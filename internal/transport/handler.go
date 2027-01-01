package transport

import (
	"context"
	"encoding/json"
	"letslearn/internal/service"
	"letslearn/internal/transport/dto"
	"net/http"
	"path/filepath"
)

type TutorService interface {
	Ask(ctx context.Context, userID int64, prompt string, reset bool) (service.AskResult, error)
}

type Handler struct {
	tutor TutorService
}

func NewHandler(tutor TutorService) *Handler {
	return &Handler{tutor: tutor}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	const path = "./web"
	http.ServeFile(w, r, filepath.Join(path, "index.html"))
}

func (h *Handler) Ask(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		writeAuthJSON(w, http.StatusUnauthorized, dto.ErrorResponse{Error: "Требуется авторизация."})
		return
	}

	var req dto.AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := h.tutor.Ask(r.Context(), user.ID, req.Prompt, req.Reset)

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
