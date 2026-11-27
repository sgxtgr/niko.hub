package store

import (
	"context"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
)

func (p *Postgres) ChatSessionActive(ctx context.Context, student, session uuid.UUID) (bool, error) {
	var active bool
	err := p.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth_sessions a JOIN users u ON u.id=a.user_id
		WHERE a.id=$1 AND a.user_id=$2 AND a.revoked_at IS NULL AND a.expires_at>now()
		AND u.is_active AND u.role='student')`, session, student).Scan(&active)
	return active, err
}

func (p *Postgres) PracticeVersion(ctx context.Context, student, session uuid.UUID) (domain.TestVersion, error) {
	return scanTestVersion(p.pool.QueryRow(ctx, `SELECT `+versionColumns+`
		FROM test_sessions s JOIN test_versions v ON v.id=s.test_version_id AND v.test_id=s.test_id
		WHERE s.id=$1 AND s.student_id=$2 AND s.mode='practice' AND s.status='active'
		AND NOT EXISTS (SELECT 1 FROM test_sessions e WHERE e.student_id=s.student_id
			AND e.mode='simulation' AND e.status='active' AND e.deadline_at>now())`, session, student))
}
