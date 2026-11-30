package handler

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/static/")
	cleaned := path.Clean(rel)

	if cleaned == "" || cleaned == "." || strings.HasPrefix(cleaned, "..") {
		http.NotFound(w, r)
		return
	}

	// Block hidden files (e.g. .gitkeep) and prevent directory listing.
	for _, seg := range strings.Split(cleaned, "/") {
		if strings.HasPrefix(seg, ".") {
			http.NotFound(w, r)
			return
		}
	}

	info, err := fs.Stat(h.staticFS, cleaned)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	if strings.HasSuffix(cleaned, "htmx.min.js") {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}

	http.ServeFileFS(w, r, h.staticFS, cleaned)
}
