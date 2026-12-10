// Package migrations holds the schema history, one file per change.
// `gok make:migration` and `gok make:module` add new ones to All.
package migrations

import (
	"github.com/kazemmdev/gok/migrate"
)

// All is every migration; they run in name order.
var All = []migrate.Migration{
	createCategoriesTable,
	createPostsTable,
	createUsersTable,
}
