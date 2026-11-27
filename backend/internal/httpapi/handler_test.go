package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
)

type testAuthRepository struct {
	auth.Repository
	user domain.User
}

func (r *testAuthRepository) CreateUser(_ context.Context, email, hash, name string, role domain.Role) (domain.User, error) {
	r.user = domain.User{
		ID: uuid.New(), Email: email, PasswordHash: hash, Role: role, DisplayName: name, IsActive: true,
	}
	return r.user, nil
}

func (r *testAuthRepository) UserByEmail(_ context.Context, email string) (domain.User, error) {
	if r.user.Email != email {
		return domain.User{}, domain.ErrNotFound
	}
	return r.user, nil
}

func (r *testAuthRepository) CreateRefreshSession(_ context.Context, _ domain.RefreshSession) error {
	return nil
}

func TestRegistrationAndLoginContract(t *testing.T) {
	repository := &testAuthRepository{}
	tokens := auth.NewTokenManager("a-secret-that-is-at-least-32-characters", "test", 30*time.Minute, 168*time.Hour)
	handler := NewHandler(auth.NewService(repository, tokens), repository, nil, true)
	router, err := NewRouter(handler, tokens, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	post := func(path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set(idempotencyHeader, uuid.NewString())
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}

	const credentials = `{"email":"student@example.com","password":"test-password"}`
	missingName := post("register", credentials)
	if missingName.Code != http.StatusBadRequest {
		t.Fatalf("register without displayName = %d; body: %s", missingName.Code, missingName.Body.String())
	}
	assertProblem(t, missingName, http.StatusBadRequest, "VALIDATION_ERROR")

	registered := post("register", `{"email":"student@example.com","password":"test-password","displayName":" Student "}`)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register = %d; body: %s", registered.Code, registered.Body.String())
	}
	if repository.user.DisplayName != "Student" {
		t.Fatalf("stored displayName = %q, want Student", repository.user.DisplayName)
	}

	loggedIn := post("login", credentials)
	if loggedIn.Code != http.StatusOK {
		t.Fatalf("login = %d; body: %s", loggedIn.Code, loggedIn.Body.String())
	}
	var body struct {
		AccessToken string `json:"accessToken"`
		TokenType   string `json:"tokenType"`
		ExpiresIn   int    `json:"expiresIn"`
		User        struct {
			DisplayName string `json:"displayName"`
			IsActive    bool   `json:"isActive"`
		} `json:"user"`
	}
	if err := json.Unmarshal(loggedIn.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.AccessToken == "" || body.TokenType != "Bearer" || body.ExpiresIn != 1800 ||
		body.User.DisplayName != "Student" || !body.User.IsActive {
		t.Fatalf("unexpected login response: %s", loggedIn.Body.String())
	}
	cookies := loggedIn.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookie count = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != refreshCookieName || cookie.Path != "/api/v1/auth" ||
		!cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.MaxAge <= 0 || cookie.MaxAge > int(168*time.Hour/time.Second) {
		t.Fatalf("unexpected refresh cookie attributes")
	}

	loggedOut := post("logout", "")
	cookies = loggedOut.Result().Cookies()
	if loggedOut.Code != http.StatusNoContent || len(cookies) != 1 || cookies[0].MaxAge != -1 ||
		cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("logout did not clear the refresh cookie with SameSite=Strict")
	}
}
