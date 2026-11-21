package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, databaseURL string) (*Postgres, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	config.MaxConns = 20
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 15 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

func (p *Postgres) CreateUser(ctx context.Context, email, passwordHash string, role domain.Role) (domain.User, error) {
	const query = `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, role, created_at, updated_at`
	var user domain.User
	err := p.pool.QueryRow(ctx, query, email, passwordHash, role).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if isUniqueViolation(err) {
		return domain.User{}, domain.ErrEmailAlreadyUsed
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (p *Postgres) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email = $1`
	return p.scanUser(p.pool.QueryRow(ctx, query, email))
}

func (p *Postgres) UserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const query = `SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE id = $1`
	return p.scanUser(p.pool.QueryRow(ctx, query, id))
}

func (p *Postgres) scanUser(row pgx.Row) (domain.User, error) {
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	return user, nil
}

func (p *Postgres) CreateRefreshSession(ctx context.Context, session domain.RefreshSession) error {
	const query = `
		INSERT INTO refresh_sessions (id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`
	if _, err := p.pool.Exec(ctx, query, session.ID, session.UserID, session.TokenHash, session.ExpiresAt); err != nil {
		return fmt.Errorf("create refresh session: %w", err)
	}
	return nil
}

func (p *Postgres) RotateRefreshSession(ctx context.Context, currentID uuid.UUID, currentHash []byte, next domain.RefreshSession) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin refresh rotation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const revoke = `
		UPDATE refresh_sessions
		SET revoked_at = now()
		WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL AND expires_at > now()`
	result, err := tx.Exec(ctx, revoke, currentID, currentHash)
	if err != nil {
		return fmt.Errorf("revoke refresh session: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrInvalidToken
	}
	const insert = `INSERT INTO refresh_sessions (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`
	if _, err = tx.Exec(ctx, insert, next.ID, next.UserID, next.TokenHash, next.ExpiresAt); err != nil {
		return fmt.Errorf("insert rotated refresh session: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit refresh rotation: %w", err)
	}
	return nil
}

func (p *Postgres) RevokeRefreshSession(ctx context.Context, id uuid.UUID, tokenHash []byte) error {
	const query = `
		UPDATE refresh_sessions SET revoked_at = now()
		WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL`
	if _, err := p.pool.Exec(ctx, query, id, tokenHash); err != nil {
		return fmt.Errorf("revoke refresh session: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
