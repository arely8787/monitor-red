//go:build pulso_web

package web

import (
	"embed"
	"io/fs"
)

// Requiring index.html makes an incomplete production build fail at compile time.
//
//go:embed dist/index.html dist
var embedded embed.FS

func frontend() fs.FS {
	dist, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err)
	}
	return dist
}
