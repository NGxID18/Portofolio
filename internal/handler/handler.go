package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"github.com/NGxID18/Portofolio/internal/config"
	"github.com/NGxID18/Portofolio/internal/middleware"
	"github.com/NGxID18/Portofolio/internal/store"
	"github.com/NGxID18/Portofolio/internal/telemetry"
	"github.com/NGxID18/Portofolio/web/components"
)

// Handler wires HTTP routes to telemetry, content stores, and templ views.
type Handler struct {
	cfg           config.Config
	logger        *slog.Logger
	telemetry     *telemetry.Collector
	projects      store.ProjectStore
	writeups      store.WriteupStore
	cliLimiter    store.RateLimiter
	readyCheckers []store.ReadinessChecker
	staticFS      fs.FS
	cvURL         string
}

// New constructs a Handler from validated dependencies.
func New(
	cfg config.Config,
	logger *slog.Logger,
	tel *telemetry.Collector,
	projects store.ProjectStore,
	writeups store.WriteupStore,
	cliLimiter store.RateLimiter,
	embeddedWebFS fs.FS,
	readyCheckers ...store.ReadinessChecker,
) (*Handler, error) {
	subStatic, err := fs.Sub(embeddedWebFS, "static")
	if err != nil {
		return nil, err
	}

	cvURL := cfg.CVURL
	if cvURL == "" {
		if _, err := fs.Stat(subStatic, "docs/cv.pdf"); err == nil {
			cvURL = "/static/docs/cv.pdf"
		}
	}

	return &Handler{
		cfg:           cfg,
		logger:        logger,
		telemetry:     tel,
		projects:      projects,
		writeups:      writeups,
		cliLimiter:    cliLimiter,
		readyCheckers: readyCheckers,
		staticFS:      subStatic,
		cvURL:         cvURL,
	}, nil
}

// Routes configures the application HTTP router and security middleware chain.
func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer(h.logger))
	r.Use(middleware.RequestLogger(h.logger))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.MaxBodyBytes(1 << 20))

	r.Get("/", h.handleHome)
	r.Get("/projects/{slug}", h.handleProjectDetail)
	r.Get("/writeups/{slug}", h.handleWriteupDetail)
	r.Get("/api/telemetry", h.handleTelemetry)
	r.With(middleware.RateLimit(h.cliLimiter, h.logger)).Get("/api/cli", h.handleCLI)
	r.Get("/healthz", h.handleHealthz)
	r.Get("/readyz", h.handleReadyz)
	r.Get("/static/*", h.handleStatic)
	r.NotFound(h.handleNotFound)

	return r
}

func (h *Handler) pageMeta(title, description, activeNav string, snap telemetry.Snapshot) components.PageMeta {
	return components.PageMeta{
		Title:        title,
		Description:  description,
		SiteURL:      h.cfg.SiteURL,
		ContactEmail: h.cfg.ContactEmail,
		GitHubURL:    h.cfg.GitHubURL,
		CVURL:        h.cvURL,
		OSLabel:      snap.OS,
		Arch:         snap.Architecture,
		ActiveNav:    activeNav,
	}
}

func (h *Handler) handleHome(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projects.ListProjects(r.Context())
	if err != nil {
		h.logger.Error("list_projects_failed", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	writeups, err := h.writeups.ListWriteups(r.Context())
	if err != nil {
		h.logger.Error("list_writeups_failed", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	snap := h.telemetry.Snapshot()
	meta := h.pageMeta(
		"Fitznigel Diamond Daniel Ginting (@ngxid18) — Infrastructure Engineer",
		"Portfolio of Fitznigel Diamond Daniel Ginting (@ngxid18): Linux & Windows administration, Btrfs CoW storage, rootless containers, and hardened network architecture.",
		"home",
		snap,
	)
	h.render(w, r, http.StatusOK, components.HomePage(meta, snap, projects, writeups))
}

func (h *Handler) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	project, err := h.projects.GetProjectBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.handleNotFound(w, r)
			return
		}
		h.logger.Error("get_project_failed", "slug", slug, "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	snap := h.telemetry.Snapshot()
	meta := h.pageMeta(project.Title+" — @ngxid18", project.Summary, "projects", snap)
	h.render(w, r, http.StatusOK, components.ProjectDetailPage(meta, project))
}

func (h *Handler) handleWriteupDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	writeup, err := h.writeups.GetWriteupBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.handleNotFound(w, r)
			return
		}
		h.logger.Error("get_writeup_failed", "slug", slug, "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	snap := h.telemetry.Snapshot()
	meta := h.pageMeta(writeup.Title+" — @ngxid18", writeup.Summary, "writeups", snap)
	h.render(w, r, http.StatusOK, components.WriteupDetailPage(meta, writeup))
}

func (h *Handler) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	snap := h.telemetry.Snapshot()
	h.render(w, r, http.StatusOK, components.TelemetryPanel(snap))
}

func (h *Handler) handleNotFound(w http.ResponseWriter, r *http.Request) {
	snap := h.telemetry.Snapshot()
	meta := h.pageMeta("404 Not Found — @ngxid18", "Requested page could not be found.", "", snap)
	h.render(w, r, http.StatusNotFound, components.NotFoundPage(meta))
}

func (h *Handler) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]string, len(h.readyCheckers))
	for _, checker := range h.readyCheckers {
		if err := checker.Ping(ctx); err != nil {
			h.logger.Warn("readiness_check_failed", "dependency", checker.Name(), "error", err)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "unavailable",
				"failed": checker.Name(),
			})
			return
		}
		checks[checker.Name()] = "ok"
	}

	if len(checks) == 0 {
		checks["storage"] = "seed-memory"
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ready",
		"checks": checks,
	})
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, status int, cmp templ.Component) {
	var buf bytes.Buffer
	if err := cmp.Render(r.Context(), &buf); err != nil {
		h.logger.Error("templ_render_failed", "path", r.URL.Path, "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}
