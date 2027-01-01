package http

import (
	"net/http"
	"path/filepath"
)

func NewRouter(staticDir string) http.Handler {
	mux := http.NewServeMux()

	indexPath := filepath.Join(staticDir, "index.html")
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, indexPath)
	})

	return mux
}
