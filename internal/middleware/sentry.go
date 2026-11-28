package middleware

import (
	"net/http"

	"github.com/getsentry/sentry-go"
)

func SentryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer sentry.Recover()
		next.ServeHTTP(w, r)
	})
}
