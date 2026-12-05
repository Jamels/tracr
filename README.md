# TRACR

Interactive network diagnostics for macOS and Linux. Follow a connection from system DNS through TCP, TLS trust and an HTTP response. Inspect the evidence, save a baseline and export a report without leaving the terminal.

![TRACR numbered main menu showing the offline demo](docs/screenshots/main.png)

## Try TRACR

Install [Go 1.27.4 or later](https://go.dev/dl/), clone this repository, then build and run:

```sh
go build -o tracr ./cmd/tracr
./tracr demo   # offline, clearly labeled synthetic recordings
./tracr        # live diagnostics; starts with an idle main menu
```

In the live menu press **2**, enter an authorized hostname or HTTP(S) URL, and review the exact request before confirming. Choose **1** on the result to inspect evidence; use **Left/Right** to switch stages and **Up/Down** to scroll. Results are recorded locally as stages complete. Choose **2** for a redacted Markdown or JSON report in your current directory. Press **0** to return to the main menu, or **Ctrl+C** to exit safely.

TRACR sends one HEAD request per endpoint, with no redirects, cookies or authentication. Credentials, query strings and fragments are not accepted in target URLs. Only test destinations you're authorized to test. Repeating an older saved recording asks for the original URL or profile again because complete request paths and profiles are not stored.

## Modes

| Key | Mode | What it does |
| --- | --- | --- |
| 1 | Diagnose network | Inspect interfaces, default route, resolver and process proxy configuration, then check a confirmed endpoint. |
| 2 | Trace connection | Measure DNS, TCP, TLS and HTTP where applicable. |
| 3 | Inspect certificates | Inspect a presented certificate chain, validity dates, TLS protocol and trust evidence. |
| 4 | Test application | Review and test the endpoints in a versioned local JSON profile. Start from the [self-hosted template](testdata/self-hosted.profile.json). |
| 5 | Compare recordings | Select a baseline and a second recording, then inspect changes and incomparable evidence. |
| 6 | Saved reports | Open, rename, export or delete recordings. |
| 7 | Settings | Set a default destination, timeout, privacy, theme and retention. |

In live mode, Diagnose network, Trace connection and Inspect certificates prefill `google.com` when no default destination is saved in Settings. You can edit it before reviewing the scope; nothing is sent until you confirm. Clear the saved destination to restore the built-in default.

Launch with `--theme grid|light|mono|auto`, `--no-color` or `--ascii` if needed. A terminal of at least 80 × 24 provides the intended layout. Press **?** for contextual help. For direct commands:

```sh
./tracr trace https://your-authorized-service.example/health
./tracr profile run ./testdata/self-hosted.profile.json
./tracr sessions list
./tracr export SESSION_ID --format markdown --output report.md
```

Direct diagnostics emit redacted JSON and do not enter the alternate screen. Exit codes: `0` usable result, `1` usage/local error, `2` failed/denied/timed-out/inconclusive probe, `130` interrupted direct diagnostic.

## Capabilities and limits

| Capability | Linux | macOS |
| --- | --- | --- |
| DNS, TCP, TLS trust, HTTP, SQLite | Shared Go implementation | Shared Go implementation |
| Local interfaces | OS interface table | OS interface table |
| Local IPv4 default route | Optional `ip` command | `/sbin/route` |
| Resolver configuration | `/etc/resolv.conf` (may show a local stub) | `scutil --dns` |
| Proxy behavior | HTTP(S) environment proxy; desktop settings not discovered | HTTP(S) environment proxy; enabled native proxy/PAC detected and marked unsupported |
| Native runtime verification | Linux x86-64 | CI configured; native terminal and network checks pending |

A timeout doesn't identify filtering; an HTTP 403 doesn't identify the denying party; a certificate change doesn't demonstrate interception. HEAD behavior may differ from what a browser or application does. Comparison requires matching targets, probe configuration, platform and route type. TLS trust is never disabled. See [implementation decisions](docs/decisions.md), [report schema](docs/report-schema.md) and [privacy policy](PRIVACY.md).

See the [verification notes](docs/verification.md), [sample Markdown](docs/example-report.md) and [sample JSON](docs/example-report.json). Sample reports are explicitly synthetic.

## Troubleshooting

- **TLS validation failed:** check the endpoint name, system clock and authorized trust configuration. TRACR won't bypass verification.
- **Configured route unavailable:** native PAC, authenticated proxies and unsupported proxy types are not used. Ask your network administrator about a supported diagnostic route.
- **Export already exists:** keep or move the existing file and retry, or choose a new `--output` path with the direct command.
- **No colors or clipped text:** check terminal color support and size; try `--no-color --ascii`.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)
