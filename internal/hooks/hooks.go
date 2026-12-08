// Package hooks holds the PowerShell integration script, the particle shader and renders it for a given binary path.
package hooks

import (
	_ "embed"
	"strings"
)

//go:embed scripts/aniterm.ps1
var script string

//go:embed scripts/aniterm.hlsl
var Shader []byte

// ShaderName is the pixel shader's file name; it also marks the setting as aniterm's.
const ShaderName = "aniterm.hlsl"

// FileName is the hook file name written into the data directory.
const FileName = "aniterm.ps1"

// Render returns the hook script with the binary path filled in.
func Render(binPath string) string {
	// The placeholder sits inside a single-quoted PowerShell literal.
	return strings.ReplaceAll(script, "__ANITERM_BIN__", strings.ReplaceAll(binPath, "'", "''"))
}
