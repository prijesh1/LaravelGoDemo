// Package migrations ships the testimonials table with the package.
//
// Laravel Go cannot scan a directory for functions, so All is the list
// Register passes to the application. migrate runs it in name order beside
// the host application's migrations.
package migrations

import "go.laravel.com/db"

// All are the package migrations.
var All = []db.Migration{
	{Name: "2026_05_27_180000_create_testimonials_table", Run: createTestimonialsTable},
}
