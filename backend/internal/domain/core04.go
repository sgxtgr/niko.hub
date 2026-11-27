package domain

import (
	"time"

	"github.com/google/uuid"
)

type Class struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	InviteCode string    `json:"inviteCode"`
}

type Membership struct {
	ClassID  uuid.UUID `json:"classId"`
	JoinedAt time.Time `json:"joinedAt"`
}

type ClassStudent struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	JoinedAt    time.Time `json:"joinedAt"`
}

type TestVersion struct {
	TestID          uuid.UUID
	VersionID       uuid.UUID
	Title           string
	Bucket          string
	ObjectKey       string
	ObjectVersionID string
}

type ProctorEvent struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (e ProctorEvent) Valid() bool {
	if e.ID == uuid.Nil || e.OccurredAt.IsZero() {
		return false
	}
	switch e.Type {
	case "visibility_hidden", "blur", "clipboard_blocked", "heartbeat":
		return true
	}
	return false
}

type ProctorMessage struct {
	ProctorEvent
	TestID    uuid.UUID `json:"testId"`
	SessionID uuid.UUID `json:"sessionId"`
	StudentID uuid.UUID `json:"studentId"`
}

type ProctorBatch struct {
	SessionID uuid.UUID      `json:"sessionId"`
	Events    []ProctorEvent `json:"events"`
}

type ProctorAccepted struct {
	Accepted int `json:"accepted"`
}
