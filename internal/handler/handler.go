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
	"github.com/NGxID18/Portofolio/web/components"
)

// Handler wires HTTP routes to content stores and templ views.
type Handler struct {
	cfg           config.Config
	logger        *slog.Logger
	projects      store.ProjectStore
	readyCheckers []store.ReadinessChecker
	staticFS      fs.FS
	cvURL         string
}

// New constructs a Handler from validated dependencies.
func New(
	cfg config.Config,
	logger *slog.Logger,
	projects store.ProjectStore,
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
		projects:      projects,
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
	r.Get("/healthz", h.handleHealthz)
	r.Get("/readyz", h.handleReadyz)
	r.Get("/static/*", h.handleStatic)
	r.NotFound(h.handleNotFound)

	return r
}

func (h *Handler) pageMeta(title, description string) components.PageMeta {
	return components.PageMeta{
		Title:        title,
		Description:  description,
		SiteURL:      h.cfg.SiteURL,
		ContactEmail: h.cfg.ContactEmail,
		GitHubURL:    h.cfg.GitHubURL,
		CVURL:        h.cvURL,
	}
}

func (h *Handler) handleHome(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projects.ListProjects(r.Context())
	if err != nil {
		h.logger.Error("list_projects_failed", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	meta := h.pageMeta(
		"Fitznigel Diamond Daniel Ginting (@ngxid18)",
		"Portfolio of Fitznigel Diamond Daniel Ginting (@ngxid18) — SysAdmin & Infrastructure Engineer.",
	)
	h.render(w, r, http.StatusOK, components.HomePage(meta, projects))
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

	meta := h.pageMeta(project.Title+" — @ngxid18", project.Summary)
	h.render(w, r, http.StatusOK, components.ProjectDetailPage(meta, project))
}

func (h *Handler) handleNotFound(w http.ResponseWriter, r *http.Request) {
	meta := h.pageMeta("404 Not Found — @ngxid18", "Requested page could not be found.")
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
