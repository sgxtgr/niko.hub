package httpapi

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
	"niko-hub/recsys-service/internal/auth"
	"niko-hub/recsys-service/internal/domain"
	"niko-hub/recsys-service/internal/recommendation"
	"niko-hub/recsys-service/internal/repository/postgres"
	"strconv"
	"time"
)

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, status int) {
	codes := map[int]string{400: "VALIDATION_ERROR", 401: "UNAUTHORIZED_ACCESS", 403: "INSUFFICIENT_PERMISSIONS", 404: "RESOURCE_NOT_FOUND", 500: "INTERNAL_SERVER_ERROR"}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "about:blank", "title": http.StatusText(status), "status": status, "detail": http.StatusText(status), "code": codes[status]})
}

type Item struct {
	TestID     string `json:"testId"`
	VersionID  string `json:"versionId"`
	QuestionID string `json:"questionId"`
	Topic      string `json:"topic"`
}

type Repository interface {
	Active(context.Context, string, string) (bool, error)
	Observations(context.Context, string) ([]domain.AnswerObservation, error)
	Candidates(context.Context) ([]domain.Question, error)
	Stats(context.Context, string, string) (postgres.ClassStats, int, error)
}

func Handler(r Repository, engine *recommendation.Engine, secret, issuer string) http.Handler {
	mux := http.NewServeMux()
	protect := func(role string, fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
		return func(w http.ResponseWriter, q *http.Request) {
			c, e := auth.Parse(q.Header.Get("Authorization"), secret, issuer)
			if e != nil {
				problem(w, 401)
				return
			}
			if c.Role != role {
				problem(w, 403)
				return
			}
			ok, e := r.Active(q.Context(), c.Subject, role)
			if e != nil {
				problem(w, 500)
				return
			}
			if !ok {
				problem(w, 403)
				return
			}
			fn(w, q, c.Subject)
		}
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, q *http.Request) { write(w, 200, map[string]string{"status": "alive"}) })
	mux.HandleFunc("GET /api/v1/recommendations", protect("student", func(w http.ResponseWriter, q *http.Request, id string) {
		limit, offset := 20, 0
		var e error
		v := q.URL.Query()
		if v.Has("limit") {
			limit, e = strconv.Atoi(v.Get("limit"))
			if e != nil || limit < 1 || limit > 100 {
				problem(w, 400)
				return
			}
		}
		if v.Has("offset") {
			offset, e = strconv.Atoi(v.Get("offset"))
			if e != nil || offset < 0 {
				problem(w, 400)
				return
			}
		}
		obs, e := r.Observations(q.Context(), id)
		if e != nil {
			problem(w, 500)
			return
		}
		qs, e := r.Candidates(q.Context())
		if e != nil {
			problem(w, 500)
			return
		}
		rank := engine.Rank(id, qs, obs, time.Now())
		items := []Item{}
		if offset < len(rank) {
			end := offset + limit
			if end > len(rank) {
				end = len(rank)
			}
			for _, x := range rank[offset:end] {
				p := x.Question
				items = append(items, Item{p.TestID, p.VersionID, p.QuestionID, p.Topic})
			}
		}
		write(w, 200, map[string]any{"recommendations": items, "limit": limit, "offset": offset, "total": len(rank)})
	}))
	mux.HandleFunc("GET /api/v1/classes/{class_id}/stats", protect("teacher", func(w http.ResponseWriter, q *http.Request, id string) {
		class := q.PathValue("class_id")
		if uuid.Validate(class) != nil {
			problem(w, 400)
			return
		}
		s, status, e := r.Stats(q.Context(), class, id)
		if e != nil {
			problem(w, 500)
			return
		}
		if status != 200 {
			problem(w, status)
			return
		}
		write(w, 200, s)
	}))
	return mux
}
