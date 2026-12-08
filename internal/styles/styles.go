// Package styles is the single source of truth for animation kinds and styles.
// The CLI, config validation, shell hooks and docs all read from here.
package styles

import (
	"fmt"
	"strings"
)

// Kind is one of the four places an animation can happen on the prompt line.
type Kind string

const (
	Typing     Kind = "typing"     // a character is typed
	Backspace  Kind = "backspace"  // a character is deleted
	Completion Kind = "completion" // tab completion inserts text
	History    Kind = "history"    // up/down arrows swap in another command
)

// Kinds lists every kind in display order.
var Kinds = []Kind{Typing, Backspace, Completion, History}

// Style is one selectable animation for a kind.
type Style struct {
	Name        string
	Description string
}

var registry = map[Kind][]Style{
	Typing: {
		{"glitch", "the new character flickers through noise before it settles"},
		{"blink", "the new character blinks once"},
		{"particles", "the new character gathers out of dust"},
		{"blur", "the new character resolves out of a soft blur"},
		{"spring", "the new character pops up oversized, then settles"},
		{"tracking", "the new character lands with wide spacing that tightens"},
		{"none", "no animation"},
	},
	Backspace: {
		{"dissolve", "the character being deleted dissolves before it goes"},
		{"blink", "the character being deleted blinks once before it goes"},
		{"erase", "the deleted text is eaten from the right by an underscore"},
		{"particles", "the deleted text disintegrates into dust"},
		{"accelerate", "deleted text goes letter by letter, slow at first and then faster"},
		{"blur", "the deleted text dissolves into a soft blur"},
		{"none", "no animation"},
	},
	Completion: {
		{"scramble", "the completed text resolves out of noise"},
		{"typeout", "the completed text is typed out"},
		{"particles", "the completed text gathers out of dust"},
		{"ghost", "when you pause, the suggestion types itself in grey; Tab accepts it"},
		{"snap", "the accepted text snaps into place with a small spring"},
		{"blur", "the completed text comes into focus out of a blur"},
		{"keycap", "when you pause and Tab has a suggestion, a Tab keycap pulses"},
		{"none", "no animation"},
	},
	History: {
		{"wipe", "the recalled command is revealed from the left"},
		{"blur", "the recalled command comes into focus out of a blur"},
		{"typeout", "the current line is erased, then the recalled command is typed out"},
		{"scramble", "the recalled command resolves out of noise"},
		{"particles", "the old command disintegrates into dust and the recalled one gathers out of it"},
		{"none", "no animation"},
	},
}

var defaults = map[Kind]string{
	Typing:     "glitch",
	Backspace:  "dissolve",
	Completion: "scramble",
	History:    "wipe",
}

var aliases = map[string]Kind{
	"typing": Typing, "type": Typing, "typed": Typing,
	"backspace": Backspace, "delete": Backspace, "bs": Backspace,
	"completion": Completion, "complete": Completion, "tab": Completion, "autocomplete": Completion,
	"history": History, "arrows": History, "up": History, "down": History,
}

// ParseKind resolves a kind name or alias such as "tab" or "delete".
func ParseKind(s string) (Kind, error) {
	if k, ok := aliases[strings.ToLower(s)]; ok {
		return k, nil
	}
	if _, ok := registry[Kind(s)]; ok {
		return Kind(s), nil
	}
	return "", fmt.Errorf("unknown animation %q; choose one of: typing, backspace, completion, history (aliases: tab, delete, up/down)", s)
}

// For returns the styles available for a kind.
func For(k Kind) []Style {
	return registry[k]
}

// Default returns the style a kind uses on a fresh install.
func Default(k Kind) string {
	return defaults[k]
}

// Lookup finds a style by name for a kind.
func Lookup(k Kind, name string) (Style, error) {
	for _, s := range registry[k] {
		if s.Name == name {
			return s, nil
		}
	}
	names := make([]string, 0, len(registry[k]))
	for _, s := range registry[k] {
		names = append(names, s.Name)
	}
	return Style{}, fmt.Errorf("%s has no style %q; choose one of: %s", k, name, strings.Join(names, ", "))
}
