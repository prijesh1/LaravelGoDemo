package routes

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/prijesh1/LaravelGoDemo/handlers/testimonials"
)

// API registers the JSON routes. Laravel Go prefixes this file with /api.
//
// Goravel declared the same paths in packages/testimonials/routes/routes.go
// under the admin prefix and the testimonial module middleware.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/testimonials", testimonials.Active).Name("testimonials.active")

	admin := route.Prefix("/" + adminPrefix())
	admin.Get("/testimonials", testimonials.Index).Name("testimonials.index")
	admin.Post("/testimonials", testimonials.Store).Name("testimonials.store")
	admin.Get("/testimonials/{testimonial}", testimonials.Show).Name("testimonials.show")
	admin.Put("/testimonials/{testimonial}", testimonials.Update).Name("testimonials.update")
	admin.Post("/testimonials/{testimonial}", testimonials.Update).Name("testimonials.update.form")
	admin.Delete("/testimonials/{testimonial}", testimonials.Destroy).Name("testimonials.destroy")
}

func adminPrefix() string {
	prefix := strings.Trim(config.ReadEnv(config.Root()).String("TESTIMONIALS_ROUTE_PREFIX", "admin"), "/")
	if prefix == "" {
		return "admin"
	}
	return prefix
}
