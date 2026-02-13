package tui

import (
    "github.com/charmbracelet/bubbles/spinner"
    "github.com/charmbracelet/bubbles/textinput"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "github.com/deinusername/epse-tui/internal/setup"
)

type model struct {
    projectName textinput.Model
    spinner     spinner.Model
    state       int
    projectPath string
    err         error
    checkResult *setup.CheckResult
}

const (
    stateCheck = iota
    stateInput
    stateGenerating
    stateDone
)

func initialModel() model {
    ti := textinput.New()
    ti.Placeholder = "mein-python-projekt"
    ti.Focus()
    ti.CharLimit = 50
    ti.Width = 30

    s := spinner.New()
    s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("63"))
    s.Spinner = spinner.Dot

    // Sofort den Setup-Check durchführen
    result := setup.Check()

    return model{
        projectName: ti,
        spinner:     s,
        state:       stateCheck,
        checkResult: result,
    }
}

func Start() error {
    p := tea.NewProgram(initialModel(), tea.WithAltScreen())
    _, err := p.Run()
    return err
}

func (m model) Init() tea.Cmd {
    return textinput.Blink
}
