// Package hooks embeds the PowerShell hook and the particle shader.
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

const FileName = "aniterm.ps1"

func Render(binPath string) string {
	// The placeholder sits inside a single-quoted PowerShell literal.
	return strings.ReplaceAll(script, "__ANITERM_BIN__", strings.ReplaceAll(binPath, "'", "''"))
}
