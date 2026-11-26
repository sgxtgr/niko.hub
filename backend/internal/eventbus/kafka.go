package eventbus

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/store"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type Repository interface {
	PublishNext(context.Context, string, func(context.Context, string, []byte) error) (bool, error)
	PersistProctorEvent(context.Context, domain.ProctorMessage) error
}

func Run(ctx context.Context, repo Repository, brokers []string, group string, logger *slog.Logger) {
	var workers sync.WaitGroup
	for _, topic := range []string{store.ProctoringTopic, store.ResultsTopic} {
		workers.Go(func() { publish(ctx, repo, brokers, topic, logger) })
	}
	workers.Go(func() { consume(ctx, repo, brokers, group, logger) })
	workers.Wait()
}

func publish(ctx context.Context, repo Repository, brokers []string, topic string, logger *slog.Logger) {
	writer := &kafka.Writer{
		Addr: kafka.TCP(brokers...), Topic: topic, Balancer: &kafka.Hash{},
		RequiredAcks: kafka.RequireAll, MaxAttempts: 1, BatchSize: 1, WriteTimeout: 4 * time.Second,
		ReadTimeout: 4 * time.Second,
	}
	defer writer.Close()
	for ctx.Err() == nil {
		sent, err := repo.PublishNext(ctx, topic, func(ctx context.Context, key string, payload []byte) error {
			sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return writer.WriteMessages(sendCtx, kafka.Message{Key: []byte(key), Value: payload})
		})
		if err != nil && ctx.Err() == nil {
			logger.Error("Kafka outbox publish failed", "topic", topic, "error", err)
			wait(ctx, 2*time.Second)
		} else if !sent {
			wait(ctx, 400*time.Millisecond)
		}
	}
}

func consume(ctx context.Context, repo Repository, brokers []string, group string, logger *slog.Logger) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, Topic: store.ProctoringTopic, GroupID: group,
		MinBytes: 1, MaxBytes: 1 << 20, StartOffset: kafka.FirstOffset,
	})
	defer reader.Close()
	for ctx.Err() == nil {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				logger.Error("Kafka proctoring fetch failed", "error", err)
				wait(ctx, 2*time.Second)
			}
			continue
		}
		var event domain.ProctorMessage
		if json.Unmarshal(message.Value, &event) == nil && event.Valid() &&
			event.StudentID != uuid.Nil && event.TestID != uuid.Nil && event.SessionID != uuid.Nil {
			for ctx.Err() == nil {
				if err := repo.PersistProctorEvent(ctx, event); err == nil {
					break
				} else if ctx.Err() == nil {
					logger.Error("persist proctoring event failed", "error", err, "event_id", event.ID)
					wait(ctx, 2*time.Second)
				}
			}
		} else {
			logger.Warn("discard malformed proctoring message", "partition", message.Partition, "offset", message.Offset)
		}
		for ctx.Err() == nil {
			if err := reader.CommitMessages(ctx, message); err == nil {
				break
			} else if ctx.Err() == nil {
				logger.Error("Kafka proctoring commit failed", "error", err)
				wait(ctx, 2*time.Second)
			}
		}
	}
}

func wait(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
