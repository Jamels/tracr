# Report format v1

Session exports are UTF-8 Markdown or JSON. JSON uses `schema_version: 1` and includes recording ID, label, mode, UTC timestamps, platform, request scope, an ordered list of target references and protocols, timeout in seconds, route summaries, probes, findings and a `partial` and `demo` flag.

Raw recordings may include a `network` object with the observed Wi-Fi name, default-route interface and gateway. `friendly_network` is a user-entered local label available in Saved reports and Compare. Default report and comparison exports omit both fields.

Probe objects name the `stage`, 1-indexed `endpoint` (0 for local inspection), `status`, observation, source, optional category, limitation and protocol or certificate evidence. `duration_ns` is an integer number of nanoseconds; an omitted duration means no timing was observed. Findings link to probes using a zero-indexed `probe_index`. Not all stages produce findings. Redacted network references identify endpoints within the recording, not globally.

Survey recordings include a `survey_summary` and planned `survey_checks` (one-indexed endpoint and test), including checks not reached in a partial run. Each observed probe includes `survey_outcome` and `interpretation`, optionally `alt_svc_h3` and `connect_status` (separate from origin `http_status`). Redacted exports retain the endpoint indexes, evidence and interpretation but omit identifying network metadata.

Comparison JSON uses `schema_version: 1`, two recording IDs, `baseline_partial` and `comparison_partial` flags, a comparable-check count, changed observations and a separate list of incomparable observations. Comparisons do not establish policy changes. Demo fixtures are explicitly flagged.
