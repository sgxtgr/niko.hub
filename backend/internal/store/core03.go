package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const sessionGrace = 15 * time.Minute

func (p *Postgres) StartTestSession(ctx context.Context, student, test, key uuid.UUID, mode string) (domain.TestSession, error) {
	return idempotent(ctx, p.pool, student, "startTestSession", key, struct {
		Test uuid.UUID
		Mode string
	}{test, mode}, http.StatusCreated, func(tx pgx.Tx) (domain.TestSession, error) {
		if _, err := tx.Exec(ctx, `UPDATE test_sessions SET status='expired',closed_at=now()
			WHERE student_id=$1 AND test_id=$2 AND status='active' AND mode='simulation'
			AND deadline_at IS NOT NULL AND deadline_at + interval '15 minutes' < now()`, student, test); err != nil {
			return domain.TestSession{}, err
		}
		var existing domain.TestSession
		err := tx.QueryRow(ctx, `SELECT id,test_id,test_version_id,mode,status,started_at,deadline_at
			FROM test_sessions WHERE student_id=$1 AND test_id=$2 AND status='active'
			ORDER BY started_at DESC LIMIT 1 FOR UPDATE`, student, test).Scan(
			&existing.ID, &existing.TestID, &existing.VersionID, &existing.Mode,
			&existing.Status, &existing.StartedAt, &existing.DeadlineAt)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return domain.TestSession{}, err
		}
		if mode != "practice" && mode != "simulation" {
			return domain.TestSession{}, domain.ErrInvalidInput
		}
		var version uuid.UUID
		var duration int
		err = tx.QueryRow(ctx, `SELECT v.id,v.duration_seconds FROM tests t
			JOIN test_versions v ON v.id=t.current_version_id AND v.test_id=t.id
			WHERE t.id=$1`, test).Scan(&version, &duration)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.TestSession{}, domain.ErrNotFound
		}
		if err != nil {
			return domain.TestSession{}, err
		}
		id := uuid.New()
		started := time.Now().UTC()
		var deadline *time.Time
		if mode == "simulation" {
			value := started.Add(time.Duration(duration) * time.Second)
			deadline = &value
		}
		_, err = tx.Exec(ctx, `INSERT INTO test_sessions
			(id,student_id,test_id,test_version_id,mode,status,started_at,deadline_at)
			VALUES ($1,$2,$3,$4,$5,'active',$6,$7)`, id, student, test, version, mode, started, deadline)
		if err != nil {
			return domain.TestSession{}, err
		}
		return domain.TestSession{ID: id, TestID: test, VersionID: version, Mode: mode,
			Status: "active", StartedAt: started, DeadlineAt: deadline}, nil
	})
}

func (p *Postgres) SubmitTest(ctx context.Context, student, test, key, session uuid.UUID, answers []domain.SubmittedAnswer, score int, gradingStatus string) (domain.Submission, error) {
	return idempotent(ctx, p.pool, student, "submitTest", key, struct {
		Test, Session uuid.UUID
		Answers       []domain.SubmittedAnswer
		Score         int
		Status        string
	}{test, session, answers, score, gradingStatus}, http.StatusOK, func(tx pgx.Tx) (domain.Submission, error) {
		var status, mode string
		var deadline *time.Time
		err := tx.QueryRow(ctx, `SELECT status,mode,deadline_at FROM test_sessions
			WHERE id=$1 AND test_id=$2 AND student_id=$3 FOR UPDATE`, session, test, student).Scan(&status, &mode, &deadline)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Submission{}, domain.ErrNotFound
		}
		if err != nil {
			return domain.Submission{}, err
		}
		if status != "active" {
			return domain.Submission{}, domain.ErrConflict
		}
		if mode == "simulation" && deadline != nil && time.Now().UTC().After(deadline.Add(sessionGrace)) {
			_, _ = tx.Exec(ctx, "UPDATE test_sessions SET status='expired',closed_at=now() WHERE id=$1", session)
			return domain.Submission{}, domain.ErrConflict
		}
		id := uuid.New()
		now := time.Now().UTC()
		var result domain.Submission
		err = tx.QueryRow(ctx, `INSERT INTO submissions(id,session_id,primary_score,grading_status,submitted_at)
			VALUES ($1,$2,$3,$4,$5) RETURNING id,session_id,submitted_at,primary_score,grading_status`,
			id, session, score, gradingStatus, now).Scan(&result.ID, &result.SessionID, &result.SubmittedAt, &result.Score, &result.GradingStatus)
		if err != nil {
			return domain.Submission{}, err
		}
		for _, answer := range answers {
			value, err := json.Marshal(answer.Value)
			if err != nil {
				return domain.Submission{}, err
			}
			if _, err = tx.Exec(ctx, `INSERT INTO submission_answers
				(submission_id,question_id,value,answer_type,auto_score)
				VALUES ($1,$2,$3,$4,$5)`, id, answer.QuestionID, string(value), answer.AnswerType, answer.AutoScore); err != nil {
				return domain.Submission{}, err
			}
		}
		if _, err = tx.Exec(ctx, `UPDATE test_sessions SET status='submitted',closed_at=$2 WHERE id=$1`, session, now); err != nil {
			return domain.Submission{}, err
		}
		return result, nil
	})
}

func (p *Postgres) GradeSubmission(ctx context.Context, teacher, key, submission uuid.UUID, grades []domain.Grade) (domain.Submission, error) {
	return idempotent(ctx, p.pool, teacher, "gradeSubmission", key, struct {
		Submission uuid.UUID
		Grades     []domain.Grade
	}{submission, grades}, http.StatusOK, func(tx pgx.Tx) (domain.Submission, error) {
		var student uuid.UUID
		err := tx.QueryRow(ctx, `SELECT s.student_id FROM submissions sub JOIN test_sessions s ON s.id=sub.session_id
			WHERE sub.id=$1 AND EXISTS (SELECT 1 FROM class_memberships m JOIN classes c ON c.id=m.class_id
				WHERE m.student_id=s.student_id AND c.teacher_id=$2) FOR UPDATE`, submission, teacher).Scan(&student)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Submission{}, domain.ErrForbidden
		}
		if err != nil {
			return domain.Submission{}, err
		}
		for _, grade := range grades {
			if grade.Score < 0 {
				return domain.Submission{}, domain.ErrInvalidInput
			}
			if _, err := tx.Exec(ctx, `INSERT INTO answer_grades(submission_id,question_id,criterion_id,teacher_id,score)
				VALUES ($1,$2,$3,$4,$5) ON CONFLICT (submission_id,question_id,criterion_id)
				DO UPDATE SET score=EXCLUDED.score,teacher_id=EXCLUDED.teacher_id,graded_at=now()`,
				submission, grade.QuestionID, grade.CriterionID, teacher, grade.Score); err != nil {
				return domain.Submission{}, err
			}
		}
		return scanSubmission(tx.QueryRow(ctx, `SELECT id,session_id,submitted_at,primary_score,grading_status FROM submissions WHERE id=$1`, submission))
	})
}

func (p *Postgres) ClassStats(ctx context.Context, teacher, class uuid.UUID) (domain.ClassStats, error) {
	var stats domain.ClassStats
	stats.ClassID = class
	err := p.pool.QueryRow(ctx, `SELECT count(DISTINCT m.student_id), COALESCE(avg(sub.primary_score),0)
		FROM classes c JOIN class_memberships m ON m.class_id=c.id
		LEFT JOIN test_sessions s ON s.student_id=m.student_id
		LEFT JOIN submissions sub ON sub.session_id=s.id
		WHERE c.id=$1 AND c.teacher_id=$2`, class, teacher).Scan(&stats.StudentCount, &stats.AverageScore)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ClassStats{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ClassStats{}, fmt.Errorf("class stats: %w", err)
	}
	stats.Topics = []any{}
	return stats, nil
}

func scanSubmission(row pgx.Row) (domain.Submission, error) {
	var result domain.Submission
	err := row.Scan(&result.ID, &result.SessionID, &result.SubmittedAt, &result.Score, &result.GradingStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Submission{}, domain.ErrNotFound
	}
	return result, err
}
