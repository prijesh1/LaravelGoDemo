# Laravel Go Demo

This is a Laravel Go application. It is the testimonials feature from the Goravel store, laid out the way a Laravel Go project is laid out, so the two codebases can be compared file by file.

The Goravel package is:

`/var/www/html/Theme Development/goecomm-core/goravel-ecommerce/packages/testimonials`

Open that folder on one side and this repository on the other.

## Run

```bash
cd /var/www/html/LaravelGoDemo
cp .env.example .env
go run . migrate
go run .
```

The site listens at http://127.0.0.1:8000. Open that address for the testimonials list, then use **New testimonial** to create, edit, and delete quotes in the browser.

Create a testimonial:

```bash
curl -s -X POST http://127.0.0.1:8000/api/admin/testimonials \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ananya","content":"Excellent range","image_url":"quotes/a.jpg","sort_order":2,"is_active":true}'
```

List published quotes:

```bash
curl -s http://127.0.0.1:8000/api/testimonials
```

`go test ./...` runs the same routes against an in-memory database.

## Structure

Goravel puts an independent feature in `packages/testimonials` and boots it from the host application. Laravel Go puts the same feature in the application folders and boots it from `bootstrap/app.go`.

```text
Goravel package                                      Laravel Go application
packages/testimonials/                               LaravelGoDemo/
  service_provider.go                                  main.go
  routes/routes.go                                     bootstrap/app.go
  http/controllers/admin/testimonials_controller.go    routes/web.go
  http/requests/testimonial_request.go                 routes/api.go
  services/testimonial_service.go                      handlers/home/home.go
  internal/repositories/testimonial_repository.go      handlers/testimonials/testimonials.go
  models/testimonial.go                                service/testimonial.go
  database/migrations/...                              models/testimonial.go
  resources/views/testimonials/*.liquid                database/migrations/...
                                                       tests/feature/testimonials_test.go
```

Host wiring:

| Goravel | Laravel Go |
| --- | --- |
| `bootstrap/providers.go` lists `&testimonials.ServiceProvider{}` | `bootstrap/app.go` returns `laravel.Options` with routes, migrations, and the SQLite driver |
| `main` boots Goravel and Artisan | `main.go` calls `laravel.Run(bootstrap.Options())` |
| `go work use ./packages/testimonials` | This repository is the application. `go.mod` is `github.com/prijesh1/LaravelGoDemo` |

`bootstrap/app.go` is the file that was missing from the first draft. That draft was a library you would install into some other app. This repository is the app.

## Functionality

Both sides store the same quote: name, designation, title, type (`text`, `image`, or `video`), content, avatar, image, video, active flag, sort order, and a soft delete.

| Action | Goravel | Laravel Go |
| --- | --- | --- |
| List published quotes | `TestimonialService.ListActiveTestimonials` for the theme | `GET /api/testimonials` |
| Admin list | `GET /admin/testimonials` renders Liquid, and `GET /admin/testimonials/data` feeds the datatable | `GET /api/admin/testimonials?q=&page=&per_page=` returns JSON |
| Create | `POST /admin/testimonials` | `POST /api/admin/testimonials` |
| Read one | edit form `GET /admin/testimonials/{id}/edit` | `GET /api/admin/testimonials/{id}` |
| Update | `POST` or `PUT /admin/testimonials/{id}` | `PUT` or `POST /api/admin/testimonials/{id}` |
| Delete | `DELETE /admin/testimonials/{id}` sets the soft-delete column | `DELETE /api/admin/testimonials/{id}` sets `deleted_at` |
| Type | video URL, else image, else `text` | same rule in `service/testimonial.go` |
| Active flag | missing checkbox is active on create and inactive on update | same rule for a missing `is_active` |
| Media URL | `helpers/storage` turns an R2 key into a public URL | `TESTIMONIALS_PUBLIC_URL` prefixes the stored key. The database keeps the key |
| Who can call admin | `rbac.RequireModule("testimonial")` on the admin stack | the routes are open in this demo |
| Which database | the merchant's tenant database | the SQLite file in `DATABASE_URL` |

The Liquid admin screens and the tenant migration registry stay in the Goravel app. This demo answers with JSON so the behavior can be shown with a browser and with curl.

## Code, side by side

Boot. Goravel:

```go
func (s *ServiceProvider) Boot(app foundation.Application) {
    routes.Web(trees.Current())
    tenancyhelpers.RegisterTenantMigration(&migrations.M20260527180000CreateTestimonialsTable{})
}
```

Laravel Go, `bootstrap/app.go`:

```go
func Options() laravel.Options {
    return laravel.Options{
        Drivers:    []db.Driver{sqlite.Driver},
        Migrations: migrations.All,
        Routes: laravel.Routes{
            Web:    routes.Web,
            API:    routes.API,
            Health: "/up",
        },
    }
}
```

Route. Goravel groups under the admin prefix. Laravel Go, `routes/api.go`, registers the same paths and the framework adds `/api`. The admin segment comes from `TESTIMONIALS_ROUTE_PREFIX` and defaults to `admin`:

```go
func API(route *routing.Router, _ *config.Config) {
    route.Get("/testimonials", testimonials.Active).Name("testimonials.active")

    admin := route.Prefix("/" + adminPrefix())
    admin.Get("/testimonials", testimonials.Index).Name("testimonials.index")
    admin.Post("/testimonials", testimonials.Store).Name("testimonials.store")
}
```

Model. Goravel embeds a GORM model. Laravel Go, `models/testimonial.go`, is a plain struct. `model.Query[models.Testimonial]()` in `service/testimonial.go` replaces `internal/repositories`.

Migration. Goravel uses `Up` and `Down` methods. Laravel Go, `database/migrations/migrations.go`, lists one function. `go run . migrate` runs it.
