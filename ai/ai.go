// Package ai holds the Claude Code setup `gok new --ai` adds to a service:
// CLAUDE.md, agents, slash commands, a gok skill, planning docs and
// scripts/check.sh. Adapted from the Claude-Framework project template.
//
// Files ending in .tmpl are rendered with [[ ]] delimiters; the {{UPPER_CASE}}
// placeholders that remain are filled by the /bootstrap interview.
package ai

import "embed"

// FS holds the template under files/.
//
//go:embed all:files
var FS embed.FS
