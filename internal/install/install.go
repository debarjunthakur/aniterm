// Package install wires aniterm into the user's shells. It writes hook files
// into a data directory and adds one clearly marked block to each rc file.
// Every change is reversible with Uninstall.
package install

import (
	"errors"
	"fmt"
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
	GOOS     string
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
		GOOS:     runtime.GOOS,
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

// Action records what happened for one shell.
type Action struct {
	Shell  hooks.Shell
	Path   string // file that was changed or would be changed
	Status string // human-readable outcome
}

// Install writes hook files and adds the rc blocks for every shell it finds.
func Install(env Env) ([]Action, error) {
	var out []Action
	hookDir := filepath.Join(env.DataDir, "hooks")
	if err := os.MkdirAll(hookDir, 0o755); err != nil {
		return nil, err
	}
	for _, s := range hooks.Shells {
		target, ok := targetFor(env, s)
		if !ok {
			out = append(out, Action{Shell: s, Status: "not found, skipped"})
			continue
		}
		body, err := hooks.Render(s, env.BinPath)
		if err != nil {
			return out, err
		}
		hookPath := filepath.Join(hookDir, hooks.FileName(s))
		if err := os.WriteFile(hookPath, []byte(body), 0o644); err != nil {
			return out, err
		}
		if err := wireUp(env, s, target, hookPath); err != nil {
			return out, err
		}
		path := target.rc
		if target.fishFile != "" {
			path = target.fishFile
		}
		out = append(out, Action{Shell: s, Path: path, Status: "installed"})
	}
	return out, nil
}

// Uninstall removes the rc blocks, fish conf file and hook files.
func Uninstall(env Env) ([]Action, error) {
	var out []Action
	for _, s := range hooks.Shells {
		target, ok := targetFor(env, s)
		if !ok {
			continue
		}
		if target.fishFile != "" {
			if err := removeIfExists(target.fishFile); err != nil {
				return out, err
			}
			out = append(out, Action{Shell: s, Path: target.fishFile, Status: "removed"})
			continue
		}
		for _, rc := range target.rcs {
			changed, err := removeBlock(rc)
			if err != nil {
				return out, err
			}
			if changed {
				out = append(out, Action{Shell: s, Path: rc, Status: "block removed"})
			}
		}
	}
	if err := os.RemoveAll(filepath.Join(env.DataDir, "hooks")); err != nil {
		return out, err
	}
	return out, nil
}

// target describes where one shell's integration lives.
type target struct {
	rc       string   // primary rc file that gets the marked block
	rcs      []string // every rc file that may hold a block (for uninstall)
	fishFile string   // fish uses a file in conf.d instead of an rc block
}

// targetFor reports whether a shell is present and where its integration goes.
func targetFor(env Env, s hooks.Shell) (target, bool) {
	has := func(bin string) bool {
		if env.LookPath == nil {
			return false
		}
		_, err := env.LookPath(bin)
		return err == nil
	}
	switch s {
	case hooks.Zsh:
		zdot := env.Home
		if v := os.Getenv("ZDOTDIR"); v != "" {
			zdot = v
		}
		rc := filepath.Join(zdot, ".zshrc")
		if !has("zsh") && !fileExists(rc) {
			return target{}, false
		}
		return target{rc: rc, rcs: []string{rc}}, true
	case hooks.Bash:
		rc := filepath.Join(env.Home, ".bashrc")
		if !has("bash") && !fileExists(rc) {
			return target{}, false
		}
		rcs := []string{rc}
		profile := filepath.Join(env.Home, ".bash_profile")
		if fileExists(profile) {
			rcs = append(rcs, profile)
		}
		return target{rc: rc, rcs: rcs}, true
	case hooks.Fish:
		if !has("fish") {
			return target{}, false
		}
		conf := filepath.Join(env.Home, ".config", "fish", "conf.d", "aniterm.fish")
		return target{fishFile: conf}, true
	case hooks.Pwsh:
		candidates := pwshProfiles(env)
		for _, p := range candidates {
			if fileExists(p) || (has("pwsh") && dirExists(filepath.Dir(p))) {
				return target{rc: p, rcs: candidates}, true
			}
		}
		return target{}, false
	}
	return target{}, false
}

func pwshProfiles(env Env) []string {
	if env.GOOS == "windows" {
		docs := filepath.Join(env.Home, "Documents")
		return []string{
			filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1"),
			filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
		}
	}
	return []string{filepath.Join(env.Home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1")}
}

func wireUp(env Env, s hooks.Shell, t target, hookPath string) error {
	if s == hooks.Fish {
		if err := os.MkdirAll(filepath.Dir(t.fishFile), 0o755); err != nil {
			return err
		}
		return os.WriteFile(t.fishFile, []byte(fmt.Sprintf("source %s\n", fishQuote(hookPath))), 0o644)
	}
	line := sourceLine(s, hookPath)
	block := beginMarker + "\n" + line + "\n" + endMarker + "\n"
	if s == hooks.Pwsh {
		block = beginMarker + "\n. " + psQuote(hookPath) + "\n" + endMarker + "\n"
	}
	for _, rc := range t.rcs {
		if s == hooks.Bash && rc != t.rc && !fileExists(rc) {
			continue
		}
		if s == hooks.Pwsh && rc != t.rc && !fileExists(rc) {
			continue
		}
		if err := upsertBlock(rc, block); err != nil {
			return err
		}
	}
	return nil
}

func sourceLine(s hooks.Shell, hookPath string) string {
	if s == hooks.Pwsh {
		return ". " + psQuote(hookPath)
	}
	return fmt.Sprintf("[ -r '%s' ] && . '%s'", strings.ReplaceAll(hookPath, "'", `'\''`), strings.ReplaceAll(hookPath, "'", `'\''`))
}

func psQuote(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "''") + "'"
}

func fishQuote(v string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), "'", `\'`) + "'"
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

func removeIfExists(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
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
