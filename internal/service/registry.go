package service

import (
	"context"
	"sync"
	"time"
)

type tutorRegistryEntry struct {
	tutor      *TutorService
	references int
	lastUsed   time.Time
}

type TutorRegistry struct {
	llm     LLMRunner
	mu      sync.Mutex
	entries map[int64]*tutorRegistryEntry
}

func NewTutorRegistry(llm LLMRunner) *TutorRegistry {
	return &TutorRegistry{
		llm:     llm,
		entries: make(map[int64]*tutorRegistryEntry),
	}
}

func (r *TutorRegistry) Ask(ctx context.Context, userID int64, prompt string, reset bool) (AskResult, error) {
	r.mu.Lock()
	entry := r.entries[userID]
	if entry == nil {
		entry = &tutorRegistryEntry{tutor: NewTutorService(r.llm), lastUsed: time.Now()}
		r.entries[userID] = entry
	}
	entry.references++
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		entry.references--
		entry.lastUsed = time.Now()
		r.mu.Unlock()
	}()

	return entry.tutor.Ask(ctx, prompt, reset)
}

func (r *TutorRegistry) EvictIdle(maxIdle time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for userID, entry := range r.entries {
		if entry.references == 0 && time.Since(entry.lastUsed) > maxIdle {
			delete(r.entries, userID)
		}
	}
}
