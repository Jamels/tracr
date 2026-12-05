# Verification

## Automated and native Linux

Go 1.27.4 on Ubuntu/Linux x86-64, kernel 6.8.0-1060-aws. Ran:

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/tracr
govulncheck ./...
python testdata/verify_pty.py ./tracr  # Python with pexpect
```

All commands completed successfully. Govulncheck reported `No vulnerabilities found.` Direct local fixtures cover HTTP semantics, TLS validation and failure cases, cancellation, unavailable measurements, privacy, comparison and SQLite. The PTY check verified terminal restoration, arrow/number navigation, explicit scope, live system DNS/TCP/HTTP 403, evidence, Markdown, resize, Escape cancellation and a persisted partial recording. Konsole captures show both synthetic fixtures and an authorized loopback request with a deliberately slow fixture.

The survey PTY run also verified scope gating, an HTTP denial, row detail, repeat scope and redacted JSON. Separate Go fixtures exercise a verified loopback QUIC/HTTP/3 server, a silent UDP sink, cancellation, a WebSocket Upgrade and an IPv6 loopback listener.

Pure-Go builds (`GOOS=… GOARCH=… CGO_ENABLED=0 go build -trimpath ./cmd/tracr`) also completed for Darwin arm64/amd64 and Linux arm64. Those are compilation checks, not native runtime claims. Mac network and terminal behavior still need native verification. The CI workflow requests a native macOS test runner.

## Terminal views

| Screen | Capture |
| --- | --- |
| Main and target | [Main](screenshots/main.png), [Target](screenshots/target.png), [Scope](screenshots/scope.png) |
| Network Policy Survey demo | [Scope](screenshots/survey-scope.png), [Results](screenshots/survey-results.png) |
| Real loopback | [Active](screenshots/running.png), [Result](screenshots/loopback-result.png) |
| Demo outcomes and evidence | [Success](screenshots/result-pass.png), [Denial](screenshots/result-denied.png), [HTTP evidence](screenshots/evidence.png), [Certificate](screenshots/certificate.png) |
| Reports and comparison | [Reports](screenshots/saved.png), [Comparison](screenshots/comparison.png), [Empty](screenshots/empty.png), [Error](screenshots/error.png) |
| Alternate themes and compact mode | [Light](screenshots/light.png), [Light reports](screenshots/light-reports.png), [Monochrome ASCII](screenshots/mono.png), [Resize guidance](screenshots/compact.png) |

Screenshots are actual Linux terminal captures, not mockups. The visual review covered selected states at 80×24, 100×30 and a larger light-theme terminal. The automated view test covers 80×24, 100×30, 120×40, 160×50 and a too-small terminal with long CJK, combining marks, emoji and control characters. A PTY run verified 16- and 256-color SGR selection and no SGR under `TERM=dumb`. A complete manual visual sweep of every state at every size has not been performed.

## Performance

Reference: Linux x86-64 VM (4 logical CPUs, Intel Xeon), live TUI, 80×24 PTY, no color. Time from spawning to the first main-menu item on five launches: **31.6, 28.0, 30.7, 26.8 and 27.3 ms**, median **28.0 ms** (first launch created a fresh data directory). From Linux `/proc`: **15,620 KiB** resident at the idle menu and **no CPU ticks observed** over **10.05 s** (0.00% at scheduler tick resolution). This is not a benchmark of large databases or other platforms.

## Remaining limits

- Native macOS and Linux arm64 runtime, managed proxy/PAC configurations and physical network behavior have not been verified.
- HTTP HEAD is not a browser emulation. There is no generic captive-portal verdict without a known expected response; reports identify unexpected profile responses without attributing their cause.
- Native system proxy/PAC routing and authenticated proxies are not implemented. Linux desktop-specific proxy configuration is not observed. Authorized loopback and controlled fixture behavior were verified; no external endpoint was probed as part of automated tests.
- No release, tag, package or external deployment was published.
