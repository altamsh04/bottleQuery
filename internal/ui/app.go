package ui

import tea "github.com/charmbracelet/bubbletea"

type screen int

const (
	screenFilePicker screen = iota
	screenQuery
)

type App struct {
	current       screen
	filePicker    FilePickerModel
	queryMode     QueryModeModel
	width, height int
}

func NewApp() App {
	return App{
		current:    screenFilePicker,
		filePicker: NewFilePicker(),
	}
}

func (a App) Init() tea.Cmd {
	return a.filePicker.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		a.width = msg.Width
		a.height = msg.Height
	}

	switch a.current {
	case screenFilePicker:
		return a.updateFilePicker(msg)
	case screenQuery:
		return a.updateQueryMode(msg)
	}
	return a, nil
}

func (a App) updateFilePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(fileSelectedMsg); ok {
		a.current = screenQuery
		a.queryMode = NewQueryMode(msg.path)
		a.queryMode.width = a.width
		a.queryMode.height = a.height
		return a, a.queryMode.Init()
	}
	var cmd tea.Cmd
	a.filePicker, cmd = a.filePicker.Update(msg)
	return a, cmd
}

func (a App) updateQueryMode(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(backToPickerMsg); ok {
		a.current = screenFilePicker
		a.filePicker = NewFilePicker()
		a.filePicker.width = a.width
		a.filePicker.height = a.height
		return a, a.filePicker.Init()
	}
	var cmd tea.Cmd
	a.queryMode, cmd = a.queryMode.Update(msg)
	return a, cmd
}

func (a App) View() string {
	switch a.current {
	case screenFilePicker:
		return a.filePicker.View()
	case screenQuery:
		return a.queryMode.View()
	}
	return ""
}
