package middleware

import (
	"log"
	"net/http"
	"time"
)

func LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		start := time.Now()
		defer func() {
			log.Printf("%s %s %s", r.Method, path, time.Since(start))
		}()
		next.ServeHTTP(w, r)
	})
}
