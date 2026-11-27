package exam

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Mode string

const (
	ModePractice   Mode = "practice"
	ModeSimulation Mode = "simulation"
)

type State string

const (
	StateActive    State = "active"
	StateSubmitted State = "submitted"
	StateExpired   State = "expired"
)

const DefaultSubmissionGrace = 15 * time.Minute

var (
	ErrInvalidSession    = errors.New("invalid session")
	ErrSessionNotActive  = errors.New("session is not active")
	ErrSubmissionExpired = errors.New("submission window has expired")
	ErrInvalidMode       = errors.New("invalid session mode")
	ErrActiveSession     = errors.New("an active session already exists")
	ErrInvalidAnswer     = errors.New("invalid answer")
	ErrQuestionNotFound  = errors.New("question not found")
	ErrScoreOutOfRange   = errors.New("score is out of range")
)

type Session struct {
	ID         uuid.UUID
	StudentID  uuid.UUID
	TestID     uuid.UUID
	VersionID  uuid.UUID
	Mode       Mode
	State      State
	StartedAt  time.Time
	DeadlineAt *time.Time
	ClosedAt   *time.Time
	Grace      time.Duration
}

func NewSession(now time.Time, studentID, testID, versionID uuid.UUID, mode Mode, duration time.Duration) (Session, error) {
	if studentID == uuid.Nil || testID == uuid.Nil || versionID == uuid.Nil {
		return Session{}, ErrInvalidSession
	}
	if mode != ModePractice && mode != ModeSimulation {
		return Session{}, ErrInvalidMode
	}
	if mode == ModeSimulation && duration <= 0 {
		return Session{}, ErrInvalidSession
	}
	now = now.UTC()
	s := Session{ID: uuid.New(), StudentID: studentID, TestID: testID, VersionID: versionID, Mode: mode, State: StateActive, StartedAt: now, Grace: DefaultSubmissionGrace}
	if mode == ModeSimulation {
		deadline := now.Add(duration)
		s.DeadlineAt = &deadline
	}
	return s, nil
}

// InputOpen reports whether the student may still edit answers. The 15-minute
// delivery grace accepts an already cached final submission but never reopens input.
func (s Session) InputOpen(now time.Time) bool {
	return s.State == StateActive && (s.DeadlineAt == nil || now.Before(*s.DeadlineAt))
}

// Advance applies the timer. A simulation remains submit-capable during the
// delivery grace, but its input is locked at DeadlineAt.
func (s *Session) Advance(now time.Time) error {
	if s.State != StateActive || s.DeadlineAt == nil {
		return nil
	}
	now = now.UTC()
	if now.After(s.DeadlineAt.Add(s.Grace)) {
		s.State = StateExpired
		s.ClosedAt = timePtr(now)
	}
	return nil
}

func (s *Session) Submit(now time.Time) error {
	if s.State != StateActive {
		return ErrSessionNotActive
	}
	now = now.UTC()
	if s.DeadlineAt != nil && now.After(s.DeadlineAt.Add(s.Grace)) {
		s.State = StateExpired
		s.ClosedAt = timePtr(now)
		return ErrSubmissionExpired
	}
	s.State = StateSubmitted
	s.ClosedAt = timePtr(now)
	return nil
}

func (s *Session) Stop(now time.Time) error {
	return s.Submit(now)
}

func timePtr(value time.Time) *time.Time {
	return &value
}
