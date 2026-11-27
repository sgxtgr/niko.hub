package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/kim"

	"github.com/google/uuid"
)

type core04TestRepo struct {
	Core04Repository
	user    domain.User
	version domain.TestVersion
	owned   bool
}

func (r *core04TestRepo) UserByID(context.Context, uuid.UUID) (domain.User, error) {
	return r.user, nil
}

func (r *core04TestRepo) TestForStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TestVersion, error) {
	return r.version, nil
}

func (r *core04TestRepo) AssetVersionForStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TestVersion, error) {
	if !r.owned {
		return domain.TestVersion{}, domain.ErrForbidden
	}
	return r.version, nil
}

type manifestFixture string

func (m manifestFixture) Get(context.Context, domain.TestVersion) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(string(m))), nil
}

func TestKIMAllowsOnlyPublicContentAndOwnedArchive(t *testing.T) {
	fixture := manifestFixture(`{
	  "questions":[{"id":"q1","type":"short","prompt":"Question","topic":"math","maxScore":1,
	    "correctAnswer":"private answer","explanation":"private explanation",
	    "criteria":[{"label":"private criterion"}],"assetPaths":["images/a+b.svg","missing.pdf","../invalid"]}],
	  "assets":[{"path":"images/a+b.svg","contentType":"image/svg+xml","data":"cHVibGlj"},
	            {"path":"private.pdf","contentType":"application/pdf","data":"cHJpdmF0ZQ=="}]
	}`)
	repo := &core04TestRepo{
		user:    domain.User{ID: uuid.New(), Role: domain.RoleStudent, IsActive: true},
		version: domain.TestVersion{TestID: uuid.New(), VersionID: uuid.New(), Title: "Test"},
	}
	tokens := auth.NewTokenManager("a-secret-that-is-at-least-32-characters", "core04-test", time.Minute, time.Hour)
	pair, err := tokens.IssuePair(repo.user)
	if err != nil {
		t.Fatal(err)
	}
	router, err := NewRouter(&Handler{}, tokens, nil, nil, NewCore04(repo, kim.NewReader(fixture)), nil)
	if err != nil {
		t.Fatal(err)
	}
	get := func(route string, authenticated bool) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, route, nil)
		if authenticated {
			req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
		}
		router.ServeHTTP(rec, req)
		return rec
	}
	path := "/api/v1/tests/" + repo.version.TestID.String()
	if got := get(path, false); got.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", got.Code)
	}
	resp := get(path, true)
	if resp.Code != http.StatusOK || strings.Contains(resp.Body.String(), "private") ||
		strings.Contains(resp.Body.String(), "missing.pdf") || strings.Contains(resp.Body.String(), "cHVibGlj") {
		t.Fatalf("unexpected public response: %d %s", resp.Code, resp.Body.String())
	}
	var view kim.TestView
	if err := json.Unmarshal(resp.Body.Bytes(), &view); err != nil || len(view.Assets) != 1 || view.Assets[0].Path != "images/a+b.svg" {
		t.Fatalf("incorrect assets list: %+v, %v", view.Assets, err)
	}
	if got := get(view.Assets[0].URL, true); got.Code != http.StatusForbidden {
		t.Fatalf("unowned archived asset status = %d, body = %s", got.Code, got.Body.String())
	}
	repo.owned = true
	got := get(view.Assets[0].URL, true)
	if got.Code != http.StatusOK || got.Body.String() != "public" || got.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("public asset status = %d, body = %s", got.Code, got.Body.String())
	}
	if got := get(path+"/versions/"+repo.version.VersionID.String()+"/assets/private.pdf", true); got.Code != http.StatusNotFound {
		t.Fatalf("unlisted asset status = %d", got.Code)
	}
	repo.user.IsActive = false
	if got := get(path, true); got.Code != http.StatusForbidden {
		t.Fatalf("inactive user's status = %d", got.Code)
	}
}
