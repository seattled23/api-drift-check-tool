package tui

import (
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// --- Constants & Styles ---

const (
	CityWidth    = 80
	MaxBuildingH = 20
	SeismoWidth  = 20
	SeismoHeight = 5
	FrameRate    = time.Millisecond * 100 // 10 FPS
)

var (
	// Building Styles
	styleWindowOn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE082")).SetString("⚬") // Light yellow
	styleWindowOff = lipgloss.NewStyle().Foreground(lipgloss.Color("#546E7A")).SetString("·") // Dark blue-grey
	styleBrick     = lipgloss.NewStyle().Foreground(lipgloss.Color("#455A64")).SetString("▒") // Concrete
	styleCrack     = lipgloss.NewStyle().Foreground(lipgloss.Color("#78909C")).SetString("↯") // Cracks
	styleShatter   = lipgloss.NewStyle().Foreground(lipgloss.Color("#B0BEC5")).SetString("✴") // Broken Window
	styleFire      = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF3D00")).SetString("&") // Fire red
	styleSmoke     = lipgloss.NewStyle().Foreground(lipgloss.Color("#90A4AE")).SetString("~") // Smoke grey
	styleRubble    = lipgloss.NewStyle().Foreground(lipgloss.Color("#37474F")).SetString("#") // Dark rubble

	// Sky Colors (Gradients)
	colorDayTop   = lipgloss.Color("#4FC3F7") // Light Blue
	colorDayBot   = lipgloss.Color("#B3E5FC") // Lighter Blue
	colorNightTop = lipgloss.Color("#1A237E") // Deep Blue
	colorNightBot = lipgloss.Color("#311B92") // Indigo
	colorDoomTop  = lipgloss.Color("#3E2723") // Dark Brown/Red
	colorDoomBot  = lipgloss.Color("#BF360C") // Deep Orange/Red (Fire sky)

	// Seismograph
	styleSeismoLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#00E676")) // Matrix Green
	styleSeismoCrit = lipgloss.NewStyle().Foreground(lipgloss.Color("#D50000")) // Alarm Red
)

// --- Structs ---

type Building struct {
	X            int
	Width        int
	CurrentH     int
	TargetH      int
	GrowSpeed    int // 1 = slow, 3 = fast
	RubbleHeight int
	LastUpdate   int // Frame counter for staggered growth

	// Damage States
	HasCracks    bool
	HasShattered bool
	IsOnFire     bool
	IsCollapsing bool
}

type Particle struct {
	X, Y  int
	VelX  int
	Char  string
	Style lipgloss.Style
	Life  int
}

type Seismograph struct {
	Data      []int
	Intensity int // 0-100 scale of shaking
}

type Sky struct {
	TimeOfDay float64 // 0.0 to 1.0 (0=Day, 0.5=Sunset, 1=Night)
	IsDoom    bool    // Triggers eclipse/red sky
}

type Simulation struct {
	Buildings  []Building
	Particles  []Particle
	Seismo     Seismograph
	Sky        Sky
	Frames     int
	Width      int
	Height     int
	ChaosLevel float64 // 0.0 -> 1.0
}

// --- Logic ---

func NewSimulation(w, h int) *Simulation {
	s := &Simulation{
		Width:  w,
		Height: h,
		Sky:    Sky{TimeOfDay: 0.0},
		Seismo: Seismograph{Data: make([]int, SeismoWidth)},
	}
	s.InitCity()
	return s
}

func (s *Simulation) InitCity() {
	// Randomly generate building slots
	xCursor := 2
	for xCursor < s.Width-5 {
		w := rand.Intn(4) + 3 // Width 3-6
		target := rand.Intn(MaxBuildingH-5) + 5

		s.Buildings = append(s.Buildings, Building{
			X:         xCursor,
			Width:     w,
			CurrentH:  0, // Start from ground
			TargetH:   target,
			GrowSpeed: rand.Intn(10) + 1, // Random growth speed
		})
		xCursor += w + rand.Intn(2) // Gap of 0-1
	}
}

// Tick advances the physics/animation one step
// severity: 0 = safe, 1.0 = 1 breaking change, 5.0 = 5 breaking changes, etc.
func (s *Simulation) Tick(severity float64) {
	s.Frames++
	isBreaking := severity > 0

	// 0. Update Chaos Level
	if isBreaking {
		// Ramp up chaos. Faster if severity is higher.
		ramp := 0.005 * (1.0 + (severity * 0.2))
		if s.ChaosLevel < 1.0 {
			s.ChaosLevel += ramp
		}
	} else {
		// Construction mode, reset chaos
		if s.ChaosLevel > 0 {
			s.ChaosLevel -= 0.01
		}
		if s.ChaosLevel < 0 {
			s.ChaosLevel = 0
		}
	}

	// 1. Sky Cycle
	if s.ChaosLevel > 0.8 {
		s.Sky.IsDoom = true
	} else {
		s.Sky.IsDoom = false
		cycle := float64(s.Frames%200) / 200.0
		if cycle > 0.5 {
			s.Sky.TimeOfDay = 1.0 - ((cycle - 0.5) * 2)
		} else {
			s.Sky.TimeOfDay = cycle * 2
		}
	}

	// 2. Seismograph Logic
	// Scale intensity by ChaosLevel and Severity
	baseShake := int(s.ChaosLevel * 80)
	if isBreaking {
		impact := int(severity * 5)
		shake := baseShake + rand.Intn(20) + impact
		if shake > 100 {
			shake = 100
		}
		s.Seismo.Intensity = shake
	} else {
		if rand.Intn(10) > 7 {
			s.Seismo.Intensity = rand.Intn(5)
		} else {
			s.Seismo.Intensity = 0
		}
	}
	s.Seismo.Data = append(s.Seismo.Data[1:], s.Seismo.Intensity)

	// 3. City Logic
	for i := range s.Buildings {
		b := &s.Buildings[i]

		if isBreaking {
			// DESTRUCTION MODE

			// Probability of "Damage Event" scales with Chaos and Severity
			// Base chance 2% + Chaos + Severity
			eventChance := 2 + int(s.ChaosLevel*10) + int(severity)
			if rand.Intn(1000) < eventChance {
				// TRIGGER DAMAGE EVENT

				// Severity Progression
				roll := rand.Float64()

				// 1. Structural Cracks (Low severity, common)
				if !b.HasCracks && roll < 0.5 {
					b.HasCracks = true
				}

				// 2. Shattered Windows (Medium)
				if !b.HasShattered && roll < 0.3+(s.ChaosLevel*0.3) {
					b.HasShattered = true
					// Spawn glass shards
					s.spawnDebris(b.X, b.Width, s.Height-b.CurrentH, 3, "x")
				}

				// 3. Fire (High)
				if !b.IsOnFire && roll < 0.1+(s.ChaosLevel*0.4) {
					b.IsOnFire = true
				}

				// 4. Collapse / Snap (Critical)
				if !b.IsCollapsing && roll < (s.ChaosLevel*0.2) {
					b.IsCollapsing = true
					// Snap in half effect?
					if b.CurrentH > 10 && rand.Intn(2) == 0 {
						// High-rise snap
						cut := b.CurrentH / 2
						b.CurrentH = cut
						b.RubbleHeight += cut / 2
						s.spawnExplosion(b.X, b.Width, s.Height-cut)
					}
				}
			}

			// Continuous Effects (Fire, Collapse)
			if b.IsOnFire {
				if rand.Intn(5) == 0 {
					s.spawnParticle(b.X+rand.Intn(b.Width), s.Height-b.CurrentH, styleSmoke.Render(), -1)
				}
				if rand.Intn(10) == 0 {
					s.spawnParticle(b.X+rand.Intn(b.Width), s.Height-b.CurrentH, styleFire.Render(), -1)
				}
			}

			if b.IsCollapsing {
				if b.CurrentH > 0 && rand.Intn(5) == 0 {
					b.CurrentH--
					b.RubbleHeight++
					if rand.Intn(2) == 0 {
						s.spawnParticle(b.X+rand.Intn(b.Width), s.Height-b.CurrentH, styleRubble.Render(), 1)
					}
				}
			}

			// Panic in the streets
			if (b.IsCollapsing || b.IsOnFire) && rand.Intn(20) == 0 {
				s.spawnPanic(b.X)
			}

		} else {
			// CONSTRUCTION MODE
			if b.CurrentH < b.TargetH && s.Frames%b.GrowSpeed == 0 {
				b.CurrentH++
			}
			// Repair damage if safe? (Reset flags)
			b.HasCracks = false
			b.HasShattered = false
			b.IsOnFire = false
			b.IsCollapsing = false
		}
	}

	// 4. Particle Physics
	// Filter out dead particles
	nextParticles := s.Particles[:0]
	for _, p := range s.Particles {
		p.Life--
		p.X += p.VelX

		// Gravity / Buoyancy (Grid Y: 0 is top, Height is bottom)
		if p.Char == styleSmoke.Render() || p.Char == styleFire.Render() {
			p.Y -= 1 // Rise (Decrease Y to go up)
		} else if strings.Contains(p.Char, "웃") {
			// Stay on ground
		} else {
			// Gravity (Falling debris)
			p.Y += 1 // Fall down (Increase Y)
		}

		if p.Life > 0 && p.X >= 0 && p.X < s.Width && p.Y < s.Height && p.Y >= 0 {
			nextParticles = append(nextParticles, p)
		}
	}
	s.Particles = nextParticles
}

func (s *Simulation) spawnDebris(x, w, y, count int, char string) {
	for i := 0; i < count; i++ {
		s.Particles = append(s.Particles, Particle{
			X:    x + rand.Intn(w),
			Y:    y, // Grid Y
			VelX: rand.Intn(3) - 1,
			Char: char,
			Life: 15,
		})
	}
}

func (s *Simulation) spawnExplosion(x, w, y int) {
	for i := 0; i < 10; i++ {
		s.Particles = append(s.Particles, Particle{
			X:    x + rand.Intn(w),
			Y:    y,
			VelX: rand.Intn(5) - 2,
			Char: styleFire.Render(),
			Life: 20,
		})
	}
}

func (s *Simulation) spawnParticle(x, y int, char string, velY int) {
	s.Particles = append(s.Particles, Particle{
		X:    x,
		Y:    y,
		VelX: rand.Intn(3) - 1,
		Char: char,
		Life: 15,
	})
}

func (s *Simulation) spawnPanic(x int) {
	s.Particles = append(s.Particles, Particle{
		X:    x,
		Y:    s.Height - 1, // Ground level
		VelX: (rand.Intn(2) * 2) - 1,
		Char: lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).SetString("웃").Render(),
		Life: 30,
	})
}

// Render returns the string view of the simulation
func (s *Simulation) Render() string {
	grid := make([][]string, s.Height)
	for y := 0; y < s.Height; y++ {
		grid[y] = make([]string, s.Width)
		for x := 0; x < s.Width; x++ {
			grid[y][x] = " "
		}
	}

	// 1. Sky
	skyStyle := lipgloss.NewStyle()
	if s.Sky.IsDoom {
		skyStyle = skyStyle.Background(colorDoomBot)
	} else if s.ChaosLevel > 0.3 {
		skyStyle = skyStyle.Background(colorDoomTop)
	} else {
		if s.Sky.TimeOfDay > 0.5 {
			skyStyle = skyStyle.Background(colorNightTop)
		} else {
			skyStyle = skyStyle.Background(colorDayTop)
		}
	}

	// 2. Buildings
	groundLevel := s.Height - 1
	for _, b := range s.Buildings {
		// Rubble
		for r := 0; r < b.RubbleHeight; r++ {
			y := groundLevel - r
			if y >= 0 && y < s.Height {
				for x := 0; x < b.Width; x++ {
					if b.X+x < s.Width {
						grid[y][b.X+x] = styleRubble.Render()
					}
				}
			}
		}

		// Structure
		for h := 0; h < b.CurrentH; h++ {
			y := groundLevel - b.RubbleHeight - h
			if y >= 0 && y < s.Height {
				for x := 0; x < b.Width; x++ {
					if b.X+x < s.Width {
						char := styleBrick.Render()

						// Damage Overlays
						if b.HasCracks && rand.Intn(5) == 0 {
							char = styleCrack.Render()
						}

						// Windows
						if x > 0 && x < b.Width-1 && h%2 != 0 {
							if b.HasShattered && rand.Intn(3) == 0 {
								char = styleShatter.Render()
							} else if (b.X*x*h+s.Frames)%7 == 0 {
								char = styleWindowOn.Render()
							} else {
								char = styleWindowOff.Render()
							}
						}

						grid[y][b.X+x] = char
					}
				}
			}
		}
	}

	// 3. Particles
	for _, p := range s.Particles {
		if p.Y >= 0 && p.Y < s.Height && p.X >= 0 && p.X < s.Width {
			grid[p.Y][p.X] = p.Char
		}
	}

	// 4. Seismograph
	seismoX := s.Width - SeismoWidth - 2
	seismoY := s.Height - SeismoHeight - 2
	if seismoY < 0 {
		seismoY = 0
	}
	if seismoX < 0 {
		seismoX = 0
	}

	boxColor := styleSeismoLine
	if s.Sky.IsDoom {
		boxColor = styleSeismoCrit
	}

	for i, val := range s.Seismo.Data {
		if seismoX+i < s.Width {
			h := (val * SeismoHeight) / 100
			if h > 0 {
				for k := 0; k < h; k++ {
					if seismoY+SeismoHeight-k < s.Height && seismoY+SeismoHeight-k >= 0 {
						char := "│"
						if k == h-1 {
							char = "●"
						}
						grid[seismoY+SeismoHeight-k][seismoX+i] = boxColor.Render(char)
					}
				}
			} else {
				if seismoY+SeismoHeight < s.Height {
					grid[seismoY+SeismoHeight][seismoX+i] = boxColor.Render("_")
				}
			}
		}
	}

	var sb strings.Builder
	for y := 0; y < s.Height; y++ {
		row := lipgloss.JoinHorizontal(lipgloss.Top, grid[y]...)
		sb.WriteString(skyStyle.Render(row))
		sb.WriteString("\n")
	}

	return sb.String()
}
