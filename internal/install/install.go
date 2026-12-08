// Package install wires aniterm into PowerShell. It writes the hook file
// into a data directory and adds one clearly marked block to each profile.
// Every change is reversible with Uninstall.
package install

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"aniterm/internal/hooks"
)

const (
	beginMarker = "# >>> aniterm >>>"
	endMarker   = "# <<< aniterm <<<"
)

// Env describes where to read and write. Tests substitute their own.
type Env struct {
	Home     string
	DataDir  string
	BinPath  string
	LookPath func(string) (string, error)
}

// DefaultEnv uses the real system.
func DefaultEnv(binPath string) (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	return Env{
		Home:     home,
		DataDir:  dataDir(home),
		BinPath:  binPath,
		LookPath: lookPath,
	}, nil
}

func dataDir(home string) string {
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			return filepath.Join(local, "aniterm")
		}
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "aniterm")
}

// Action records what happened to one file.
type Action struct {
	Path   string // file that was changed
	Status string // human-readable outcome
}

// Install writes the hook file and adds the profile block.
func Install(env Env) ([]Action, error) {
	out, err := removeLegacy(env)
	if err != nil {
		return out, err
	}
	profiles := pwshProfiles(env)
	rc := ""
	_, lookErr := env.LookPath("pwsh")
	for _, p := range profiles {
		if fileExists(p) || (lookErr == nil && dirExists(filepath.Dir(p))) {
			rc = p
			break
		}
	}
	if rc == "" {
		return append(out, Action{Status: "PowerShell profile folder not found, skipped"}), nil
	}
	hookPath := filepath.Join(env.DataDir, "hooks", hooks.FileName)
	if _, err := WriteShader(env.DataDir); err != nil {
		return out, err
	}
	if err := os.WriteFile(hookPath, []byte(hooks.Render(env.BinPath)), 0o644); err != nil {
		return out, err
	}
	block := beginMarker + "\n. " + psQuote(hookPath) + "\n" + endMarker + "\n"
	for _, p := range profiles {
		if p != rc && !fileExists(p) {
			continue
		}
		if err := upsertBlock(p, block); err != nil {
			return out, err
		}
		out = append(out, Action{Path: p, Status: "installed"})
	}
	return out, nil
}

// WriteShader puts the particle shader next to the hook and returns its path.
func WriteShader(dataDir string) (string, error) {
	path := filepath.Join(dataDir, "hooks", hooks.ShaderName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, hooks.Shader, 0o644)
}

// Uninstall removes the profile blocks and hook files.
func Uninstall(env Env) ([]Action, error) {
	out, err := removeLegacy(env)
	if err != nil {
		return out, err
	}
	for _, p := range pwshProfiles(env) {
		changed, err := removeBlock(p)
		if err != nil {
			return out, err
		}
		if changed {
			out = append(out, Action{Path: p, Status: "block removed"})
		}
	}
	return out, os.RemoveAll(filepath.Join(env.DataDir, "hooks"))
}

// removeLegacy clears the zsh, bash and fish integrations that releases up to v0.2.0 added.
func removeLegacy(env Env) ([]Action, error) {
	var out []Action
	zdot := env.Home
	if v := os.Getenv("ZDOTDIR"); v != "" {
		zdot = v
	}
	for _, rc := range []string{
		filepath.Join(zdot, ".zshrc"),
		filepath.Join(env.Home, ".bashrc"),
		filepath.Join(env.Home, ".bash_profile"),
	} {
		changed, err := removeBlock(rc)
		if err != nil {
			return out, err
		}
		if changed {
			out = append(out, Action{Path: rc, Status: "old block removed"})
		}
	}
	for _, f := range []string{
		filepath.Join(env.Home, ".config", "fish", "conf.d", "aniterm.fish"),
		filepath.Join(env.DataDir, "hooks", "aniterm.zsh"),
		filepath.Join(env.DataDir, "hooks", "aniterm.bash"),
		filepath.Join(env.DataDir, "hooks", "aniterm.fish"),
	} {
		err := os.Remove(f)
		if err == nil {
			out = append(out, Action{Path: f, Status: "old hook removed"})
		} else if !errors.Is(err, fs.ErrNotExist) {
			return out, err
		}
	}
	return out, nil
}

func pwshProfiles(env Env) []string {
	docs := filepath.Join(env.Home, "Documents")
	return []string{
		filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1"),
		filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
	}
}

func psQuote(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "''") + "'"
}

// upsertBlock replaces the aniterm block in path, or appends one. Other content is untouched.
func upsertBlock(path, block string) error {
	existing, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	cleaned, _ := stripBlock(existing)
	if cleaned != "" && !strings.HasSuffix(cleaned, "\n") {
		cleaned += "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(cleaned+block), 0o644)
}

// removeBlock deletes the aniterm block from path, reporting whether anything changed.
func removeBlock(path string) (bool, error) {
	if !fileExists(path) {
		return false, nil
	}
	existing, err := readOrEmpty(path)
	if err != nil {
		return false, err
	}
	cleaned, found := stripBlock(existing)
	if !found {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(cleaned), 0o644)
}

// stripBlock removes every marked block from text.
func stripBlock(text string) (string, bool) {
	var out strings.Builder
	found := false
	in := false
	for _, line := range strings.SplitAfter(text, "\n") {
		trimmed := strings.TrimRight(line, "\r\n")
		switch {
		case trimmed == beginMarker:
			in, found = true, true
		case trimmed == endMarker && in:
			in = false
		case !in:
			out.WriteString(line)
		}
	}
	return out.String(), found
}

func readOrEmpty(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func lookPath(name string) (string, error) {
	return exec.LookPath(name)
}

// DefaultDataDir is where hook files live for the current user.
func DefaultDataDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return dataDir(home)
}
