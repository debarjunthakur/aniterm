// Package hooks holds the per-shell integration scripts and renders them for a given binary path.
package hooks

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed scripts/*
var scripts embed.FS

// Shell names a supported shell.
type Shell string

const (
	Zsh  Shell = "zsh"
	Bash Shell = "bash"
	Fish Shell = "fish"
	Pwsh Shell = "pwsh"
)

// Shells lists every shell that has a hook.
var Shells = []Shell{Zsh, Bash, Fish, Pwsh}

// FileName is the hook file name written into the data directory.
func FileName(s Shell) string {
	switch s {
	case Zsh:
		return "aniterm.zsh"
	case Bash:
		return "aniterm.bash"
	case Fish:
		return "aniterm.fish"
	case Pwsh:
		return "aniterm.ps1"
	}
	return ""
}

// Render returns the hook script for a shell with the binary path filled in.
func Render(s Shell, binPath string) (string, error) {
	name := FileName(s)
	if name == "" {
		return "", fmt.Errorf("no hook for shell %q", s)
	}
	data, err := scripts.ReadFile("scripts/" + name)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "__ANITERM_BIN__", quote(s, binPath)), nil
}

// quote makes a single-quoted literal for the given shell.
func quote(s Shell, value string) string {
	if s == Pwsh {
		return strings.ReplaceAll(value, "'", "''")
	}
	if s == Fish {
		return strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), "'", `\'`)
	}
	return strings.ReplaceAll(value, "'", `'\''`)
}
