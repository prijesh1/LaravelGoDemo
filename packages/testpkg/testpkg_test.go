package testpkg_test

import (
	"slices"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/event"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"

	testpkg "testpkg"
	"testpkg/database/migrations"
	"testpkg/database/seeders"
	"testpkg/events"
	"testpkg/helpers"
	"testpkg/jobs"
)

func TestServiceProviderRegistersRoutesMiddlewareViewsHelpersEventsAndQueue(t *testing.T) {
	t.Setenv("APP_URL", "http://example.com")

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{testpkg.New()},
	})

	// 1. Routes + Middleware (stack & route-scoped)
	client.GetJSON("/api/testpkg/ping").
		AssertOK().
		AssertHeader("X-TestPkg", "active").
		AssertHeader("X-TestPkg-Scope", "api").
		AssertJSONPath("package", "testpkg").
		AssertJSONPath("queue", "testpkg")

	// 2. Helpers
	if got := helpers.Slugify("Hello Laravel Go!"); got != "hello-laravel-go" {
		t.Fatalf("Slugify = %q, want %q", got, "hello-laravel-go")
	}
	if got := helpers.FormatStatus("processed"); got != "Processed" {
		t.Fatalf("FormatStatus = %q, want %q", got, "Processed")
	}

	// 3. Views + ViewFuncs + Web Middleware
	client.Get("/testpkg/preview").
		AssertOK().
		AssertHeader("X-TestPkg", "active").
		AssertHeader("X-TestPkg-Scope", "web").
		AssertSee("Package View Item").
		AssertSee("package-view-item").
		AssertSee("Pending")

	// 4. Events + Sync Listener + Queued Listener -> NotifyItemJob
	if err := event.Dispatch(client.Context(), events.ItemCreated{
		ItemID:    42,
		Title:     "Queued Event Item",
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("event.Dispatch failed: %v", err)
	}

	tracker := testpkg.From(client.Context())
	if got := tracker.Events(); !slices.Contains(got, "created:42:Queued Event Item") {
		t.Fatalf("events = %v, want created:42:Queued Event Item", got)
	}
	if got := tracker.Notifications(); !slices.Contains(got, "notified:42:Queued Event Item") {
		t.Fatalf("notifications = %v, want notified:42:Queued Event Item", got)
	}

	// 5. Direct queue dispatch on package's registered queue connection
	if _, err := queue.From(client.Context()).Connection("testpkg").Dispatch(client.Context(), jobs.NotifyItemJob{
		ItemID: 99,
		Title:  "Direct Queue Job",
	}); err != nil {
		t.Fatalf("queue.Dispatch failed: %v", err)
	}
	if got := tracker.Notifications(); !slices.Contains(got, "notified:99:Direct Queue Job") {
		t.Fatalf("notifications = %v, want notified:99:Direct Queue Job", got)
	}

	// 6. Migrations & Seeders exported
	if len(migrations.All) == 0 || len(seeders.All) == 0 {
		t.Fatalf("expected non-empty migrations (%d) and seeders (%d)", len(migrations.All), len(seeders.All))
	}

	// 7. Console command
	client.Command("testpkg:status").AssertSuccessful()
}

func containsAll(haystack string, needles ...string) bool {
	for _, n := range needles {
		if !slices.Contains([]string{haystack}, n) && !stringContains(haystack, n) {
			return false
		}
	}
	return true
}

func stringContains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && indexString(s, substr) >= 0)
}

func indexString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
