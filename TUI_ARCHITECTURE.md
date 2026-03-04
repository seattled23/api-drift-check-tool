# TUI Architecture: Drift Guard City Simulation

## System Overview

```mermaid
graph TB
    subgraph "Main Entry"
        CLI[CLI --tui flag]
    end

    subgraph "Bubble Tea Framework"
        INIT[Model.Init]
        UPDATE[Model.Update]
        VIEW[Model.View]
        TICK[Tick Timer 100ms]
    end

    subgraph "Simulation Engine"
        SIM[Simulation]
        PHYSICS[Physics Tick]
        RENDER[Render Grid]
    end

    subgraph "Visual Elements"
        SKY[Sky System]
        BUILDINGS[Buildings]
        PARTICLES[Particles]
        SEISMO[Seismograph]
    end

    subgraph "User Input"
        QUIT[q/Ctrl+C → Quit]
        TOGGLE[Enter/Tab → Toggle View]
        DEMO[d/D → Demo Mode]
    end

    CLI --> INIT
    INIT --> TICK
    TICK --> UPDATE
    UPDATE --> PHYSICS
    UPDATE --> VIEW

    PHYSICS --> SKY
    PHYSICS --> BUILDINGS
    PHYSICS --> PARTICLES
    PHYSICS --> SEISMO

    SKY --> RENDER
    BUILDINGS --> RENDER
    PARTICLES --> RENDER
    SEISMO --> RENDER

    RENDER --> VIEW

    QUIT -.->|KeyMsg| UPDATE
    TOGGLE -.->|KeyMsg| UPDATE
    DEMO -.->|KeyMsg| UPDATE
```

## Data Flow: Breaking Changes → Visual Destruction

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Differ
    participant Model
    participant Simulation
    participant Render

    User->>CLI: --tui spec-old.yaml spec-new.yaml
    CLI->>Differ: Compare(old, new)
    Differ-->>CLI: DiffReport (3 breaking changes)
    CLI->>Model: NewModel(report)
    Model->>Simulation: NewSimulation(width, height)
    Simulation-->>Model: Initialize city with buildings

    loop Every 100ms (10 FPS)
        Model->>Simulation: Tick(severity=3.0)

        alt Breaking Changes
            Simulation->>Simulation: ChaosLevel += 0.005 * (1 + 3*0.2)
            Simulation->>Simulation: Damage buildings
            Note over Simulation: Random damage events:<br/>Cracks → Shatter → Fire → Collapse
            Simulation->>Simulation: Update particles (debris, smoke)
            Simulation->>Simulation: Sky → Doom mode (red)
        else No Breaking Changes
            Simulation->>Simulation: Buildings grow
            Simulation->>Simulation: Repair damage
            Simulation->>Simulation: Sky → Day/Night cycle
        end

        Simulation->>Simulation: Update seismograph
        Simulation->>Render: Render()
        Render-->>Model: Grid string
        Model-->>User: Display city + status
    end

    User->>Model: Press 'd' (Demo Mode)
    Model->>Simulation: Tick(severity=100.0)
    Note over Simulation: MAXIMUM CHAOS:<br/>All buildings collapse/burn
    Simulation-->>User: DOOM ENABLED
```

## State Machine: Building Damage Progression

```mermaid
stateDiagram-v2
    [*] --> Constructing: No breaking changes
    Constructing --> Growing: Height < Target
    Growing --> Complete: Height = Target
    Complete --> Constructing: Continue safe

    Complete --> Cracked: Breaking change (50% chance)
    Cracked --> Shattered: Severity increases
    Shattered --> OnFire: High severity
    OnFire --> Collapsing: Critical severity
    Collapsing --> Rubble: Continuous damage
    Rubble --> [*]

    note right of Cracked
        Visual: ↯ symbols
    end note

    note right of Shattered
        Visual: ✴ symbols
        Spawns: Glass debris (x particles)
    end note

    note right of OnFire
        Visual: & symbols
        Spawns: Smoke (~), Fire (&)
    end note

    note right of Collapsing
        Height decreases
        RubbleHeight increases
        Spawns: Explosions
        Spawns: Panicking citizens (웃)
    end note
```

## Chaos Level System

```
ChaosLevel: 0.0 → 1.0

Breaking Changes Present:
  ChaosLevel += 0.005 * (1.0 + (severity * 0.2))

  severity = 1 breaking change  → ramp = 0.006/frame
  severity = 5 breaking changes → ramp = 0.01/frame
  severity = 100 (Demo Mode)    → ramp = 0.105/frame

Safe State:
  ChaosLevel -= 0.01/frame (repair)

Effects by ChaosLevel:
  > 0.0  → Damage events possible
  > 0.3  → Sky darkens (doom top color)
  > 0.8  → Sky enters Doom Mode (eclipse)
  = 1.0  → Maximum destruction
```

## Sky System

```mermaid
graph LR
    subgraph "Normal Cycle"
        DAY[Day<br/>Light Blue]
        SUNSET[Sunset<br/>Gradient]
        NIGHT[Night<br/>Deep Blue]
    end

    subgraph "Doom Mode"
        DOOM[Eclipse<br/>Dark Brown/Red]
    end

    DAY -->|TimeOfDay 0→0.5| SUNSET
    SUNSET -->|TimeOfDay 0.5→1.0| NIGHT
    NIGHT -->|TimeOfDay 1.0→0| DAY

    DAY -.->|ChaosLevel > 0.8| DOOM
    NIGHT -.->|ChaosLevel > 0.8| DOOM
    DOOM -.->|ChaosLevel < 0.8| DAY
```

## Particle Physics

```
Particle Types:
  1. Glass Debris (x)
     - Spawn: Window shatter event
     - Physics: Gravity (fall down)
     - VelX: Random horizontal velocity
     - Life: 15 frames

  2. Fire (&)
     - Spawn: Building on fire
     - Physics: Buoyancy (rise up)
     - Color: Red (#FF3D00)
     - Life: 15-20 frames

  3. Smoke (~)
     - Spawn: Building on fire
     - Physics: Buoyancy (rise up)
     - Color: Grey (#90A4AE)
     - Life: 15 frames

  4. Rubble (#)
     - Spawn: Building collapse
     - Physics: Gravity (fall down)
     - Color: Dark grey (#37474F)
     - Life: Until hits ground

  5. Panicking Citizens (웃)
     - Spawn: Building collapse/fire
     - Physics: None (stay on ground)
     - VelX: Run left or right
     - Color: Red (#FF0000)
     - Life: 30 frames

Update Logic (every frame):
  - Life decreases by 1
  - X += VelX (horizontal movement)
  - Y += gravity (fall) or -buoyancy (rise)
  - Remove if Life = 0 or out of bounds
```

## Seismograph Display

```
┌─────────────────────┐
│   Seismograph       │
│                     │
│       ●             │ ← Peak activity (100)
│       │             │
│  ●    │    ●        │
│  │    │    │   ●    │
│  │  ● │ ●  │ ● │  ● │
│ _│__│_│_│__│_│_│__│_│ ← Baseline (0)
└─────────────────────┘

Data: [10, 35, 25, 80, 60, 45, 70, 55, 40, 15]
Width: 20 samples (rolling)
Height: 5 levels (0-100 scale)

Colors:
  Green (#00E676) → Safe state
  Red (#D50000)   → Doom mode

Intensity Calculation:
  baseShake = ChaosLevel * 80
  if breaking:
    impact = severity * 5
    shake = baseShake + random(20) + impact
    shake = min(shake, 100)
```

## View Modes

### City View (Default)
```
┌────────────────────────────────────────────┐
│  [Animated City Skyline]                   │
│                                            │
│   ▒⚬▒     ▒·▒       ▒⚬▒                   │
│   ▒⚬▒     ▒·▒       ▒↯▒    ← Cracked      │
│   ▒·▒     ▒⚬▒       ▒✴▒    ← Shattered    │
│   ▒⚬▒     ▒·▒       &&&    ← On fire      │
│   ▒·▒     ▒⚬▒       ###    ← Rubble       │
│ ______________________________             │
│                                            │
│              [Seismograph]                 │
│                                            │
│  STATUS: CRITICAL FAILURE (3 BREAKING)     │
│  Press [ENTER] to view report details      │
└────────────────────────────────────────────┘
```

### List View (Toggle with Enter/Tab)
```
┌────────────────────────────────────────────┐
│  Drift Guard - API Diff Report             │
│                                            │
│  [X] param:/pets:GET:q|query:required_a... │
│      Parameter became required: q          │
│                                            │
│  [X] resp:/pets:GET:200:field_removed:n... │
│      Response GET /pets 200: field rem...  │
│                                            │
│  [X] resp:/pets:GET:200:type_change:id     │
│      Response GET /pets 200: type chan...  │
│                                            │
│  [Filter: ]                                │
│  q: quit • /: filter                       │
└────────────────────────────────────────────┘
```

## Demo Mode Easter Egg

```
Normal Mode:
  User Input: d or D
  ↓
  demoMode = !demoMode
  ↓
  if demoMode:
    severity = 100.0 (force maximum)
    status = "DEMO MODE: DOOM ENABLED"
    background = Red (#D50000)
  ↓
  All buildings simultaneously:
    - Develop cracks
    - Shatter windows → Glass debris everywhere
    - Catch fire → Smoke and flames rise
    - Collapse → Rubble piles, explosions
    - Citizens panic and flee
  ↓
  Sky turns to Doom Mode (eclipse)
  Seismograph goes critical (red)
```

## Component Hierarchy

```
RenderTUI(report)
  └─ tea.NewProgram(model)
      └─ model
          ├─ list (Bubble Tea list component)
          │   ├─ items ([]Change)
          │   └─ delegate (list item renderer)
          │
          ├─ report (DiffReport)
          │   ├─ Changes []Change
          │   └─ Summary string
          │
          ├─ sim (Simulation)
          │   ├─ Buildings []Building
          │   │   ├─ X, Width, Height
          │   │   ├─ Damage flags
          │   │   └─ RubbleHeight
          │   │
          │   ├─ Particles []Particle
          │   │   ├─ X, Y, VelX
          │   │   ├─ Char, Style
          │   │   └─ Life
          │   │
          │   ├─ Seismo (Seismograph)
          │   │   ├─ Data []int (rolling buffer)
          │   │   └─ Intensity int (0-100)
          │   │
          │   └─ Sky
          │       ├─ TimeOfDay (0.0-1.0)
          │       └─ IsDoom bool
          │
          ├─ severity (float64)
          │   = count of breaking changes
          │
          ├─ showList (bool)
          │   Toggle: City View ↔ List View
          │
          └─ demoMode (bool)
              Secret: Force chaos level = 100
```

## Performance Characteristics

```
Frame Rate: 10 FPS (100ms per frame)
Typical Building Count: 15-20 buildings
Max Particles: ~50 active (auto-cleanup)

Update Cycle Time Budget:
  Tick:       <10ms  (physics simulation)
  Render:     <30ms  (grid string building)
  Display:    <60ms  (terminal update)
  Total:      <100ms (stays within frame budget)

Memory:
  Buildings: ~1KB (20 structs * 50 bytes)
  Particles: ~2KB (50 structs * 40 bytes)
  Grid:      ~100KB (80x40 strings)
  Total:     <1MB resident
```

## Integration Points

```go
// Entry Point
cmd/root.go:
  useTUI, _ := cmd.Flags().GetBool("tui")
  if useTUI {
    tui.RenderTUI(report)
  }

// Initialization
pkg/tui/model.go:
  func NewModel(report *models.DiffReport) model
  func (m model) Init() tea.Cmd

// Event Loop
pkg/tui/model.go:
  func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
  func (m model) View() string

// Physics Engine
pkg/tui/simulation.go:
  func NewSimulation(w, h int) *Simulation
  func (s *Simulation) Tick(severity float64)
  func (s *Simulation) Render() string

// Styling
pkg/tui/style.go:
  var styleWindowOn, styleWindowOff, styleBrick, ...
  var colorDayTop, colorNightTop, colorDoomTop, ...
```

---

**Architecture Type**: Event-driven TUI with real-time particle simulation
**Framework**: Bubble Tea (Elm Architecture pattern)
**Rendering**: String-based grid with Lipgloss styling
**Animation**: Tick-based (10 FPS)
**State Management**: Immutable updates via Elm pattern
**Easter Egg**: Demo Mode (chaos level override)
