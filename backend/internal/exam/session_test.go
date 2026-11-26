package exam

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSimulationLocksInputAndAcceptsCachedSubmissionDuringGrace(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	session, err := NewSession(now, uuid.New(), uuid.New(), uuid.New(), ModeSimulation, 45*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !session.InputOpen(now.Add(44 * time.Minute)) {
		t.Fatal("input should be open before deadline")
	}
	if session.InputOpen(now.Add(45 * time.Minute)) {
		t.Fatal("input should be locked at deadline")
	}
	if err = session.Submit(now.Add(45*time.Minute + 10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if session.State != StateSubmitted {
		t.Fatalf("state = %s", session.State)
	}
}

func TestSimulationExpiresAfterDeliveryGrace(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	session, _ := NewSession(now, uuid.New(), uuid.New(), uuid.New(), ModeSimulation, time.Hour)
	if err := session.Advance(now.Add(75*time.Minute + time.Second)); err != nil {
		t.Fatal(err)
	}
	if session.State != StateExpired {
		t.Fatalf("state = %s", session.State)
	}
	if err := session.Submit(now.Add(75*time.Minute + time.Second)); err != ErrSessionNotActive {
		t.Fatalf("submit error = %v", err)
	}
}

func TestPracticeSessionHasNoTimer(t *testing.T) {
	now := time.Now()
	session, err := NewSession(now, uuid.New(), uuid.New(), uuid.New(), ModePractice, 0)
	if err != nil {
		t.Fatal(err)
	}
	if session.DeadlineAt != nil || !session.InputOpen(now.Add(24*time.Hour)) {
		t.Fatal("practice session should have no timer")
	}
}
