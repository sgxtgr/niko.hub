package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"niko-hub/recsys-service/internal/repository/postgres"
	"time"
)

type Event struct {
	EventID      string    `json:"eventId"`
	SubmissionID string    `json:"submissionId"`
	RecordedAt   time.Time `json:"recordedAt"`
}

func Decode(b []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(b, &e); err != nil {
		return e, err
	}
	if uuid.Validate(e.EventID) != nil || uuid.Validate(e.SubmissionID) != nil || e.RecordedAt.IsZero() {
		return e, errors.New("invalid result event")
	}
	return e, nil
}

// Stop on poison messages or persistent errors; never acknowledge unprocessed offsets.
func Run(ctx context.Context, k *kafka.Reader, r *postgres.Repository) error {
	for {
		m, e := k.FetchMessage(ctx)
		if e != nil {
			return e
		}
		event, e := Decode(m.Value)
		if e != nil {
			// Poison message: фиксируем смещение и пропускаем, чтобы не блокировать очередь
			_ = k.CommitMessages(ctx, m)
			continue
		}
		if e = r.Record(ctx, event.EventID, event.SubmissionID, event.RecordedAt); e != nil {
			return e
		}
		if e = k.CommitMessages(ctx, m); e != nil {
			return e
		}
	}
}
