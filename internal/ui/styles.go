package ui

import "github.com/charmbracelet/lipgloss"

var (
	TitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("140")).PaddingLeft(1)
	SelectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("108")).PaddingLeft(1)
	NormalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("250")).PaddingLeft(3)
	DimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	ErrorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("167")).Bold(true)
	PromptStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("108")).Bold(true)
	ResultStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	HintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Italic(true).PaddingLeft(1)

	CompletionStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	CompletionSelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("108")).Bold(true)
)
