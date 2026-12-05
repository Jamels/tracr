# TRACR

Interactive network diagnostics for macOS and Linux. Survey observed network restrictions across authorized destinations, inspect the evidence, save a baseline and export a report without leaving the terminal.

Captured natively in Apple Terminal on macOS 26.6.2 (arm64) using local diagnostic fixtures. Identifying values are redacted in the images.

| | |
| --- | --- |
| ![Numbered TRACR main menu with Network Policy Survey selected](docs/screenshots/macos-menu.png)<br>**Main menu** | ![Network Policy Survey results with outcomes, evidence and interpretations](docs/screenshots/macos-survey.png)<br>**Network Policy Survey** |
| ![Diagnose network results for a local HTTP fixture](docs/screenshots/macos-diagnose.png)<br>**Network diagnosis** | ![Survey evidence showing a refused TCP connection classified as unreachable](docs/screenshots/macos-closed-port.png)<br>**Closed-port evidence** |
| ![Certificate evidence showing a trust failure and no negotiated TLS protocol](docs/screenshots/macos-certificate.png)<br>**TLS failure evidence** | ![TRACR main menu in an 80-column by 24-row terminal](docs/screenshots/macos-menu-80x24.png)<br>**Menu at 80 × 24** |

## Try TRACR

Install [Go 1.27.4 or later](https://go.dev/dl/), clone this repository, then build and run:

```sh
go build -o tracr ./cmd/tracr
./tracr demo   # offline, clearly labeled synthetic recordings
./tracr        # live diagnostics; starts with an idle main menu
```

To install the built binary on your PATH, run `go install ./cmd/tracr` from this checkout. Go uses `GOBIN` if set, otherwise it installs into `$(go env GOPATH)/bin`. Release archives and the Homebrew tap (`Jamels/homebrew-tap`) are planned, not published or available to install yet.

In the live menu press **1** for **Network Policy Survey**, then enter a local JSON profile path or leave it blank for the built-in profile. Review every destination and test before confirming. In the result table use **Up/Down** to select a row, **Enter** for evidence, **R** to repeat just that test after reviewing scope again, and **E** to export redacted Markdown or JSON. Results are saved locally as tests complete. Press **0** to return to the main menu, or **Ctrl+C** to exit safely.

HTTP tests use HEAD; WebSocket tests send a GET Upgrade and no frames. No redirects, cookies or authentication. Credentials, query strings and fragments are not accepted in target URLs. Only test destinations you're authorized to test. Repeating an older saved recording asks for the original URL or profile again because complete paths and profiles are not saved.

## Modes

| Key | Mode | What it does |
| --- | --- | --- |
| 1 | Network Policy Survey | Run profile-listed tests and compare observed restrictions across authorized networks. |
| 2 | Diagnose network | Inspect interfaces, default route, resolver and process proxy configuration, then check a confirmed endpoint. |
| 3 | Trace connection | Measure DNS, TCP, TLS and HTTP where applicable. |
| 4 | Inspect certificates | Inspect a presented certificate chain, validity dates, TLS protocol and trust evidence. |
| 5 | Test application | Review and test the endpoints in a versioned local JSON profile. Start from the [self-hosted template](testdata/self-hosted.profile.json). |
| 6 | Compare recordings | Select a baseline and a second recording, then inspect changes and incomparable evidence. |
| 7 | Saved reports | Open, rename, export or delete recordings. Press **N** to set a friendly network name for a recording. |
| 8 | Settings | Set a default destination, timeout, privacy, theme and retention. |

In live mode, Diagnose network, Trace connection and Inspect certificates prefill `google.com` when no default destination is saved in Settings. The built-in survey lists `google.com` plus a distinct saved Settings destination. Nothing is sent from the menu or before confirming scope.

### Survey profiles

Start with the [survey template](testdata/network-policy.survey.json). A v1 profile has a name, timeout (1–30 seconds per test), and 1–8 explicit URLs with their own test lists. Use HTTP URLs for `http`, HTTPS for `https` and `tls_validation`, HTTPS on port 443 for `http3`, and WS/WSS for `websocket`. `app_endpoint` uses the listed HTTP(S) URL and can specify an expected status. The remaining tests are `dns`, `proxy`, `ipv4` and `ipv6`. The family-specific checks connect to the listed port; they do not scan.

The survey reports available, explicitly denied, unreachable, timed out, unsupported, or inconclusive observations. A TCP refusal or reset is a connection failure, not an explicit policy denial. A proxy CONNECT denial establishes that the proxy declined the tunnel, not why. NXDOMAIN, private DNS answers and an untrusted certificate alone are not evidence of intentional filtering. HTTP/3 uses one verified QUIC connection over UDP 443 and preserves any observed HTTPS Alt-Svc advertisement without following it. Compare the same profile on different authorized networks using two recordings from the same installation.

Launch with `--theme grid|light|mono|auto`, `--no-color` or `--ascii` if needed. A terminal of at least 80 × 24 provides the intended layout. Press **?** for contextual help. For direct commands:

```sh
./tracr survey --profile ./my-authorized.survey.json
./tracr trace https://your-authorized-service.example/health
./tracr profile run ./testdata/self-hosted.profile.json
./tracr sessions list
./tracr export SESSION_ID --format markdown --output report.md
```

Direct diagnostics emit redacted JSON and do not enter the alternate screen. Running a direct survey authorizes the selected profile; the scope is printed to stderr before probes start. Exit codes: `0` usable result, `1` usage/local error, `2` failed/denied/timed-out/inconclusive probe or a survey test that was not available, `130` interrupted direct diagnostic.

## Capabilities and limits

| Capability | Linux | macOS |
| --- | --- | --- |
| DNS, TCP, TLS trust, HTTP, SQLite | Shared Go implementation | Shared Go implementation |
| Local interfaces | OS interface table | OS interface table |
| Local IPv4 default route | Optional `ip` command | `/sbin/route` |
| Observed network name | `nmcli` or `iwgetid` on the default-route interface | `networksetup` or `ipconfig` where permitted by macOS |
| Resolver configuration | `/etc/resolv.conf` (may show a local stub) | `scutil --dns` |
| Proxy behavior | HTTP(S) environment proxy; desktop settings not discovered | HTTP(S) environment proxy; enabled native proxy/PAC detected and marked unsupported |
| Native runtime verification | Linux x86-64 | macOS arm64 tested on the first readiness patch; updated patch rerun pending |

A timeout doesn't identify filtering; an HTTP 403 doesn't identify the denying party; a certificate change doesn't demonstrate interception. HEAD behavior may differ from what a browser or application does. Comparison requires matching targets, probe configuration and platform. Trace comparisons also check route type; the survey deliberately compares observed outcome changes across routes. TLS trust is never disabled. See the [product goal](docs/goal.md), [implementation decisions](docs/decisions.md), [report schema](docs/report-schema.md) and [privacy policy](PRIVACY.md).

After a live run, the terminal shows the default-route interface, gateway and Wi-Fi name when available. Friendly names are stored locally and shown in Saved reports and Compare; default exports omit both friendly and observed identifiers. When two authorized certificate recordings retain raw evidence and both validate, a different issuer across a direct route and a configured proxy is reported as possible interception, not proof. TRACR never probes directly to get that baseline when a proxy is configured.

See the [verification notes](docs/verification.md), [sample Markdown](docs/example-report.md) and [sample JSON](docs/example-report.json). Sample reports are explicitly synthetic.

## Troubleshooting

- **TLS validation failed:** check the endpoint name, system clock and authorized trust configuration. TRACR won't bypass verification.
- **Configured route unavailable:** native PAC, authenticated proxies and unsupported proxy types are not used. Ask your network administrator about a supported diagnostic route.
- **Export already exists:** keep or move the existing file and retry, or choose a new `--output` path with the direct command.
- **No colors or clipped text:** check terminal color support and size; try `--no-color --ascii`.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)
