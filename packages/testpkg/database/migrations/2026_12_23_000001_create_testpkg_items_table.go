package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTestPkgItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "testpkg_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("slug").Unique()
		table.Text("body").Nullable()
		table.String("status").Length(32).Default("pending")
		table.Timestamp("processed_at").Nullable()
		table.Timestamps()
		table.Index("status")
	})
}

