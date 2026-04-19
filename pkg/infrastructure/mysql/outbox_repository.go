package mysql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yemaung/go-clean-api/pkg/ddd"
	"github.com/yemaung/go-clean-api/pkg/outbox"
	"gorm.io/gorm"
)

// EventMarshaler turns a domain event into JSON bytes for the outbox payload.
// Bounded contexts provide a function that type-asserts known events.
type EventMarshaler func(e ddd.DomainEvent) ([]byte, error)

// OutboxRepository persists domain events and supports the relay poller.
type OutboxRepository struct {
	db       *gorm.DB
	marshal  EventMarshaler
	statusPending, statusPublished string
}

// NewOutboxRepository constructs an OutboxRepository. marshal must be supplied
// by the calling module (e.g. wallet) so pkg/ does not depend on internal/.
func NewOutboxRepository(db *gorm.DB, marshal EventMarshaler) *OutboxRepository {
	return &OutboxRepository{
		db:              db,
		marshal:         marshal,
		statusPending:   "pending",
		statusPublished: "published",
	}
}

var _ outbox.Repository = (*OutboxRepository)(nil)
var _ ddd.EventSaver = (*OutboxRepository)(nil)

// SaveEvents implements ddd.EventSaver and outbox.Repository.
func (r *OutboxRepository) SaveEvents(ctx context.Context, events []ddd.DomainEvent) error {
	if len(events) == 0 {
		return nil
	}
	db := DB(ctx, r.db)
	now := time.Now().UTC()
	for _, e := range events {
		payload, err := r.marshal(e)
		if err != nil {
			return fmt.Errorf("marshal event %q: %w", e.EventName(), err)
		}
		row := OutboxRow{
			ID:        uuid.New().String(),
			EventName: e.EventName(),
			Payload:   payload,
			Status:    r.statusPending,
			CreatedAt: now,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

// FetchPending returns unpublished events, oldest first.
func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]outbox.Record, error) {
	var rows []OutboxRow
	err := r.db.WithContext(ctx).
		Where("status = ?", r.statusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]outbox.Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, outbox.Record{
			ID:        row.ID,
			EventName: row.EventName,
			Payload:   row.Payload,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

// MarkPublished sets the outbox row to published.
func (r *OutboxRepository) MarkPublished(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Model(&OutboxRow{}).
		Where("id = ?", id).
		Update("status", r.statusPublished)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("outbox: no row updated")
	}
	return nil
}
