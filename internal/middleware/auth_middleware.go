package middleware

import (
    "context"
    "net/http"
    "strings"

    "pemrograman_fungsional/internal/jwt"
)

type ctxKey string

const UserIDKey ctxKey = "user_id"

func AuthMiddleware(jwtSvc *jwt.JWTService) func(next http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            auth := r.Header.Get("Authorization")
            if auth == "" {
                http.Error(w, "Authorization header diperlukan", http.StatusUnauthorized)
                return
            }

            parts := strings.SplitN(auth, " ", 2)
            if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
                http.Error(w, "Authorization header format: Bearer <token>", http.StatusUnauthorized)
                return
            }

            token := parts[1]
            claims, err := jwtSvc.ValidateToken(token)
            if err != nil {
                http.Error(w, "Token tidak valid: "+err.Error(), http.StatusUnauthorized)
                return
            }

            // simpan user_id di context agar bisa diakses handler
            ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
