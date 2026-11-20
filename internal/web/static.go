package web

import (
	"embed"
	"net/http"
)

//go:embed static/index.html static/app.js static/style.css
var staticFS embed.FS

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	data, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func serveFile(w http.ResponseWriter, contentType, name string) {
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
	serveFile(w, "application/javascript; charset=utf-8", "app.js")
}

func (s *Server) handleCSS(w http.ResponseWriter, _ *http.Request) {
	serveFile(w, "text/css; charset=utf-8", "style.css")
}
