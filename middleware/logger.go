package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger logs incoming requests
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log request start
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.RequestURI)

		// Call the next handler
		next.ServeHTTP(w, r)

		// Log request completion
		log.Printf("Completed %s %s in %v", r.Method, r.RequestURI, time.Since(start))
	})
}