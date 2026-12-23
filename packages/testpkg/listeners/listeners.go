package listeners

import (
	"context"
	"fmt"

	laravel "go.laravel.com"

	"testpkg/events"
	"testpkg/helpers"
	"testpkg/jobs"
)

// All returns the event listeners registered by testpkg.
// queueConnection selects the queue connection for queued listeners.
func All(queueConnection string) []laravel.Listener {
	queued := laravel.ListenQueued(QueueItemNotification)
	if queueConnection != "" {
		queued = queued.Connection(queueConnection)
	}

	return []laravel.Listener{
		laravel.Listen(OnItemCreated),
		laravel.Listen(OnItemProcessed),
		queued,
	}
}

// OnItemCreated records ItemCreated events synchronously.
func OnItemCreated(ctx context.Context, e events.ItemCreated) error {
	helpers.From(ctx).RecordEvent(fmt.Sprintf("created:%d:%s", e.ItemID, e.Title))
	return nil
}

// OnItemProcessed records ItemProcessed events synchronously.
func OnItemProcessed(ctx context.Context, e events.ItemProcessed) error {
	helpers.From(ctx).RecordEvent(fmt.Sprintf("processed:%d:%s", e.ItemID, e.Title))
	return nil
}

// QueueItemNotification maps ItemCreated into a queued NotifyItemJob.
func QueueItemNotification(e events.ItemCreated) jobs.NotifyItemJob {
	return jobs.NotifyItemJob{
		ItemID: e.ItemID,
		Title:  e.Title,
	}
}

