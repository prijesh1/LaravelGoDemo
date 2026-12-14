// Package bootstrap is the Laravel Go application configuration.
//
// Goravel registers a package in bootstrap/providers.go. This file is the
// same place in a Laravel Go application: routes, migrations, and the
// database driver.
package bootstrap

import (
	"net"
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"github.com/prijesh1/LaravelGoDemo/database/migrations"
	"github.com/prijesh1/LaravelGoDemo/resources"
	"github.com/prijesh1/LaravelGoDemo/routes"
)

// Options is what main.go passes to laravel.Run.
func Options() laravel.Options {
	return laravel.Options{
		Drivers: []db.Driver{postgres.Driver},
		// DB_CONNECTION=postgres selects this connection. Laravel Go stores
		// the connection as a URL, built here from the DB_* variables.
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Database.Connections = map[string]config.Connection{
				"postgres": {URL: postgresURL(env)},
			}
		},
		Migrations: migrations.All,
		Views:      resources.Views,
		Routes: laravel.Routes{
			Web: routes.Web,
			API: routes.API,
		},
	}
}

// postgresURL builds postgres://user:pass@host:port/database from DB_HOST,
// DB_PORT, DB_DATABASE, DB_USERNAME, and DB_PASSWORD.
func postgresURL(env *config.Env) string {
	database := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(env.String("DB_USERNAME", "postgres"), env.String("DB_PASSWORD", "")),
		Host:   net.JoinHostPort(env.String("DB_HOST", "127.0.0.1"), env.String("DB_PORT", "5432")),
		Path:   "/" + env.String("DB_DATABASE", "laravel_go_demo"),
	}
	query := database.Query()
	query.Set("sslmode", "disable")
	database.RawQuery = query.Encode()

	return database.String()
}
