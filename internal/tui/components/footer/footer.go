package footer

import (
	"fmt"
	"path"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/git"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/keys"
	"github.com/dlvhdr/gh-dash/v4/internal/utils"
)

const (
	viewSeparator    = " │ "
	helpColSeparator = "    "
	helpEllipsis     = "…"
)

type Model struct {
	ctx             *context.ProgramContext
	leftSection     *string
	rightSection    *string
	width           int
	helpSearch      textinput.Model
	searching       bool
	ShowAll         bool
	ShowConfirmQuit bool
}

func NewModel(ctx *context.ProgramContext) Model {
	l := ""
	r := ""
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "search keys"
	ti.SetStyles(helpSearchStyles(ctx))
	return Model{
		ctx:          ctx,
		helpSearch:   ti,
		leftSection:  &l,
		rightSection: &r,
	}
}

func helpSearchStyles(ctx *context.ProgramContext) textinput.Styles {
	state := textinput.StyleState{
		Placeholder: lipgloss.NewStyle().Foreground(ctx.Theme.FaintText),
		Prompt:      lipgloss.NewStyle().Foreground(ctx.Theme.SecondaryText),
		Text:        lipgloss.NewStyle().Foreground(ctx.Theme.PrimaryText),
	}
	return textinput.Styles{
		Focused: state,
		Blurred: state,
		// Blink messages are not routed to the footer, so a blinking cursor would freeze.
		Cursor: textinput.CursorStyle{Color: ctx.Theme.FaintText, Shape: tea.CursorBar},
	}
}

func (m Model) View() string {
	var footer string

	if m.ShowConfirmQuit {
		footer = lipgloss.NewStyle().
			Render("Really quit? (Press y/enter to confirm, any other key to cancel)")
	} else {
		helpIndicator := lipgloss.NewStyle().
			Background(m.ctx.Theme.FaintText).
			Foreground(m.ctx.Theme.SelectedBackground).
			Padding(0, 1).
			Render("? help")
		donationIndicator := zone.Mark("donate", lipgloss.NewStyle().
			Background(m.ctx.Theme.SelectedBackground).
			Foreground(m.ctx.Theme.WarningText).
			Padding(0, 1).
			Underline(true).
			Render(fmt.Sprintf("%s donate", constants.DonateIcon)))
		viewSwitcher := m.renderViewSwitcher(m.ctx)
		leftSection := ""
		if m.leftSection != nil {
			leftSection = *m.leftSection
		}
		rightSection := ""
		if m.rightSection != nil {
			rightSection = *m.rightSection
		}
		spacing := lipgloss.NewStyle().
			Background(m.ctx.Theme.SelectedBackground).
			Render(
				strings.Repeat(
					" ",
					utils.Max(0,
						m.ctx.ScreenWidth-lipgloss.Width(
							viewSwitcher,
						)-lipgloss.Width(leftSection)-
							lipgloss.Width(rightSection)-
							lipgloss.Width(
								helpIndicator,
							)-lipgloss.Width(donationIndicator),
					)))

		footer = m.ctx.Styles.Common.FooterStyle.
			Render(lipgloss.JoinHorizontal(lipgloss.Top, viewSwitcher, leftSection, spacing,
				rightSection, donationIndicator, helpIndicator))
	}

	if !m.ShowAll {
		return footer
	}

	fullHelp, matches, hidden := m.renderFullHelp(
		keys.CreateKeyMapForView(m.ctx.View).FullHelp(),
	)
	if m.searching || m.helpSearch.Value() != "" {
		return lipgloss.JoinVertical(lipgloss.Left,
			footer, m.renderSearchLine(matches, hidden), fullHelp)
	}
	return lipgloss.JoinVertical(lipgloss.Left, footer, fullHelp)
}

// ToggleHelp opens or closes the full help, dropping any help search state.
func (m *Model) ToggleHelp() {
	m.ShowAll = !m.ShowAll
	m.searching = false
	m.helpSearch.Blur()
	m.helpSearch.Reset()
}

func (m Model) IsSearchFocused() bool {
	return m.searching
}

func (m *Model) StartSearch() tea.Cmd {
	m.searching = true
	return m.helpSearch.Focus()
}

// UpdateSearch handles a key while the help search input is focused.
// Esc drops the query; Enter keeps it so the highlights stay while navigating.
func (m *Model) UpdateSearch(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.helpSearch.Reset()
		fallthrough
	case "enter":
		m.searching = false
		m.helpSearch.Blur()
		return nil
	}
	var cmd tea.Cmd
	m.helpSearch, cmd = m.helpSearch.Update(msg)
	return cmd
}

func (m Model) renderSearchLine(matches, hidden int) string {
	line := m.helpSearch.View()
	if m.helpSearch.Value() == "" {
		return line
	}
	count := fmt.Sprintf("%d matches", matches)
	if matches == 1 {
		count = "1 match"
	}
	if hidden > 0 {
		count += fmt.Sprintf(" (%d hidden)", hidden)
	}
	return line + "  " + lipgloss.NewStyle().Foreground(m.ctx.Theme.FaintText).Render(count)
}

// renderFullHelp lays out binding groups as columns like bubbles' help.FullHelpView,
// styling each row by whether it matches the help search query. Columns that do not
// fit the width are dropped; their matches are reported as hidden.
func (m Model) renderFullHelp(groups [][]key.Binding) (view string, matches, hidden int) {
	styles := m.ctx.Styles.Help.BubbleStyles
	query := strings.ToLower(m.helpSearch.Value())
	matchDesc := styles.FullDesc.Foreground(m.ctx.Theme.PrimaryText)
	dim := lipgloss.NewStyle().Foreground(m.ctx.Theme.FaintText)
	hl := lipgloss.NewStyle().Foreground(m.ctx.Theme.WarningText).Bold(true)

	var out []string
	totalWidth := 0
	truncated := false
	for _, group := range groups {
		var keyLines, descLines []string
		colMatches := 0
		for _, kb := range group {
			if !kb.Enabled() {
				continue
			}
			k, d := kb.Help().Key, kb.Help().Desc
			switch {
			case query == "":
				keyLines = append(keyLines, styles.FullKey.Render(k))
				descLines = append(descLines, styles.FullDesc.Render(d))
			case strings.Contains(strings.ToLower(k), query) ||
				strings.Contains(strings.ToLower(d), query):
				colMatches++
				keyLines = append(keyLines, highlight(k, query, styles.FullKey, hl))
				descLines = append(descLines, highlight(d, query, matchDesc, hl))
			default:
				keyLines = append(keyLines, dim.Render(k))
				descLines = append(descLines, dim.Render(d))
			}
		}
		matches += colMatches
		if len(keyLines) == 0 {
			continue
		}
		if truncated {
			hidden += colMatches
			continue
		}

		sep := ""
		if totalWidth > 0 {
			sep = styles.FullSeparator.Inline(true).Render(helpColSeparator)
		}
		col := lipgloss.JoinHorizontal(lipgloss.Top,
			sep,
			strings.Join(keyLines, "\n"),
			" ",
			strings.Join(descLines, "\n"),
		)
		w := lipgloss.Width(col)
		if m.width > 0 && totalWidth+w > m.width {
			truncated = true
			hidden += colMatches
			tail := " " + styles.Ellipsis.Inline(true).Render(helpEllipsis)
			if totalWidth+lipgloss.Width(tail) < m.width {
				out = append(out, tail)
			}
			continue
		}
		totalWidth += w
		out = append(out, col)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, out...), matches, hidden
}

// highlight renders each case-insensitive occurrence of lowerQuery in s with hl,
// and the rest with base.
func highlight(s, lowerQuery string, base, hl lipgloss.Style) string {
	lower := strings.ToLower(s)
	if len(lower) != len(s) {
		// Lowercasing shifted byte offsets; highlight everything rather than misalign.
		return hl.Render(s)
	}
	var b strings.Builder
	for s != "" {
		i := strings.Index(lower, lowerQuery)
		if i < 0 {
			b.WriteString(base.Render(s))
			break
		}
		if i > 0 {
			b.WriteString(base.Render(s[:i]))
		}
		end := i + len(lowerQuery)
		b.WriteString(hl.Render(s[i:end]))
		s, lower = s[end:], lower[end:]
	}
	return b.String()
}

func (m *Model) SetShowConfirmQuit(val bool) {
	m.ShowConfirmQuit = val
}

func (m *Model) SetWidth(width int) {
	m.width = width
}

func (m *Model) UpdateProgramContext(ctx *context.ProgramContext) {
	m.ctx = ctx
	m.helpSearch.SetStyles(helpSearchStyles(ctx))
}

func (m *Model) renderViewButton(view config.ViewType) string {
	isActive := m.ctx.View == view

	// Define icons and labels for each view
	var icon, label string
	// Define icons - notifications has solid/outline variants
	solidBell := ""
	outlineBell := ""

	switch view {
	case config.NotificationsView:
		if m.ctx.View == config.NotificationsView {
			icon = solidBell
		} else {
			icon = outlineBell
		}
		label = ""
	case config.PRsView:
		icon = ""
		label = " PRs"
	case config.IssuesView:
		icon = ""
		label = " Issues"
	}

	if isActive {
		// Active: colored icon + prominent background
		// Use gold for notifications bell, green for others
		iconColor := m.ctx.Theme.SuccessText
		if view == config.NotificationsView {
			iconColor = compat.AdaptiveColor{
				Light: lipgloss.Color("#B8860B"),
				Dark:  lipgloss.Color("#FFD700"),
			} // Gold
		}
		activeStyle := lipgloss.NewStyle().
			Foreground(iconColor).
			Background(m.ctx.Styles.ViewSwitcher.ActiveView.GetBackground()).
			Bold(true)
		if label != "" {
			return activeStyle.Render(icon) + activeStyle.Render(label)
		}
		return activeStyle.Render(icon)
	}

	// Inactive: faint styling
	return m.ctx.Styles.ViewSwitcher.InactiveView.Render(icon + label)
}

func (m *Model) renderViewSwitcher(ctx *context.ProgramContext) string {
	var repo string
	if m.ctx.RepoPath != "" {
		name := path.Base(m.ctx.RepoPath)
		if m.ctx.RepoUrl != "" {
			name = git.GetRepoShortName(m.ctx.RepoUrl)
		}
		repo = ctx.Styles.Common.FooterStyle.Render(fmt.Sprintf(" %s", name))
	}

	var user string
	if ctx.User != "" {
		user = ctx.Styles.Common.FooterStyle.Render("@" + ctx.User)
	}

	view := lipgloss.JoinHorizontal(
		lipgloss.Top,
		ctx.Styles.ViewSwitcher.ViewsSeparator.PaddingLeft(1).
			Render(m.renderViewButton(config.NotificationsView)),
		ctx.Styles.ViewSwitcher.ViewsSeparator.Render(viewSeparator),
		m.renderViewButton(config.PRsView),
		ctx.Styles.ViewSwitcher.ViewsSeparator.Render(viewSeparator),
		m.renderViewButton(config.IssuesView),
		lipgloss.NewStyle().Background(ctx.Styles.Common.FooterStyle.GetBackground()).Foreground(
			ctx.Styles.ViewSwitcher.ViewsSeparator.GetBackground()).Render(" "),
		repo,
		ctx.Styles.Common.FooterStyle.Foreground(m.ctx.Theme.FaintText).Render(" • "),
		user,
		ctx.Styles.Common.FooterStyle.Foreground(m.ctx.Theme.FaintBorder).Render(" │"),
	)

	return ctx.Styles.ViewSwitcher.Root.Render(view)
}

func (m *Model) SetLeftSection(leftSection string) {
	*m.leftSection = leftSection
}

func (m *Model) SetRightSection(rightSection string) {
	*m.rightSection = rightSection
}
