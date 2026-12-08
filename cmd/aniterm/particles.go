package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"aniterm/internal/config"
	"aniterm/internal/install"
	"aniterm/internal/styles"
	"aniterm/internal/theme"
)

// cmdParticles handles "particles", "particles on|off" and "particles <effect...>".
// The hidden "particles hook" prints what the PowerShell hook needs:
// speed, three colors and each enabled effect with its motion.
func cmdParticles(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "hook" {
		c, err := config.Load(config.Path())
		if err == nil && c.Enabled {
			if events := hookEvents(c); len(events) > 0 {
				p := paletteFor(c.Theme)
				fmt.Fprintf(stdout, "%g %s %s %s %s\n", c.Speed, p.Accent, p.Hot, p.Second, strings.Join(events, ","))
			}
		}
		return 0
	}
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	if len(args) == 0 {
		fmt.Fprintf(stdout, "particles: %s\neffects:   %s\n", particleList(c), strings.Join(config.ParticleEvents, " "))
		return 0
	}

	var picked []string
	switch {
	case len(args) == 1 && args[0] == "on":
		picked = slices.Clone(config.ParticleEvents)
	case len(args) == 1 && args[0] == "off":
	default:
		for _, a := range args {
			switch a {
			case "backspace":
				a = "delete"
			case "completion":
				a = "tab"
			}
			if !slices.Contains(config.ParticleEvents, a) {
				return fail(stderr, fmt.Sprintf("unknown particle effect %q; choose from: %s", a, strings.Join(config.ParticleEvents, " ")))
			}
			picked = append(picked, a)
		}
	}

	if err := useShader(len(picked) > 0); err != nil {
		return fail(stderr, err.Error())
	}
	c.Particles = picked
	return save(c, stdout, stderr, "particles: "+particleList(c))
}

// useShader puts the shader into Windows Terminal, or takes it out.
func useShader(on bool) error {
	paths := theme.SettingsPaths()
	shader := ""
	if on {
		if len(paths) == 0 {
			return errors.New("Windows Terminal settings not found; particles need Windows Terminal (open it once first)")
		}
		var err error
		if shader, err = install.WriteShader(install.DefaultDataDir()); err != nil {
			return err
		}
	}
	for _, p := range paths {
		if err := theme.SetShader(p, shader); err != nil {
			return fmt.Errorf("cannot update Windows Terminal: %w", err)
		}
	}
	return nil
}

// kindOf is the animation kind whose style shapes an effect.
var kindOf = map[string]styles.Kind{
	"typing": styles.Typing, "delete": styles.Backspace, "tab": styles.Completion, "history": styles.History,
}

// motions are the shader's looks, by style name (same numbers as in aniterm.hlsl).
// Styles not listed, and effects without a style, use 1, the plain blur.
var motions = map[string]int{
	"spring": 2, "snap": 2, "tracking": 3, "glitch": 4, "scramble": 4, "blink": 5,
	"particles": 6, "typeout": 7, "erase": 7, "accelerate": 8, "dissolve": 9,
}

// hookEvents lists the enabled effects as "name=motion", leaving out style "none".
func hookEvents(c config.Config) []string {
	var out []string
	for _, e := range c.Particles {
		style := c.Style(kindOf[e])
		if style == "none" {
			continue
		}
		motion, ok := motions[style]
		if !ok {
			motion = 1
		}
		out = append(out, fmt.Sprintf("%s=%d", e, motion))
	}
	return out
}

// smooth turns on the GPU version of a kind's style when run inside Windows Terminal,
// so that picking a style there does not give text-character animations.
func smooth(c *config.Config, kind styles.Kind, style string, stderr io.Writer) {
	if os.Getenv("WT_SESSION") == "" || style == "none" {
		return
	}
	for event, k := range kindOf {
		if k != kind || slices.Contains(c.Particles, event) {
			continue
		}
		if err := useShader(true); err != nil {
			fmt.Fprintln(stderr, "aniterm: using text-character animations:", err)
			return
		}
		c.Particles = append(c.Particles, event)
	}
}

func particleList(c config.Config) string {
	if len(c.Particles) == 0 {
		return "off"
	}
	return strings.Join(c.Particles, " ")
}
