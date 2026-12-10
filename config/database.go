package config

import (
	"strings"

	"github.com/kazemmdev/gok/db"
)

// Database is the default database config, used when a service does not set
// Options.Database. It mirrors Laravel's config/database.php: one connection
// per driver, DB_CONNECTION picks the default, and DB_HOST, DB_PORT,
// DB_DATABASE, DB_USERNAME, DB_PASSWORD fill it in. DB_URL, when set,
// overrides those parts.
//
// Services get a copy of this in config/database.go to edit.
func Database(env *Env) db.Config {
	url := env.String("DB_URL", "")
	mysqlLike := func(driver string) db.ConnConfig {
		return db.ConnConfig{
			Driver:    driver,
			URL:       url,
			Host:      env.String("DB_HOST", "127.0.0.1"),
			Port:      env.Int("DB_PORT", 3306),
			Database:  env.String("DB_DATABASE", "gok"),
			Username:  env.String("DB_USERNAME", "root"),
			Password:  env.String("DB_PASSWORD", ""),
			Charset:   env.String("DB_CHARSET", "utf8mb4"),
			Collation: env.String("DB_COLLATION", "utf8mb4_unicode_ci"),
		}
	}
	return db.Config{
		Default: strings.ToLower(env.String("DB_CONNECTION", "sqlite")),
		Connections: map[string]db.ConnConfig{
			"sqlite": {
				Driver:   "sqlite",
				URL:      url,
				Database: env.String("DB_DATABASE", "storage/app.db"),
			},
			"mysql":   mysqlLike("mysql"),
			"mariadb": mysqlLike("mariadb"),
			"pgsql": {
				Driver:   "pgsql",
				URL:      url,
				Host:     env.String("DB_HOST", "127.0.0.1"),
				Port:     env.Int("DB_PORT", 5432),
				Database: env.String("DB_DATABASE", "gok"),
				Username: env.String("DB_USERNAME", "postgres"),
				Password: env.String("DB_PASSWORD", ""),
				Charset:  env.String("DB_CHARSET", "utf8"),
				Options:  map[string]string{"sslmode": env.String("DB_SSLMODE", "prefer")},
			},
		},
	}
}
