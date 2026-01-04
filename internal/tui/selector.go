package tui

import (
	"os"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
)

type item string

func (i item) FilterValue() string { return string(i) }
func (i item) Title() string       { return string(i) }
func (i item) Description() string { return "" }

type model struct {
	list     list.Model
	choice   string
	quitting bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch keypress := msg.String(); keypress {
		case "enter":
			i, ok := m.list.SelectedItem().(item)
			if ok {
				m.choice = string(i)
			}
			m.quitting = true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return ""
	}
	return "\n" + m.list.View()
}

// SelectCommand shows a TUI list to select a command.
// Returns the selected command string, or empty string if canceled.
func SelectCommand(options []string) (string, error) {
	if len(options) == 0 {
		return "", nil
	}

	items := make([]list.Item, len(options))
	for i, opt := range options {
		items[i] = item(opt)
	}

	// Create list with default delegate
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select Command"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false) // We already filtered via fuzzy
    l.SetShowHelp(false)

	// Custom size settings - dynamic height based on item count but capped
	const defaultWidth = 20
	const listHeight = 14
	l.SetSize(defaultWidth, listHeight)

	m := model{list: l}

	// IMPORTANT: Output to Stderr so Stdout is clean for the result
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	
	finalModel, err := p.Run()
	if err != nil {
		return "", err
	}

	if finalM, ok := finalModel.(model); ok {
		return finalM.choice, nil
	}

	return "", nil
}
