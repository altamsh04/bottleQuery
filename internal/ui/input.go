package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type textinputModel = textinput.Model

var ghostStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

func newSearchInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 0
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("140"))
	ti.Prompt = "  > "
	ti.ShowSuggestions = true
	ti.CompletionStyle = ghostStyle
	disableSuggestionKeys(&ti)
	return ti
}

func newQueryInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Focus()
	ti.CharLimit = 1024
	ti.Width = 0
	ti.Prompt = ""
	ti.Placeholder = placeholder
	ti.ShowSuggestions = true
	ti.CompletionStyle = ghostStyle
	disableSuggestionKeys(&ti)
	return ti
}

func disableSuggestionKeys(ti *textinput.Model) {
	ti.KeyMap.AcceptSuggestion = key.NewBinding(key.WithKeys(""))
	ti.KeyMap.NextSuggestion = key.NewBinding(key.WithKeys(""))
	ti.KeyMap.PrevSuggestion = key.NewBinding(key.WithKeys(""))
}

func blinkCmd() tea.Cmd {
	return textinput.Blink
}
