// Package stubs holds the templates the gok generators fill. Copy one into a
// project's stubs/ folder (gok stub:publish) to change what gets generated.
package stubs

import "embed"

// FS holds every *.tmpl file.
//
//go:embed *.tmpl
var FS embed.FS
