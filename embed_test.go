package cuydown

import (
	"io/fs"
	"testing"
)

func TestStaticFiles(t *testing.T) {
	for _, name := range []string{
		"index.html",
		"assets/css/styles.css",
		"assets/js/app.js",
		"assets/fonts/shantell-sans.woff2",
	} {
		if _, err := fs.Stat(Static, name); err != nil {
			t.Error(err)
		}
	}
}
