package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestRequireIdempotencyKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/resource", RequireIdempotencyKey(), func(c *gin.Context) { c.Status(http.StatusCreated) })

	for name, testCase := range map[string]struct {
		key    string
		status int
	}{
		"missing": {status: http.StatusBadRequest},
		"invalid": {key: "not-a-uuid", status: http.StatusBadRequest},
		"valid":   {key: uuid.NewString(), status: http.StatusCreated},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/resource", nil)
			request.Header.Set(idempotencyHeader, testCase.key)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != testCase.status {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, testCase.status, response.Body.String())
			}
		})
	}
}

func TestAuthenticationAndRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens := auth.NewTokenManager("a-secret-that-is-at-least-32-characters", "test", time.Minute, time.Hour)

	studentPair, err := tokens.IssuePair(domain.User{ID: uuid.New(), Role: domain.RoleStudent})
	if err != nil {
		t.Fatal(err)
	}
	adminPair, err := tokens.IssuePair(domain.User{ID: uuid.New(), Role: domain.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin", Authenticate(tokens), RequireRoles(domain.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	for name, testCase := range map[string]struct {
		token  string
		status int
	}{
		"missing": {status: http.StatusUnauthorized},
		"student": {token: studentPair.AccessToken, status: http.StatusForbidden},
		"admin":   {token: adminPair.AccessToken, status: http.StatusNoContent},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			if testCase.token != "" {
				request.Header.Set("Authorization", "Bearer "+testCase.token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != testCase.status {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, testCase.status, response.Body.String())
			}
		})
	}
}
