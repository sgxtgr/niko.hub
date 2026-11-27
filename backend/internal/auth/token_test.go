package auth

import (
	"testing"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
)

func TestTokenManagerIssueAndParse(t *testing.T) {
	manager := NewTokenManager("a-secret-that-is-at-least-32-characters", "test-issuer", 30*time.Minute, time.Hour)
	user := domain.User{ID: uuid.New(), Email: "student@example.com", Role: domain.RoleStudent}

	pair, err := manager.IssuePair(user)
	if err != nil {
		t.Fatalf("IssuePair() error = %v", err)
	}

	accessClaims, err := manager.Parse(pair.AccessToken, AccessToken)
	if err != nil {
		t.Fatalf("Parse(access) error = %v", err)
	}
	if accessClaims.Subject != user.ID.String() || accessClaims.Role != domain.RoleStudent {
		t.Fatalf("unexpected access claims: %#v", accessClaims)
	}

	if accessClaims.SessionID != pair.RefreshSessionID.String() {
		t.Fatal("access token does not reference its auth session")
	}

	refreshClaims, err := manager.Parse(pair.RefreshToken, RefreshToken)
	if err != nil {
		t.Fatalf("Parse(refresh) error = %v", err)
	}
	if refreshClaims.ID != pair.RefreshSessionID.String() {
		t.Fatalf("refresh session ID = %q, want %q", refreshClaims.ID, pair.RefreshSessionID)
	}
}

func TestTokenManagerRejectsWrongTokenTypeAndSecret(t *testing.T) {
	manager := NewTokenManager("a-secret-that-is-at-least-32-characters", "test-issuer", time.Minute, time.Hour)
	user := domain.User{ID: uuid.New(), Role: domain.RoleTeacher}
	pair, err := manager.IssuePair(user)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manager.Parse(pair.RefreshToken, AccessToken); err == nil {
		t.Fatal("Parse() accepted refresh token as access token")
	}

	other := NewTokenManager("another-secret-that-has-32-characters", "test-issuer", time.Minute, time.Hour)
	if _, err = other.Parse(pair.AccessToken, AccessToken); err == nil {
		t.Fatal("Parse() accepted a token signed with another secret")
	}
}

func TestTokenManagerRejectsExpiredToken(t *testing.T) {
	manager := NewTokenManager("a-secret-that-is-at-least-32-characters", "test-issuer", time.Minute, time.Hour)
	base := time.Now().Add(-2 * time.Hour)
	manager.now = func() time.Time { return base }
	pair, err := manager.IssuePair(domain.User{ID: uuid.New(), Role: domain.RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manager.Parse(pair.AccessToken, AccessToken); err == nil {
		t.Fatal("Parse() accepted an expired token")
	}
}
