# TRACR

Interactive network diagnostics for macOS and Linux. Trace connection stages, inspect TLS certificates, survey network restrictions across authorized endpoints, and export redacted reports from your terminal.

| | |
| --- | --- |
| ![TRACR main menu grouped into Diagnostics and History & settings](docs/screenshots/menu.png)<br>**Main menu** | ![Network survey table with semantic outcomes and selected-row detail](docs/screenshots/survey.png)<br>**Network survey** |
| ![Trace connection result showing DNS, TCP, TLS PASS and HTTP DENIED 403](docs/screenshots/trace.png)<br>**Connection trace** | ![Evidence detail showing HTTP 403 observation, source and limitations](docs/screenshots/evidence.png)<br>**Evidence detail** |

## Quick start

Build from source with [Go 1.27.4 or later](https://go.dev/dl/):

```sh
go build -o tracr ./cmd/tracr
./tracr demo   # explore offline sample recordings first
./tracr        # live terminal interface (starts idle; sends nothing until confirmed)
```

To install on your `PATH`, run `go install ./cmd/tracr`. Prebuilt archives and checksums are published on [GitHub Releases](https://github.com/Jamels/tracr/releases) when tagged.

## Interactive modes

| Key | Mode | What it does |
| --- | --- | --- |
| `1` | **Network survey** | Run protocol checks (`dns`, `https`, `http3`, `tls_validation`, `proxy`, `ipv4`/`ipv6`, `websocket`) from the default set or a JSON profile. |
| `2` | **Trace connection** | Step through DNS, TCP, TLS trust and HTTP `HEAD` for a single target. |
| `3` | **Diagnose network** | Inspect local interfaces, default route, resolvers and proxy environment, then trace a target. |
| `4` | **Inspect certificate** | Check presented TLS certificate chain, trust, hostname match, protocol/ALPN and expiry. |
| `5` | **Test profile** | Check every endpoint defined in a local v1 application profile JSON. |
| `6` | **Saved reports** | Open, compare (`C`), export (`E`), rename (`R`), label networks (`N`), or delete (`D`) recordings. |
| `7` | **Settings** | Set default target, stage timeout, local storage redaction, theme and retention. |

Press `?` on any screen for contextual shortcuts, `Esc` to go back or cancel an active probe, `0` to return to the menu or exit, and `Ctrl+C` to exit safely.

## Direct CLI usage

Direct commands emit redacted JSON to stdout without entering the alternate screen:

```sh
./tracr doctor
./tracr survey --profile ./testdata/network-policy.survey.json
./tracr trace https://example.com/health
./tracr diagnose https://example.com/health
./tracr cert https://example.com
./tracr profile run ./testdata/self-hosted.profile.json
./tracr sessions list
./tracr export SESSION_ID --format markdown --output report.md
./tracr compare BASELINE_ID OTHER_ID --format markdown
```

Launch options: `--theme grid|light|mono|auto`, `--no-color`, `--ascii`.  
Exit codes: `0` usable result · `1` usage or local error · `2` failed, denied, timed-out, inconclusive or non-available check · `130` interrupted run.

## Privacy and boundaries

- **Explicit scope:** nothing leaves your machine from the main menu or before you confirm the listed targets and checks.
- **Strict verification:** TLS trust is never bypassed, redirects and auth are never followed, and proxy/PAC routes that cannot be used are reported as unsupported rather than bypassed directly.
- **Redacted by default:** local recordings and exports replace destinations with numbered endpoints (`Endpoint 01`) and omit IPs, certificate identities and network names unless configured otherwise. See [PRIVACY.md](PRIVACY.md).

Only run diagnostics against networks and destinations you are authorized to test.

## Documentation

- [Survey & application profiles](docs/profiles.md) — v1 JSON profile schema, supported tests and outcome definitions
- [Report schema](docs/report-schema.md) — Markdown and JSON v1 export fields and sample reports
- [Architecture & platform limits](docs/architecture.md) — package layout, Linux/macOS capability matrix and troubleshooting
- [Privacy](PRIVACY.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Releasing](docs/releasing.md) · [MIT license](LICENSE)
