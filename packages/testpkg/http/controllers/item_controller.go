package controllers

import (
	"net/http"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"testpkg/events"
	"testpkg/helpers"
	"testpkg/jobs"
	"testpkg/models"
)

type storeItemRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *storeItemRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(2000)),
	)
}

// Ping answers GET /api/testpkg/ping without requiring a database.
func Ping(r *web.Request) *web.Response {
	tracker := helpers.From(r)
	return web.JSON(map[string]any{
		"package":       "testpkg",
		"status":        "ok",
		"queue":         tracker.QueueName,
		"events":        tracker.Events(),
		"notifications": tracker.Notifications(),
		"processed":     tracker.Processed(),
	})
}

// Page renders GET /testpkg using the package's embedded view.
func Page(r *web.Request) *web.Response {
	items, err := model.Query[models.Item]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracker := helpers.From(r)
	return web.View("testpkg::index", map[string]any{
		"Items":         items,
		"Events":        tracker.Events(),
		"Notifications": tracker.Notifications(),
		"Flash":         r.Session().Get("status"),
	})
}

// Preview renders GET /testpkg/preview with sample items without requiring a database.
func Preview(r *web.Request) *web.Response {
	tracker := helpers.From(r)
	return web.View("testpkg::index", map[string]any{
		"Items": []models.Item{
			{Title: "Package View Item", Status: "pending", Body: "Rendered from testpkg::index"},
		},
		"Events":        tracker.Events(),
		"Notifications": tracker.Notifications(),
		"Flash":         r.Session().Get("status"),
	})
}

// StoreWeb handles POST /testpkg/items from the HTML form.
func StoreWeb(r *web.Request) *web.Response {
	form, err := r.Validate[storeItemRequest]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := createItem(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("testpkg.index").With("status", "Created item: "+item.Title)
}

// Index answers GET /api/testpkg/items.
func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Item]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items)
}

// Store answers POST /api/testpkg/items.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeItemRequest]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := createItem(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(item).WithStatus(http.StatusCreated)
}

// Dispatch answers POST /api/testpkg/items/{item}/dispatch and queues ProcessItemJob.
func Dispatch(r *web.Request) *web.Response {
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Item]().WhereEq("id", id).Sole(r); err != nil {
		return web.Fail(err)
	}
	tracker := helpers.From(r)
	q := queue.From(r)
	if tracker.QueueName != "" {
		q = q.Connection(tracker.QueueName)
	}
	if _, err := q.Dispatch(r, jobs.ProcessItemJob{ItemID: id}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"queued":  true,
		"item_id": id,
		"queue":   tracker.QueueName,
	})
}

func createItem(r *web.Request, form *storeItemRequest) (models.Item, error) {
	item := models.Item{
		Title:  form.Title,
		Slug:   helpers.Slugify(form.Title),
		Body:   form.Body,
		Status: "pending",
	}
	if err := model.Create(r, &item); err != nil {
		return models.Item{}, err
	}
	if err := event.Dispatch(r, events.ItemCreated{
		ItemID:    item.ID,
		Title:     item.Title,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		return models.Item{}, err
	}
	return item, nil
}
