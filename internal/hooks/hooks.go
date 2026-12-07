// Package hooks holds the PowerShell integration script and renders it for a given binary path.
package hooks

import (
	_ "embed"
	"strings"
)

//go:embed scripts/aniterm.ps1
var script string

// FileName is the hook file name written into the data directory.
const FileName = "aniterm.ps1"

// Render returns the hook script with the binary path filled in.
func Render(binPath string) string {
	// The placeholder sits inside a single-quoted PowerShell literal.
	return strings.ReplaceAll(script, "__ANITERM_BIN__", strings.ReplaceAll(binPath, "'", "''"))
}
