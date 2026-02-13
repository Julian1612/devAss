package cmd

import (
	"fmt"
	"github.com/deinusername/epse-tui/internal/generator"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generiere ein Projekt ohne TUI (zum Testen)",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			return fmt.Errorf("Bitte --name angeben")
		}
		path, err := generator.GeneratePython(name, ".")
		if err != nil {
			return err
		}
		fmt.Printf("Projekt erfolgreich erstellt unter: %s\n", path)
		return nil
	},
}

func init() {
	generateCmd.Flags().String("name", "", "Projektname")
	rootCmd.AddCommand(generateCmd)
}
