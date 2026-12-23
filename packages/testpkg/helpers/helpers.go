package helpers

import (
	"context"
	"html/template"
	"slices"
	"strings"
	"sync"

	laravel "go.laravel.com"
)

// Tracker stores package runtime state (events, queued job notifications, and
// configuration) registered in the application's service container.
type Tracker struct {
	HeaderName  string
	HeaderValue string
	QueueName   string

	mu            sync.Mutex
	events        []string
	notifications []string
	processed     []int64
}

// NewTracker constructs a Tracker with package defaults.
func NewTracker(headerName, headerValue, queueName string) *Tracker {
	return &Tracker{
		HeaderName:  headerName,
		HeaderValue: headerValue,
		QueueName:   queueName,
	}
}

// From retrieves the registered Tracker from ctx.
func From(ctx context.Context) *Tracker {
	return laravel.ServicesOf[*Tracker](ctx)
}

// RecordEvent records an observed event name.
func (t *Tracker) RecordEvent(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, name)
}

// Events returns a snapshot of recorded events.
func (t *Tracker) Events() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.events)
}

// RecordNotification records a queued notification message.
func (t *Tracker) RecordNotification(msg string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.notifications = append(t.notifications, msg)
}

// Notifications returns a snapshot of recorded notifications.
func (t *Tracker) Notifications() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.notifications)
}

// RecordProcessed records an item ID processed by a job.
func (t *Tracker) RecordProcessed(id int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.processed = append(t.processed, id)
}

// Processed returns a snapshot of processed item IDs.
func (t *Tracker) Processed() []int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.processed)
}

// Slugify converts a title into a URL-friendly slug.
func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case !lastDash && b.Len() > 0:
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// FormatStatus returns a human-readable badge label for an item status.
func FormatStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "processed":
		return "Processed"
	case "pending":
		return "Pending"
	default:
		return "Unknown"
	}
}

// ViewFuncs returns template helper functions exposed to all views.
func ViewFuncs(_ context.Context) template.FuncMap {
	return template.FuncMap{
		"testpkgSlug":   Slugify,
		"testpkgStatus": FormatStatus,
	}
}

