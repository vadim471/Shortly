package entity

type Car struct {
	ID           int64  `db:"id"`
	Name         string `db:"name"`
	Type         string `db:"type"`
	PayPerMinute int64  `db:"pay_per_minute"`
}
