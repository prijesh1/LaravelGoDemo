package models

import "time"

// Item represents a record managed by the testpkg package.
type Item struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	ProcessedAt *time.Time `json:"processed_at,omitzero"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the database table name for Item.
func (Item) TableName() string {
	return "testpkg_items"
}

