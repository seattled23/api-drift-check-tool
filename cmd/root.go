package cmd

import (
	"fmt"
	"os"

	"api-drift-check/pkg/differ"
	"api-drift-check/pkg/loader"
	"api-drift-check/pkg/reporter"
	"api-drift-check/pkg/tui"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "api-drift-check [old-spec-path] [new-spec-path]",
	Short: "Compare two OpenAPI spec files for API drift",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		old := args[0]
		new := args[1]

		format, _ := cmd.Flags().GetString("format")
		useTUI, _ := cmd.Flags().GetBool("tui")

		oldSpec, err := loader.LoadSpec(old)
		if err != nil {
			return fmt.Errorf("failed to load old spec: %w", err)
		}
		newSpec, err := loader.LoadSpec(new)
		if err != nil {
			return fmt.Errorf("failed to load new spec: %w", err)
		}

		report := differ.Compare(oldSpec, newSpec)

		if useTUI {
			if err := tui.RenderTUI(report); err != nil {
				return err
			}
			// TUI doesn't use exit codes for breaking changes usually,
			// but we can preserve the logic if needed.
			// For now, let's exit cleanly.
			return nil
		}

		var breaking int
		switch format {
		case "json":
			breaking = reporter.PrintReportJSON(report)
		default:
			breaking = reporter.PrintReport(report)
		}

		// Enforce strict exit codes per project scope:
		// 0 = no breaking changes, 1 = breaking changes
		if breaking > 0 {
			os.Exit(1)
		}
		return nil
	},
}

var (
	// Version variables are injected at build time via -ldflags
	Version = "dev"
	Commit  = ""
	Date    = ""
)

func init() {
	rootCmd.Flags().StringP("format", "f", "text", "output format: text|json")
	rootCmd.Flags().BoolP("tui", "i", false, "enable interactive TUI mode")
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Version: %s\nCommit: %s\nDate: %s\n", Version, Commit, Date)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
