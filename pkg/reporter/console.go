package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"api-drift-check/internal/models"

	"github.com/fatih/color"
)

// PrintReport prints the DiffReport to the console using colors.
// Returns the number of breaking changes found.
func PrintReport(r *models.DiffReport) int {
	if r == nil {
		fmt.Println("No report to print")
		return 0
	}

	red := color.New(color.FgRed).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	blue := color.New(color.FgBlue).SprintFunc()

	fmt.Println(blue("API Drift Report"))
	fmt.Println("Summary:", r.Summary)

	breaking := 0
	for _, c := range r.Changes {
		switch c.Level {
		case models.Breaking:
			breaking++
			fmt.Printf("%s %s - %s\n", red("[X]"), c.ID, c.Message)
		case models.Safe:
			fmt.Printf("%s %s - %s\n", green("[+]"), c.ID, c.Message)
		default:
			fmt.Printf("%s %s - %s\n", blue("[i]"), c.ID, c.Message)
		}
	}

	if breaking > 0 {
		fmt.Printf("\n%d breaking change(s) detected\n", breaking)
	} else {
		fmt.Println("\nNo breaking changes detected")
	}
	return breaking
}

// PrintReportJSON prints the report as JSON to stdout and returns breaking count.
func PrintReportJSON(r *models.DiffReport) int {
	if r == nil {
		_, _ = fmt.Fprintln(os.Stdout, "null")
		return 0
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "failed to marshal report:", err)
		return 0
	}
	_, _ = fmt.Fprintln(os.Stdout, string(b))
	breaking := 0
	for _, c := range r.Changes {
		if c.Level == models.Breaking {
			breaking++
		}
	}
	return breaking
}
