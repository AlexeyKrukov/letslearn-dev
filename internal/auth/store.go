package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("auth record not found")

type User struct {
	ID    int64
	Email string
}

type userCredentials struct {
	User
	passwordHash string
}

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) userByEmail(ctx context.Context, email string) (userCredentials, error) {
	var credentials userCredentials
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash
		FROM users
		WHERE email = $1 AND is_deleted = FALSE
	`, email).Scan(&credentials.ID, &credentials.Email, &credentials.passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return userCredentials{}, ErrNotFound
	}
	if err != nil {
		return userCredentials{}, fmt.Errorf("find user by email: %w", err)
	}
	return credentials, nil
}

func (s *PostgresStore) createSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, is_deleted, expires_at)
		VALUES ($1, $2, FALSE, $3)
	`, tokenHash, userID, expiresAt)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (s *PostgresStore) userBySession(ctx context.Context, tokenHash []byte) (User, error) {
	var user User
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email
		FROM sessions AS s
		JOIN users AS u ON u.id = s.user_id
		WHERE s.token_hash = $1
			AND s.is_deleted = FALSE
			AND s.expires_at > NOW()
			AND u.is_deleted = FALSE
	`, tokenHash).Scan(&user.ID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find active session: %w", err)
	}
	return user, nil
}

func (s *PostgresStore) revokeSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET is_deleted = TRUE
		WHERE token_hash = $1 AND is_deleted = FALSE
	`, tokenHash)
	if err != nil {
		return fmt.Errorf("soft delete session: %w", err)
	}
	return nil
}

func (s *PostgresStore) markExpiredSessions(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET is_deleted = TRUE
		WHERE is_deleted = FALSE AND expires_at <= NOW()
	`)
	if err != nil {
		return fmt.Errorf("soft delete expired sessions: %w", err)
	}
	return nil
}
