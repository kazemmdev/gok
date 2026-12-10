// Package bootstrap is the service's single wiring point. Everything the app
// runs is listed here as plain Go, so the compiler checks the wiring.
// The gok generators keep the lists in modules/, database/ and commands/ up to date.
package bootstrap

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/db/sqlite"

	"example.com/blog/commands"
	"example.com/blog/config"
	"example.com/blog/database/migrations"
	"example.com/blog/database/seeders"
	"example.com/blog/modules"
)

// App returns everything the service registers.
func App() gok.Options {
	return gok.Options{
		// Only the drivers listed here are compiled in. To switch databases,
		// add the driver (sqlite.Driver, mysql.Driver, mysql.MariaDB,
		// pgsql.Driver) and set DB_CONNECTION.
		Drivers:    []db.Driver{sqlite.Driver},
		Database:   config.Database,
		Modules:    modules.All,
		Migrations: migrations.All,
		Seeders:    seeders.All,
		Commands:   commands.All,
	}
}
