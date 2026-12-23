package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"testpkg/http/controllers"
	"testpkg/http/middleware"
)

// API registers testpkg JSON API routes under /api.
func API(route *routing.Router, _ *config.Config) {
	group := route.Prefix("/testpkg").Middleware(middleware.RouteTag{Scope: "api"})
	group.Get("/ping", controllers.Ping).Name("api.testpkg.ping")
	group.Get("/items", controllers.Index).Name("api.testpkg.items.index")
	group.Post("/items", controllers.Store).Name("api.testpkg.items.store")
	group.Post("/items/{item}/dispatch", controllers.Dispatch).Name("api.testpkg.items.dispatch")
}

