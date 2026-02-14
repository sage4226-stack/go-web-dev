package middleware

import (
	"log"
	"net/http"
	"time"
)

func RequestLog() Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			h.ServeHTTP(w, r)
			log.Printf(
				"Method: %s | Path: %s | Duration: %v",
				r.Method, r.URL.Path, time.Since(start),
			)
		})
	}
}
