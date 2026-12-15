package web

import (
	"embed"
	"io/fs"
)

//go:embed static/*
var rawStatic embed.FS

// StaticFS returns the embedded static assets rooted at the static directory.
func StaticFS() (fs.FS, error) {
	return fs.Sub(rawStatic, "static")
}
