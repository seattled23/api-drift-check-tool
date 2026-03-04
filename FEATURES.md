# api-drift-check - Complete Feature List

## Core Features

### ✅ API Drift Detection
- **Endpoint Removal** - Detects when endpoints are deleted
- **Parameter Tightening** - Detects when optional params become required
- **Response Type Changes** - Detects when field types change (e.g., integer → string)
- **Field Removals** - Detects when response fields are removed
- **New Endpoints** - Detects safe additions (new endpoints)
- **Parameter Relaxation** - Detects safe changes (required → optional)
- **Optional Parameters** - Detects safe additions

### ✅ Input Formats
- **Local Files** - YAML or JSON spec files
- **Remote URLs** - HTTP/HTTPS URLs to fetch specs
- **OpenAPI v3.0** - Full support
- **OpenAPI v3.1** - Full support

### ✅ Output Formats

#### 1. Text (Default)
```
API Drift Report
Summary: Found 3 changes
[X] param:/pets:GET:q|query:required_added - Parameter became required: q (in query)
[X] resp:/pets:GET:200:field_removed:name - Response GET /pets 200: field removed 'name'
[X] resp:/pets:GET:200:type_change:id - Response GET /pets 200: type changed at 'id' from 'integer' to 'string'

3 breaking change(s) detected
```
- Color-coded output (red for breaking, green for safe)
- Human-readable messages
- Change IDs for tracking

#### 2. JSON
```json
{
  "changes": [
    {
      "id": "param:/pets:GET:q|query:required_added",
      "path": "/pets",
      "level": 0,
      "message": "Parameter became required: q (in query)"
    }
  ],
  "summary": "Found 3 changes"
}
```
- Machine-readable format
- CI/CD integration friendly
- Parseable with jq, Python, etc.

#### 3. Interactive TUI (Terminal UI)
- Real-time animated city visualization
- Toggleable list view with filtering
- Keyboard-driven navigation
- See "TUI Features" below

### ✅ Exit Codes
- `0` - No breaking changes detected (safe to deploy)
- `1` - Breaking changes detected (CI should fail)

## CLI Commands

### Main Command
```bash
api-drift-check [old-spec-path] [new-spec-path] [flags]
```

### Flags
- `-f, --format string` - Output format: `text` (default) | `json`
- `-i, --tui` - Enable interactive TUI mode
- `-h, --help` - Show help

### Subcommands
- `version` - Print version information (Version, Commit, Date)
- `completion` - Generate shell autocompletion (bash, zsh, fish, PowerShell)
- `help` - Help for any command

## TUI Features (Interactive Mode)

### Activation
```bash
api-drift-check --tui spec-old.yaml spec-new.yaml
```

### Visual Elements

#### 1. City Simulation
- **Buildings** - Represent API endpoints
  - `⚬` Window lights (on)
  - `·` Window lights (off)
  - `▒` Building bricks
- **Damage States** (when breaking changes occur)
  - `↯` Structural cracks
  - `✴` Shattered windows
  - `&` Fire
  - `~` Smoke
  - `#` Rubble

#### 2. Dynamic Effects
- **Day/Night Cycle** - Sky color changes over time
- **Doom Mode** - Red/brown sky when critical (ChaosLevel > 0.8)
- **Building Growth** - Buildings grow during safe API changes
- **Building Destruction** - Buildings crack, shatter, burn, collapse during breaking changes
- **Particle Physics**:
  - Glass debris (falling)
  - Fire and smoke (rising)
  - Rubble (collapsing)
  - Panicking citizens (`웃` fleeing)

#### 3. Seismograph
- Real-time "API earthquake" intensity meter
- Green when safe, red when critical
- Rolling buffer showing last 20 data points
- Scales 0-100 based on breaking change severity

#### 4. Status Overlay
- `STATUS: SAFE` (green) - No breaking changes
- `STATUS: CRITICAL FAILURE (N BREAKING)` (red) - Breaking changes detected
- `DEMO MODE: DOOM ENABLED` (red) - Easter egg activated

### Keyboard Controls
- `q` or `Ctrl+C` - Quit TUI
- `Enter` or `Tab` - Toggle between City View and List View
  - **City View**: Animated simulation with visual effects
  - **List View**: Traditional change report with filtering
- `d` or `D` - 🎮 **DEMO MODE** (Easter Egg - see below)

### View Modes

#### City View (Default)
- Full-screen animated city skyline
- Real-time damage visualization
- Seismograph in bottom-right corner
- Status bar at bottom
- Help text overlay

#### List View
- Traditional change report
- Bubble Tea list component
- Filterable/searchable
- Arrow key navigation
- Color-coded severity

## 🎮 Easter Eggs

### 1. Demo Mode (Undocumented)

**Activation**: Press `d` or `D` while in TUI mode

**What It Does**:
- **Forces maximum chaos level (100.0)** regardless of actual breaking changes
- Overrides the real severity count
- Status changes to: `"DEMO MODE: DOOM ENABLED"` (red background)
- Sky immediately turns to doom mode (eclipse/fire colors)

**Visual Effects**:
- **All buildings simultaneously**:
  - Develop structural cracks (`↯`)
  - Shatter all windows (`✴`) with flying glass debris
  - Catch fire (`&`) with rising smoke (`~`)
  - Start collapsing into rubble (`#`)
- **Particles everywhere**:
  - Glass shards falling
  - Fire and smoke rising
  - Explosions at collapse points
  - Panicking citizens (`웃`) running in random directions
- **Seismograph goes critical** (red instead of green)
- **Sky turns to fire** (dark brown/red gradient)

**Purpose**:
- Demonstrates full destruction simulation capabilities
- Shows what 100 breaking changes would look like
- Fun demo for presentations
- No need to create a spec with actual 100 breaking changes

**Toggle**: Press `d` again to disable and return to normal severity

### 2. GUI Package (Removed)

**Status**: Not accessible (intentionally disabled)

**What Was There**:
- HTML interface at `pkg/gui/index.html`
- File upload support
- URL input fields
- Web-based diff viewing

**Why Removed**:
```go
// cmd/gui.go:
// GUI command removed to keep project strictly CLI-only.
// If a web UI is required, implement in a separate project.
```

## Developer Features

### Build System (Makefile)
```bash
make build    # Compile to bin/api-drift-check
make install  # Install to GOPATH/bin
make test     # Run test suite
make fmt      # Format code with gofmt
make vet      # Run go vet
make lint     # Run golangci-lint (auto-installs if missing)
make check    # Run all checks (fmt, vet, test, lint)
make release  # Create release with goreleaser
make clean    # Remove build artifacts
```

### Test Coverage
- **pkg/differ** - Core comparison logic (endpoint removal, param tightening, type changes)
- **pkg/loader** - File and URL loading
- **pkg/reporter** - Console output formatting
- **pkg/tui** - TUI model, simulation physics, rendering

**Total**: 14+ test cases across 4 packages

### Code Quality
- **Lines of Code**: 1,718 (Go)
- **Files**: 17 Go files
- **Linter**: golangci-lint configured
- **Formatter**: gofmt standard

## Technical Architecture

### Dependencies
- `github.com/spf13/cobra` - CLI framework
- `github.com/getkin/kin-openapi` - OpenAPI v3 parsing
- `github.com/fatih/color` - Terminal colors
- `github.com/charmbracelet/bubbletea` - TUI framework (Elm Architecture)
- `github.com/charmbracelet/lipgloss` - Terminal styling
- `github.com/charmbracelet/bubbles` - TUI components (list, etc.)

### Package Structure
```
cmd/
  api-drift-check/main.go - Binary entry point
  root.go                 - Cobra root command
  gui.go                  - Stub (GUI removed)

pkg/
  differ/                 - Core comparison logic
    differ.go             - Compare() function
    *_test.go             - Test cases
  loader/                 - Spec loading
    loader.go             - LoadSpec() (file + URL)
    *_test.go             - Test cases
  reporter/               - Output formatting
    console.go            - PrintReport(), PrintReportJSON()
    *_test.go             - Test cases
  tui/                    - Terminal UI
    model.go              - Bubble Tea model (event loop)
    simulation.go         - City physics engine
    style.go              - Lipgloss styles
    *_test.go             - Test cases
  gui/                    - Web UI (not wired)
    index.html            - HTML template

internal/
  models/                 - Data structures
    diff.go               - DiffReport, Change

examples/
  spec-old.yaml           - Example old spec
  spec-new.yaml           - Example new spec (3 breaking changes)
```

### Simulation Engine (TUI)

**Frame Rate**: 10 FPS (100ms per tick)

**Chaos Level System**:
- Range: 0.0 (safe) to 1.0 (maximum destruction)
- Increases when breaking changes present
- Decreases when safe (repair mode)
- Triggers damage events probabilistically
- Controls sky color and seismograph intensity

**Damage Progression**:
1. **Cracks** (low severity, 50% chance)
2. **Shattered Windows** (medium, 30% chance + chaos)
3. **Fire** (high, 10% chance + chaos)
4. **Collapse** (critical, chaos-based)

**Particle System**:
- Glass debris (gravity, falls down)
- Fire (buoyancy, rises up)
- Smoke (buoyancy, rises up)
- Rubble (gravity, falls down)
- Citizens (ground-level, run left/right)

**Sky States**:
- Day (light blue)
- Night (deep blue)
- Doom (dark brown/red, when ChaosLevel > 0.8 or Demo Mode)

## Use Cases

### 1. CI/CD Integration
```yaml
# GitHub Actions example
- name: Check API Drift
  run: |
    api-drift-check --format=json \
      https://api.example.com/v1/openapi.yaml \
      https://api.example.com/v2/openapi.yaml \
      > drift-report.json

    # Exit code 1 will fail the build if breaking changes found
```

### 2. Pre-Release Validation
```bash
# Compare production spec against release candidate
api-drift-check \
  https://api.prod.example.com/openapi.yaml \
  ./openapi-v2.yaml
```

### 3. Development Workflow
```bash
# Quick visual check during development
api-drift-check --tui spec-v1.yaml spec-v2.yaml
```

### 4. Documentation / Presentations
```bash
# Demo mode for showcasing tool capabilities
api-drift-check --tui spec-old.yaml spec-new.yaml
# Then press 'd' for dramatic effect
```

### 5. Automated Reporting
```bash
# Generate JSON report for storage/analysis
api-drift-check --format=json old.yaml new.yaml | \
  jq '.changes[] | select(.level == 0)' | \
  wc -l  # Count breaking changes
```

## Limitations (As Documented)

### What It Does NOT Do
- ❌ Swagger 2.0 support (OpenAPI v3 only)
- ❌ GraphQL schema comparison
- ❌ gRPC proto comparison
- ❌ Runtime traffic analysis
- ❌ Proxy/middleware integration
- ❌ Log file analysis
- ❌ Auto-discovery of API endpoints
- ❌ Heuristic matching (strict deterministic only)
- ❌ Auto-remediation or fixes
- ❌ Web GUI (removed, CLI-only)

### What It DOES Do
- ✅ Static OpenAPI v3 spec comparison
- ✅ Deterministic breaking change detection
- ✅ Local file and remote URL support
- ✅ JSON output for automation
- ✅ Interactive TUI visualization
- ✅ Exit codes for CI/CD
- ✅ Comprehensive test coverage

---

**Last Updated**: 2026-03-03
**Version**: dev (68ac5bd)
**Status**: Production Ready ✅
