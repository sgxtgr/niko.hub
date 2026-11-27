package postgres

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestIntegrationRead(t *testing.T) {
	dsn := os.Getenv("RECSYS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set RECSYS_TEST_DATABASE_URL to an isolated migrated database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r, e := Open(ctx, dsn)
	if e != nil {
		t.Fatal("database connection failed")
	}
	defer r.Close()
	qs, e := r.Candidates(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if len(qs) == 0 {
		t.Fatal("seed catalog first")
	}
	var id string
	e = r.pool.QueryRow(ctx, "SELECT student_id::text FROM recsys.answer_observations LIMIT 1").Scan(&id)
	if e != nil {
		t.Fatal(e)
	}
	obs, e := r.Observations(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	if len(obs) == 0 {
		t.Fatal("missing observations")
	}
	for _, o := range obs {
		if o.StudentID != id || o.Score < 0 || o.Score > o.MaxScore {
			t.Fatal("invalid observation")
		}
	}
	t.Logf("candidates=%d observations=%d", len(qs), len(obs))
}
