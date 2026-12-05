# v0.1.0 release readiness

## Baseline gap review

| Goal and design area | Existing behavior | Gap or release gate |
| --- | --- | --- |
| Goal §§5, 19; design §§5–6 — survey | Option 1 already scopes a bounded set of authorized endpoint tests. The results table supports row detail, repeat, recording and export. | Make the report readable as a consolidated restriction summary; keep every interpretation traceable to evidence and preserve per-address uncertainty. |
| Goal §§7, 11–12, 20 — network context | Local diagnostics inspect interfaces and the default route, and recordings have editable labels. | Display the active route interface, gateway and Wi-Fi name where observable; distinguish a local friendly network name from the recording title and omit both from default exports. |
| Goal §§16–18; design §§4, 7, 9 — terminal | Numbered primary workflows, persistent alternate screen, semantic colors and compact layouts exist. | Verify real terminal rendering and keyboard behavior; remove separators or repeated text where they compete with evidence. |
| Goal §§14–15, 24 — accuracy | TCP, TLS, HTTP, QUIC and proxy tests use local fixtures. The engine never retries directly around unsupported routes. | Exercise DNS answers and connection failures under controlled conditions. Keep trust failures separate from any suspicion of interception; record untested platforms and policy paths. |
| Goal §§11, 19–20 — reports | Markdown, documented JSON, SQLite and survey comparison already exist. | Verify saved records across restart, default privacy, and the evidence supporting changed survey outcomes. |
| Goal §§28, 30–32 — release preparation | CI covers Linux/macOS tests and vulnerability checks; archive packaging is disabled for publication. | Record native evidence, licenses, secret review, packaging validation and Homebrew prerequisites. Do not publish or push. |

## Verification status

| Surface | Status |
| --- | --- |
| Linux amd64 | Native PTY and Konsole runs, live loopback diagnostics, and an isolated namespace filtering lab. |
| macOS arm64 | The separate session ran the first patch natively on macOS 26.6.2 and found four issues. Native rerun of the updated patch is pending. |
| macOS amd64 | Cross-compiled only. |
| Linux arm64 | Cross-compiled only. |
| Managed proxy/PAC and Wi-Fi | No managed or physical Wi-Fi lab. Unsupported managed routes detected on macOS are not retried directly. |
| Release archives and Homebrew | Configuration validated locally. The tap, signed/notarized binaries, and hosted release are not available. |

See [verification](verification.md) for commands and observed results.
