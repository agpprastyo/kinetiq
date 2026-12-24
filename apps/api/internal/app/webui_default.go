//go:build !embed_web

package app

import "io/fs"

var embeddedWebFS fs.FS
