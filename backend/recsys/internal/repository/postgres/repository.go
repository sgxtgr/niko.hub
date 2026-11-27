package postgres

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"niko-hub/recsys-service/internal/domain"
)

type Repository struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*Repository, error) {
	p, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err = p.Ping(ctx); err != nil {
		p.Close()
		return nil, err
	}
	return &Repository{pool: p}, nil
}
func (r *Repository) Close() { r.pool.Close() }
func (r *Repository) Observations(ctx context.Context, studentID string) ([]domain.AnswerObservation, error) {
	rows, err := r.pool.Query(ctx, `SELECT submission_id::text, student_id::text, test_id::text, test_version_id::text, question_id,literacy_area,topic,score::float8,max_score::float8,answered_at FROM recsys.answer_observations WHERE student_id=$1::uuid ORDER BY answered_at,submission_id,question_id`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AnswerObservation{}
	for rows.Next() {
		var o domain.AnswerObservation
		if err = rows.Scan(&o.SubmissionID, &o.StudentID, &o.TestID, &o.VersionID, &o.QuestionID, &o.LiteracyArea, &o.Topic, &o.Score, &o.MaxScore, &o.AnsweredAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Candidates returns catalogued current versions; additional eligibility rules belong to the application layer.
func (r *Repository) Candidates(ctx context.Context) ([]domain.Question, error) {
	rows, err := r.pool.Query(ctx, `SELECT test_id::text,test_version_id::text,question_id,literacy_area,topic FROM recsys.candidates ORDER BY test_id,test_version_id,question_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Question{}
	for rows.Next() {
		var q domain.Question
		if err = rows.Scan(&q.TestID, &q.VersionID, &q.QuestionID, &q.LiteracyArea, &q.Topic); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}
