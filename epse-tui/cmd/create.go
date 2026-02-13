package cmd

import (
    "github.com/spf13/cobra"
    "github.com/deinusername/epse-tui/internal/tui"
)

var createCmd = &cobra.Command{
    Use:   "create",
    Short: "Interaktive Projekterstellung mit TUI",
    RunE: func(cmd *cobra.Command, args []string) error {
        return tui.Start()
    },
}

func init() {
    rootCmd.AddCommand(createCmd)
}
