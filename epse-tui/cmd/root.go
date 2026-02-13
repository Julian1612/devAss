package cmd

import (
    "os"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "epse",
    Short: "Enterprise Project Scaffolding Engine",
    Long:  "EPSE generiert standardisierte Projektgerüste mit Devcontainer, CI, Security und lokalem KI-Assistenten.",
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}
