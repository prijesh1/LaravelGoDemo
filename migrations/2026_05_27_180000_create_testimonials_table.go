package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTestimonialsTable matches the Goravel testimonials table.
// is_active is a boolean here; the Goravel migration used a tinyint of 0 or 1.
func createTestimonialsTable(ctx context.Context) error {
	return schema.Create(ctx, "testimonials", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("designation").Nullable()
		table.String("title").Nullable()
		table.String("testimonial_type").Length(50).Default("text")
		table.Text("content").Nullable()
		table.Text("media_url").Nullable()
		table.Text("avatar_url").Nullable()
		table.Text("image_url").Nullable()
		table.Text("video_url").Nullable()
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.SoftDeletes()
		table.Timestamps()
		table.Index("is_active", "sort_order")
	})
}
