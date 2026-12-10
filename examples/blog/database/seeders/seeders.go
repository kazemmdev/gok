// Package seeders fills the database with data (`gok db:seed`).
// `gok make:seeder` adds new ones to All.
package seeders

import (
	"github.com/kazemmdev/gok"
)

// All runs in order.
var All = []gok.Seeder{
	categorySeeder,
}
