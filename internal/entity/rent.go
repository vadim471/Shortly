package entity

import "time"

type Rent struct {
	ID        int64     `db:"id"`
	CreatedAt time.Time `db:"created_at"`
	EndedAt   time.Time `db:"ended_at"`
	Duration  int64     `db:"duration"`
	Cost      int64     `db:"cost"`
	Paid      bool      `db:"paid"`
}
