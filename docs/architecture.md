# Architecture and platform behavior

## Repository layout

| Path | Responsibility |
| --- | --- |
| `cmd/tracr` | Entry point and signal handling |
| `internal/cli` | Direct non-interactive commands (`trace`, `survey`, `diagnose`, `cert`, `profile`, `sessions`, `export`, `compare`, `doctor`) |
| `internal/tui` | Bubble Tea v2 / Lip Gloss v2 terminal interface and centralized theme tokens (`view.go`) |
| `internal/diagnostics` | Measurement engine, target/profile validation, local network inspection and deterministic interpretation |
| `internal/reports` | Redacted Markdown/JSON report serialization and session comparison |
| `internal/storage` | Pure-Go SQLite persistence (`modernc.org/sqlite`), retention pruning and safe file creation |
| `testdata` | Example survey/application profiles and PTY integration script |

## Measurement principles

- **No silent fallbacks:** HTTP tests send a single `HEAD` request without following redirects, sending cookies, or authenticating. If an unsupported proxy or macOS PAC configuration is active, checks stop cleanly rather than bypassing the proxy.
- **Evidence separate from interpretation:** Every probe records its observation, measurement source (`System resolver`, `TCP connect`, `Go TLS verifier`, `HTTP response`, `QUIC/HTTP/3`), elapsed duration, and measurement limitations.
- **No fabricated data:** Unobserved timings are omitted (`—` in the UI, omitted `duration_ns` in JSON), never zero.
- **Safe comparison:** Comparisons require matching targets, mode, platform, timeout and protocols. Survey comparisons compare normalized outcomes across networks; trace comparisons flag differing routes or proxy paths as incomparable unless validated certificate chains show differing issuers between direct and proxied routes.

## Platform capabilities

| Capability | Linux | macOS |
| --- | --- | --- |
| DNS, TCP, TLS, HTTP, HTTP/3, SQLite | Shared Go implementation | Shared Go implementation |
| Active interfaces | Go `net.Interfaces` | Go `net.Interfaces` |
| Default route | `ip route show default` | `/sbin/route -n get default` |
| Observed Wi-Fi SSID | `nmcli` or `iwgetid` | `networksetup` or `ipconfig` (when permitted) |
| Resolver configuration | `/etc/resolv.conf` | `scutil --dns` |
| Proxy support | `HTTP_PROXY` / `HTTPS_PROXY` env vars | Env vars respected; active native/PAC macOS proxies detected and marked unsupported |

## Troubleshooting

- **TLS validation failed:** Check the target hostname, system clock, and OS trust store. TRACR does not disable certificate verification.
- **Configured route unavailable:** Native PAC, `ALL_PROXY`, SOCKS, and authenticated proxies are unsupported and will not fall back directly.
- **Export file already exists:** TRACR never overwrites existing files. Move the existing file or use `tracr export <id> --output <new-path>`.
- **Clipped output or broken glyphs:** TRACR is designed for at least `80 × 24` terminals (minimum `48 × 16`). Pass `--no-color --ascii` on minimal terminals.
