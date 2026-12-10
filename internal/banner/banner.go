// Package banner prints the gok logo in a terminal.
package banner

import (
	"fmt"
	"io"
	"os"
)

// Text is the logo as plain text.
const Text = "" +
	"              _\n" +
	"   __ _  ___ | | __\n" +
	"  / _` |/ _ \\| |/ /\n" +
	" | (_| | (_) |   <\n" +
	"  \\__, |\\___/|_|\\_\\\n" +
	"  |___/\n\n"

// Print writes the logo and version to w, in color when w is a terminal and
// NO_COLOR is not set.
func Print(w io.Writer, version string) {
	cyan, reset := "", ""
	if IsTerminal(w) && os.Getenv("NO_COLOR") == "" {
		cyan, reset = "\033[36m", "\033[0m"
	}
	fmt.Fprintf(w, "%s%s%s  %s\n\n", cyan, Text, reset, version)
}

// IsTerminal reports whether w is a terminal rather than a file or a pipe.
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
