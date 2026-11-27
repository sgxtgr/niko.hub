package httpapi

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"net/http/httptest"
	"niko-hub/recsys-service/internal/auth"
	"niko-hub/recsys-service/internal/config"
	"niko-hub/recsys-service/internal/domain"
	"niko-hub/recsys-service/internal/recommendation"
	"niko-hub/recsys-service/internal/repository/postgres"
	"testing"
	"time"
)

type fakeRepo struct{ active bool }

func (f fakeRepo) Active(context.Context, string, string) (bool, error) { return f.active, nil }
func (f fakeRepo) Observations(context.Context, string) ([]domain.AnswerObservation, error) {
	return nil, nil
}
func (f fakeRepo) Candidates(context.Context) ([]domain.Question, error) { return nil, nil }
func (f fakeRepo) Stats(context.Context, string, string) (postgres.ClassStats, int, error) {
	return postgres.ClassStats{}, 403, nil
}
func TestHTTP(t *testing.T) {
	const secret = "test-secret-not-for-production"
	engine, err := recommendation.NewEngine(config.DefaultRecommendationConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, role string
		active     bool
		status     int
	}{
		{"/api/v1/recommendations", "", true, 401},
		{"/api/v1/recommendations", "teacher", true, 403},
		{"/api/v1/recommendations", "student", false, 403},
		{"/api/v1/recommendations?limit=101", "student", true, 400},
		{"/api/v1/recommendations?offset=-1", "student", true, 400},
		{"/api/v1/recommendations", "student", true, 200},
		{"/api/v1/classes/invalid/stats", "teacher", true, 400},
		{"/api/v1/classes/11111111-1111-4111-8111-111111111111/stats", "teacher", true, 403},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		if tc.role != "" {
			c := auth.Claims{Role: tc.role, Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "niko-core", Subject: "11111111-1111-4111-8111-111111111111", ID: "22222222-2222-4222-8222-222222222222", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
			token, e := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(secret))
			if e != nil {
				t.Fatal(e)
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		Handler(fakeRepo{tc.active}, engine, secret, "niko-core").ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d want %d", tc.path, tc.role, w.Code, tc.status)
		}
	}
}
