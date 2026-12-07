# Changelog

## 0.1.0

- Interactive terminal UI with grouped 7-item navigation: **Network survey**, **Trace connection**, **Diagnose network**, **Inspect certificate**, **Test profile**, **Saved reports** (with in-place **Compare**), and **Settings**.
- Progressive-disclosure **Network survey** supporting built-in defaults, custom v1 JSON profiles, per-row detail inspection, single-check repeat, and outcome comparison across networks.
- Pure-Go SQLite persistence (`modernc.org/sqlite`), redacted-by-default Markdown/JSON exports, choice pickers in Settings, offline `demo` mode, and direct CLI commands (`survey`, `trace`, `diagnose`, `cert`, `profile`, `sessions`, `export`, `compare`, `doctor`).
- Cross-platform Linux and macOS CI and GoReleaser checksummed archive configuration.
