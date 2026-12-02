package cuydown

import (
	"embed"
	"io/fs"
)

//go:embed static
var files embed.FS

var Static, _ = fs.Sub(files, "static")
