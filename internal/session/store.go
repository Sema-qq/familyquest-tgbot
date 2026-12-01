package session

import (
	"sync"
	"time"
)

type Step string

const (
	StepNone             Step = ""
	StepLogin            Step = "login"
	StepPassword         Step = "password"
	StepSubmitComment    Step = "submit_comment"
	StepRejectionComment Step = "rejection_comment"
)

type Session struct {
	Token       string
	ExpiresAt   time.Time
	Role        string
	Login       string
	Step        Step
	PendingID   string
	PendingDate string
}

func (s Session) Authorized(now time.Time) bool {
	return s.Token != "" && now.Before(s.ExpiresAt)
}

type Store interface {
	Get(userID int64) (Session, bool)
	Set(userID int64, session Session)
	Delete(userID int64)
}

type MemoryStore struct {
	mu       sync.RWMutex
	sessions map[int64]Session
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{sessions: make(map[int64]Session)}
}

func (s *MemoryStore) Get(userID int64) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.sessions[userID]
	return value, ok
}

func (s *MemoryStore) Set(userID int64, session Session) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[userID] = session
}

func (s *MemoryStore) Delete(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, userID)
}
