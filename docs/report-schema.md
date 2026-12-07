# Report format (v1)

TRACR exports reports in UTF-8 Markdown or structured JSON (`schema_version: 1`). Default exports are redacted: `network` and `friendly_network` are omitted, target URLs are replaced with `Endpoint 01`, `Endpoint 02`, etc., and certificate subjects/issuers/SANs/fingerprints and raw IP details are stripped.

Sample exports generated from offline demo data: [example-report.md](example-report.md) · [example-report.json](example-report.json).

## Session JSON fields

| Field | Type | Notes |
| --- | --- | --- |
| `schema_version` | integer | Always `1` |
| `id` | string | 24-hex recording ID (or `demo-*` in demo mode) |
| `label` | string | Session label (redacted to `mode` in default exports) |
| `mode` | string | Diagnostic mode (`Network Policy Survey`, `Trace connection`, `Diagnose network`, `Inspect certificates`, `Test application`) |
| `started_at`, `completed_at` | RFC 3339 | UTC timestamps (`completed_at` omitted if incomplete) |
| `platform` | string | `<os>/<arch>` |
| `scope` | string | Summary of authorized requests |
| `targets`, `protocols` | string[] | Numbered `Endpoint NN` in redacted exports; schemes |
| `timeout_seconds` | integer | Configured per-stage timeout (1–30) |
| `routes` | string[] | Observed route per endpoint (`Direct (system routing)`, `Configured HTTP(S) proxy`, `Unavailable`) |
| `probes` | Probe[] | Ordered stage or survey observations |
| `findings` | Finding[] | Interpretations referencing zero-indexed `probe_index` |
| `partial`, `demo` | boolean | Whether interrupted/incomplete or synthetic demo data |
| `survey_summary`, `survey_checks` | string, SurveyCheck[] | Included for `Network Policy Survey` runs |

## Probe JSON fields

| Field | Notes |
| --- | --- |
| `endpoint`, `stage`, `status` | `1`-indexed endpoint (`0` for local checks), stage/test name, status (`PASS`, `FAIL`, `DENIED`, `TIMEOUT`, `N/A`, `SKIP`, `CANCELED`, `INCONCLUSIVE`) |
| `duration_ns` | Integer nanoseconds; omitted when no timing was measured |
| `observation`, `source`, `category`, `limitation` | Observed fact, measurement source, normalized category, and explicit limitations |
| `http_status`, `connect_status` | Origin HTTP status and proxy `CONNECT` status (kept separate) |
| `tls_version`, `alpn`, `trust`, `hostname_validation`, `chain` | TLS evidence (`subject`, `issuer`, `names`, `sha256` stripped in redacted exports) |
| `survey_outcome`, `interpretation`, `alt_svc_h3` | Survey outcome classification, rule interpretation, and passive `Alt-Svc` `h3` note |

## Comparison JSON fields

Comparison exports use `schema_version: 1` and include `baseline_id`, `comparison_id`, `demo`, `baseline_partial`, `comparison_partial`, `comparable_checks`, `changed` (`check`, `baseline`, `comparison`), and `incomparable` (reasons checks could not be compared). Local-only labels and friendly network names are never included in comparison exports.
