package main

import (
	"log"
	"net/http"
	"os"
	"redditclone/internal/handler"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func stripTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && strings.HasSuffix(r.URL.Path, "/") {
			r.URL.Path = strings.TrimSuffix(r.URL.Path, "/")
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	err := sentry.Init(
		sentry.ClientOptions{
			Dsn:   os.Getenv("SENTRY_DSN"),
			Debug: true,
		})
	if err != nil {
		log.Fatal(err)
	}
	defer sentry.Flush(2 * time.Second)

	// Initialize repositories (in-memory)
	userRepo := user.NewMemoryRepo()
	postRepo := post.NewMemoryRepo()

	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "redditclone_posts",
		Help: "Curr number of posts in storage",
	}, func() float64 {
		count, _ := postRepo.Count()
		return float64(count)
	}))

	// Initialize handlers
	userHandler := handler.NewUserHandler(userRepo)
	postHandler := handler.NewPostHandler(postRepo)

	// Main router
	mux := http.NewServeMux()

	mux.Handle("GET /metrics", promhttp.Handler())

	// --- Public routes ---
	// User routes
	mux.HandleFunc("POST /api/register", userHandler.Register)
	mux.HandleFunc("POST /api/login", userHandler.Login)
	mux.HandleFunc("GET /api/user/{USER_LOGIN}", postHandler.ListByUser)

	// Post routes
	mux.HandleFunc("GET /api/posts", postHandler.List)
	mux.HandleFunc("GET /api/posts/{CATEGORY_NAME}", postHandler.ListByCategory)
	mux.HandleFunc("GET /api/post/{POST_ID}", postHandler.GetByID)

	// --- Authenticated routes ---
	authMux := http.NewServeMux()
	authMux.HandleFunc("POST /api/posts", postHandler.Add)
	authMux.HandleFunc("POST /api/post/{POST_ID}", postHandler.AddComment)
	authMux.HandleFunc("DELETE /api/post/{POST_ID}/{COMMENT_ID}", postHandler.DeleteComment)
	authMux.HandleFunc("GET /api/post/{POST_ID}/upvote", postHandler.Upvote)
	authMux.HandleFunc("GET /api/post/{POST_ID}/downvote", postHandler.Downvote)
	authMux.HandleFunc("GET /api/post/{POST_ID}/unvote", postHandler.Unvote)
	authMux.HandleFunc("DELETE /api/post/{POST_ID}", postHandler.Delete)

	// Apply Auth middleware to the authenticated router
	mux.Handle("/api/", middleware.Auth(authMux))

	// --- Static file serving ---
	// Serve static files from the html directory
	staticHTMLHandler := http.FileServer(http.Dir("./static/html"))
	mux.Handle("/", staticHTMLHandler)

	// Serve other static assets like css, js
	staticHandler := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests.",
	}, []string{"method", "code"})
	prometheus.MustRegister(requests)

	app :=
		promhttp.InstrumentHandlerCounter(requests,
			middleware.SentryMiddleware(
				middleware.LogRequest(
					stripTrailingSlash(
						mux,
					),
				),
			))

	log.Println("Starting server on :8080")
	server := &http.Server{
		Addr:         ":8080",
		Handler:      app,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
