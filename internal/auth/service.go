package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

const SessionCookieName = "letslearn_session"

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrUnauthorized = errors.New("unauthorized")

type Service struct {
	store             *PostgresStore
	sessionTTL        time.Duration
	dummyHash         string
	passwordSemaphore chan struct{}
}

func NewService(store *PostgresStore, sessionTTL time.Duration) (*Service, error) {
	dummyHash, err := HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	return &Service{
		store:             store,
		sessionTTL:        sessionTTL,
		dummyHash:         dummyHash,
		passwordSemaphore: make(chan struct{}, 2),
	}, nil
}

func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized {
		return "", errors.New("invalid email")
	}
	at := strings.LastIndex(normalized, "@")
	dot := strings.LastIndex(normalized, ".")
	if at <= 0 || dot < at+2 || dot == len(normalized)-1 || len(normalized) > 254 {
		return "", errors.New("invalid email")
	}
	return normalized, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (User, string, time.Time, error) {
	normalizedEmail, emailErr := NormalizeEmail(email)
	if emailErr == nil && password != "" {
		credentials, err := s.store.userByEmail(ctx, normalizedEmail)
		if err == nil {
			valid, verifyErr := s.verifyPassword(ctx, credentials.passwordHash, password)
			if verifyErr != nil {
				return User{}, "", time.Time{}, verifyErr
			}
			if valid {
				return s.createSession(ctx, credentials.User)
			}
		} else if !errors.Is(err, ErrNotFound) {
			return User{}, "", time.Time{}, err
		} else {
			if _, err := s.verifyPassword(ctx, s.dummyHash, password); err != nil {
				return User{}, "", time.Time{}, err
			}
		}
	} else {
		if _, err := s.verifyPassword(ctx, s.dummyHash, password); err != nil {
			return User{}, "", time.Time{}, err
		}
	}

	return User{}, "", time.Time{}, ErrInvalidCredentials
}

func (s *Service) createSession(ctx context.Context, user User) (User, string, time.Time, error) {
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return User{}, "", time.Time{}, fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	expiresAt := time.Now().UTC().Add(s.sessionTTL)
	if err := s.store.createSession(ctx, user.ID, hashToken(token), expiresAt); err != nil {
		return User{}, "", time.Time{}, err
	}
	return user, token, expiresAt, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthorized
	}
	user, err := s.store.userBySession(ctx, hashToken(token))
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.revokeSession(ctx, hashToken(token))
}

func (s *Service) MarkExpiredSessions(ctx context.Context) error {
	return s.store.markExpiredSessions(ctx)
}

func (s *Service) verifyPassword(ctx context.Context, encodedHash, password string) (bool, error) {
	select {
	case s.passwordSemaphore <- struct{}{}:
		defer func() { <-s.passwordSemaphore }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	return VerifyPassword(encodedHash, password)
}

func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
