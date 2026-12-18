package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"v-monitor/config"
	"v-monitor/core"
)

func TestEndpoints(t *testing.T) {
	cfg := config.Config{
		IntervalS:       5,
		StaticIntervalS: 7200,
		HTTPPort:        ":8080",
		Umbrals: config.Umbrals{
			CPUMax:  85.0,
			RAMMax:  20.0,
			DiskMax: 90.0,
		},
	}

	m := core.NewMonitor(cfg)
	m.CollectStatic()
	m.CollectDynamic()

	handler := NewHandler(m)

	endpoints := []string{"/", "/api/all", "/api/dynamic", "/api/static", "/health"}
	for _, path := range endpoints {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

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
}
