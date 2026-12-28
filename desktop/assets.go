package main

import (
	"embed"
	"io/fs"
)

//go:embed all:frontend_dist
var frontendEmbed embed.FS

//go:embed appicon.png
var appIconPNG []byte

func frontendDistFS() (fs.FS, error) {
	return fs.Sub(frontendEmbed, "frontend_dist")
}
