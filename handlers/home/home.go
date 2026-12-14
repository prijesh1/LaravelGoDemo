package home

import "go.laravel.com/web"

// Show sends the browser to the testimonials list.
func Show(r *web.Request) *web.Response {
	return web.Redirect("/testimonials")
}
