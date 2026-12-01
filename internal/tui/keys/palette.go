package keys

import (
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
)

// CommandPaletteBindings lists what the command palette offers for a view: the help
// bindings minus help and the palette itself.
func CommandPaletteBindings(view config.ViewType) []key.Binding {
	var out []key.Binding
	for _, group := range CreateKeyMapForView(view).FullHelp() {
		for _, b := range group {
			if !b.Enabled() || len(b.Keys()) == 0 ||
				same(b, Keys.Help) || same(b, Keys.CommandPalette) {
				continue
			}
			out = append(out, b)
		}
	}
	return out
}

// Sequence is the key presses that trigger b. New and remove section only act after the
// section mode key, so they need it pressed first.
func Sequence(b key.Binding) []string {
	if same(b, Keys.NewSection) || same(b, Keys.RemoveSection) {
		return []string{Keys.SectionMode.Keys()[0], b.Keys()[0]}
	}
	return []string{b.Keys()[0]}
}

// Bindings are copied around by value, so identity is their keys plus help text.
func same(a, b key.Binding) bool {
	return a.Help() == b.Help() && slices.Equal(a.Keys(), b.Keys())
}

var keyMods = map[string]tea.KeyMod{
	"ctrl":  tea.ModCtrl,
	"alt":   tea.ModAlt,
	"shift": tea.ModShift,
	"meta":  tea.ModMeta,
	"hyper": tea.ModHyper,
	"super": tea.ModSuper,
}

// namedKeys maps names like "enter" or "pgdown" to key codes. bubbletea keeps its own
// table private, so ask it for the name of every special key code instead.
var namedKeys = func() map[string]rune {
	m := map[string]rune{}
	codes := []rune{tea.KeyBackspace, tea.KeyTab, tea.KeyEnter, tea.KeyEscape, tea.KeySpace}
	for c := tea.KeyExtended + 1; c < tea.KeyExtended+512; c++ {
		codes = append(codes, c)
	}
	for _, c := range codes {
		name := tea.Key{Code: c}.Keystroke()
		if len(name) > 1 && isLowerAlnum(name) {
			m[name] = c
		}
	}
	return m
}()

func isLowerAlnum(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// KeyPress builds the key press whose String() is s, e.g. "ctrl+d", "G", "pgdown".
func KeyPress(s string) (tea.KeyPressMsg, bool) {
	var mod tea.KeyMod
	name := s
	// Split modifiers off the front; a trailing "+" is the plus key itself.
	for {
		before, after, found := strings.Cut(name, "+")
		if !found || after == "" {
			break
		}
		m, ok := keyMods[before]
		if !ok {
			return tea.KeyPressMsg{}, false
		}
		mod |= m
		name = after
	}

	if code, ok := namedKeys[name]; ok {
		return tea.KeyPressMsg{Code: code, Mod: mod}, true
	}
	r, size := utf8.DecodeRuneInString(name)
	if r == utf8.RuneError || size != len(name) {
		return tea.KeyPressMsg{}, false
	}
	msg := tea.KeyPressMsg{Code: r, Mod: mod}
	if mod&^tea.ModShift == 0 {
		msg.Text = name
	}
	return msg, true
}
