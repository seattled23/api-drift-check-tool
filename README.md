# api-drift-check

`api-drift-check` is a lightweight, single-binary CLI that performs purely static comparisons of two OpenAPI (v3) specification files to detect API drift. It is intentionally focused on deterministic, static analysis — it does not inspect runtime traffic, proxies, or logs.

Key behaviours
- Detect breaking changes (endpoint removal, parameter tightening, response type changes, field removals).
- Detect safe changes (new endpoints, parameter relaxations, optional parameter additions).
- Outputs human-friendly colored text and optional JSON output for automation.

Quick start

Build from source (local):

```bash
make build
./bin/api-drift-check examples/spec-old.yaml examples/spec-new.yaml
```

Install to your Go bin (with embedded version metadata):

```bash
make install
```

Usage examples

- Run and show colored report:

```bash
api-drift-check examples/spec-old.yaml examples/spec-new.yaml
```

- Run and produce machine-readable JSON:

```bash
api-drift-check --format=json examples/spec-old.yaml examples/spec-new.yaml
```

Developer helper commands

- Format the code: `make fmt`
- Run vet: `make vet`
- Run tests: `make test`
- Run lint (installs `golangci-lint` locally if missing): `make lint`
- Run checks (fmt, vet, test, lint): `make check`
- Create a release (requires `goreleaser` and repo creds): `make release`

Exit codes
- `0`: no breaking changes
- `1`: breaking changes found

Scope & boundaries
- INPUT: Accepts OpenAPI v3.0/v3.1 JSON or YAML via local file path or HTTP(S) URL. No Swagger 2.0, GraphQL, gRPC, or auto-discovery.
- LOGIC: Deterministic static spec diffing only: endpoint removal, new required parameters, response type changes, and field removals. No runtime analysis, heuristic matching, or remediation.
- OUTPUT: Colored human text + `--format=json` machine output. Exit codes are strictly `0` (no breaking) or `1` (breaking).

See [CONTRIBUTING.md](CONTRIBUTING.md) for development and release guidance.
