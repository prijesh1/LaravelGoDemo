// Package migrations lists the schema changes migrate runs.
//
// Goravel discovered a migration struct with Signature, Up, and Down, and
// registered it per tenant. Laravel Go lists functions here, and
// bootstrap/app.go passes All to the application.
package migrations

import "go.laravel.com/db"

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_05_27_180000_create_testimonials_table", Run: createTestimonialsTable},
}
