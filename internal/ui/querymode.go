package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/altamsh04/bottleQuery/internal/completer"
	"github.com/altamsh04/bottleQuery/internal/engine"
)

const queryPrefix = "bq"

type jsonLoadedMsg struct {
	data  interface{}
	index *engine.KeyIndex
	err   error
}

type backToPickerMsg struct{}

type QueryModeModel struct {
	filePath       string
	collectionName string
	data           interface{}
	keyIndex       *engine.KeyIndex
	input          textinputModel
	history        history
	completer      *completer.Completer
	completions    []string
	compCursor     int
	showComp       bool
	showHint       bool
	scrollOffset   int
	loading        bool
	err            error
	width, height  int
}

func NewQueryMode(filePath string) QueryModeModel {
	name := engine.CollectionName(filePath)
	return QueryModeModel{
		filePath:       filePath,
		collectionName: name,
		input:          newQueryInput(queryPrefix + "."),
		history:        newHistory(),
		showHint:       true,
		loading:        true,
	}
}

func (m QueryModeModel) Init() tea.Cmd {
	path := m.filePath
	return tea.Batch(blinkCmd(), func() tea.Msg {
		data, index, err := engine.LoadJSON(path)
		return jsonLoadedMsg{data: data, index: index, err: err}
	})
}

func (m QueryModeModel) Update(msg tea.Msg) (QueryModeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case jsonLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.data = msg.data
		m.keyIndex = msg.index
		m.completer = completer.New(queryPrefix, msg.index)
		m.refreshSuggestions()
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if cmd := m.handleKey(msg); cmd != nil {
			return m, cmd
		}
		return m, nil
	}

	var cmd tea.Cmd
	prev := m.input.Value()
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		m.refreshSuggestions()
	}
	return m, cmd
}

func (m *QueryModeModel) handleKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c", "esc":
		return tea.Quit
	case "ctrl+d":
		return func() tea.Msg { return backToPickerMsg{} }
	case "tab":
		m.handleTab()
		return nil
	case "enter":
		return m.handleEnter()
	case "up":
		m.handleUp()
		return nil
	case "down":
		m.handleDown()
		return nil
	default:
		if m.showComp {
			m.showComp = false
			m.completions = nil
		}
		return nil
	}
}

func (m *QueryModeModel) handleTab() {
	if m.completer == nil {
		return
	}

	if suggestion := m.input.CurrentSuggestion(); suggestion != "" && suggestion != m.input.Value() {
		m.input.SetValue(suggestion)
		m.input.SetCursor(len(suggestion))
		m.maybeAppendDot()
		m.refreshSuggestions()
		return
	}

	completions := m.completer.Complete(m.input.Value())
	switch len(completions) {
	case 0:
		return
	case 1:
		m.input.SetValue(completions[0])
		m.input.SetCursor(len(completions[0]))
		m.showComp = false
		m.completions = nil
		m.maybeAppendDot()
	default:
		m.completions = completions
		m.compCursor = 0
		m.showComp = true
		if prefix := longestCommonPrefix(completions); len(prefix) > len(m.input.Value()) {
			m.input.SetValue(prefix)
			m.input.SetCursor(len(prefix))
		}
	}
	m.refreshSuggestions()
}

func (m *QueryModeModel) handleEnter() tea.Cmd {
	if m.showComp && len(m.completions) > 0 {
		m.input.SetValue(m.completions[m.compCursor])
		m.input.SetCursor(len(m.input.Value()))
		m.showComp = false
		m.completions = nil
		m.refreshSuggestions()
		return nil
	}
	return m.executeQuery()
}

func (m *QueryModeModel) handleUp() {
	if m.showComp {
		if m.compCursor > 0 {
			m.compCursor--
		}
		return
	}
	if val, ok := m.history.BrowseUp(m.input.Value()); ok {
		m.input.SetValue(val)
		m.input.SetCursor(len(val))
		m.refreshSuggestions()
	}
}

func (m *QueryModeModel) handleDown() {
	if m.showComp {
		if m.compCursor < len(m.completions)-1 {
			m.compCursor++
		}
		return
	}
	if val, ok := m.history.BrowseDown(); ok {
		m.input.SetValue(val)
		m.input.SetCursor(len(val))
		m.refreshSuggestions()
	}
}

func (m *QueryModeModel) executeQuery() tea.Cmd {
	raw := strings.TrimSpace(m.input.Value())
	if raw == "" {
		return nil
	}

	m.input.SetValue("")
	m.scrollOffset = 0
	defer m.refreshSuggestions()

	switch raw {
	case "exit", "quit":
		return func() tea.Msg { return backToPickerMsg{} }
	case "help":
		m.showHint = false
		m.history.Add(raw, helpText(), false)
		return nil
	case "$tree":
		m.showHint = false
		tree := engine.BuildTree(m.data, m.collectionName)
		m.history.Add(raw, tree, false)
		return nil
	}

	m.showHint = false

	path := stripPrefix(raw)
	result, err := engine.ResolvePath(m.data, path)
	if err != nil {
		m.history.Add(raw, err.Error(), true)
	} else {
		m.history.Add(raw, engine.PrettyFormat(result), false)
	}
	return nil
}

func stripPrefix(query string) string {
	prefix := queryPrefix + "."
	if strings.HasPrefix(query, prefix) {
		return query[len(prefix):]
	}
	if query == queryPrefix {
		return ""
	}
	return query
}

func (m *QueryModeModel) refreshSuggestions() {
	if m.completer == nil {
		m.input.SetSuggestions(nil)
		return
	}
	input := m.input.Value()
	if input == "" {
		m.input.SetSuggestions(nil)
		return
	}
	completions := m.completer.Complete(input)
	if len(completions) == 1 && completions[0] != input && strings.HasPrefix(completions[0], input) {
		m.input.SetSuggestions(completions)
	} else {
		m.input.SetSuggestions(nil)
	}
}

func (m *QueryModeModel) maybeAppendDot() {
	val := m.input.Value()
	keyPath := stripPrefix(val)
	if m.keyIndex != nil && m.keyIndex.HasChildren(keyPath) {
		m.input.SetValue(val + ".")
		m.input.SetCursor(len(val) + 1)
	}
}

func (m QueryModeModel) View() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(TitleStyle.Render("  bottleQuery"))
	b.WriteString(DimStyle.Render(" > "))
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("108")).Render(m.filePath))
	b.WriteString("\n")
	b.WriteString(DimStyle.Render("  ─────────────────────────────────────────────"))
	b.WriteString("\n")

	if m.loading {
		b.WriteString(DimStyle.Render("\n  Loading JSON data...\n"))
		return b.String()
	}
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ErrorStyle.Render(fmt.Sprintf("  Error: %s", m.err.Error())))
		b.WriteString("\n")
		b.WriteString(HintStyle.Render("\n  ctrl+d back  esc quit\n"))
		return b.String()
	}

	m.renderHistory(&b)
	m.renderCompletions(&b)
	m.renderInput(&b)

	return b.String()
}

func (m QueryModeModel) renderHistory(b *strings.Builder) {
	entries := m.history.Entries()
	var lines []string
	for _, e := range entries {
		lines = append(lines, "")
		lines = append(lines, PromptStyle.Render("  "+m.collectionName+"> ")+DimStyle.Render(e.query))
		if e.isErr {
			lines = append(lines, ErrorStyle.Render("  Error: "+e.result))
		} else {
			for _, line := range strings.Split(e.result, "\n") {
				lines = append(lines, ResultStyle.Render("  "+line))
			}
		}
	}

	maxLines := max(m.height-8, 5)
	if len(lines) > maxLines {
		start := max(0, len(lines)-maxLines-m.scrollOffset)
		end := min(start+maxLines, len(lines))
		lines = lines[start:end]
	}

	for _, line := range lines {
		b.WriteString(line)
		b.WriteString("\n")
	}
}

func (m QueryModeModel) renderCompletions(b *strings.Builder) {
	if !m.showComp || len(m.completions) == 0 {
		return
	}
	b.WriteString("\n")
	maxShow := min(len(m.completions), 8)
	for i := 0; i < maxShow; i++ {
		if i == m.compCursor {
			b.WriteString(CompletionSelectedStyle.Render("  > " + m.completions[i]))
		} else {
			b.WriteString(CompletionStyle.Render("    " + m.completions[i]))
		}
		b.WriteString("\n")
	}
	if len(m.completions) > maxShow {
		b.WriteString(DimStyle.Render(fmt.Sprintf("    ... %d more", len(m.completions)-maxShow)))
		b.WriteString("\n")
	}
}

func (m QueryModeModel) renderInput(b *strings.Builder) {
	b.WriteString("\n")
	prompt := PromptStyle.Render(m.collectionName + "> ")
	b.WriteString("  " + prompt + m.input.View())
	b.WriteString("\n")
	if m.showHint {
		b.WriteString(HintStyle.Render("  tab complete  ctrl+d back  esc quit  type 'help' for usage"))
		b.WriteString("\n")
	}
}

func helpText() string {
	return fmt.Sprintf("Usage:\n  %s              → show full JSON\n  %s.key          → access a field\n  %s.key.nested   → nested access\n  %s.arr[0]       → array element\n  %s.arr[0].key   → nested array access\n  $tree           → show key structure\n  exit            → back to file picker\n  Tab             → autocomplete",
		queryPrefix, queryPrefix, queryPrefix, queryPrefix, queryPrefix)
}

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]
	for _, s := range strs[1:] {
		for !strings.HasPrefix(s, prefix) {
			prefix = prefix[:len(prefix)-1]
			if prefix == "" {
				return ""
			}
		}
	}
	return prefix
}
