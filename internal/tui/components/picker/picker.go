// Package picker is a centered fuzzy-filter popup that returns the chosen item's value.
package picker

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sahilm/fuzzy"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/inputbox"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

const (
	width      = 60
	maxVisible = 12
)

// Item is one row. Prefix and Label are fuzzy matched as one string; Prefix is drawn faint.
// Hint is drawn faint and right-aligned, and is not matched.
type Item[T any] struct {
	Prefix string
	Label  string
	Hint   string
	Value  T
}

func (it Item[T]) text() string { return it.Prefix + it.Label }

type texts[T any] []Item[T]

func (t texts[T]) String(i int) string { return t[i].text() }
func (t texts[T]) Len() int            { return len(t) }

type match struct {
	index   int
	matched []int
}

type Model[T any] struct {
	ctx         *context.ProgramContext
	title       string
	placeholder string
	noResults   string
	input       textinput.Model
	items       []Item[T]
	filtered    []match
	selected    int
	open        bool
}

func New[T any](ctx *context.ProgramContext, title, placeholder, noResults string) Model[T] {
	return Model[T]{ctx: ctx, title: title, placeholder: placeholder, noResults: noResults}
}

func (m *Model[T]) IsOpen() bool { return m.open }

func (m *Model[T]) Open(items []Item[T]) tea.Cmd {
	m.items = items
	m.input = inputbox.DefaultTextInput(m.ctx)
	m.input.Placeholder = m.placeholder
	m.input.SetWidth(width - 22)
	m.open = true
	m.filter()
	return m.input.Focus()
}

func (m *Model[T]) filter() {
	m.selected = 0
	m.filtered = nil
	q := m.input.Value()
	if q == "" {
		for i := range m.items {
			m.filtered = append(m.filtered, match{index: i})
		}
		return
	}
	for _, fm := range fuzzy.FindFrom(q, texts[T](m.items)) {
		m.filtered = append(m.filtered, match{fm.Index, fm.MatchedIndexes})
	}
}

// Update handles a key while the picker is open. It returns the chosen value on enter.
func (m *Model[T]) Update(msg tea.KeyMsg) (tea.Cmd, *T) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.open = false
		return nil, nil
	case "enter":
		m.open = false
		if m.selected < len(m.filtered) {
			v := m.items[m.filtered[m.selected].index].Value
			return nil, &v
		}
		return nil, nil
	case "up", "ctrl+p", "ctrl+k", "shift+tab":
		if m.selected > 0 {
			m.selected--
		}
		return nil, nil
	case "down", "ctrl+n", "ctrl+j", "tab":
		if m.selected < len(m.filtered)-1 {
			m.selected++
		}
		return nil, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.filter()
	return cmd, nil
}

func (m *Model[T]) View() string {
	if !m.open {
		return ""
	}
	s := m.ctx.Styles.Select
	faint := lipgloss.NewStyle().Foreground(m.ctx.Theme.FaintText)
	divider := faint.Render(strings.Repeat("─", width))

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(m.ctx.Theme.PrimaryText).
		Render(m.title)
	count := faint.Render(fmt.Sprintf("%d/%d", len(m.filtered), len(m.items)))
	header := title + "  " + m.input.View()
	gap := max(1, width-lipgloss.Width(header)-lipgloss.Width(count))
	header += strings.Repeat(" ", gap) + count

	// Scroll so the selected row stays in view.
	start := max(0, m.selected-maxVisible+1)
	end := min(len(m.filtered), start+maxVisible)

	lines := []string{header, divider}
	if len(m.filtered) == 0 {
		lines = append(lines, s.NoResults.Render(m.noResults))
	}
	for i := start; i < end; i++ {
		lines = append(lines, m.row(m.filtered[i], i == m.selected))
	}
	// Fixed height so the popup does not jump while filtering.
	for len(lines) < min(maxVisible, len(m.items))+2 {
		lines = append(lines, "")
	}

	key := lipgloss.NewStyle().Foreground(m.ctx.Theme.SecondaryText)
	help := key.Render("enter") + faint.Render(" select   ") +
		key.Render("esc") + faint.Render(" cancel   ") +
		key.Render("↑/↓/tab") + faint.Render(" move")
	lines = append(lines, divider, help)

	return s.PopupStyle.Padding(0, 1).Width(width + 4).Render(strings.Join(lines, "\n"))
}

func (m *Model[T]) row(mt match, selected bool) string {
	t := m.ctx.Theme
	it := m.items[mt.index]
	base := lipgloss.NewStyle()
	if selected {
		base = base.Background(t.SelectedBackground)
	}
	prefix := base.Foreground(t.FaintText)
	label := base.Foreground(t.SecondaryText)
	if selected {
		label = base.Foreground(t.PrimaryText).Bold(true)
	}
	hit := base.Foreground(m.ctx.Styles.Colors.OpenIssue).Bold(true)

	var b strings.Builder
	if selected {
		pointer := m.ctx.Styles.Select.Pointer.Inherit(base)
		b.WriteString(pointer.Render(constants.SelectionIcon + " "))
	} else {
		b.WriteString("  ")
	}
	// fuzzy reports byte offsets into Prefix+Label, which is what range yields.
	for i, r := range it.text() {
		st := label
		if i < len(it.Prefix) {
			st = prefix
		}
		if slices.Contains(mt.matched, i) {
			st = hit
		}
		b.WriteString(st.Render(string(r)))
	}

	hint := ""
	if it.Hint != "" {
		hint = base.Foreground(t.FaintText).Render(it.Hint + " ")
	}
	gap := max(1, width-lipgloss.Width(b.String())-lipgloss.Width(hint))
	return b.String() + base.Render(strings.Repeat(" ", gap)) + hint
}
