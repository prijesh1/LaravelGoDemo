package middleware

import (
	"go.laravel.com/web"

	"testpkg/helpers"
)

// TagHeader attaches a package response header to every handled request.
type TagHeader struct{}

// Handle implements web.Middleware.
func (TagHeader) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil {
		return nil
	}
	tracker := helpers.From(r)
	if tracker.HeaderName != "" {
		res.Header.Set(tracker.HeaderName, tracker.HeaderValue)
	}
	return res
}

// RouteTag attaches a route-scoped header to responses from testpkg routes.
type RouteTag struct {
	Scope string
}

// Handle implements web.Middleware.
func (m RouteTag) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res != nil && m.Scope != "" {
		res.Header.Set("X-TestPkg-Scope", m.Scope)
	}
	return res
}

