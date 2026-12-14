// Package resources embeds the HTML templates in views.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed all:views
var embedded embed.FS

// Views is the resources/views tree, which bootstrap passes to Laravel.
var Views = mustSub(embedded)

func mustSub(files embed.FS) fs.FS {
	sub, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}
	return sub
}
