package seeders

import laravel "go.laravel.com"

// All lists all database seeders provided by testpkg.
var All = []laravel.Seeder{
	{Name: "testpkg:items", Run: seedItems},
}

