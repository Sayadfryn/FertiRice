package middleware

import (
	"context"
	"fertirice/internal/jwt"
	"fertirice/pkg/response"
	"fertirice/pkg/router"
	"net/http"
	"strings"
	"time"
)


type contextKey string

const (
	userIDKey   contextKey = "user_id"
	usernameKey contextKey = "username"
)

func extractToken(r *http.Request) string {
	bearerToken := r.Header.Get("Authorization")
	return parseBearer(bearerToken)
}

func parseBearer(bearerToken string) string {
	if len(bearerToken) > 7 && strings.ToUpper(bearerToken[0:7]) == "BEARER " {
		return bearerToken[7:]
	}
	return ""
}

func createErrorResponse(w http.ResponseWriter, message string) {
	response.Error(w, http.StatusUnauthorized, message)
}

func JWTAuth() router.Middleware {
	return createJWTMiddleware(jwt.ValidateToken)
}

func createJWTMiddleware(validateFn func(string, string) (*jwt.Claims, error)) router.Middleware {
	return func(next router.HandlerFunc) router.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r)

			if token == "" {
				createErrorResponse(w, "Unauthorized: No token provided")
				return
			}

			claims, err := validateFn(token, "fertirice-secret-key-2025")
			if err != nil {
				createErrorResponse(w, "Unauthorized: Invalid token")
				return
			}

			ctx := addClaimsToContext(r.Context(), claims)
			
			next(w, r.WithContext(ctx))
		}
	}
}

func addClaimsToContext(ctx context.Context, claims *jwt.Claims) context.Context {
	ctx = context.WithValue(ctx, userIDKey, claims.UserID)
	ctx = context.WithValue(ctx, usernameKey, claims.Username)
	return ctx
}


func GetUserID(r *http.Request) string {
	if userID, ok := r.Context().Value(userIDKey).(string); ok {
		return userID
	}
	return ""
}

func GetUsername(r *http.Request) string {
	if username, ok := r.Context().Value(usernameKey).(string); ok {
		return username
	}
	return ""
}

func CORS() router.Middleware {
	return func(next router.HandlerFunc) router.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, X-Requested-With")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next(w, r)
		}
	}
}


func Logger() router.Middleware {
	return func(next router.HandlerFunc) router.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next(rw, r)

			logRequest(createLogEntry(r, rw.statusCode, time.Since(start)))
		}
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

type LogEntry struct {
	Method     string
	Path       string
	StatusCode int
	Duration   time.Duration
	Timestamp  time.Time
}

func createLogEntry(r *http.Request, statusCode int, duration time.Duration) LogEntry {
	return LogEntry{
		Method:     r.Method,
		Path:       r.URL.Path,
		StatusCode: statusCode,
		Duration:   duration,
		Timestamp:  time.Now(),
	}
}

func logRequest(entry LogEntry) {
	formatted := formatLogEntry(entry)
	println(formatted)
}

func formatLogEntry(entry LogEntry) string {
	return entry.Timestamp.Format("2006-01-02 15:04:05") + " | " +
		entry.Method + " " + entry.Path + " | " +
		"Status: " + string(rune(entry.StatusCode)) + " | " +
		"Duration: " + entry.Duration.String()
}


func RateLimit(maxRequests int, window time.Duration) router.Middleware {
	limiter := createRateLimiter(maxRequests, window)

	return func(next router.HandlerFunc) router.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			clientIP := r.RemoteAddr

			if !limiter.Allow(clientIP) {
				response.Error(w, http.StatusTooManyRequests, "Rate limit exceeded")
				return
			}

			next(w, r)
		}
	}
}

type rateLimiter struct {
	maxRequests int
	window      time.Duration
	requests    map[string][]time.Time
}

func createRateLimiter(maxRequests int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		maxRequests: maxRequests,
		window:      window,
		requests:    make(map[string][]time.Time),
	}
}

func (rl *rateLimiter) Allow(clientIP string) bool {
	now := time.Now()
	
	rl.requests[clientIP] = filterRecentRequests(rl.requests[clientIP], now, rl.window)

	if len(rl.requests[clientIP]) >= rl.maxRequests {
		return false
	}

	rl.requests[clientIP] = append(rl.requests[clientIP], now)
	return true
}

func filterRecentRequests(requests []time.Time, now time.Time, window time.Duration) []time.Time {
	cutoff := now.Add(-window)
	result := make([]time.Time, 0)
	
	for _, reqTime := range requests {
		if reqTime.After(cutoff) {
			result = append(result, reqTime)
		}
	}
	
	return result
}