// Package bootstrap is the Laravel Go application configuration.
//
// Goravel registers a package in bootstrap/providers.go. This file is the
// same place in a Laravel Go application: routes, migrations, and the
// database driver.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/prijesh1/LaravelGoDemo/database/migrations"
	"github.com/prijesh1/LaravelGoDemo/resources"
	"github.com/prijesh1/LaravelGoDemo/routes"
)

// Options is what main.go passes to laravel.Run.
func Options() laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Views:      resources.Views,
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
	}
}
