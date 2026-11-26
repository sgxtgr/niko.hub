package exam

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Engine coordinates session transitions and grading. The store boundary is
// deliberately small so the HTTP layer can replace this in-memory map with
// PostgreSQL transactions without changing the domain rules.
type Engine struct {
	mu       sync.Mutex
	kim      KIM
	sessions map[uuid.UUID]Session
}

func NewEngine(kim KIM) *Engine {
	return &Engine{kim: kim, sessions: make(map[uuid.UUID]Session)}
}

func (e *Engine) Start(now time.Time, studentID, testID, versionID uuid.UUID, mode Mode, duration time.Duration) (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	session, err := NewSession(now, studentID, testID, versionID, mode, duration)
	if err != nil {
		return Session{}, err
	}
	for _, existing := range e.sessions {
		if existing.StudentID == studentID && existing.TestID == testID && existing.State == StateActive {
			return Session{}, ErrActiveSession
		}
	}
	e.sessions[session.ID] = session
	return session, nil
}

func (e *Engine) Stop(id uuid.UUID, now time.Time) (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	session, ok := e.sessions[id]
	if !ok {
		return Session{}, ErrInvalidSession
	}
	err := session.Stop(now)
	e.sessions[id] = session
	return session, err
}

func (e *Engine) Advance(id uuid.UUID, now time.Time) (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	session, ok := e.sessions[id]
	if !ok {
		return Session{}, ErrInvalidSession
	}
	err := session.Advance(now)
	e.sessions[id] = session
	return session, err
}

func (e *Engine) Submit(id uuid.UUID, now time.Time, answers map[string]any, teacherScores map[string]int) (Session, Result, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	session, ok := e.sessions[id]
	if !ok {
		return Session{}, Result{}, ErrInvalidSession
	}
	result, err := e.kim.Grade(answers, teacherScores)
	if err != nil {
		return session, Result{}, err
	}
	if err := session.Submit(now); err != nil {
		e.sessions[id] = session
		return session, Result{}, err
	}
	e.sessions[id] = session
	return session, result, nil
}
