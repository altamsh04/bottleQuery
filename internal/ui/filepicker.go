package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/altamsh04/bottleQuery/internal/engine"
)

type filesScannedMsg struct{ files []string }
type fileSelectedMsg struct{ path string }

type FilePickerModel struct {
	allFiles    []string
	filtered    []string
	cursor      int
	searchInput textinputModel
	width       int
	height      int
}

func NewFilePicker() FilePickerModel {
	return FilePickerModel{
		searchInput: newSearchInput("Search JSON files..."),
	}
}

func (m FilePickerModel) Init() tea.Cmd {
	return tea.Batch(blinkCmd(), scanFiles)
}

func scanFiles() tea.Msg {
	files, _ := engine.ScanJSONFiles(".")
	return filesScannedMsg{files: files}
}

func (m FilePickerModel) Update(msg tea.Msg) (FilePickerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case filesScannedMsg:
		m.allFiles = msg.files
		m.filtered = msg.files
		m.cursor = 0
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
	prev := m.searchInput.Value()
	m.searchInput, cmd = m.searchInput.Update(msg)
	if m.searchInput.Value() != prev {
		m.refilter()
		m.refreshSuggestions()
	}
	return m, cmd
}

func (m *FilePickerModel) handleKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "up", "ctrl+k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "ctrl+j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
	case "tab":
		return m.acceptSuggestion()
	case "enter":
		return m.selectFile()
	case "esc", "ctrl+c":
		return tea.Quit
	default:
		return nil
	}
	return nil
}

func (m *FilePickerModel) acceptSuggestion() tea.Cmd {
	suggestion := m.searchInput.CurrentSuggestion()
	if suggestion == "" || suggestion == m.searchInput.Value() {
		return nil
	}

	m.searchInput.SetValue(suggestion)
	m.searchInput.SetCursor(len(suggestion))
	m.refilter()
	m.searchInput.SetSuggestions(nil)

	for _, f := range m.allFiles {
		if f == suggestion {
			selected := suggestion
			return func() tea.Msg { return fileSelectedMsg{path: selected} }
		}
	}
	return nil
}

func (m *FilePickerModel) selectFile() tea.Cmd {
	if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
		return nil
	}
	selected := m.filtered[m.cursor]
	return func() tea.Msg { return fileSelectedMsg{path: selected} }
}

func (m *FilePickerModel) refilter() {
	query := strings.ToLower(m.searchInput.Value())
	m.filtered = nil
	for _, f := range m.allFiles {
		if query == "" || strings.Contains(strings.ToLower(f), query) {
			m.filtered = append(m.filtered, f)
		}
	}
	m.cursor = clamp(m.cursor, 0, len(m.filtered)-1)
}

func (m *FilePickerModel) refreshSuggestions() {
	query := m.searchInput.Value()
	if query == "" {
		m.searchInput.SetSuggestions(nil)
		return
	}

	for _, f := range m.allFiles {
		if f == query {
			m.searchInput.SetSuggestions(nil)
			return
		}
	}

	lower := strings.ToLower(query)
	var match string
	count := 0
	for _, f := range m.allFiles {
		if strings.HasPrefix(strings.ToLower(f), lower) {
			match = f
			count++
		}
	}

	if count == 1 {
		m.searchInput.SetSuggestions([]string{match})
	} else {
		m.searchInput.SetSuggestions(nil)
	}
}

func (m FilePickerModel) View() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(TitleStyle.Render("  bottleQuery"))
	b.WriteString(DimStyle.Render(" - Select a JSON file"))
	b.WriteString("\n\n")
	b.WriteString(m.searchInput.View())
	b.WriteString("\n\n")

	if len(m.allFiles) == 0 {
		b.WriteString(ErrorStyle.Render("  No .json files found in current directory\n"))
	} else if len(m.filtered) == 0 {
		b.WriteString(DimStyle.Render("  No files match your search\n"))
	} else {
		m.renderFileList(&b)
	}

	b.WriteString("\n")
	b.WriteString(HintStyle.Render("  ↑↓ navigate  tab autocomplete  enter select  esc quit\n"))

	return b.String()
}

func (m FilePickerModel) renderFileList(b *strings.Builder) {
	maxVisible := max(m.height-10, 5)
	start := 0
	if m.cursor >= maxVisible {
		start = m.cursor - maxVisible + 1
	}
	end := min(start+maxVisible, len(m.filtered))

	for i := start; i < end; i++ {
		num := fmt.Sprintf("%d.", i+1)
		if i == m.cursor {
			b.WriteString(SelectedStyle.Render(fmt.Sprintf(" > %s %s", DimStyle.Render(num), m.filtered[i])))
		} else {
			b.WriteString(NormalStyle.Render(fmt.Sprintf("   %s %s", num, m.filtered[i])))
		}
		b.WriteString("\n")
	}

	if len(m.filtered) > maxVisible {
		b.WriteString(DimStyle.Render(fmt.Sprintf("\n   ... %d of %d files\n", len(m.filtered), len(m.allFiles))))
	}
}

func clamp(val, lo, hi int) int {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}
