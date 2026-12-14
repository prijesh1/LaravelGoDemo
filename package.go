// Package testimonials is the Laravel Go form of the independent Goravel
// testimonials package from Theme Development
// (goecomm-core/goravel-ecommerce/packages/testimonials).
//
// Install it by adding the module, then listing testimonials.New() in
// laravel.Options.Packages. Register adds the testimonials migration and a
// JSON API. Storefront code in the host application can also call ListActive
// on the value testimonials.From returns.
package testimonials

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"testimonials/migrations"
	"testimonials/models"
	"testimonials/service"
)

// Config is the package settings.
type Config struct {
	// PublicBaseURL prefixes stored avatar, image, and media keys in responses.
	// TESTIMONIALS_PUBLIC_URL sets it. Empty leaves stored keys unchanged.
	PublicBaseURL string

	// RoutePrefix is the admin path segment under /api. TESTIMONIALS_ROUTE_PREFIX
	// sets it. The default is admin, so admin routes start at /api/admin/testimonials.
	RoutePrefix string
}

// Testimonials is the package. List it from laravel.Options.Packages.
type Testimonials struct {
	cfg       Config
	configure []func(*Config)
	svc       service.Service
}

// New returns the package. Each function runs after the environment is read,
// so the host can override TESTIMONIALS_PUBLIC_URL and TESTIMONIALS_ROUTE_PREFIX.
func New(configure ...func(*Config)) *Testimonials {
	return &Testimonials{configure: configure}
}

// Register installs migrations, the service, and the JSON routes.
func (t *Testimonials) Register(app *laravel.Registrar) error {
	env := app.Env()
	t.cfg = Config{
		PublicBaseURL: strings.TrimRight(strings.TrimSpace(env.String("TESTIMONIALS_PUBLIC_URL", "")), "/"),
		RoutePrefix:   strings.Trim(env.String("TESTIMONIALS_ROUTE_PREFIX", "admin"), "/"),
	}
	for _, configure := range t.configure {
		configure(&t.cfg)
	}
	t.cfg.PublicBaseURL = strings.TrimRight(strings.TrimSpace(t.cfg.PublicBaseURL), "/")
	t.cfg.RoutePrefix = strings.Trim(t.cfg.RoutePrefix, "/")
	if t.cfg.RoutePrefix == "" {
		t.cfg.RoutePrefix = "admin"
	}
	t.svc = service.New(t.cfg.PublicBaseURL)

	app.Migrations(migrations.All...)
	app.Services(t)
	app.API(func(route *routing.Router, _ *config.Config) {
		route.Get("/testimonials", t.Active).Name("testimonials.active")

		admin := route.Prefix("/" + t.cfg.RoutePrefix)
		admin.Get("/testimonials", t.Index).Name("testimonials.index")
		admin.Post("/testimonials", t.Store).Name("testimonials.store")
		admin.Get("/testimonials/{testimonial}", t.Show).Name("testimonials.show")
		admin.Put("/testimonials/{testimonial}", t.Update).Name("testimonials.update")
		admin.Post("/testimonials/{testimonial}", t.Update).Name("testimonials.update.form")
		admin.Delete("/testimonials/{testimonial}", t.Destroy).Name("testimonials.destroy")
	})
	return nil
}

// From returns the Testimonials value the application installed.
func From(ctx context.Context) *Testimonials {
	return laravel.ServicesOf[*Testimonials](ctx)
}

// ListActive returns published testimonials for a storefront page.
func (t *Testimonials) ListActive(ctx context.Context, opts service.ActiveListOptions) ([]models.Testimonial, error) {
	return t.svc.ListActive(ctx, opts)
}

// ListByIDs returns the given testimonials, including inactive ones, in id order.
func (t *Testimonials) ListByIDs(ctx context.Context, ids []int64) ([]models.Testimonial, error) {
	return t.svc.ListByIDs(ctx, ids)
}
