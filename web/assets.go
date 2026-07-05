//go:build embedweb

// Package web embeds the built SvelteKit dashboard. Build with -tags embedweb
// after `npm run build` (the Docker image does this); the embed reads web/build
// in place, so no copy step is needed.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var buildFS embed.FS

// Assets returns the dashboard's static files and true when embedded.
func Assets() (fs.FS, bool) {
	sub, err := fs.Sub(buildFS, "build")
	if err != nil {
		return nil, false
	}
	return sub, true
}
