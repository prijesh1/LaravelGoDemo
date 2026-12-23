package resources

import (
	"embed"
	"io/fs"
)

//go:embed all:views
var embedded embed.FS

// Views is the package's embedded template filesystem.
var Views = mustSub(embedded)

func mustSub(files embed.FS) fs.FS {
	sub, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}
	return sub
}

