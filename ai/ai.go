// Package ai holds the Claude Code setup `gok new --ai` adds to a service:
// CLAUDE.md, agents, slash commands, skills, the knowledge layer and
// scripts/check.sh. Work is planned and tracked in GitHub Issues.
//
// Files ending in .tmpl are rendered with [[ ]] delimiters at `gok new`; the
// {{UPPER_CASE}} placeholders that remain are filled by the /bootstrap
// interview, which then deletes itself.
//
// Two kinds of file live here. Managed files belong to gok: `gok ai:update`
// refreshes them in an existing service unless the service changed them.
// Every other file belongs to the service once it is written.
package ai

import (
	"embed"
	"strings"
)

// FS holds the template under files/.
//
//go:embed all:files
var FS embed.FS

// ManifestPath is where a service records the managed files it was given and
// their hashes, relative to its root.
const ManifestPath = ".claude/gok-ai.json"

// managedDirs and managedFiles list what gok owns, relative to the service root.
var (
	managedDirs  = []string{".claude/agents/", ".claude/commands/", ".claude/skills/", ".githooks/"}
	managedFiles = []string{"scripts/setup-hooks.sh", "scripts/parallel.sh", "docs/ai.md", "docs/agents/issue-tracker.md"}
)

// Bootstrap is the one-time command; it deletes itself, so it is never managed.
const Bootstrap = ".claude/commands/bootstrap.md"

// Managed reports whether gok owns the file at rel (a slash path relative to
// the service root), so `gok ai:update` may refresh it.
func Managed(rel string) bool {
	if rel == Bootstrap {
		return false
	}
	for _, f := range managedFiles {
		if rel == f {
			return true
		}
	}
	for _, d := range managedDirs {
		if strings.HasPrefix(rel, d) {
			return true
		}
	}
	return false
}
