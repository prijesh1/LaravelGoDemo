// Package testpkg is a publish-ready Laravel Go package that bundles its own
// migrations, seeders, middleware, routes, views, controllers, helpers, jobs,
// queue connection, events, listeners, and console commands behind a single
// ServiceProvider.
package testpkg

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/queue"

	"testpkg/commands"
	"testpkg/database/migrations"
	"testpkg/database/seeders"
	"testpkg/helpers"
	"testpkg/http/middleware"
	"testpkg/jobs"
	"testpkg/listeners"
	"testpkg/resources"
	"testpkg/routes"
)

// ServiceProvider registers all testpkg features with a Laravel Go application.
type ServiceProvider struct {
	tracker *helpers.Tracker
}

// New returns a ServiceProvider ready to pass in laravel.Options.Packages.
func New() *ServiceProvider {
	return &ServiceProvider{}
}

// From returns the testpkg runtime Tracker registered on ctx's application.
func From(ctx context.Context) *helpers.Tracker {
	return helpers.From(ctx)
}

// Register attaches testpkg's migrations, seeders, middleware, routes, views,
// view helpers, jobs, queue connection, events/listeners, and commands to app.
func (s *ServiceProvider) Register(app *laravel.Registrar) error {
	headerName := app.Env().String("TESTPKG_HEADER_NAME", "X-TestPkg")
	headerValue := app.Env().String("TESTPKG_HEADER_VALUE", "active")
	queueName := app.Env().String("TESTPKG_QUEUE", "testpkg")

	if s.tracker == nil {
		s.tracker = helpers.NewTracker(headerName, headerValue, queueName)
	}

	app.Services(s.tracker)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)
	app.Views("testpkg", resources.Views)
	app.ViewFuncs(helpers.ViewFuncs)
	app.Middleware(func(m *laravel.Middleware) {
		m.Web.Append(middleware.TagHeader{})
		m.API.Append(middleware.TagHeader{})
	})
	app.Web(routes.Web)
	app.API(routes.API)
	app.QueueConnection(queueName, queue.Connection{
		Driver: queue.SyncDriver,
		Queue:  queueName,
	})
	app.Jobs(jobs.All...)
	app.Listeners(listeners.All(queueName)...)
	app.Commands(&commands.StatusCommand{})

	return nil
}

