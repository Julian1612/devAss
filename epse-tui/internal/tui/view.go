package tui

import (
    "fmt"
    "strings"
    "github.com/charmbracelet/lipgloss"
)

var (
    titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("63")).Bold(true)
    infoStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
    successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
    warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
    errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
    boxStyle   = lipgloss.NewStyle().
            Border(lipgloss.RoundedBorder()).
            BorderForeground(lipgloss.Color("63")).
            Padding(1, 2).
            Width(70)
)

func (m model) View() string {
    var content string

    switch m.state {
    case stateCheck:
        // Setup-Ergebnisse anzeigen
        result := m.checkResult
        checkLines := []string{
            fmt.Sprintf("Docker installiert:   %s", boolToSymbol(result.DockerInstalled)),
            fmt.Sprintf("Docker läuft:         %s", boolToSymbol(result.DockerRunning)),
            fmt.Sprintf("VS Code installiert:  %s", boolToSymbol(result.VSCodeInstalled)),
            fmt.Sprintf("Git installiert:      %s", boolToSymbol(result.GitInstalled)),
        }
        checkStr := strings.Join(checkLines, "\n")
        var warnMsg string
        if !result.DockerRunning {
            warnMsg = warningStyle.Render("\n⚠️  Docker läuft nicht. Bitte starte Docker Desktop.")
        }
        content = fmt.Sprintf(
            "%s\n\n%s\n\n%s\n\n%s",
            titleStyle.Render("🔧 System-Check"),
            checkStr,
            warnMsg,
            infoStyle.Render("(Drücke eine beliebige Taste, um fortzufahren)"),
        )

    case stateInput:
        content = fmt.Sprintf(
            "%s\n\n%s\n\n%s\n\n%s",
            titleStyle.Render("✨ EPSE - Python-Projekt erstellen ✨"),
            "Wie soll dein neues Python-Projekt heißen?",
            m.projectName.View(),
            infoStyle.Render("(Enter bestätigen, Ctrl+C abbrechen)"),
        )

    case stateGenerating:
        content = fmt.Sprintf(
            "%s\n\n%s %s\n\n%s",
            titleStyle.Render("Generierung läuft..."),
            m.spinner.View(),
            "Bitte warten, dein Projekt wird erstellt.",
            infoStyle.Render("Dies kann einige Sekunden dauern."),
        )

    case stateDone:
        if m.err != nil {
            content = fmt.Sprintf(
                "%s\n\n%s\n\n%s\n\n%s",
                errorStyle.Render("❌ Fehler bei der Generierung!"),
                m.err.Error(),
                "Bitte überprüfe die Konsole auf weitere Details.",
                infoStyle.Render("(Drücke eine beliebige Taste zum Beenden)"),
            )
        } else {
            content = fmt.Sprintf(
                "%s\n\n%s\n\n%s\n\n%s",
                successStyle.Render("✅ Projekt erfolgreich erstellt!"),
                fmt.Sprintf("Pfad: %s", m.projectPath),
                "VS Code öffnet sich automatisch mit dem Projekt.",
                infoStyle.Render("(Drücke eine beliebige Taste zum Beenden)"),
            )
        }
    }

    return boxStyle.Render(content)
}

func boolToSymbol(b bool) string {
    if b {
        return successStyle.Render("✅")
    }
    return errorStyle.Render("❌")
}
