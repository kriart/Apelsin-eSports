package history

import (
	"time"

	"github.com/uptrace/bun"
)

type historyEventRecord struct {
	bun.BaseModel `bun:"table:history_events"`
	ID            int64     `bun:",pk,autoincrement"`
	Title         string    `bun:",notnull"`
	Description   string    `bun:",notnull"`
	EventYear     int       `bun:"event_year,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
