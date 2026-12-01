// Package web embeds the front-end files into the binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var files embed.FS

// Static is the content served at the site root.
var Static, _ = fs.Sub(files, "static")
