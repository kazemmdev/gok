package category

import (
	"github.com/kazemmdev/gok/orm"
)

// Category is one row of the "categories" table.
type Category struct {
	orm.Model
	Name string `db:"name"`
}
