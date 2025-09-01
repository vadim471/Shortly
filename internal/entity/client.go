package entity

type Client struct {
	ID       int64  `db:"id"`
	Nickname string `db:"nick_name"`
	Name     string `db:"name"`
}
