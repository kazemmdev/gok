package post

import (
	"time"

	"github.com/kazemmdev/gok/orm"
)

// Post is one row of the "posts" table.
type Post struct {
	orm.Model
	CategoryID  int64      `db:"category_id"`
	Title       string     `db:"title"`
	Body        *string    `db:"body"`
	Status      string     `db:"status"`
	PublishedAt *time.Time `db:"published_at"`
}
