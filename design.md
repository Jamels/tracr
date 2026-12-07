# TRACR / Design specification

Product: interactive network diagnostics for macOS and Linux  
Executable: `tracr`

## 1. Direction

TRACR is a network diagnostic instrument, not a hacking simulator. Its visual identity draws on disciplined grid typography and high-clarity technical readouts. The interface should feel precise, quiet, and purposeful — information is the decoration.

Use the terminal's character grid as the primary layout system. Prefer alignment, spacing, and single horizontal rules over nested borders, cards, or ornamental graphics. Users should be able to read results at a glance and inspect evidence without leaving the application.

This document is the source of truth for terminal appearance and keyboard interaction. Update it whenever a deliberate design decision changes.

## 2. Visual references

| Reference | Principle applied | Avoid |
| --- | --- | --- |
| [GMUNK: TRON Board Room](https://gmunk.com/TRON-Board-Room) / [TRON: Legacy](https://gmunk.com/TRON-Legacy) | Grid discipline, sparse rules, aligned labels, restrained hierarchy | Film branding, circular HUDs, decorative graphics |
| [GMUNK: TRON: Ares](https://gmunk.com/TRON-Ares-Computer-Vision) / [Cisco Torres](https://ciscotorres.tv/ui-work/tron-ares) | Data-driven status states, connected evidence and technical precision | Combat/tactical imagery, fake telemetry, scanning animations |
| [lazygit](https://github.com/jesseduffield/lazygit) | Immediate keyboard navigation, visible focus, practical density | Multi-pane box borders |
| [btop](https://github.com/aristocratos/btop) | Stable numeric alignment and efficient rendering | Decorative gauges or charts |
| [Charm Crush](https://github.com/charmbracelet/crush) | Modern Bubble Tea v2 terminal interaction | AI-chat layout |

## 3. Theme tokens

Centralize all semantic tokens in `internal/tui/view.go`. Components must reference tokens rather than ad hoc RGB values. Default to the dark Grid theme, detect terminal background for `auto`, and respect `NO_COLOR`, `--no-color`, `TERM=dumb`, and non-TTY stdout. `--ascii` selects plain ASCII glyphs independently of color.

| Token | Dark (`grid`) | Light (`light`) | Use |
| --- | --- | --- | --- |
| `canvas` | `#080B10` | `#F5F8FB` | Application background |
| `surface` | `#10242D` | `#E0EEF4` | Selected row fill, used sparingly |
| `foreground` | `#DCECF2` | `#12252F` | Primary text and evidence |
| `muted` | `#94A3B8` | `#435A67` | Labels, column headers, timings, footer hints |
| `rule` | `#304752` | `#A0B2BE` | Header and footer horizontal rules |
| `accent` | `#55DDF5` | `#006377` | Screen title, section headings, menu numbers, focus |
| `success` | `#65CFA0` | `#006345` | Successful checks (`PASS`, `available`, validated trust) |
| `warning` | `#FFB547` | `#804600` | Denials, timeouts, partial runs, uncertainty |
| `failure` | `#FF3545` | `#A1132D` | Confirmed failures (`FAIL`, `unreachable`, expired/untrusted certs) |

Never force fonts or Nerd Fonts. Use text labels and markers alongside color so monochrome and colorblind usage remain clear.

## 4. Layout grammar

- Left align headers and primary content; keep max content width at `min(100, width - 2*pad)` (`pad = 2` for width >= 80, `pad = 1` below).
- Header: `TRACR / <Screen>` in `accent` left-aligned; version (`menu` only), `COMPLETE`/`PARTIAL` badge, progress count, or `DEMO` marker right-aligned in `muted`.
- Anchor every screen with a top `rule` below the header and a bottom `rule` above the footer key hints.
- Use sentence case for labels and headings; reserve uppercase for compact status tokens (`PASS`, `FAIL`, `DENIED`, `TIMEOUT`, `N/A`, `SKIP`, `CANCELED`, `INCONCLUSIVE`, `COMPLETE`, `PARTIAL`).
- Column headers use `muted`; data rows carry `foreground` and semantic status colors.
- All selectable lists and tables highlight the focused row with `>` plus `surface` background fill.
- Align key-value detail blocks via a shared `kv` helper (omitting empty values and indenting wrapped continuation lines).
- Show `—` for unobserved timings, never `0 ms`. Omit unavailable network fields rather than printing placeholder labels.
- Footer lists only keys relevant to the current screen and state; only show scroll hints when content exceeds viewport height.
- No cards, giant logos, gradients, emojis, fake boot sequences, blinking text, or arbitrary security scores.

## 5. Navigation contract

`tracr` enters an alternate-screen TUI via Bubble Tea v2 (`AltScreen = true`) and never prints menus into scrollback.

| Key | Behavior |
| --- | --- |
| `1`–`7` | Activate displayed numbered options on menus, settings, pickers, export, and delete dialogs |
| `Up`/`Down` | Move row selection or scroll overflowing content without animation |
| `Left`/`Right` | Switch between stages on the Evidence screen |
| `Enter` | Open selection, confirm scope, or submit a form |
| `Esc` | Go back one screen; cancel running probes and save a partial result |
| `0` | Exit on the main menu; return to the main menu on other screens |
| `?` | Open context-specific help for the current screen |
| `Q` | Exit outside text input |
| `Ctrl+C` | Cancel active I/O cleanly, preserve committed checkpoints, restore terminal, and exit |

Text input fields always take precedence over global shortcuts (`0`, `q`, `?`, digits). Pasted content is sanitized and never triggers menu navigation.

The main menu starts zero outbound probes. Every diagnostic workflow presents its normalized destinations, checks, timeout, and route policy on a Scope confirmation screen before sending traffic.

## 6. Screen architecture

### A. Main menu (grouped 7-item hierarchy)

```text
TRACR                                           v0.1.0
Terminal network diagnostics
------------------------------------------------------

Diagnostics
> 1  Network survey        Check protocols and restrictions
  2  Trace connection      Step through DNS, TCP, TLS and HTTP
  3  Diagnose network      Check local network plus a target
  4  Inspect certificate   Check TLS chain, trust and expiry
  5  Test profile          Run an application endpoint profile

History & settings
  6  Saved reports         Inspect, compare and export runs
  7  Settings              Default target, privacy and theme
  0  Exit

------------------------------------------------------
[1-7] Select   [Up/Down] Navigate   [?] Help   [0] Exit
```

All items fit inside `80 × 24` without scrolling. On terminals narrower than 64 columns, omit the secondary description column.

### B. Progressive disclosure for Network survey

Selecting `1 Network survey` opens the Scope screen directly with the built-in default survey (zero probes sent). Pressing `P` opens the custom JSON profile path input (`Esc` returns cleanly to Scope).

### C. Result screens tailored per mode

- **Network survey:** Concise summary counts and honest uncertainty caveat above a 3-column table (`Test`, `Outcome`, `Evidence`), with a live `Target / Evidence / Interpretation` detail strip below for the selected row. Stacks cleanly below 72 columns.
- **Diagnose network:** Separates `Local network` configuration (`Interfaces`, `Default route`, `Resolvers`, `Proxy` with inline summaries) from `Target check` (`DNS`, `TCP`, `TLS`, `HTTP`).
- **Inspect certificate:** Displays the stage table alongside a `Certificate` summary (`Trust`, `Hostname`, `Protocol`, leaf `Subject`, `Issuer`, `Validity` with expiry warnings, and chain count).
- **Trace / Profile:** Target header, `Stage / Time / Result` table, single primary `Finding` (without duplicate stage prefixes), and `1 View evidence`, `2 Export report`, `3 Repeat check`.

### D. Saved reports & in-place comparison

- **Empty state:** Explains that runs are saved automatically and offers `1 Network survey` and `2 Trace connection`.
- **Populated list:** `[Enter] Open`, `[C] Compare` (marks baseline, advances cursor, compares compatible checks in-place), `[E] Export`, `[R] Rename`, `[N] Network`, `[D] Delete`.
- **Comparison view:** Shows human-friendly local labels (`Network · Label (id)`), plural-accurate summary counts, and an aligned `Check / Baseline / Comparison` table plus any `Not directly comparable` items.

### E. Settings

Guided 5-item list (`Default target`, `Stage timeout`, `Local storage`, `Theme`, `Retention`) using direct choice pickers (`pickSetting`) for `Local storage` and `Theme`, and validated single-field inputs for `Default target`, `Stage timeout`, and `Retention`.

### F. Export, Delete, Error & Help

- **Export:** Shows exact destination filenames (`tracr-<id>.md` / `.json`), redaction reminder, and non-overwrite guarantee.
- **Delete:** Defaults selection to `1 Cancel` before `2 Delete recording`.
- **Error:** Displays sanitized failure in `failure` color, optional actionable recovery hint in `muted`, and `[Enter] Retry` when retryable.
- **Help (`?`):** Screen-specific key reference plus global shortcuts and runtime/storage summary.

## 7. Responsive and accessibility requirements

- Supported layouts: `80 × 24` (minimum full layout), `100 × 30`, `120 × 40`, `160 × 50` (capped at 100 columns for comfortable reading), and `< 48 × 16` resize guidance with exit/back keys remaining active.
- Resize events preserve active screen, input draft, focus, and scroll offset without restarting running probes.
- Use Unicode display-cell width (`ansi.StringWidth` / `ansi.Truncate` / `ansi.Wrap`), sanitize all external strings (`diagnostics.Clean`), and keep footers untruncated at `80 × 24`.
- No animations on navigation, focus changes, or loading states.
