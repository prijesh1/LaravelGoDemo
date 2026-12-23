package commands

import (
	"context"

	"go.laravel.com/console"

	"testpkg/helpers"
)

// StatusCommand reports the runtime status of testpkg.
type StatusCommand struct{}

// Name returns the Artisan-style command name.
func (*StatusCommand) Name() string { return "testpkg:status" }

// Description returns the command description.
func (*StatusCommand) Description() string { return "Display testpkg package status and counters" }

// Run prints the current testpkg tracker state.
func (*StatusCommand) Run(ctx context.Context, c *console.Console) error {
	tracker := helpers.From(ctx)
	c.Infof("testpkg is active (queue=%s, events=%d, notifications=%d, processed=%d)",
		tracker.QueueName,
		len(tracker.Events()),
		len(tracker.Notifications()),
		len(tracker.Processed()),
	)
	return nil
}
