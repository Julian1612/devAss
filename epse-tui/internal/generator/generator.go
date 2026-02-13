package generator

import (
    "embed"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
    "text/template"

    "github.com/Masterminds/sprig/v3"
    "github.com/deinusername/epse-tui/internal/git"
)

//go:embed all:templates
var templateFS embed.FS

// Generate erstellt ein neues Python-Projekt.
func GeneratePython(projectName, targetDir string) (string, error) {
    projectPath := filepath.Join(targetDir, projectName)
    if err := os.MkdirAll(projectPath, 0755); err != nil {
        return "", err
    }

    // Wichtig: Das FS beginnt bereits bei "templates", daher nur "python-basic"
    templateRoot := "python-basic"
    err := fs.WalkDir(templateFS, templateRoot, func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }
        if d.IsDir() {
            return nil
        }

        relPath, err := filepath.Rel(templateRoot, path)
        if err != nil {
            return err
        }
        targetFile := filepath.Join(projectPath, relPath)

        if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
            return err
        }

        if strings.HasSuffix(relPath, ".tmpl") {
            targetFile = strings.TrimSuffix(targetFile, ".tmpl")
            tmplContent, err := templateFS.ReadFile(path)
            if err != nil {
                return err
            }

            tmpl, err := template.New(filepath.Base(path)).
                Funcs(sprig.FuncMap()).
                Parse(string(tmplContent))
            if err != nil {
                return err
            }

            out, err := os.Create(targetFile)
            if err != nil {
                return err
            }
            defer out.Close()

            data := map[string]interface{}{
                "ProjectName": projectName,
            }
            if err := tmpl.Execute(out, data); err != nil {
                return err
            }
        } else {
            content, err := templateFS.ReadFile(path)
            if err != nil {
                return err
            }
            if err := os.WriteFile(targetFile, content, 0644); err != nil {
                return err
            }
        }
        return nil
    })
    if err != nil {
        return "", err
    }

    // Git-Repo initialisieren
    if err := git.InitAndCommit(projectPath, "Initial commit from EPSE"); err != nil {
        return "", fmt.Errorf("Git-Init fehlgeschlagen: %w", err)
    }

    return projectPath, nil
}
