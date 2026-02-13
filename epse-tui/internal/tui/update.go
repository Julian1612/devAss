package tui

import (
    "fmt"
    "os/exec"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/bubbles/textinput"
    "github.com/deinusername/epse-tui/internal/generator"
)

type generationFinishedMsg struct {
    path string
    err  error
}

func generateCmd(projectName string) tea.Cmd {
    return func() tea.Msg {
        fmt.Println("DEBUG: Starte Generierung für", projectName)
        path, err := generator.GeneratePython(projectName, ".")
        return generationFinishedMsg{path: path, err: err}
    }
}

func openVSCode(path string) tea.Cmd {
    return func() tea.Msg {
        cmd := exec.Command("code", path)
        _ = cmd.Run()
        return nil
    }
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        if m.state == stateCheck {
            // Im Check-Zustand: beliebige Taste geht weiter zum Input
            if msg.String() != "" {
                m.state = stateInput
                return m, textinput.Blink
            }
        } else if m.state == stateInput {
            switch msg.String() {
            case "ctrl+c", "esc":
                return m, tea.Quit
            case "enter":
                if m.projectName.Value() != "" {
                    m.state = stateGenerating
                    return m, tea.Batch(
                        m.spinner.Tick,
                        generateCmd(m.projectName.Value()),
                    )
                }
            }
        } else if m.state == stateDone {
            return m, tea.Quit
        }

    case generationFinishedMsg:
        if msg.err != nil {
            m.err = msg.err
            m.state = stateDone
            return m, nil
        } else {
            m.projectPath = msg.path
            m.state = stateDone
            return m, openVSCode(msg.path)
        }

    default:
        var cmd tea.Cmd
        if m.state == stateInput {
            m.projectName, cmd = m.projectName.Update(msg)
        } else if m.state == stateGenerating {
            m.spinner, cmd = m.spinner.Update(msg)
        }
        return m, cmd
    }

    return m, nil
}
