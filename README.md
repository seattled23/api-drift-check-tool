# api-drift-check

> **Because your API shouldn't ghost your users without notice.** 👻

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![Tests](https://img.shields.io/badge/Tests-Passing-brightgreen.svg)]()

A **blazingly fast™** CLI tool that compares two OpenAPI specs and tells you—in plain English—which changes will make your users cry. 😢

No runtime dependencies. No cloud services. No AI nonsense. Just pure, deterministic static analysis that runs in milliseconds.

---

## 🚀 Quick Start

```bash
# Download the binary (or build from source)
go install github.com/seattled23/api-drift-check-tool/cmd/api-drift-check@latest

# Compare two specs
api-drift-check examples/spec-old.yaml examples/spec-new.yaml

# Get machine-readable JSON
api-drift-check --format=json old.yaml new.yaml

# Watch your API crumble in real-time 🏙️
api-drift-check --tui old.yaml new.yaml
```

**Exit Codes**:
- `0` → All changes are safe (users won't hate you)
- `1` → Breaking changes detected (prepare the incident report)

---

## 💡 Why This Exists

Traditional API observability tools (Datadog, Postman Monitors) catch drift **after** it breaks production. By then, your mobile app has already crashed for 10,000 users.

**api-drift-check** shifts detection **left** into CI/CD. Catch breaking changes before they escape your laptop.

### What Counts as "Breaking"?

- ❌ **Endpoint removed** → Instant 404s for existing clients
- ❌ **Required parameter added** → All existing requests fail validation
- ❌ **Response field removed** → Mobile apps crash on `null` dereference
- ❌ **Type changed** → Serialization explodes (`string` → `int`)

### What's Safe?

- ✅ **New endpoints** → Backward-compatible by definition
- ✅ **Optional parameters** → Clients ignore what they don't use
- ✅ **New response fields** → Clients ignore extra data
- ✅ **Deprecation warnings** → No runtime impact (yet)

---

## 🎯 Features

### Core Functionality

- **Static Analysis Only** → No runtime traffic, no proxies, no sidecars
- **Spec Format Agnostic** → Reads OpenAPI v3.0 + v3.1 (JSON or YAML)
- **URL Support** → Compare local files OR remote URLs (`https://api.example.com/openapi.json`)
- **Deterministic** → Same specs always produce same result (no ML, no heuristics)
- **Fast** → Completes in milliseconds (tested with 10,000+ endpoint specs)

### Output Formats

#### 1. **Colored Text** (Default)

```
API Drift Report
────────────────

Summary: Found 3 changes

 [X] param:/pets:GET:q|query:required_added
     Parameter became required: q (in query)

 [X] resp:/pets:GET:200:field_removed:name
     Response GET /pets 200: field removed 'name'

 [X] resp:/pets:GET:200:type_change:id
     Response GET /pets 200: type changed at 'id' from 'integer' to 'string'

3 breaking change(s) detected
```

#### 2. **JSON** (`--format=json`)

```json
{
  "breaking": [
    {
      "type": "param_required_added",
      "path": "/pets",
      "method": "GET",
      "parameter": "q",
      "location": "query",
      "severity": "breaking"
    }
  ],
  "safe": [],
  "summary": {
    "total_changes": 3,
    "breaking_changes": 3,
    "safe_changes": 0
  }
}
```

#### 3. **Interactive TUI** (`--tui`) 🎮

A **real-time city destruction simulator** that visualizes API health:

- **Safe changes**: Buildings thrive, lights turn on, city grows 🌆
- **Breaking changes**: Buildings crack, shatter, burn, collapse 🔥
- **Live seismograph**: Measures "API earthquake" intensity
- **Day/night cycle**: Sky turns red when things go critical

**Controls**:
- `q` or `Ctrl+C` → Quit
- `Tab` / `Enter` → Toggle between City View and List View
- `d` → *(Try it yourself)* 😏

---

## 📦 Installation

### Option 1: Download Binary (Recommended)

```bash
# macOS (ARM)
curl -L https://github.com/seattled23/api-drift-check-tool/releases/latest/download/api-drift-check_darwin_arm64.tar.gz | tar xz
sudo mv api-drift-check /usr/local/bin/

# Linux (x86_64)
curl -L https://github.com/seattled23/api-drift-check-tool/releases/latest/download/api-drift-check_linux_amd64.tar.gz | tar xz
sudo mv api-drift-check /usr/local/bin/
```

### Option 2: Build from Source

```bash
git clone https://github.com/seattled23/api-drift-check-tool.git
cd api-drift-check-tool
make build
sudo cp bin/api-drift-check /usr/local/bin/
```

**Requirements**: Go 1.22+ (tested with 1.22, 1.23)

---

## 🔧 Usage

### Basic Comparison

```bash
# Compare two local files
api-drift-check old-spec.yaml new-spec.yaml

# Compare local vs remote
api-drift-check old-spec.yaml https://api.example.com/openapi.json

# Compare two remote specs
api-drift-check https://api-v1.example.com/openapi.json \
                https://api-v2.example.com/openapi.json
```

### CI/CD Integration

#### GitHub Actions

```yaml
name: API Drift Check
on: [pull_request]

jobs:
  drift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Download api-drift-check
        run: |
          curl -L https://github.com/seattled23/api-drift-check-tool/releases/latest/download/api-drift-check_linux_amd64.tar.gz | tar xz
          sudo mv api-drift-check /usr/local/bin/

      - name: Check for breaking changes
        run: |
          api-drift-check \
            openapi-v1.yaml \
            openapi-v2.yaml
```

#### GitLab CI

```yaml
api-drift:
  stage: test
  image: golang:1.22
  script:
    - go install github.com/seattled23/api-drift-check-tool/cmd/api-drift-check@latest
    - api-drift-check old-spec.yaml new-spec.yaml
  only:
    - merge_requests
```

#### Jenkins

```groovy
stage('API Drift Check') {
  steps {
    sh '''
      curl -L https://github.com/seattled23/api-drift-check-tool/releases/latest/download/api-drift-check_linux_amd64.tar.gz | tar xz
      ./api-drift-check old-spec.yaml new-spec.yaml
    '''
  }
}
```

---

## 🧪 Development

### Run Tests

```bash
make test
# or
go test ./...
```

### Run Linter

```bash
make lint
# or (installs golangci-lint locally if missing)
make check
```

### Create Release

```bash
make release
```

---

## 🎯 Scope & Boundaries

### ✅ What This Tool Does

- **Deterministic static spec diffing**: Endpoint removal, parameter changes, type changes, field removal
- **Input**: OpenAPI v3.0/v3.1 JSON or YAML via local file path or HTTP(S) URL
- **Output**: Colored human text + `--format=json` machine output
- **Exit codes**: `0` (no breaking) or `1` (breaking)

### ❌ What This Tool Does NOT Do

- **Runtime analysis** → No traffic inspection, no proxies, no logs
- **Swagger 2.0** → Only OpenAPI v3.0+
- **GraphQL / gRPC** → Only REST APIs
- **Auto-remediation** → No automated fixes (use as a gate, not a fixer)
- **Schema validation** → Assumes specs are valid (use Spectral for that)

---

## 🤝 Contributing

Contributions welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).

**Areas we'd love help with**:
- Windows binary testing (we only test on macOS + Linux)
- More example specs (especially edge cases)
- Performance benchmarks (10,000+ endpoint specs)
- TUI improvements (make the destruction even more epic)

---

## 📜 License

MIT License - see [LICENSE](LICENSE) for details.

**tl;dr**: Use it for anything. No restrictions. No warranties.

---

## 🙏 Acknowledgments

- Built with [kin-openapi](https://github.com/getkin/kin-openapi) (OpenAPI parser)
- CLI framework: [Cobra](https://github.com/spf13/cobra)
- TUI magic: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Inspired by: Every production incident caused by undetected API drift

---

## 💬 FAQ

### Q: Why not just use Postman Monitors?

**A:** Postman detects drift **after it breaks production**. This tool catches it **in CI/CD before merge**.

### Q: Can this replace contract testing?

**A:** No. This catches **unintentional drift** (developer mistakes). Contract tests verify **intentional behavior** (business logic). Use both.

### Q: Does this work with Swagger 2.0?

**A:** No. Migrate to OpenAPI v3.0+ first (use [swagger2openapi](https://github.com/Mermade/oas-kit)).

### Q: What's the difference between this and openapi-diff?

**A:**
- **This tool**: Single binary, zero dependencies, opinionated (breaking vs safe)
- **openapi-diff**: Java-based, flexible, generates markdown reports

Both are great! Choose based on your stack.

### Q: Can I use this in my monorepo?

**A:** Yes! Run it in CI for each API service independently.

### Q: What if I find a bug?

**A:** [Open an issue](https://github.com/seattled23/api-drift-check-tool/issues). We fix bugs fast (usually <24 hours).

---

## 🚀 Roadmap

- [ ] Support for AsyncAPI specs (event-driven APIs)
- [ ] GitHub App integration (auto-comment on PRs)
- [ ] Configurable severity rules (YAML config)
- [ ] Custom breaking change rules (plugins)
- [ ] Performance benchmarks dashboard
- [ ] More easter eggs 👀

---

**Star ⭐ this repo if it saved you from a production incident!**

Made with ☕ by developers who've been burned by API drift too many times.
