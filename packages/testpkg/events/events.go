package events

import "time"

// ItemCreated is dispatched when a new testpkg item is created.
type ItemCreated struct {
	ItemID    int64
	Title     string
	CreatedAt time.Time
}

// ItemProcessed is dispatched when ProcessItemJob finishes processing an item.
type ItemProcessed struct {
	ItemID      int64
	Title       string
	ProcessedAt time.Time
}

