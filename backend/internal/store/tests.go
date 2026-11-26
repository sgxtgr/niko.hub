package store

import (
	"context"
	"errors"
	"fmt"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const versionColumns = "v.test_id,v.id,v.title,v.bucket,v.object_key,v.object_version_id"

func (p *Postgres) TestForStudent(ctx context.Context, test, student, session uuid.UUID) (domain.TestVersion, error) {
	if session == uuid.Nil {
		return scanTestVersion(p.pool.QueryRow(ctx, `SELECT `+versionColumns+`
			FROM tests t JOIN test_versions v ON v.id=t.current_version_id AND v.test_id=t.id WHERE t.id=$1`, test))
	}
	return scanTestVersion(p.pool.QueryRow(ctx, `SELECT `+versionColumns+`
		FROM test_sessions s JOIN test_versions v ON v.id=s.test_version_id AND v.test_id=s.test_id
		WHERE s.id=$1 AND s.test_id=$2 AND s.student_id=$3`, session, test, student))
}

func (p *Postgres) AssetVersionForStudent(ctx context.Context, test, version, student uuid.UUID) (domain.TestVersion, error) {
	var result domain.TestVersion
	var allowed bool
	err := p.pool.QueryRow(ctx, `SELECT `+versionColumns+`, COALESCE(t.current_version_id=v.id, false)
		OR EXISTS (SELECT 1 FROM test_sessions s WHERE s.test_id=t.id AND s.test_version_id=v.id AND s.student_id=$3)
		FROM tests t JOIN test_versions v ON v.test_id=t.id WHERE t.id=$1 AND v.id=$2`, test, version, student).
		Scan(&result.TestID, &result.VersionID, &result.Title, &result.Bucket, &result.ObjectKey, &result.ObjectVersionID, &allowed)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, domain.ErrNotFound
	}
	if err != nil {
		return result, fmt.Errorf("read asset version: %w", err)
	}
	if !allowed {
		return result, domain.ErrForbidden
	}
	return result, nil
}

func scanTestVersion(row pgx.Row) (domain.TestVersion, error) {
	var result domain.TestVersion
	err := row.Scan(&result.TestID, &result.VersionID, &result.Title, &result.Bucket, &result.ObjectKey, &result.ObjectVersionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, domain.ErrNotFound
	}
	return result, err
}
