package web

import (
	"embed"
	"net/http"
)

//go:embed static/index.html static/app.js static/style.css static/v2.html static/v2.js static/v2.css
var staticFS embed.FS

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	serveStatic(w, "text/html; charset=utf-8", "index.html")
}

// handleV2 serves the Mission Control ADE shell. It is read-only: every
// control present in the page reads the v1 API, and no mutation is offered.
func (s *Server) handleV2(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v2" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	serveStatic(w, "text/html; charset=utf-8", "v2.html")
}

func serveStatic(w http.ResponseWriter, contentType, name string) {
	data, err := staticFS.ReadFile("static/" + name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleJS(w http.ResponseWriter, _ *http.Request) {
	serveStatic(w, "application/javascript; charset=utf-8", "app.js")
}

func (s *Server) handleCSS(w http.ResponseWriter, _ *http.Request) {
	serveStatic(w, "text/css; charset=utf-8", "style.css")
}

func (s *Server) handleV2JS(w http.ResponseWriter, _ *http.Request) {
	serveStatic(w, "application/javascript; charset=utf-8", "v2.js")
}

func (s *Server) handleV2CSS(w http.ResponseWriter, _ *http.Request) {
	serveStatic(w, "text/css; charset=utf-8", "v2.css")
}
