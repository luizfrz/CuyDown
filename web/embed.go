package web

import (
	"embed"
	"io/fs"
)

var files embed.FS

var Static, _ = fs.Sub(files, "static")
