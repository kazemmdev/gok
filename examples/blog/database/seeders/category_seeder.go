package seeders

import (
	"context"

	"example.com/blog/modules/category"
	"github.com/kazemmdev/gok"
)

// categorySeeder fills the database with data. Run it with `gok db:seed --class=CategorySeeder`.
var categorySeeder = gok.Seeder{
	Name: "CategorySeeder",
	Run: func(ctx context.Context) error {
		for _, name := range []string{"News", "Guides", "Releases"} {
			if _, err := category.CreateCategory(ctx, category.CategoryInput{Name: name}); err != nil {
				return err
			}
		}
		return nil
	},
}
