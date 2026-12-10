// Package config holds the service's own configuration files, read from
// .env and the process environment.
package config

import (
	"strings"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/db"
)

// Database lists the database connections, like Laravel's config/database.php.
//
// DB_CONNECTION picks the default one. Each connection names its driver; the
// driver must be listed in Drivers in bootstrap/app.go. DB_URL, when set,
// overrides the host, port, database, username and password of a connection.
//
// To use a second database, add a connection with its own env keys:
//
//	"reporting": {
//		Driver:   "pgsql",
//		URL:      env.String("DB_REPORTING_URL", ""),
//		Host:     env.String("DB_REPORTING_HOST", "127.0.0.1"),
//		Port:     env.Int("DB_REPORTING_PORT", 5432),
//		Database: env.String("DB_REPORTING_DATABASE", "reporting"),
//		Username: env.String("DB_REPORTING_USERNAME", "postgres"),
//		Password: env.String("DB_REPORTING_PASSWORD", ""),
//	},
//
// and point a model or migration at it with --db=reporting.
func Database(env *gok.Env) db.Config {
	url := env.String("DB_URL", "")
	return db.Config{
		Default: strings.ToLower(env.String("DB_CONNECTION", "sqlite")),
		Connections: map[string]db.ConnConfig{
			"sqlite": {
				Driver:   "sqlite",
				URL:      url,
				Database: env.String("DB_DATABASE", "storage/app.db"),
			},
			"mysql": {
				Driver:    "mysql",
				URL:       url,
				Host:      env.String("DB_HOST", "127.0.0.1"),
				Port:      env.Int("DB_PORT", 3306),
				Database:  env.String("DB_DATABASE", "blog"),
				Username:  env.String("DB_USERNAME", "root"),
				Password:  env.String("DB_PASSWORD", ""),
				Charset:   env.String("DB_CHARSET", "utf8mb4"),
				Collation: env.String("DB_COLLATION", "utf8mb4_unicode_ci"),
			},
			"mariadb": {
				Driver:    "mariadb",
				URL:       url,
				Host:      env.String("DB_HOST", "127.0.0.1"),
				Port:      env.Int("DB_PORT", 3306),
				Database:  env.String("DB_DATABASE", "blog"),
				Username:  env.String("DB_USERNAME", "root"),
				Password:  env.String("DB_PASSWORD", ""),
				Charset:   env.String("DB_CHARSET", "utf8mb4"),
				Collation: env.String("DB_COLLATION", "utf8mb4_unicode_ci"),
			},
			"pgsql": {
				Driver:   "pgsql",
				URL:      url,
				Host:     env.String("DB_HOST", "127.0.0.1"),
				Port:     env.Int("DB_PORT", 5432),
				Database: env.String("DB_DATABASE", "blog"),
				Username: env.String("DB_USERNAME", "postgres"),
				Password: env.String("DB_PASSWORD", ""),
				Charset:  env.String("DB_CHARSET", "utf8"),
				Options:  map[string]string{"sslmode": env.String("DB_SSLMODE", "prefer")},
			},
		},
	}
}
