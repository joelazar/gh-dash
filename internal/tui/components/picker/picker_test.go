package picker

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

func openPicker(t *testing.T, labels ...string) Model[string] {
	t.Helper()
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../../../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	require.NoError(t, err)
	ctx := &context.ProgramContext{Config: &cfg}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)

	var items []Item[string]
	for _, l := range labels {
		items = append(items, Item[string]{Label: l, Hint: "k", Value: l})
	}
	m := New[string](ctx, "Commands", "filter", "nothing")
	m.Open(items)
	return m
}

func typeText(m *Model[string], s string) {
	for _, r := range s {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func TestPicker_EmptyQueryKeepsOrderAndEnterReturnsSelection(t *testing.T) {
	m := openPicker(t, "refresh", "toggle preview", "approve")
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown}) // clamps at the last row
	_, got := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, "approve", *got)
	require.False(t, m.IsOpen())
}

func TestPicker_FiltersFuzzilyOnLabel(t *testing.T) {
	m := openPicker(t, "refresh", "toggle preview", "approve")
	typeText(&m, "tgpv")
	view := ansi.Strip(m.View())
	require.Contains(t, view, "1/3")
	require.Contains(t, view, "toggle preview")
	require.NotContains(t, view, "approve")

	_, got := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, "toggle preview", *got)
}

func TestPicker_EscAndNoMatchReturnNothing(t *testing.T) {
	m := openPicker(t, "refresh")
	typeText(&m, "zzz")
	require.Contains(t, ansi.Strip(m.View()), "nothing")
	_, got := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Nil(t, got)

	m = openPicker(t, "refresh")
	_, got = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	require.Nil(t, got)
	require.False(t, m.IsOpen())
}

func TestPicker_TabAndShiftTabMove(t *testing.T) {
	m := openPicker(t, "refresh", "toggle preview", "approve")
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	_, got := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, "toggle preview", *got)
}
