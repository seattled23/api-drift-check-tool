# Contributing

Thanks for contributing to api-drift-check. This project aims to be a small, single-binary CLI.

Development
- Install Go 1.22+.
- Run tests: `go test ./...` or `make test`.
- Format: `gofmt -w .`

Releases
- We use goreleaser for building releases. To create a release locally: `goreleaser --snapshot --rm-dist`.

CI
- GitHub Actions runs tests and `golangci-lint` on push/PR.
