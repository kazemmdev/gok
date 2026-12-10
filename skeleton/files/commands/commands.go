// Package commands holds the service's own console commands (`./app <name>`).
// `gok make:command` adds new ones to All.
package commands

import (
	"github.com/kazemmdev/gok"
)

// All is registered next to the built-in commands.
var All = []gok.Command{}
