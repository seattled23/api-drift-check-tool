package tui

import (
	"testing"
	"time"

	"api-drift-check/internal/models"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelInit(t *testing.T) {
	r := &models.DiffReport{}
	m := NewModel(r)
	if m.sim != nil {
		t.Error("expected nil sim before init")
	}
	cmd := m.Init()
	if cmd == nil {
		t.Error("expected non-nil init cmd (tick)")
	}
}

func TestModelUpdate(t *testing.T) {
	r := &models.DiffReport{
		Changes: []models.Change{{Level: models.Breaking}},
	}
	m := NewModel(r)

	// Test WindowSizeMsg init
	m, _ = updateModel(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.sim == nil {
		t.Error("expected sim to be initialized")
	}
	if m.width != 80 {
		t.Errorf("expected width 80, got %d", m.width)
	}

	// Test Tick
	m, cmd := updateModel(m, tickMsg(time.Now()))
	if cmd == nil {
		t.Error("expected tick cmd")
	}
	if m.sim.Frames != 1 {
		t.Errorf("expected frame 1, got %d", m.sim.Frames)
	}

	// Test Key Quit
	m, cmd = updateModel(m, tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m.quitting {
		t.Error("expected quitting true")
	}
	if cmd == nil { // tea.Quit is a cmd
		t.Error("expected quit cmd")
	}

	// Test Key Enter (Toggle List)
	m.quitting = false
	m, _ = updateModel(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.showList {
		t.Error("expected showList true")
	}
}

// Helper to cast tea.Model back to our model struct for assertions
func updateModel(m model, msg tea.Msg) (model, tea.Cmd) {
	mod, cmd := m.Update(msg)
	return mod.(model), cmd
}

func TestView(t *testing.T) {
	r := &models.DiffReport{}
	m := NewModel(r)

	// Init sim
	m, _ = updateModel(m, tea.WindowSizeMsg{Width: 80, Height: 24})

	// View City
	out := m.View()
	if len(out) == 0 {
		t.Error("expected output")
	}

	// View List
	m.showList = true
	out = m.View()
	if len(out) == 0 {
		t.Error("expected output list")
	}

	// Quit view
	m.quitting = true
	out = m.View()
	if out != "" {
		t.Error("expected empty view on quit")
	}
}

func TestSimulationLogic(t *testing.T) {
	sim := NewSimulation(20, 10)
	if len(sim.Buildings) == 0 {
		t.Error("expected buildings")
	}

	// Normal tick
	sim.Tick(0)
	if sim.Sky.IsDoom {
		t.Error("expected normal sky")
	}

	// Breaking tick
	// Chaos ramps up by 0.005 per tick. Need > 0.8 to trigger doom.
	// 0.8 / 0.005 = 160 ticks.
	for i := 0; i < 200; i++ {
		sim.Tick(1.0)
	}
	if !sim.Sky.IsDoom {
		t.Errorf("expected doom sky after chaos ramp, got chaos level %f", sim.ChaosLevel)
	}

	// Render check
	out := sim.Render()
	if len(out) == 0 {
		t.Error("expected rendered string")
	}
}
