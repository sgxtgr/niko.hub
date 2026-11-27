package postgres

import (
	"context"
	"github.com/jackc/pgx/v5"
	"time"
)

type TopicStat struct {
	Name         string  `json:"name"`
	AverageScore float64 `json:"averageScore"`
}
type ClassStats struct {
	ClassID      string      `json:"classId"`
	StudentCount int         `json:"studentCount"`
	AverageScore *float64    `json:"averageScore"`
	Topics       []TopicStat `json:"topics"`
}

func (r *Repository) Active(ctx context.Context, id, role string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.users WHERE id=$1::uuid AND role=$2 AND is_active)`, id, role).Scan(&ok)
	return ok, err
}
func (r *Repository) Stats(ctx context.Context, id, teacher string) (s ClassStats, status int, err error) {
	s.ClassID = id
	s.Topics = []TopicStat{}
	status = 200
	err = pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var owner string
		e := tx.QueryRow(ctx, `SELECT teacher_id::text FROM public.classes WHERE id=$1::uuid`, id).Scan(&owner)
		if e == pgx.ErrNoRows {
			status = 404
			return nil
		}
		if e != nil {
			return e
		}
		if owner != teacher {
			status = 403
			return nil
		}
		if e = tx.QueryRow(ctx, `SELECT student_count,average_raw_score::float8 FROM analytics.class_summary WHERE class_id=$1::uuid`, id).Scan(&s.StudentCount, &s.AverageScore); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT topic, (sum(earned_score)::float8 / sum(answer_count)) FROM analytics.class_topic_statistics WHERE class_id=$1::uuid GROUP BY topic ORDER BY topic`, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var t TopicStat
			if e = rows.Scan(&t.Name, &t.AverageScore); e != nil {
				return e
			}
			s.Topics = append(s.Topics, t)
		}
		return rows.Err()
	})
	return
}
func (r *Repository) Record(ctx context.Context, event, submission string, at time.Time) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `INSERT INTO recsys.processed_events(event_id,submission_id) VALUES($1::uuid,$2::uuid) ON CONFLICT DO NOTHING`, event, submission)
		if e != nil || tag.RowsAffected() == 0 {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO recsys.submission_state(submission_id,recorded_at) VALUES($1::uuid,$2) ON CONFLICT(submission_id) DO UPDATE SET recorded_at=excluded.recorded_at WHERE recsys.submission_state.recorded_at<excluded.recorded_at`, submission, at)
		return e
	})
}

type Version struct{ ID, Bucket, Key, ObjectVersion string }

func (r *Repository) Versions(ctx context.Context) ([]Version, error) {
	rows, e := r.pool.Query(ctx, `SELECT v.id::text,v.bucket,v.object_key,v.object_version_id FROM public.test_versions v WHERE NOT EXISTS(SELECT 1 FROM analytics.question_catalog q WHERE q.test_version_id=v.id) ORDER BY v.id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		if e = rows.Scan(&v.ID, &v.Bucket, &v.Key, &v.ObjectVersion); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type Metadata struct {
	ID, Area, Topic string
	Max             int
}

func (r *Repository) SaveCatalog(ctx context.Context, v string, items []Metadata) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		for _, q := range items {
			_, e := tx.Exec(ctx, `INSERT INTO analytics.question_catalog(test_version_id,question_id,literacy_area,topic,max_score) VALUES($1::uuid,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, v, q.ID, q.Area, q.Topic, q.Max)
			if e != nil {
				return e
			}
		}
		return nil
	})
}
