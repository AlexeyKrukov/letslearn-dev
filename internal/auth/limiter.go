package auth

import (
	"sync"
	"time"
)

const (
	loginFailureLimit  = 5
	loginBlockDuration = 15 * time.Minute
	loginEntryTTL      = time.Hour
)

type loginAttempt struct {
	failures     int
	blockedUntil time.Time
	lastSeen     time.Time
}

type LoginLimiter struct {
	mu       sync.Mutex
	attempts map[string]*loginAttempt
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{attempts: make(map[string]*loginAttempt)}
}

func (l *LoginLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.cleanup(now)
	attempt := l.attempts[key]
	if attempt == nil {
		return true
	}
	attempt.lastSeen = now
	if attempt.blockedUntil.After(now) {
		return false
	}
	if !attempt.blockedUntil.IsZero() {
		attempt.failures = 0
		attempt.blockedUntil = time.Time{}
	}
	return true
}

func (l *LoginLimiter) Failure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	attempt := l.attempts[key]
	if attempt == nil {
		attempt = &loginAttempt{}
		l.attempts[key] = attempt
	}
	attempt.lastSeen = now
	attempt.failures++
	if attempt.failures >= loginFailureLimit {
		attempt.blockedUntil = now.Add(loginBlockDuration)
	}
}

func (l *LoginLimiter) Success(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if attempt := l.attempts[key]; attempt != nil {
		attempt.failures = 0
		attempt.blockedUntil = time.Time{}
		attempt.lastSeen = time.Now()
	}
}

func (l *LoginLimiter) cleanup(now time.Time) {
	for key, attempt := range l.attempts {
		if now.Sub(attempt.lastSeen) > loginEntryTTL {
			delete(l.attempts, key)
		}
	}
}
