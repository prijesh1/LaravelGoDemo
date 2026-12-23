# `testpkg` — Laravel Go Test Package

A self-contained, portable Laravel Go (`go.laravel.com`) package that bundles its own migrations, seeders, middleware, routes, controllers, views, helpers, events, listeners, jobs, queue connection, and console command—automatically attached to any Laravel Go application through its `ServiceProvider`.

---

## Installation

### 1. Link the package with `go.work`

From your Laravel Go root project directory:

```bash
# If your project does not have a go.work file yet:
go work init . ./packages/testpkg

# If go.work already exists:
go work use ./packages/testpkg
```

### 2. Register the Service Provider

In your root project's `bootstrap/app.go`, import `testpkg` and add `testpkg.New()` to `laravel.Options.Packages`:

```go
package bootstrap

import (
	laravel "go.laravel.com"
	"testpkg"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			testpkg.New(),
		},
	}
}
```

### 3. Run Migrations and Seeders (Optional, requires database)

```bash
go run . migrate
go run . db:seed testpkg:items
```

### 4. Optional Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `TESTPKG_HEADER_NAME` | `X-TestPkg` | Response header added by the stack middleware |
| `TESTPKG_HEADER_VALUE` | `active` | Value of the response header |
| `TESTPKG_QUEUE` | `testpkg` | Queue connection name registered by the package |

---

## What `testpkg` Provides

All components below are automatically registered when `testpkg.New()` is listed in `laravel.Options.Packages`:

### 1. Service Provider (`service_provider.go`)
- `testpkg.New() *ServiceProvider` implements `laravel.Package`.
- `testpkg.From(ctx context.Context) *helpers.Tracker` retrieves the package's runtime service/tracker from the application context.

### 2. Database Migrations (`database/migrations/`)
- `2026_12_23_000001_create_testpkg_items_table` creates the `testpkg_items` table (`id`, `title`, `slug`, `body`, `status`, `processed_at`, `created_at`, `updated_at`) with a unique index on `slug` and an index on `status`.

### 3. Model (`models/item.go`)
- `models.Item` mapped to `testpkg_items`.

### 4. Database Seeders (`database/seeders/`)
- `testpkg:items` (`item_seeder.go`) idempotently inserts sample `pending` and `processed` items into `testpkg_items`.

### 5. Middleware (`http/middleware/tag_header.go`)
- `TagHeader` — appended to both `Web` and `API` middleware stacks; adds `X-TestPkg: active` (configurable via env) to responses.
- `RouteTag` — route-group middleware that adds `X-TestPkg-Scope: web` on web routes and `X-TestPkg-Scope: api` on API routes.

### 6. Routes & Controllers (`routes/`, `http/controllers/item_controller.go`)

**Web Routes (`routes/web.go`)**

| Method | Path | Name | Controller | Description |
| --- | --- | --- | --- | --- |
| `GET` | `/testpkg` | `testpkg.index` | `controllers.Page` | Renders `testpkg::index` with items from DB |
| `GET` | `/testpkg/preview` | `testpkg.preview` | `controllers.Preview` | Renders `testpkg::index` with sample data (no DB required) |
| `POST` | `/testpkg/items` | `testpkg.store` | `controllers.StoreWeb` | Validates form input, creates item, dispatches `ItemCreated` |

**API Routes (`routes/api.go`, prefixed with `/api`)**

| Method | Path | Name | Controller | Description |
| --- | --- | --- | --- | --- |
| `GET` | `/api/testpkg/ping` | `api.testpkg.ping` | `controllers.Ping` | Health/status JSON with event, notification, and job counters |
| `GET` | `/api/testpkg/items` | `api.testpkg.items.index` | `controllers.Index` | Lists all `testpkg_items` |
| `POST` | `/api/testpkg/items` | `api.testpkg.items.store` | `controllers.Store` | Validates JSON input, creates item, dispatches `ItemCreated` |
| `POST` | `/api/testpkg/items/{item}/dispatch` | `api.testpkg.items.dispatch` | `controllers.Dispatch` | Queues `ProcessItemJob` for the given item |

### 7. Views & Template Helpers (`resources/views/index.html`, `helpers/helpers.go`)
- Embedded under namespace `testpkg` (`web.View("testpkg::index", data)`).
- Registers global template functions via `app.ViewFuncs`:
  - `testpkgSlug` — converts a title into a URL-friendly slug.
  - `testpkgStatus` — formats `"pending"` / `"processed"` into display labels.

### 8. Helpers (`helpers/helpers.go`)
- `helpers.Slugify(input string) string`
- `helpers.FormatStatus(status string) string`
- `helpers.From(ctx context.Context) *helpers.Tracker`
- `helpers.ViewFuncs(ctx context.Context) template.FuncMap`

### 9. Events & Listeners (`events/events.go`, `listeners/listeners.go`)
- **Events**:
  - `events.ItemCreated` (`ItemID`, `Title`, `CreatedAt`)
  - `events.ItemProcessed` (`ItemID`, `Title`, `ProcessedAt`)
- **Listeners**:
  - `OnItemCreated` — synchronous listener (`laravel.Listen`) that records the creation event in `Tracker`.
  - `OnItemProcessed` — synchronous listener (`laravel.Listen`) that records the processed event in `Tracker`.
  - `QueueItemNotification` — queued listener (`laravel.ListenQueued`) that dispatches `jobs.NotifyItemJob` onto the `testpkg` queue connection when `ItemCreated` fires.

### 10. Jobs & Queue Connection (`jobs/jobs.go`)
- Registers a dedicated queue connection (`testpkg` by default, backed by `queue.SyncDriver`).
- `jobs.ProcessItemJob` — updates an item's status to `"processed"`, sets `processed_at`, records the ID in `Tracker`, and dispatches `events.ItemProcessed`.
- `jobs.NotifyItemJob` — records a notification entry in `Tracker`.

### 11. Console Command (`commands/status_command.go`)
- `testpkg:status` — prints the active queue name and counts of recorded events, notifications, and processed jobs:

```bash
go run . testpkg:status
```

---

## Running Package Tests

From the root workspace (or inside `packages/testpkg`):

```bash
go test -v ./packages/testpkg/...
```
