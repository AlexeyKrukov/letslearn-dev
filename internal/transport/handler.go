package transport

import (
	"net/http"
	"path/filepath"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	const path = "./web"

	http.ServeFile(w, r, filepath.Join(path, "index.html"))
}
