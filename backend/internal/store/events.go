package store

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	ProctoringTopic = "proctoring-events"
	ResultsTopic    = "test-submissions"
)

func (p *Postgres) EnqueueProctorEvents(ctx context.Context, test, student, key uuid.UUID, batch domain.ProctorBatch) (domain.ProctorAccepted, error) {
	input := struct {
		TestID uuid.UUID
		domain.ProctorBatch
	}{test, batch}
	return idempotent(ctx, p.pool, student, "submitProctorEvents", key, input, http.StatusAccepted, func(tx pgx.Tx) (domain.ProctorAccepted, error) {
		var mode string
		err := tx.QueryRow(ctx, "SELECT mode FROM test_sessions WHERE id=$1 AND test_id=$2 AND student_id=$3", batch.SessionID, test, student).Scan(&mode)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ProctorAccepted{}, domain.ErrNotFound
		}
		if err != nil {
			return domain.ProctorAccepted{}, err
		}
		if mode != "simulation" {
			return domain.ProctorAccepted{}, domain.ErrBusinessRule
		}
		var result domain.ProctorAccepted
		for _, event := range batch.Events {
			payload, err := json.Marshal(domain.ProctorMessage{
				ProctorEvent: event, SessionID: batch.SessionID, TestID: test, StudentID: student,
			})
			if err != nil {
				return domain.ProctorAccepted{}, err
			}
			tag, err := tx.Exec(ctx, `INSERT INTO core_event_outbox (topic,source_key,partition_key,payload)
				VALUES ($1,$2,$3,$4::jsonb) ON CONFLICT (topic,source_key) DO NOTHING`,
				ProctoringTopic, event.ID.String(), batch.SessionID, payload)
			if err != nil {
				return domain.ProctorAccepted{}, err
			}
			if tag.RowsAffected() == 1 {
				result.Accepted++
				continue
			}
			var matches bool
			if err := tx.QueryRow(ctx, `SELECT payload=$3::jsonb FROM core_event_outbox WHERE topic=$1 AND source_key=$2`,
				ProctoringTopic, event.ID.String(), payload).Scan(&matches); err != nil {
				return domain.ProctorAccepted{}, err
			}
			if !matches {
				return domain.ProctorAccepted{}, domain.ErrConflict
			}
		}
		return result, nil
	})
}

func (p *Postgres) PublishNext(ctx context.Context, topic string, publish func(context.Context, string, []byte) error) (bool, error) {
	var sent bool
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var id, partition uuid.UUID
		var payload []byte
		err := tx.QueryRow(ctx, `SELECT event_id,partition_key,payload FROM core_event_outbox
			WHERE topic=$1 AND published_at IS NULL ORDER BY created_at,event_id
			LIMIT 1 FOR UPDATE SKIP LOCKED`, topic).Scan(&id, &partition, &payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := publish(ctx, partition.String(), payload); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE core_event_outbox SET published_at=now() WHERE event_id=$1", id)
		sent = err == nil
		return err
	})
	return sent, err
}

func (p *Postgres) PersistProctorEvent(ctx context.Context, message domain.ProctorMessage) error {
	_, err := p.pool.Exec(ctx, `INSERT INTO proctoring_events (id,session_id,event_type,occurred_at)
		SELECT $1,s.id,$5,$6 FROM test_sessions s WHERE s.id=$2 AND s.test_id=$3 AND s.student_id=$4
		AND s.mode='simulation' ON CONFLICT (id) DO NOTHING`, message.ID, message.SessionID,
		message.TestID, message.StudentID, message.Type, message.OccurredAt)
	return err
}

func (p *Postgres) ListSubmissionEvents(ctx context.Context, submission, teacher uuid.UUID, limit, offset int) ([]domain.ProctorEvent, int, error) {
	var events []domain.ProctorEvent
	var total int
	err := pgx.BeginTxFunc(ctx, p.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var session uuid.UUID
		var allowed bool
		err := tx.QueryRow(ctx, `SELECT s.id, EXISTS (SELECT 1 FROM class_memberships m JOIN classes c ON c.id=m.class_id
			WHERE m.student_id=s.student_id AND c.teacher_id=$2)
			FROM submissions sub JOIN test_sessions s ON s.id=sub.session_id WHERE sub.id=$1`, submission, teacher).
			Scan(&session, &allowed)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if !allowed {
			return domain.ErrForbidden
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM proctoring_events WHERE session_id=$1", session).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,event_type,occurred_at FROM proctoring_events
			WHERE session_id=$1 ORDER BY occurred_at,id LIMIT $2 OFFSET $3`, session, limit, offset)
		if err != nil {
			return err
		}
		events, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ProctorEvent])
		for i := range events {
			events[i].OccurredAt = events[i].OccurredAt.UTC()
		}
		return err
	})
	return events, total, err
}
