package handler

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NGxID18/Portofolio/internal/config"
	"github.com/NGxID18/Portofolio/internal/store"
	"github.com/NGxID18/Portofolio/web"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Config{
		Host:         "127.0.0.1",
		Port:         "8080",
		AppEnv:       "test",
		SiteURL:      "http://localhost:8080",
		ContactEmail: "ngxid18@gmail.com",
		GitHubURL:    "https://github.com/NGxID18",
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	projects := store.NewSeedContentStore()

	h, err := New(cfg, logger, projects, web.StaticFS)
	if err != nil {
		t.Fatalf("handler.New failed: %v", err)
	}
	return h.Routes()
}

func TestPublicRoutesAndSecurityHeaders(t *testing.T) {
	router := newTestRouter(t)

	cases := []struct {
		path   string
		status int
		want   string
	}{
		{"/", http.StatusOK, "Fitznigel Diamond"},
		{"/projects/btrfs-manager", http.StatusOK, "BTRFS Manager for Cockpit"},
		{"/projects/missing", http.StatusNotFound, "404"},
		{"/healthz", http.StatusOK, `"status":"ok"`},
		{"/readyz", http.StatusOK, `"status":"ready"`},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, tc.status)
		}
		if rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("GET %s missing X-Frame-Options=DENY", tc.path)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s missing X-Content-Type-Options=nosniff", tc.path)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("GET %s missing Content-Security-Policy", tc.path)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("GET %s body missing %q", tc.path, tc.want)
		}
	}
}

func TestStaticDisablesDirectoryListingAndDotfiles(t *testing.T) {
	router := newTestRouter(t)

	for _, p := range []string{"/static/", "/static/js/", "/static/css/.gitkeep", "/static/../go.mod"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", p, rec.Code)
		}
	}
}
