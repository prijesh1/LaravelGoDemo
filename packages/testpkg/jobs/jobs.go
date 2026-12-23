package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"testpkg/events"
	"testpkg/helpers"
	"testpkg/models"
)

// All lists zero values of all job types registered by testpkg.
var All = []any{
	ProcessItemJob{},
	NotifyItemJob{},
}

// ProcessItemJob marks a testpkg item as processed and dispatches ItemProcessed.
type ProcessItemJob struct {
	ItemID int64
}

// Handle executes ProcessItemJob.
func (j ProcessItemJob) Handle(ctx context.Context) error {
	now := time.Now().UTC()
	item, err := model.Query[models.Item]().WhereEq("id", j.ItemID).Sole(ctx)
	if err != nil {
		return err
	}

	item.Status = "processed"
	item.ProcessedAt = &now
	if err := model.Save(ctx, &item); err != nil {
		return err
	}

	helpers.From(ctx).RecordProcessed(item.ID)

	return event.Dispatch(ctx, events.ItemProcessed{
		ItemID:      item.ID,
		Title:       item.Title,
		ProcessedAt: now,
	})
}

// NotifyItemJob is dispatched by a queued listener when an item is created.
type NotifyItemJob struct {
	ItemID int64
	Title  string
}

// Handle executes NotifyItemJob.
func (j NotifyItemJob) Handle(ctx context.Context) error {
	helpers.From(ctx).RecordNotification(fmt.Sprintf("notified:%d:%s", j.ItemID, j.Title))
	return nil
}

