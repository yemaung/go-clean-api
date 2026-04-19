package mysql

import "time"

// OutboxRow maps to the `outbox` table (see db/migrations/003_create_outbox.sql).
type OutboxRow struct {
	ID        string    `gorm:"column:id;primaryKey;type:varchar(36)"`
	EventName string    `gorm:"column:event_name;type:varchar(100);not null"`
	Payload   []byte    `gorm:"column:payload;type:json;not null"`
	Status    string    `gorm:"column:status;type:varchar(20);not null"` // pending | published
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

// TableName overrides the default pluralized table name.
func (OutboxRow) TableName() string {
	return "outbox"
}
