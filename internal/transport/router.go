package transport

import (
	"mime"
	"net/http"
	"net/url"
	"strings"

	"letslearn/internal/transport/dto"
)

func NewRouter(h *Handler, authHandler *AuthHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", h.Index)
	mux.HandleFunc("POST /api/auth/login", apiMutation(authHandler.Login))
	mux.HandleFunc("GET /api/auth/me", authHandler.RequireUser(authHandler.Me))
	mux.HandleFunc("POST /api/auth/logout", apiMutation(authHandler.Logout))
	mux.HandleFunc("POST /api/ask", apiMutation(authHandler.RequireUser(h.Ask)))

	return mux
}

func apiMutation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
				writeAuthJSON(w, http.StatusForbidden, dto.ErrorResponse{Error: "Запрос отклонён."})
				return
			}
		}

		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || contentType != "application/json" {
			writeAuthJSON(w, http.StatusUnsupportedMediaType, dto.ErrorResponse{Error: "Ожидается application/json."})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next(w, r)
	}
}
