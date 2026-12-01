package keys

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
)

func TestKeyPress_RoundTripsEveryDefaultKey(t *testing.T) {
	seen := map[string]bool{}
	for _, view := range []config.ViewType{
		config.PRsView, config.IssuesView, config.RepoView, config.NotificationsView,
	} {
		for _, group := range CreateKeyMapForView(view).FullHelp() {
			for _, b := range group {
				for _, k := range b.Keys() {
					seen[k] = true
				}
			}
		}
	}
	for _, k := range []string{"alt+r", "ctrl+shift+a", "pgdown", "shift+tab", "+", "ctrl++"} {
		seen[k] = true
	}

	for k := range seen {
		msg, ok := KeyPress(k)
		require.True(t, ok, "parse %q", k)
		require.Equal(t, k, msg.String())
	}
}

func TestKeyPress_RejectsUnknown(t *testing.T) {
	for _, k := range []string{"", "nope", "cmd+a", "ab"} {
		_, ok := KeyPress(k)
		require.False(t, ok, k)
	}
}

func TestSequence(t *testing.T) {
	require.Equal(t, []string{"ctrl+s", "n"}, Sequence(Keys.NewSection))
	require.Equal(t, []string{"ctrl+s", "x"}, Sequence(Keys.RemoveSection))
	require.Equal(t, []string{"p"}, Sequence(Keys.TogglePreview))
	// PR close is also "x", but is not a section mode key.
	require.Equal(t, []string{"x"}, Sequence(PRKeys.Close))
}

func TestCommandPaletteBindings_SkipsHelpAndPalette(t *testing.T) {
	got := CommandPaletteBindings(config.PRsView)
	require.NotEmpty(t, got)
	for _, b := range got {
		require.False(t, same(b, Keys.Help))
		require.False(t, same(b, Keys.CommandPalette))
	}
	require.Contains(t, got, Keys.TogglePreview)
}
