# TRACR privacy

TRACR has no accounts, analytics, uploads, or cloud dependencies. It contacts only destinations you explicitly confirm, using normal system name resolution and supported HTTP(S) environment proxies. Demo mode (`tracr demo`) makes no network requests and touches no SQLite database.

## What is recorded and exported

- **Redacted by default:** Saved SQLite recordings and default Markdown/JSON exports replace target URLs with numbered labels (`Endpoint 01`, `Endpoint 02`), strip raw IP details and certificate identities/fingerprints, and omit observed Wi-Fi, interface, and gateway identifiers.
- **Comparison keys:** Target comparison uses a keyed HMAC stored locally in SQLite so two runs can be checked for compatibility without exposing destinations. Exports omit comparison keys.
- **Local labels:** Friendly network names (`N` in Saved reports), renamed report labels (`R`), and Settings entries are stored locally in SQLite as entered, so avoid putting sensitive data in labels. Default Markdown and JSON exports omit both `friendly_network` and custom `label` values.
- **Local storage setting:** Switching **Settings → Local storage** to **Keep raw metadata** retains hostnames, IPs, certificate metadata, and observed network identifiers in future SQLite rows. Switching back to **Redacted** does not rewrite earlier rows (delete them explicitly or let retention prune them), and default exports remain redacted either way.
- **No secrets collected:** TRACR never collects passwords, tokens, cookies, private keys, authorization headers, or HTTP response bodies. URLs containing embedded credentials, queries, or fragments are rejected.

## Storage locations and permissions

- **Database directory:** `$XDG_DATA_HOME/tracr` (default `~/.local/share/tracr`) on Linux, or `~/Library/Application Support/tracr` on macOS, created with `0700` directory and `0600` SQLite file permissions.
- **Retention:** Default retention is 30 days, pruned automatically when opening the database in live mode (set to `0` in Settings to disable auto-pruning).
- **Exports:** Created owner-only (`0600`) without overwriting existing files.
