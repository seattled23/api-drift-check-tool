package tui

import "github.com/charmbracelet/lipgloss"

var (
	appStyle = lipgloss.NewStyle().Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF")).
			Background(lipgloss.Color("#2563EB")). // Brand Blue
			Padding(0, 1).
			Bold(true)

	breakingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DC2626")). // Red
			Bold(true)

	safeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#059669")). // Green
			Bold(true)

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280")) // Gray

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#343433", Dark: "#C1C6B2"}).
			Background(lipgloss.AdaptiveColor{Light: "#D9DCCF", Dark: "#353533"})
)
