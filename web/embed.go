package web

import "embed"

// StaticFS embeds compiled CSS, JavaScript, and static assets under web/static.
//
//go:embed static
var StaticFS embed.FS
