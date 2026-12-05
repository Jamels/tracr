# Verification

## Native macOS follow-up

The separate verifier ran the first readiness patch on macOS 26.6.2 arm64. Build and Go tests passed; the verifier exercised all eight menu workflows, resizing, cancellation and redaction. It reproduced four issues addressed in the updated patch: repeat selection after Esc, Survey reporting TCP refusal as explicit denial, matched expected HTTP 500 failing an application run, and zero-value TLS metadata. The updated patch still needs its native macOS rerun. The Ethernet-only VM showed the default-route interface and gateway, with the network name unavailable; actual Wi-Fi lookup remains unverified.

## v0.1.0 readiness rerun

Native Linux amd64, Go 1.27.4: `go fmt ./...`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `go build ./cmd/tracr` exited 0. `govulncheck ./...` reported **0 vulnerabilities affecting called symbols, 0 in imported packages, and 12 in required modules that the scan found were not called**.

```text
PASS: alternate-screen entry/restore, arrow and number navigation, scope gate, live DNS/TCP/HTTP 403, evidence, Markdown, resize, cancel, Ctrl+C and persisted partial.
PASS: survey profile scope gate, live HTTP denial, row evidence, repeat scope and redacted JSON.
PASS: invalid profile stays in terminal; restarted Saved reports allows a local network name without exporting it.
PASS: QUIC socket buffer warnings do not overwrite the survey TUI.
```

The PTY command was `python testdata/verify_pty.py /home/ubuntu/tracr-readiness` against a native Linux binary. The refreshed [main](screenshots/main.png), [scope](screenshots/survey-scope.png), and [result](screenshots/survey-results.png) images show Konsole rendering of the offline demo; they are not live network captures.

### Controlled lab

- `go test -v ./internal/diagnostics ./internal/reports`: a loopback resolver sent real DNS replies for a sinkhole address and NXDOMAIN, and a closed loopback TCP port refused the connection. TLS fixtures covered untrusted chains, expired certificates and hostname mismatch; an HTTPS proxy offering HTTP/2 received HTTP/1.1 CONNECT and returned 407. Local QUIC fixtures exercised real HTTP/3 and silent UDP.
- Native `tracr survey --profile drop.json` in an unprivileged isolated user/network namespace (`unshare -Urn`): brought up only loopback and used `iptables -A OUTPUT -o lo -p tcp --dport 39451 -j DROP`. The two authorized IPv4 checks reported `timed out / Probe timed out` on 39451 and `unreachable / Connection refused` on 39452, both from TCP connect. The DROP counter showed 1 packet (60 bytes). No host firewall changes were made.
- Comparison tests confirm that compatible survey outcomes can change across recordings; a changed issuer is only called possible TLS interception when retained evidence shows two validated, matching-target observations on different direct and proxy routes. A synthetic comparison exercises this rule; no production interception or managed PAC deployment was tested.

### Release checks

- `go-licenses check ./cmd/tracr` and `go-licenses report ./cmd/tracr` (v2.0.1) succeeded on Linux amd64: 20 MIT, 14 BSD-3-Clause, and 1 Apache-2.0 library entries. The tool warns it cannot inspect assembly for further dependencies. Review redistribution notices before publication.
- `gitleaks git --redact=100 --log-opts='--all' .` and `gitleaks dir --redact=100 .` (v8.30.0) found no leaks in reachable local history and the working tree; this is a pattern scan, not a guarantee.
- `goreleaser check` (v2.12.7) reported `1 configuration file(s) validated`, with a deprecation notice for the requested `brews` format. Release and formula uploads remain disabled. No tap was created.
- Cross-builds succeeded for Darwin amd64/arm64 and Linux arm64. The updated patch has not been run through remote CI.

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

- Native macOS runtime of the updated patch, Linux arm64 runtime, managed proxy/PAC configurations and physical network behavior have not been verified.
- HTTP HEAD is not a browser emulation. There is no generic captive-portal verdict without a known expected response; reports identify unexpected profile responses without attributing their cause.
- Native system proxy/PAC routing and authenticated proxies are not implemented. Linux desktop-specific proxy configuration is not observed. Authorized loopback and controlled fixture behavior were verified; no external endpoint was probed as part of automated tests.
- No release, tag, package or external deployment was published.
