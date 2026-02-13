package setup

import (
    "os/exec"
    "strings"
)

type CheckResult struct {
    DockerInstalled bool
    DockerRunning   bool
    VSCodeInstalled bool
    GitInstalled    bool
}

func Check() *CheckResult {
    result := &CheckResult{}

    // Docker check
    if cmdExists("docker") {
        result.DockerInstalled = true
        // Prüfen, ob Docker läuft
        out, err := exec.Command("docker", "info").CombinedOutput()
        if err == nil && strings.Contains(string(out), "Server Version") {
            result.DockerRunning = true
        }
    }

    // VS Code check
    if cmdExists("code") {
        result.VSCodeInstalled = true
    }

    // Git check
    if cmdExists("git") {
        result.GitInstalled = true
    }

    return result
}

func cmdExists(cmd string) bool {
    _, err := exec.LookPath(cmd)
    return err == nil
}
