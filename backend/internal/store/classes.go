package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CreateClass(ctx context.Context, teacher, key uuid.UUID, name string) (domain.Class, error) {
	return idempotent(ctx, p.pool, teacher, "createClass", key, name, http.StatusCreated, func(tx pgx.Tx) (domain.Class, error) {
		for range 5 {
			var raw [8]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return domain.Class{}, err
			}
			code := strings.ToUpper(hex.EncodeToString(raw[:]))
			var class domain.Class
			err := tx.QueryRow(ctx, `INSERT INTO classes (teacher_id,name,invite_code) VALUES ($1,$2,$3)
				ON CONFLICT (invite_code) DO NOTHING RETURNING id, name, invite_code`, teacher, name, code).
				Scan(&class.ID, &class.Name, &class.InviteCode)
			if !errors.Is(err, pgx.ErrNoRows) {
				return class, err
			}
		}
		return domain.Class{}, errors.New("could not allocate a unique class invite code")
	})
}

func (p *Postgres) JoinClass(ctx context.Context, student, key uuid.UUID, code string) (domain.Membership, error) {
	return idempotent(ctx, p.pool, student, "joinClass", key, code, http.StatusOK, func(tx pgx.Tx) (domain.Membership, error) {
		var membership domain.Membership
		err := tx.QueryRow(ctx, "SELECT id FROM classes WHERE invite_code=$1", code).Scan(&membership.ClassID)
		if errors.Is(err, pgx.ErrNoRows) {
			return membership, domain.ErrNotFound
		}
		if err != nil {
			return membership, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO class_memberships (class_id,student_id) VALUES ($1,$2)
			ON CONFLICT (class_id,student_id) DO NOTHING`, membership.ClassID, student); err != nil {
			return membership, err
		}
		err = tx.QueryRow(ctx, `SELECT joined_at FROM class_memberships WHERE class_id=$1 AND student_id=$2`,
			membership.ClassID, student).Scan(&membership.JoinedAt)
		return membership, err
	})
}

func (p *Postgres) ListClasses(ctx context.Context, teacher uuid.UUID, limit, offset int) ([]domain.Class, int, error) {
	var classes []domain.Class
	var total int
	err := pgx.BeginTxFunc(ctx, p.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM classes WHERE teacher_id=$1", teacher).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,name,invite_code FROM classes WHERE teacher_id=$1
			ORDER BY created_at DESC,id LIMIT $2 OFFSET $3`, teacher, limit, offset)
		if err != nil {
			return err
		}
		classes, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Class])
		return err
	})
	return classes, total, err
}

func checkClassOwner(ctx context.Context, tx pgx.Tx, class, teacher uuid.UUID) error {
	var owner uuid.UUID
	err := tx.QueryRow(ctx, "SELECT teacher_id FROM classes WHERE id=$1", class).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if owner != teacher {
		return domain.ErrForbidden
	}
	return nil
}

func (p *Postgres) ListClassStudents(ctx context.Context, class, teacher uuid.UUID, limit, offset int) ([]domain.ClassStudent, int, error) {
	var students []domain.ClassStudent
	var total int
	err := pgx.BeginTxFunc(ctx, p.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := checkClassOwner(ctx, tx, class, teacher); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM class_memberships WHERE class_id=$1", class).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT u.id,u.display_name,m.joined_at
			FROM class_memberships AS m JOIN users AS u ON u.id=m.student_id
			WHERE m.class_id=$1 ORDER BY m.joined_at,u.id LIMIT $2 OFFSET $3`, class, limit, offset)
		if err != nil {
			return err
		}
		students, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ClassStudent])
		return err
	})
	return students, total, err
}

func (p *Postgres) RemoveClassStudent(ctx context.Context, class, teacher, student uuid.UUID) error {
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if err := checkClassOwner(ctx, tx, class, teacher); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE id=$1 AND role='student')", student).
			Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return domain.ErrNotFound
		}
		if _, err := tx.Exec(ctx, "DELETE FROM class_memberships WHERE class_id=$1 AND student_id=$2", class, student); err != nil {
			return fmt.Errorf("remove class membership: %w", err)
		}
		return nil
	})
}
