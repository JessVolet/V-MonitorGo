package api

import (
	"log"
	"net/http"
	"time"
	"v-monitor/internal/collector"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		target := r.URL.Path
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}

		level := "HTTP"
		if rec.status >= 400 {
			level = "HTTP ERROR"
		}
		log.Printf("[%s] %s %s -> %d (%s) from %s",
			level, r.Method, target, rec.status, time.Since(start).Round(time.Microsecond), r.RemoteAddr)
	})
}

func NewRouter(cache *collector.Cache) http.Handler {
	h := NewHandler(cache)
	mux := http.NewServeMux()

	mux.HandleFunc("/", h.All)
	mux.HandleFunc("/api/all", h.All)
	mux.HandleFunc("/api/static", h.Static)
	mux.HandleFunc("/api/overview", h.Overview)
	mux.HandleFunc("/api/dynamic", h.Overview)
	mux.HandleFunc("/api/storage", h.Storage)
	mux.HandleFunc("/api/storage/top", h.StorageTop)
	mux.HandleFunc("/api/network", h.Network)
	mux.HandleFunc("/api/containers", h.Containers)
	mux.HandleFunc("/api/containers/", h.ContainerByID)
	mux.HandleFunc("/api/processes", h.Processes)
	mux.HandleFunc("/api/alerts", h.Alerts)
	mux.HandleFunc("/api/health", h.Health)
	mux.HandleFunc("/health", h.Health)

	return loggingMiddleware(mux)
}

func NewServer(addr string, cache *collector.Cache) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      NewRouter(cache),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
}
