package postgres

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// toTimestampz converts time.Time to pgx's Timestampz to correctly represent SQL NULL for time
func toTimestamptz(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{Valid: false} // SQL NULL
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}
