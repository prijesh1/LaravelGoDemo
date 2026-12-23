package seeders

import (
	"context"
	"time"

	"go.laravel.com/model"

	"testpkg/models"
)

func seedItems(ctx context.Context) error {
	samples := []models.Item{
		{
			Title:  "Welcome to TestPkg",
			Slug:   "welcome-to-testpkg",
			Body:   "Seeded automatically by testpkg's database seeder.",
			Status: "pending",
		},
		{
			Title:       "Queue Pipeline Ready",
			Slug:        "queue-pipeline-ready",
			Body:        "Demonstrates migrations, seeders, events, listeners, and queued jobs.",
			Status:      "processed",
			ProcessedAt: ptrTime(time.Now().UTC()),
		},
	}

	for _, item := range samples {
		exists, err := model.Query[models.Item]().WhereEq("slug", item.Slug).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}

	return nil
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

