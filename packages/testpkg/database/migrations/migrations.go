package migrations

import "go.laravel.com/db"

// All lists all database migrations provided by testpkg.
var All = []db.Migration{
	{Name: "2026_12_23_000001_create_testpkg_items_table", Run: createTestPkgItemsTable},
}

