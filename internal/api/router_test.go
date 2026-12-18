package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"v-monitor/config"
	"v-monitor/internal/collector"
)

func TestAPIRoutes(t *testing.T) {
	cfg := config.Config{
		IntervalS:       5,
		StaticIntervalS: 7200,
		HTTPPort:        ":61208",
		Umbrals: config.Umbrals{
			CPUMax:  85.0,
			RAMMax:  20.0,
			DiskMax: 90.0,
		},
	}

	cache := collector.NewCache(cfg)
	cache.CollectStatic()
	cache.CollectStorage()
	cache.CollectContainers()
	cache.CollectFast()

	router := NewRouter(cache)

	routes := []string{
		"/",
		"/api/all",
		"/api/static",
		"/api/overview",
		"/api/dynamic",
		"/api/storage",
		"/api/storage/top",
		"/api/storage/top?limit=5",
		"/api/network",
		"/api/network?all=true",
		"/api/containers",
		"/api/processes",
		"/api/processes?limit=5",
		"/api/alerts",
		"/api/health",
		"/health",
	}

	for _, path := range routes {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s returned status %d", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("%s returned Content-Type %q", path, ct)
		}

		var js any
		if err := json.Unmarshal(rec.Body.Bytes(), &js); err != nil {
			t.Fatalf("%s returned invalid JSON: %v", path, err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/containers/does-not-exist", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing container, got %d", rec.Code)
	}
}
