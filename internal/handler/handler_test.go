package handler

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NGxID18/Portofolio/internal/config"
	"github.com/NGxID18/Portofolio/internal/store"
	"github.com/NGxID18/Portofolio/internal/telemetry"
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
	tel := telemetry.NewCollector("test-node", false)
	content := store.NewSeedContentStore()
	limiter := store.NewMemoryRateLimiter(100, time.Minute)

	h, err := New(cfg, logger, tel, content, content, limiter, web.StaticFS)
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
		{"/writeups/rootless-podman-cockpit-pod", http.StatusOK, "PostgreSQL 18"},
		{"/api/telemetry", http.StatusOK, "Memory:"},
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
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("GET %s body missing %q", tc.path, tc.want)
		}
	}
}

func TestCLIEscapesXSS(t *testing.T) {
	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, `/api/cli?cmd=%3Cscript%3Ealert(1)%3C%2Fscript%3E`, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatalf("unescaped script tag returned in CLI output: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("expected HTML-escaped output, got: %s", body)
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
