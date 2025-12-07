package router

import (
	"context"
	"net/http"
	"strings"
)

type HandlerFunc func(http.ResponseWriter, *http.Request)

type Middleware func(HandlerFunc) HandlerFunc

type Route struct {
	Method      string
	Path        string
	Handler     HandlerFunc
	Middlewares []Middleware
}

type Router struct {
	routes      []Route
	middlewares []Middleware
}


func New() *Router {
	return &Router{
		routes:      make([]Route, 0),
		middlewares: make([]Middleware, 0),
	}
}


func matchPath(pattern, path string) (bool, map[string]string) {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	if len(patternParts) != len(pathParts) {
		return false, nil
	}

	params := make(map[string]string)
	
	for i, part := range patternParts {
		if strings.HasPrefix(part, ":") {
			paramName := strings.TrimPrefix(part, ":")
			params[paramName] = pathParts[i]
		} else if part != pathParts[i] {
			return false, nil
		}
	}

	return true, params
}


func (r *Router) Use(middleware Middleware) {
	r.middlewares = append(r.middlewares, middleware)
}

func applyMiddlewares(handler HandlerFunc, middlewares []Middleware) HandlerFunc {
	return reduceRight(middlewares, handler, func(h HandlerFunc, m Middleware) HandlerFunc {
		return m(h)
	})
}

func reduceRight[T any, R any](slice []T, initial R, fn func(R, T) R) R {
	result := initial
	for i := len(slice) - 1; i >= 0; i-- {
		result = fn(result, slice[i])
	}
	return result
}


func (r *Router) GET(path string, handler HandlerFunc, middlewares ...Middleware) {
	r.addRoute("GET", path, handler, middlewares)
}

func (r *Router) POST(path string, handler HandlerFunc, middlewares ...Middleware) {
	r.addRoute("POST", path, handler, middlewares)
}

func (r *Router) PUT(path string, handler HandlerFunc, middlewares ...Middleware) {
	r.addRoute("PUT", path, handler, middlewares)
}

func (r *Router) DELETE(path string, handler HandlerFunc, middlewares ...Middleware) {
	r.addRoute("DELETE", path, handler, middlewares)
}

func (r *Router) OPTIONS(path string, handler HandlerFunc, middlewares ...Middleware) {
	r.addRoute("OPTIONS", path, handler, middlewares)
}

func (r *Router) addRoute(method, path string, handler HandlerFunc, middlewares []Middleware) {
	r.routes = append(r.routes, Route{
		Method:      method,
		Path:        path,
		Handler:     handler,
		Middlewares: middlewares,
	})
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, X-Requested-With")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Max-Age", "86400")
	
	if req.Method == "OPTIONS" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	
	route, params := r.findRoute(req.Method, req.URL.Path)
	
	if route == nil {
		http.NotFound(w, req)
		return
	}

	if len(params) > 0 {
		req = withParams(req, params)
	}

	allMiddlewares := append(r.middlewares, route.Middlewares...)
	
	finalHandler := applyMiddlewares(route.Handler, allMiddlewares)
	finalHandler(w, req)
}

func (r *Router) findRoute(method, path string) (*Route, map[string]string) {
	for _, route := range r.routes {
		if route.Method == method {
			if matched, params := matchPath(route.Path, path); matched {
				return &route, params
			}
		}
	}
	return nil, nil
}


type contextKey string

const paramsKey contextKey = "params"

func withParams(r *http.Request, params map[string]string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, paramsKey, params)
	return r.WithContext(ctx)
}

func getParams(r *http.Request) map[string]string {
	params, ok := r.Context().Value(paramsKey).(map[string]string)
	if !ok {
		return make(map[string]string)
	}
	return params
}


func Param(r *http.Request, name string) string {
	params := getParams(r)
	
	if value, ok := params[name]; ok {
		return value
	}
	
	return ""
}

func Params(r *http.Request) map[string]string {
	return getParams(r)
}

func HasParam(r *http.Request, name string) bool {
	params := getParams(r)
	_, exists := params[name]
	return exists
}

func Query(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

func QueryOr(r *http.Request, key, defaultValue string) string {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	return value
}