package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type chatTestRepo struct{ active bool }

func (r chatTestRepo) ChatSessionActive(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return r.active, nil
}

func (r chatTestRepo) PracticeVersion(context.Context, uuid.UUID, uuid.UUID) (domain.TestVersion, error) {
	return domain.TestVersion{}, domain.ErrNotFound
}

func TestChatAuthorization(t *testing.T) {
	tokens := auth.NewTokenManager("a-secret-that-is-at-least-32-characters", "test", time.Minute, time.Hour)
	pair, err := tokens.IssuePair(domain.User{ID: uuid.New(), Role: domain.RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := tokens.IssuePair(domain.User{ID: uuid.New(), Role: domain.RoleTeacher})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path, method, token, body string
		active                          bool
		status                          int
	}{
		{"missing", "/session", "GET", "", "", true, 401},
		{"revoked", "/session", "GET", pair.AccessToken, "", false, 401},
		{"teacher", "/session", "GET", teacher.AccessToken, "", true, 403},
		{"valid", "/session", "GET", pair.AccessToken, "", true, 204},
		{"invalid frame", "/hint", "POST", pair.AccessToken, "{}", true, 400},
		{"unowned or simulation", "/hint", "POST", pair.AccessToken,
			`{"sessionId":"12345678-1234-1234-1234-123456789012","questionId":"q1","hintLevel":1,"text":"help"}`, true, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			MountChat(router, tokens, chatTestRepo{active: tc.active}, nil, "", "")
			req := httptest.NewRequest(tc.method, "/internal/chat"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}
		})
	}
}
