//go:build embed_web

package app

import (
	"embed"
	"io/fs"
)

//go:embed all:webui_dist
var rawWebFS embed.FS

var embeddedWebFS fs.FS

func init() {
	if sub, err := fs.Sub(rawWebFS, "webui_dist"); err == nil {
		embeddedWebFS = sub
	}
}
