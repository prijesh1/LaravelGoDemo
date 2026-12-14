# Testimonials package for Laravel Go

This module is the testimonials backend from the Goravel store in Theme Development, rebuilt as a [Laravel Go](https://laravel.com/go) package.

The Goravel source lives at:

`/var/www/html/Theme Development/goecomm-core/goravel-ecommerce/packages/testimonials`

Laravel Go packages are ordinary Go modules. A type with `Register(*laravel.Registrar)` adds migrations, services, and routes when the host lists it in `laravel.Options.Packages`. That is the same job the Goravel `ServiceProvider` did with `Register` and `Boot`.

`go test ./...` migrates an in-memory SQLite database, creates a testimonial, lists it, updates it, and soft-deletes it.

## Install

From the Laravel Go application:

```bash
go work init . "/var/www/html/LaravelGoDemo"
go mod edit -require=testimonials@v0.0.0
```

List the package in `bootstrap/app.go`:

```go
import "testimonials"

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            testimonials.New(),
        },
        // drivers, routes, and the rest of the application
    }
}
```

The host still registers its own database driver (`sqlite.Driver`, `mysql.Driver`, or `postgres.Driver`) in `Options.Drivers`. This package only adds the `testimonials` table and the routes below.

`laravel migrate` runs `2026_05_27_180000_create_testimonials_table` with the application's other migrations.

### Settings

| Variable | Default | Purpose |
| --- | --- | --- |
| `TESTIMONIALS_PUBLIC_URL` | empty | Prefix for stored avatar, image, and media keys in JSON responses. Full `http`, `https`, and `data:` values are left as written. |
| `TESTIMONIALS_ROUTE_PREFIX` | `admin` | Path segment for the admin routes, under `/api`. |

`testimonials.New` accepts a function that changes `Config` after those variables are read. A storefront handler in the host can call `testimonials.From(ctx).ListActive` without going through HTTP.

## HTTP API

Laravel Go mounts `app.API` routes under `/api`. These handlers return JSON.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/testimonials` | Published testimonials, ordered by `sort_order`. Query: `type` (`text`, `image`, or `video`), repeated `ids`, `limit` (`0` means no cap). |
| `GET` | `/api/admin/testimonials` | Admin page, including inactive rows. Query: `q`, `page`, `per_page` (max 100). |
| `POST` | `/api/admin/testimonials` | Create. |
| `GET` | `/api/admin/testimonials/{testimonial}` | One row. |
| `PUT`, `POST` | `/api/admin/testimonials/{testimonial}` | Update. `POST` matches the Goravel form, which posted updates. |
| `DELETE` | `/api/admin/testimonials/{testimonial}` | Soft delete (`deleted_at`). |

`name` and `content` are required. `sort_order` cannot be negative. The package sets `testimonial_type` from the media fields: a video URL wins, then an image, otherwise `text`. A missing `is_active` is active on create and inactive on update, which is how the Goravel checkbox behaved.

Create body:

```json
{
  "name": "Ananya",
  "designation": "Buyer",
  "content": "Excellent range",
  "avatar_url": "avatars/a.jpg",
  "image_url": "quotes/a.jpg",
  "video_url": "",
  "sort_order": 2,
  "is_active": true
}
```

Responses rewrite stored keys with `TESTIMONIALS_PUBLIC_URL`. The database keeps the short key. Sending the public URL back on update stores the key again.

Admin routes are open endpoints on the API group. The host application adds its own authentication around `/api/admin` before those routes are reachable from the internet. The Goravel package gated the same screens with `rbac.RequireModule("testimonial")` and the admin middleware stack.

## What moved, file by file

| Goravel package | This module | What changed |
| --- | --- | --- |
| `service_provider.go` | `package.go` | `ServiceProvider.Register` / `Boot` became `Testimonials.Register`. |
| `routes/routes.go` | `package.go` | Admin routes register with `app.API` instead of the tenant router. |
| `models/testimonial.go` | `models/testimonial.go` | GORM model became a plain struct. `is_active` is a `bool`. |
| `database/migrations/20260527180000_CreateTestimonialsTable.go` | `migrations/` | `Up` / `Down` methods became one `db.Migration` function named `2026_05_27_180000_create_testimonials_table`. |
| `http/controllers/admin/testimonials_controller.go` | `http.go` | Liquid pages became JSON handlers. |
| `http/requests/testimonial_request.go` | `upsertRequest` in `http.go` | Rule maps became `validation.For` and `rule.Field`. |
| `services/testimonial_service.go` | `service/testimonial.go` | Same create, update, list, and soft-delete behavior. |
| `internal/repositories/testimonial_repository.go` | queries inside `service/` | `model.Query[models.Testimonial]` replaces the repository. |
| `resources/views/testimonials/*.liquid` | none | Admin HTML stays in the Goravel theme. This package is the backend. |
| `helpers/storage` URL helpers | `service/media.go` | `TESTIMONIALS_PUBLIC_URL` replaces the R2 disk URL. |
| `tenancy` migration registry | `app.Migrations` | Rows live on the host's default database connection. |

`ListActive` and `ListByIDs` are still Go methods, so a storefront handler can load quotes in-process the way the Goravel theme did.

## Goravel application vs Laravel Go

The Theme Development store is a Goravel application (`github.com/goravel/framework` v1.18, Go 1.26). Laravel Go is `go.laravel.com` (v0.3.0 here, Go 1.27), the full-stack framework at [laravel.com/go](https://laravel.com/go). Both borrow Laravel's names. They are different frameworks, and a Goravel package does not compile inside a Laravel Go app.

| | Goravel store (`Theme Development`) | Laravel Go |
| --- | --- | --- |
| Start the process | `main` boots the Goravel app and Artisan commands. | `main.go` calls `laravel.Run(bootstrap.Options())`. With no args it serves HTTP. With a command name it runs that command. |
| Where configuration lives | `config/*.go` read through `facades.Config()`. | `bootstrap/app.go` returns `laravel.Options`. Environment variables are read with `app.Env()` or `config.From`. |
| Add a package | `go work use ./packages/testimonials`, then `&testimonials.ServiceProvider{}` in `bootstrap/providers.go`. | `go get` or a Go workspace, then `testimonials.New()` in `Options.Packages`. |
| Package entry | `Register` binds the container. `Boot` loads routes and migrations. | `Register(*laravel.Registrar)` adds migrations, routes, and services before the app serves traffic. |
| Find a service later | `app.Bind("testimonials", ...)`. | `app.Services(t)` and `testimonials.From(ctx)` (`laravel.ServicesOf`). |
| Routes | `route.Router` groups, prefixes, and middleware on the tenant tree. | `app.Web`, `app.API`, and `app.Bare`. API paths gain the `/api` prefix. Handlers are `func(*web.Request) *web.Response`. |
| Database access | GORM through `contracts/database/orm`, often the tenant connection from `tenancyscope`. | `model.Query[T]()` on plain structs. The request is the context, so the query uses that request's connection and transaction. |
| Migrations | A struct with `Signature`, `Up`, and `Down`. This package registered it per tenant with `tenancyhelpers.RegisterTenantMigration`. | A named function in a `[]db.Migration`. `migrate` runs package and app migrations together, in name order. A later migration undoes an earlier one. |
| Validation | `ValidateRequest` plus `Rules() map[string]any` (`"required"` strings). | `r.Validate[T]()` plus `Rules() validation.Rules` built with `rule.Field`. `web.Fail` returns 422 JSON for API routes. |
| Admin UI | Liquid templates rendered by `adminview.Make`. | This package returns JSON. A Laravel Go screen would be an `html/template` view or an Inertia page in the host app. |
| Lists | The shared `datatable` package (`/testimonials/data`). | `GET /api/admin/testimonials` with `q`, `page`, and `per_page`. |
| Files | `helpers/storage` talks to the R2 disk through `facades.Storage()`. | The package stores a key and prefixes `TESTIMONIALS_PUBLIC_URL` on the way out. Uploading objects stays in the host. |
| Tenancy and permissions | Tenant ORM, tenant migrations, and `RequireModule("testimonial")`. | The application's default database. Authentication and module checks belong to the host, on its middleware. |
| Errors and logs | `facades.Log()`. | Return the error. `web.Fail` turns `*db.NotFoundError` into 404 and other errors into 500. |

Goravel fits the existing multi-tenant store: one codebase, a database per merchant, Liquid themes, and packages wired through `go.work`. Laravel Go fits a single Go module with typed models, `net/http` handlers, and packages that register themselves in `Options.Packages`. This testimonials module is the second shape, using the first package's table and rules.
