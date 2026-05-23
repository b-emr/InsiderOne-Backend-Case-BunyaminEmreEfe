package httpapi

import (
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

const staticDir = "web/static"

// registerStaticRoutes serves the SPA at GET / and assets under /static/*.
func registerStaticRoutes(r chi.Router) {
	fileServer := http.FileServer(http.Dir(staticDir))

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, filepath.Join(staticDir, "index.html"))
	})
	r.Handle("/static/*", http.StripPrefix("/static", fileServer))
}
