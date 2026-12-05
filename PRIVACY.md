# TRACR privacy

TRACR has no accounts, analytics, uploads or cloud dependency. It contacts only the confirmed target(s), using normal system name resolution and supported configured proxies. Demo mode sends no diagnostic requests and uses no persistent database.

Live observations may display endpoint, address and public certificate metadata locally. By default the saved recording uses endpoint numbers and omits raw addresses, hostnames, certificate identities and their fingerprints. A per-database secret keys target comparison identifiers; exports omit those identifiers. Explicitly entered settings and renamed labels are saved locally as entered, so avoid sensitive values in labels. The default export is redacted even for a raw saved session.

The live result may show the Wi-Fi network name, default-route interface and gateway. The observed identifiers are only retained with raw storage enabled. Friendly network names entered in Saved reports are stored locally, even with raw storage disabled, and omitted from default exports.

The **Privacy** setting can retain sensitive metadata in future SQLite recordings. Turning it off does not rewrite previous recordings; delete those explicitly or allow retention to expire them. TRACR never collects passwords, tokens, cookies, private keys, authorization headers or response bodies. Avoid embedding secrets in URL paths.

Data is stored in an owner-only TRACR directory under `$XDG_DATA_HOME` (default `~/.local/share`) on Linux or `~/Library/Application Support` on macOS. Report files are created owner-only without overwriting existing files. Default retention is 30 days, applied when the live program opens the database. Deletion is not a guarantee of forensic erasure or removal from backups.
