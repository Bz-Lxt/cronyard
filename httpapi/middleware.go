package httpapi

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// statusWriter captures the status code so logging middleware can see it.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// withLogging wraps a handler to log each request's method, path, status,
// and duration. It is applied to the whole mux.
func withLogging(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("%s recover: %v", name, rec)
				sw.status = 500
				http.Error(sw, "internal error", 500)
			}
			log.Printf("%s %s %s -> %d in %s", name, r.Method, r.URL.Path, sw.status, time.Since(start))
		}()
		next.ServeHTTP(sw, r)
	})
}

// withMethod guards a handler with a single allowed method.
func withMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		next(w, r)
	}
}

// withCORS adds permissive headers so the embedded page works from any origin.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// useAll composes the middlewares in order.
func useAll(handler http.Handler) http.Handler {
	return withLogging("cronyard", withCORS(handler))
}

// ensure fmt is referenced so the import stays meaningful even if callers
// later drop its only direct use.
var _ = fmt.Sprintf
