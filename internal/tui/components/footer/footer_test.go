package footer

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	zone "github.com/lrstanley/bubblezone/v2"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	zone.NewGlobal()
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../../../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	require.NoError(t, err)
	ctx := &context.ProgramContext{Config: &cfg, View: config.PRsView}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)
	return NewModel(ctx)
}

func binding(k, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(k), key.WithHelp(k, desc))
}

func typeQuery(m *Model, q string) {
	m.StartSearch()
	for _, r := range q {
		m.UpdateSearch(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

var testGroups = [][]key.Binding{
	{binding("a", "approve"), binding("c", "comment")},
	{binding("ctrl+s", "section mode"), binding("x", "close")},
}

func TestHighlight(t *testing.T) {
	hl := lipgloss.NewStyle().Transform(strings.ToUpper)
	require.Equal(t, "APProve", highlight("Approve", "pp", lipgloss.NewStyle(), hl))
	require.Equal(t, "COmment COde", highlight("comment code", "co", lipgloss.NewStyle(), hl))
	require.Equal(t, "close", highlight("close", "zz", lipgloss.NewStyle(), hl))
}

func TestRenderFullHelp_CountsMatchesOnKeyAndDesc(t *testing.T) {
	m := newTestModel(t)
	typeQuery(&m, "C")

	view, matches, hidden := m.renderFullHelp(testGroups)
	// Rows: comment, ctrl+s/section mode, close. Matches count rows, not occurrences.
	require.Equal(t, 3, matches)
	require.Zero(t, hidden)
	require.Contains(t, ansi.Strip(view), "approve", "non-matching rows stay in the layout")
}

func TestRenderFullHelp_MatchesInDroppedColumnsAreHidden(t *testing.T) {
	m := newTestModel(t)
	m.SetWidth(len("a approve") + 1)
	typeQuery(&m, "close")

	view, matches, hidden := m.renderFullHelp(testGroups)
	require.Equal(t, 1, matches)
	require.Equal(t, 1, hidden)
	require.NotContains(t, ansi.Strip(view), "close")
}

func TestUpdateSearch_EnterKeepsQueryEscClearsIt(t *testing.T) {
	m := newTestModel(t)
	m.ShowAll = true

	typeQuery(&m, "appr")
	m.UpdateSearch(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.False(t, m.IsSearchFocused())
	require.Contains(t, ansi.Strip(m.View()), "/ appr   2 matches", "approve + approve all workflows")

	m.StartSearch()
	m.UpdateSearch(tea.KeyPressMsg{Code: tea.KeyEscape})
	require.False(t, m.IsSearchFocused())
	require.NotContains(t, ansi.Strip(m.View()), "search keys", "search line is gone")
}

func TestToggleHelp_ClearsSearch(t *testing.T) {
	m := newTestModel(t)
	m.ToggleHelp()
	typeQuery(&m, "appr")

	m.ToggleHelp()
	m.ToggleHelp()
	require.False(t, m.IsSearchFocused())
	require.NotContains(t, ansi.Strip(m.View()), "matches")
}
