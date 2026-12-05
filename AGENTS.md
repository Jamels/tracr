# Developing TRACR

- `design.md` governs terminal rendering and keyboard behavior. Keep semantic tokens centralized in `internal/tui/view.go`.
- `internal/diagnostics` measures and interprets, `internal/storage` owns SQLite, `internal/reports` renders exports, and `internal/cli`/`internal/tui` deliver the same engine.
- Use Go 1.27.4, Charm v2 modules, pure-Go SQLite and standard-library network primitives, except for pinned quic-go for HTTP/3. Run `go fmt ./...`, `go vet ./...`, `go test ./...`, `go test -race ./...`, `go build ./cmd/tracr` and `govulncheck ./...`.
- Automated tests must use local fixtures. Do not start outbound probes from the idle menu. Do not add trust bypasses, external telemetry or raw identifiers to default recordings and exports.
- Update the ASCII menu golden deliberately using `TRACR_UPDATE_GOLDEN=1 go test ./internal/tui -run TestMenuRenderAndResize`.
