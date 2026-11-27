package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func idempotent[T any](ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, operation string, key uuid.UUID,
	input any, status int, write func(pgx.Tx) (T, error),
) (T, error) {
	var response T
	request, err := json.Marshal(input)
	if err != nil {
		return response, err
	}
	hash := sha256.Sum256(request)
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		lockKey := userID.String() + ":" + operation + ":" + key.String()
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", lockKey); err != nil {
			return fmt.Errorf("lock idempotency key: %w", err)
		}
		var storedHash, storedBody []byte
		err := tx.QueryRow(ctx, `SELECT request_hash, response_body FROM idempotency_keys
			WHERE user_id=$1 AND operation=$2 AND key=$3 AND expires_at > now()`, userID, operation, key).
			Scan(&storedHash, &storedBody)
		if err == nil {
			if !bytes.Equal(storedHash, hash[:]) {
				return domain.ErrConflict
			}
			return json.Unmarshal(storedBody, &response)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read idempotency key: %w", err)
		}
		response, err = write(tx)
		if err != nil {
			return err
		}
		body, err := json.Marshal(response)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO idempotency_keys (user_id, operation, key, request_hash, http_status, response_body)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb)
			ON CONFLICT (user_id, operation, key) DO UPDATE SET request_hash=EXCLUDED.request_hash,
			http_status=EXCLUDED.http_status, response_body=EXCLUDED.response_body,
			created_at=EXCLUDED.created_at, expires_at=EXCLUDED.expires_at`, userID, operation, key, hash[:], status, body)
		return err
	})
	return response, err
}
