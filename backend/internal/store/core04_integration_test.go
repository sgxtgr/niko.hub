package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func core04TestStore(t *testing.T, ctx context.Context) *Postgres {
	t.Helper()
	dsn := os.Getenv("CORE04_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set CORE04_TEST_DATABASE_URL to run against PostgreSQL")
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	schema := "core04_" + uuid.NewString()
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(cleanup, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = pgx.Identifier{schema}.Sanitize()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, migration := range []string{"000001_initial_schema.up.sql", "000002_core04_outbox.up.sql"} {
		sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", migration))
		if err == nil {
			_, err = pool.Exec(ctx, string(sql))
		}
		if err != nil {
			t.Fatalf("apply %s: %v", migration, err)
		}
	}
	return &Postgres{pool: pool}
}

func TestCore04Postgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := core04TestStore(t, ctx)
	user := func(name string, role domain.Role) uuid.UUID {
		t.Helper()
		created, err := p.CreateUser(ctx, name+"@example.test", "hash", name, role)
		if err != nil {
			t.Fatal(err)
		}
		return created.ID
	}
	teacher, otherTeacher := user("teacher", domain.RoleTeacher), user("other-teacher", domain.RoleTeacher)
	student, otherStudent := user("student", domain.RoleStudent), user("other-student", domain.RoleStudent)

	t.Run("class invites, ownership and replay", func(t *testing.T) {
		key := uuid.New()
		class, err := p.CreateClass(ctx, teacher, key, "Math")
		if err != nil || len(class.InviteCode) != 16 {
			t.Fatalf("create: %+v %v", class, err)
		}
		again, err := p.CreateClass(ctx, teacher, key, "Math")
		if err != nil || class != again {
			t.Fatalf("replay: %+v %v", again, err)
		}
		if _, err := p.CreateClass(ctx, teacher, key, "Other"); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("changed request: %v", err)
		}
		classes, total, err := p.ListClasses(ctx, teacher, 10, 0)
		if err != nil || total != 1 || len(classes) != 1 || classes[0] != class {
			t.Fatalf("list: %+v %d %v", classes, total, err)
		}
		first, err := p.JoinClass(ctx, student, uuid.New(), class.InviteCode)
		if err != nil || first.ClassID != class.ID {
			t.Fatalf("join: %+v %v", first, err)
		}
		second, err := p.JoinClass(ctx, student, uuid.New(), class.InviteCode)
		if err != nil || !second.JoinedAt.Equal(first.JoinedAt) {
			t.Fatalf("repeat join: %+v %v", second, err)
		}
		if _, _, err := p.ListClassStudents(ctx, class.ID, otherTeacher, 10, 0); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("other teacher has access: %v", err)
		}
		students, total, err := p.ListClassStudents(ctx, class.ID, teacher, 10, 0)
		if err != nil || total != 1 || len(students) != 1 || students[0].ID != student {
			t.Fatalf("students: %+v %d %v", students, total, err)
		}
		for range 2 {
			if err := p.RemoveClassStudent(ctx, class.ID, teacher, student); err != nil {
				t.Fatal(err)
			}
		}
	})

	test, firstVersion, latest, session := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	mustExec := func(sql string, args ...any) {
		t.Helper()
		if _, err := p.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec("INSERT INTO tests(id) VALUES ($1)", test)
	mustExec(`INSERT INTO test_versions(id,test_id,version_number,title,bucket,object_key,object_version_id,size_bytes,duration_seconds,created_by)
		VALUES ($1,$2,1,'Old','synthetic-kim','pack.json','one',42,300,$4),
		       ($3,$2,2,'New','synthetic-kim','pack.json','two',42,300,$4)`, firstVersion, test, latest, teacher)
	mustExec("UPDATE tests SET current_version_id=$1 WHERE id=$2", latest, test)
	mustExec(`INSERT INTO test_sessions(id,student_id,test_id,test_version_id,mode,deadline_at)
		VALUES ($1,$2,$3,$4,'simulation',now()+interval '5 minutes')`, session, student, test, firstVersion)

	t.Run("current and frozen KIM versions", func(t *testing.T) {
		current, err := p.TestForStudent(ctx, test, student, uuid.Nil)
		if err != nil || current.VersionID != latest || current.ObjectVersionID != "two" {
			t.Fatalf("current = %+v %v", current, err)
		}
		frozen, err := p.TestForStudent(ctx, test, student, session)
		if err != nil || frozen.VersionID != firstVersion || frozen.ObjectVersionID != "one" {
			t.Fatalf("frozen = %+v %v", frozen, err)
		}
		if _, err := p.TestForStudent(ctx, test, otherStudent, session); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("foreign session: %v", err)
		}
		if _, err := p.AssetVersionForStudent(ctx, test, firstVersion, otherStudent); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("foreign asset: %v", err)
		}
	})

	t.Run("proctoring retry and deduplication", func(t *testing.T) {
		event := domain.ProctorEvent{ID: uuid.New(), Type: "blur", OccurredAt: time.Now().UTC()}
		batch := domain.ProctorBatch{SessionID: session, Events: []domain.ProctorEvent{event}}
		key := uuid.New()
		if _, err := p.EnqueueProctorEvents(ctx, test, otherStudent, key, batch); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("foreign event: %v", err)
		}
		for _, check := range []struct {
			key      uuid.UUID
			accepted int
		}{{key, 1}, {key, 1}, {uuid.New(), 0}} {
			got, err := p.EnqueueProctorEvents(ctx, test, student, check.key, batch)
			if err != nil || got.Accepted != check.accepted {
				t.Fatalf("accepted = %+v %v, want %d", got, err, check.accepted)
			}
		}
		failed := errors.New("broker unavailable")
		if _, err := p.PublishNext(ctx, ProctoringTopic, func(context.Context, string, []byte) error { return failed }); !errors.Is(err, failed) {
			t.Fatalf("failed publication: %v", err)
		}
		var message domain.ProctorMessage
		sent, err := p.PublishNext(ctx, ProctoringTopic, func(_ context.Context, key string, body []byte) error {
			if key != session.String() {
				t.Fatalf("partition key = %q", key)
			}
			return json.Unmarshal(body, &message)
		})
		if err != nil || !sent || message.ID != event.ID {
			t.Fatalf("published = %v %+v %v", sent, message, err)
		}
		for range 2 {
			if err := p.PersistProctorEvent(ctx, message); err != nil {
				t.Fatal(err)
			}
		}
		var count int
		if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM proctoring_events WHERE id=$1", event.ID).Scan(&count); err != nil || count != 1 {
			t.Fatalf("persisted events = %d, error = %v", count, err)
		}
	})

	t.Run("outbox emits committed scores", func(t *testing.T) {
		submission := uuid.New()
		if err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "INSERT INTO submissions(id,session_id) VALUES ($1,$2)", submission, session); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO submission_answers(submission_id,question_id,value,answer_type,auto_score)
				VALUES ($1,'short-1','answer','short',3),($1,'extended','answer','extended',NULL)`, submission)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		verifyScore := func(want int) {
			t.Helper()
			var result struct {
				ID    uuid.UUID `json:"submissionId"`
				Event uuid.UUID `json:"eventId"`
				Score int       `json:"score"`
			}
			sent, err := p.PublishNext(ctx, ResultsTopic, func(_ context.Context, _ string, body []byte) error {
				return json.Unmarshal(body, &result)
			})
			if err != nil || !sent || result.ID != submission || result.Event == uuid.Nil || result.Score != want {
				t.Fatalf("result = %+v, sent = %v, error = %v, want score %d", result, sent, err, want)
			}
		}
		verifyScore(3)
		mustExec(`INSERT INTO answer_grades(submission_id,question_id,criterion_id,teacher_id,score)
			VALUES ($1,'extended','c1',$2,2),($1,'extended','c2',$2,4)`, submission, teacher)
		verifyScore(9)
		if sent, err := p.PublishNext(ctx, ResultsTopic, nil); sent || err != nil {
			t.Fatalf("outbox should be empty: %v %v", sent, err)
		}
		class, err := p.CreateClass(ctx, teacher, uuid.New(), "Events")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.JoinClass(ctx, student, uuid.New(), class.InviteCode); err != nil {
			t.Fatal(err)
		}
		events, count, err := p.ListSubmissionEvents(ctx, submission, teacher, 20, 0)
		if err != nil || count != 1 || len(events) != 1 || events[0].Type != "blur" {
			t.Fatalf("teacher report: %+v %d %v", events, count, err)
		}
		if _, _, err := p.ListSubmissionEvents(ctx, submission, otherTeacher, 20, 0); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("foreign report: %v", err)
		}
	})
}
