// Package models holds the testimonial row.
//
// The Goravel package stored the same columns on a GORM model that embedded
// soft deletes. Laravel Go models are plain structs: nullable columns are
// pointers, and deleted_at is an ordinary nullable timestamp.
package models

import "time"

// Testimonial is one customer quote. Type is text, image, or video.
type Testimonial struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Designation     *string    `json:"designation"`
	Title           *string    `json:"title"`
	TestimonialType string     `json:"testimonial_type"`
	Content         *string    `json:"content"`
	MediaURL        *string    `json:"media_url"`
	AvatarURL       *string    `json:"avatar_url"`
	ImageURL        *string    `json:"image_url"`
	VideoURL        *string    `json:"video_url"`
	IsActive        bool       `json:"is_active"`
	SortOrder       int64      `json:"sort_order"`
	DeletedAt       *time.Time `json:"deleted_at,omitzero"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TableName keeps the table name identical to the Goravel package.
func (Testimonial) TableName() string {
	return "testimonials"
}
