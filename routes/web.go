package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/prijesh1/LaravelGoDemo/handlers/home"
	"github.com/prijesh1/LaravelGoDemo/handlers/testimonials"
)

// Web registers the browser pages. These are the screens for trying the
// testimonials feature. The JSON API stays in routes/api.go.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/testimonials", testimonials.Page).Name("testimonials.page")
	route.Get("/testimonials/create", testimonials.Create).Name("testimonials.create")
	route.Post("/testimonials", testimonials.Save).Name("testimonials.save")
	route.Get("/testimonials/{testimonial}/edit", testimonials.Edit).Name("testimonials.edit")
	route.Put("/testimonials/{testimonial}", testimonials.Change).Name("testimonials.change")
	route.Delete("/testimonials/{testimonial}", testimonials.Remove).Name("testimonials.remove")
}
