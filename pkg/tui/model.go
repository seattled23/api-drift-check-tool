package tui

import (
	"fmt"
	"time"

	"api-drift-check/internal/models"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- Tick Msg ---
type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(FrameRate, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// --- List Items ---
type item struct {
	change models.Change
}

func (i item) Title() string       { return i.change.Message }
func (i item) Description() string { return i.change.Path }
func (i item) FilterValue() string { return i.change.Message + " " + i.change.Path }

// --- Main Model ---
type model struct {
	list     list.Model
	report   *models.DiffReport
	sim      *Simulation
	quitting bool
	width    int
	height   int
	severity float64
	showList bool // Toggle between city and list
	demoMode bool // Undocumented chaos trigger
}

func NewModel(report *models.DiffReport) model {
	items := make([]list.Item, len(report.Changes))
	breakingCount := 0
	for i, change := range report.Changes {
		items[i] = item{change: change}
		if change.Level == models.Breaking {
			breakingCount++
		}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(lipgloss.Color("#2563EB")).
		Foreground(lipgloss.Color("#2563EB"))

	l := list.New(items, delegate, 0, 0)
	l.Title = "Drift Guard - API Diff Report"
	l.Styles.Title = titleStyle

	return model{
		list:     l,
		report:   report,
		severity: float64(breakingCount),
		sim:      nil,   // Init on WindowSize
		showList: false, // Start with City view
	}
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter", "tab":
			m.showList = !m.showList // Toggle view
		case "D", "d": // Undocumented Demo Mode
			m.demoMode = !m.demoMode
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		h, v := appStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

		// Initialize Simulation with screen dimensions
		if m.sim == nil {
			m.sim = NewSimulation(msg.Width, msg.Height)
		} else {
			m.sim.Width = msg.Width
			m.sim.Height = msg.Height
		}

	case tickMsg:
		if m.sim != nil {
			sev := m.severity
			if m.demoMode {
				sev = 100.0 // Force max chaos
			}
			m.sim.Tick(sev)
		}
		return m, tick()
	}

	var cmd tea.Cmd
	// Only update list if visible, to save CPU
	if m.showList {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	// 1. Render Simulation Background
	var view string
	if m.sim != nil {
		view = m.sim.Render()
	} else {
		view = "Initializing City..."
	}

	// 2. Overlay List if toggled
	if m.showList {
		return appStyle.Render(m.list.View())
	}

	// 3. Overlay Help Text on City View
	helpStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#000000")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1)

	status := "SAFE"
	if m.demoMode {
		status = "DEMO MODE: DOOM ENABLED"
		helpStyle = helpStyle.Background(lipgloss.Color("#D50000"))
	} else if m.severity > 0 {
		status = fmt.Sprintf("CRITICAL FAILURE (%d BREAKING)", int(m.severity))
		helpStyle = helpStyle.Background(lipgloss.Color("#D50000"))
	} else {
		helpStyle = helpStyle.Background(lipgloss.Color("#00E676")).
			Foreground(lipgloss.Color("#000000"))
	}

	overlay := fmt.Sprintf("\n\n  STATUS: %s  |  Press [ENTER] to view report details  ", status)

	// Simply append overlay to the view?
	// In a real terminal, we'd overlap. Here we just print on top logic or return the view.
	// Since Render() returns a string grid, we can't easily position absolute text without re-implementing layout.
	// For MVP, we render the City, then just force the text at the bottom.

	return view + helpStyle.Render(overlay)
}

// RenderTUI launches the Bubble Tea program
func RenderTUI(report *models.DiffReport) error {
	p := tea.NewProgram(NewModel(report), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running TUI: %w", err)
	}
	return nil
}
