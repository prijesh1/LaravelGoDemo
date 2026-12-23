package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"testpkg/http/controllers"
	"testpkg/http/middleware"
)

// Web registers testpkg browser routes.
func Web(route *routing.Router, _ *config.Config) {
	group := route.Prefix("/testpkg").Middleware(middleware.RouteTag{Scope: "web"})
	group.Get("/", controllers.Page).Name("testpkg.index")
	group.Get("/preview", controllers.Preview).Name("testpkg.preview")
	group.Post("/items", controllers.StoreWeb).Name("testpkg.store")
}
