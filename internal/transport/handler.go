package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"test/Projects/letslearn-dev/internal/service"
	"test/Projects/letslearn-dev/internal/transport/dto"
)

type TutorService interface {
	Ask(ctx context.Context, prompt string, reset bool) (service.AskResult, error)
}

type Handler struct {
	tutor TutorService
}

func NewHandler(tutor TutorService) *Handler {
	return &Handler{
		tutor: tutor,
	}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	const path = "./web"

	http.ServeFile(w, r, filepath.Join(path, "index.html"))
}

func (h *Handler) Ask(w http.ResponseWriter, r *http.Request) {
	var req dto.AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := h.tutor.Ask(r.Context(), req.Prompt, req.Reset)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		_ = json.NewEncoder(w).Encode(dto.AskResponse{
			Role:  res.Role,
			Error: err.Error(),
		})
		return
	}

	_ = json.NewEncoder(w).Encode(dto.AskResponse{
		Reply: res.Reply,
		Role:  res.Role,
	})
}
