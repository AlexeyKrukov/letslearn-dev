package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"letslearn/internal/auth"
	"letslearn/internal/transport/dto"
)

type userContextKey struct{}

type AuthHandler struct {
	service      *auth.Service
	limiter      *auth.LoginLimiter
	cookieSecure bool
	logger       *slog.Logger
}

func NewAuthHandler(service *auth.Service, cookieSecure bool, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		service:      service,
		limiter:      auth.NewLoginLimiter(),
		cookieSecure: cookieSecure,
		logger:       logger,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	key := loginAttemptKey(r)
	if !h.limiter.Allow(key) {
		writeAuthJSON(w, http.StatusTooManyRequests, dto.ErrorResponse{Error: "Слишком много попыток входа. Повторите позже."})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req dto.LoginRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeAuthJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "Некорректный запрос."})
		return
	}
	key += "|" + strings.ToLower(strings.TrimSpace(req.Email))
	if !h.limiter.Allow(key) {
		writeAuthJSON(w, http.StatusTooManyRequests, dto.ErrorResponse{Error: "Слишком много попыток входа. Повторите позже."})
		return
	}

	user, token, expiresAt, err := h.service.Login(r.Context(), req.Email, req.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		h.limiter.Failure(key)
		writeAuthJSON(w, http.StatusUnauthorized, dto.ErrorResponse{Error: "Неверный email или пароль."})
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "login failed", "error", err)
		writeAuthJSON(w, http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера."})
		return
	}

	h.limiter.Success(key)
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	writeAuthJSON(w, http.StatusOK, dto.AuthResponse{User: dto.UserResponse{Email: user.Email}})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, _ := UserFromContext(r.Context())
	writeAuthJSON(w, http.StatusOK, dto.AuthResponse{User: dto.UserResponse{Email: user.Email}})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token := ""
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
		token = cookie.Value
	}
	if err := h.service.Logout(r.Context(), token); err != nil {
		h.logger.ErrorContext(r.Context(), "logout failed", "error", err)
		writeAuthJSON(w, http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера."})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(auth.SessionCookieName)
		if err != nil {
			writeAuthJSON(w, http.StatusUnauthorized, dto.ErrorResponse{Error: "Требуется авторизация."})
			return
		}
		user, err := h.service.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, auth.ErrUnauthorized) {
			writeAuthJSON(w, http.StatusUnauthorized, dto.ErrorResponse{Error: "Требуется авторизация."})
			return
		}
		if err != nil {
			h.logger.ErrorContext(r.Context(), "authenticate request", "error", err)
			writeAuthJSON(w, http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера."})
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey{}, user)
		next(w, r.WithContext(ctx))
	}
}

func UserFromContext(ctx context.Context) (auth.User, bool) {
	user, ok := ctx.Value(userContextKey{}).(auth.User)
	return user, ok
}

func loginAttemptKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeAuthJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
