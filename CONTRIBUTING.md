# Contributing

Install the Go version listed in `go.mod`, then verify changes locally with:

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/tracr
govulncheck ./...
```

If you change the main menu layout, update the ASCII golden test intentionally with:

```sh
TRACR_UPDATE_GOLDEN=1 go test ./internal/tui -run TestMenuRenderAndResize
```

## Guidelines

- Use local fixtures (`httptest`, loopback sockets, injected resolvers) for automated networking tests and `tracr demo` for public screenshots.
- Keep semantic theme tokens centralized in `internal/tui/view.go`, follow [design.md](design.md), and test across `80 × 24` through `160 × 50` terminal sizes.
- Include observation, measurement source, and limitations with diagnostic evidence; never bypass TLS verification or add telemetry/raw identifiers to default recordings and exports.
- Discuss new external network behavior, storage changes, or dependencies in an issue before implementing them.
