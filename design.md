# TRACR / Design specification

Status: implementation contract for v0.1
Product: interactive network diagnostics for macOS and Linux
Executable: `tracr`

## 1. Direction

TRACR is a network diagnostic instrument, not a fictional hacking simulator. Its visual identity draws on TRON: Legacy's disciplined grid and TRON: Ares' technical readouts. The interface should feel precise, quiet and purposeful. Information is the decoration.

Use the terminal's character grid as the primary layout system. Prefer alignment, spacing, and a single horizontal separator over nested borders, cards or decorative graphics. The user should be able to read results at a glance and inspect evidence without leaving the application.

This document is the source of truth for product appearance and interaction. Update it only when a deliberate design decision changes; do not silently drift from it while implementing screens.

## 2. Primary visual references

Study the original artist portfolios before implementing the theme. Review the stills and production reels where available; extract layout and typography principles, not assets. Record the references actually inspected in the design review notes.

| Source | Where to look | Apply to TRACR | Do not copy |
| --- | --- | --- | --- |
| [GMUNK: TRON Board Room](https://gmunk.com/TRON-Board-Room) | Board-room projection and light-table graphics | Grid discipline, sparse rules, aligned labels, careful hierarchy | ENCOM branding, graphics or exact layouts |
| [GMUNK: TRON: Legacy](https://gmunk.com/TRON-Legacy) | Board Room and Disc Game sections | Clear grouping, precise linework, purposeful compact readouts | Game HUDs, circular decoration or cinematic animation |
| [GMUNK: TRON: Ares - Computer Vision](https://gmunk.com/TRON-Ares-Computer-Vision) | Production reel, Concept and Interface sections | Data-driven visual states, connected information and technical detail | Decorative squarepacking, cinematic overlays or dense fake telemetry |
| [Cisco Torres: TRON: Ares](https://ciscotorres.tv/ui-work/tron-ares) | HUD and UI production work | Structured readouts, consistent geometry and status changes tied to actual operations | Combat/tactical imagery, film assets, constant scanning effects |
| [lazygit](https://github.com/jesseduffield/lazygit) | README screenshots and usage | Immediate keyboard navigation, visible focus, practical density | Its exact panel layout |
| [btop](https://github.com/aristocratos/btop) | Screenshots and live data display | Stable numeric alignment and efficient terminal rendering | Unnecessary charts or system monitor widgets |
| [Charm Crush](https://github.com/charmbracelet/crush) | README and terminal demonstrations | Modern, coherent terminal interaction | AI-chat layout and branding |

Legacy is the primary reference. Ares is a secondary reference for diagnostic evidence and failure states. The aim is approximately 80% restrained Legacy, 20% Ares-inspired technical emphasis; this is a design direction, not a measured ratio.

All production artwork belongs to its respective rights holders. Link to it in documentation; do not bundle film stills, logos, fonts, audio or other proprietary assets. TRACR has no affiliation with the films or their creators.

## 3. Theme tokens

Implement one centralized semantic theme package. Components may reference tokens, not ad hoc RGB values. Default to a dark Grid-inspired theme; detect terminal capabilities and respect user preferences. Do not globally change the user's terminal configuration.

| Token | Dark theme | Use |
| --- | --- | --- |
| `canvas` | `#080B10` | Reference background (use only within the app; support terminal-default background) |
| `surface` | `#10242D` | Selected row or focused input, used sparingly |
| `foreground` | `#DCECF2` | Main text and evidence |
| `muted` | `#94A3B8` | Secondary text, timings, contextual hints |
| `rule` | `#304752` | Nonessential horizontal separators |
| `accent` | `#55DDF5` | Menu numbers, focus, active screen identifiers |
| `success` | `#65CFA0` | Successful checks |
| `warning` | `#FFB547` | Denials, uncertainty, partial results |
| `failure` | `#FF3545` | Confirmed failed checks, not inferred firewall activity |

Light theme must use separately chosen contrast-appropriate foreground, accent and status colors (not inverted RGB values). Provide ANSI 256 and 16-color mappings and monochrome output. Respect `NO_COLOR`, `--no-color`, `TERM=dumb` and non-TTY stdout; `--ascii` selects plain ASCII glyphs independently of color. Offer `--theme grid|light|mono|auto` with explicit user selection taking precedence over automatic background detection, except that no-color settings always disable colors.

Target at least 4.5:1 contrast for meaningful small text on the specified theme background; do not claim control over contrast in user-customized terminal palettes. Use text and/or a marker as well as color. Keep low-contrast rule lines decorative only.

No forced fonts or Nerd Fonts. For documentation captures, IBM Plex Mono or JetBrains Mono may be used if installed; the application uses the user's terminal font. Never distribute a font with the project unless its license permits it and distribution is needed.

## 4. Layout grammar

- Left align the header and primary content. Keep the wordmark plain: `TRACR`.
- Header: product name, screen name, optional short session ID; version only on the main menu or About/doctor screen.
- Use sentence case for menu labels and headings. Reserve uppercase for compact status tokens and identifiers.
- Horizontal padding: 2 terminal cells where width permits; 1 cell in compact mode.
- Separate sections with one blank line or a thin horizontal rule, not both by default.
- Numeric menu column: fixed 3-4 cells. Action column: left aligned. Focus marker: explicit `>` in ASCII mode.
- Result tables: left align names, right align elapsed times and status; compute widths by terminal display cells.
- Show units consistently (`ms`, `s`). Use a dash or `N/A` for unavailable data, never zero.
- Keep important findings adjacent to their evidence. Provide a stable footer with available keys only.
- At most one focused row or text field at a time. Avoid modal stacking.
- No cards, giant logos, gratuitous gradients, emojis, fake boot sequences, blinking text, random hexadecimal strings or arbitrary scores.

## 5. Navigation contract

Running `tracr` in a supported interactive terminal enters an alternate-screen TUI. It remains open while navigating and running investigations. No screen may spawn another interactive TRACR process or flood normal terminal scrollback.

| Key | Behavior |
| --- | --- |
| `1`-`8` | Immediately activate the displayed numbered option on menu screens |
| Up/Down | Move selection without animation |
| Enter | Activate selection or submit a text field |
| Escape | Back one level; cancel current field/modal without discarding previously saved work |
| `0` | Exit on main menu; return to main menu on submenus/results |
| `?` | Context-specific help on non-input screens |
| `q` | Quit on non-input screens; confirm only if an operation is active or unsaved changes would be lost |
| Ctrl+C | Interrupt safely, cancel I/O, preserve any committed data, restore terminal and exit |

Text inputs take precedence: digits, `q` and `?` are literal input while editing. Never treat pasted text as menu navigation. Use one key binding table as the source of truth for actual handling and displayed hints. On an active diagnostic, Escape offers cancellation/back; cancel promptly, return a partial result, and ignore any stale completion messages from that run.

The root screen starts no outbound diagnostic requests by itself. Selecting a diagnostic presents its targets, scope and expected probes before explicit confirmation. Do not repeat confirmations for purely local inspection. Never hide outbound destinations from the user.

## 6. Required screens and example layouts

All values below are illustrative; use only actual results in normal mode. A separate `tracr demo` mode must label synthetic data on every screen and export.

### A. Main menu

```text
TRACR                                           v0.1.0
Network diagnostics
-------------------------------------------------------

 > 1  Network Policy Survey
   2  Diagnose network
   3  Trace connection
   4  Inspect certificates
   5  Test application
   6  Compare recordings
   7  Saved reports
   8  Settings
   0  Exit

-------------------------------------------------------
[1-8] Select   [Up/Down] Navigate   [?] Help   [0] Exit
```

At 80x24 show all options without scrolling. The highlighted row uses a subtle surface fill or inverse foreground plus a focus marker. No large centered hero, stats summary or repeated subtitles.

### B. Target and scope

```text
TRACR / Trace connection
-------------------------------------------------------
Target      [ example.com                               ]
Protocol    HTTPS
Port        443

Planned checks: DNS, TCP, TLS, HTTP
Route: system-selected; configured proxy respected

Only test services and networks you are authorized to test.

[Enter] Continue   [Esc] Back
```

Validate without generating network traffic on each keystroke. Clearly show the normalized destination and planned requests before starting. Reject unsupported URL schemes, credentials embedded in URLs and malformed targets. Do not present a bypass or alternate-route option.

### C. Diagnostic progress

```text
TRACR / Trace connection                         2 of 4
example.com:443
-------------------------------------------------------
DNS resolution                   12 ms             PASS
TCP connection                   18 ms             PASS
TLS handshake                                      RUN
HTTP request                                   PENDING

Waiting for TLS handshake. Timeout: 5 s

[Esc] Cancel   [Ctrl+C] Exit
```

Use real completed/total counts, elapsed times and stage states. No fake progress or artificial delays. If the total is unknown, show the current operation without a percentage. Redraw only on meaningful state updates or a necessary timer tick. A pending or running stage is not a failure.

### D. Result

```text
TRACR / Trace connection                       COMPLETE
example.com:443
-------------------------------------------------------
Stage                             Time           Result
DNS                              12 ms             PASS
TCP                              18 ms             PASS
TLS                              42 ms             PASS
HTTP                             68 ms              403

Finding
HTTP access denied. DNS, TCP and TLS succeeded.
The source of the denial is unconfirmed.

  1  View evidence
  2  Export report
  3  Repeat diagnosis
  0  Main menu
```

A 403 is an observed denial, not proof of a firewall. A timeout is a failed probe, not proof of filtering. Make `PASS`, `FAIL`, `DENIED`, `TIMEOUT`, `N/A`, `SKIP`, `CANCELED` and uncertainty distinct; display observed protocol response codes when relevant.

### Network Policy Survey

Option 1 accepts a local profile path or a blank entry for the default. Before running, show the profile, destination and test for each row, per-test timeout, and route limits. Keep the confirmation key behavior and minimum terminal size used by other live modes.

```text
TRACR / Network Policy Survey                                     COMPLETE
--------------------------------------------------------------------------
Can't determine what is filtering. The table shows observations and gaps.

Test                Outcome            Evidence            Interpretation
>01 / https         available          HTTP 200            HEAD succeeded
 01 / http3         timed out          Probe timed out     UDP may be dropped
 02 / websocket     explicitly denied  HTTP 403            Source unknown
--------------------------------------------------------------------------
[Enter] Detail   [R] Repeat   [E] Export   [Esc] Back   [0] Menu
```

Use semantic outcome colors, monochrome labels, and a stacked row layout when the columns do not fit. Up/Down selects a row, Enter inspects full evidence, and R shows scope for just that test before repeating. Compare saved survey outcomes per test/destination. Never attribute a failed test to an intentional firewall action.

### E. Evidence detail

```text
TRACR / Evidence / HTTP
-------------------------------------------------------
Observation    HTTP 403 Forbidden
Source         HTTP response
Route          Configured route / proxy state
Elapsed        68 ms
Confidence     Denial observed; source unconfirmed

Evidence       Response status 403
Limitations    The origin server or an intermediary may
               have produced this response.

[Esc] Back   [0] Menu
```

Show a short evidence summary first, then an optionally scrollable sanitized detail view. No response body dumps, credentials, cookies, access tokens or terminal control sequences. Untrusted data is plain text, not formatting instructions. Certificate evidence may contain public certificate metadata; omit identifying fields from shareable exports by default.

### F. Saved reports and comparisons

```text
TRACR / Saved reports
-------------------------------------------------------
ID        Label                 Date          Status
s-0003    Test network          2026-01-01    Complete
s-0002    Home baseline         2026-01-01    Complete
s-0001    Initial trace         2026-01-01    Partial

[Enter] Inspect   [E] Export   [D] Delete   [0] Menu
```

Compare comparable probe observations, not an invented security score. Mark differences in configuration, target, protocol or probe version as non-comparable. Use a short summary followed by changed checks and a separate list of missing/incomparable checks. Confirm deletion and overwrite; default to cancel on destructive dialogs.

### G. Empty, error and settings states

- Empty reports: `No recordings yet.` and a direct action to diagnose.
- Unsupported capability: `Not available on this platform.` followed by a concise reason and next step if appropriate.
- Error: show the operation that failed, a sanitized reason and Retry/Back actions. Do not expose stack traces in normal UI.
- Settings: simple numbered categories (targets, timeouts, privacy, appearance, storage). Show current values, validate changes, save explicitly. Do not request administrator privileges or change OS network settings.

## 7. Responsive and accessibility requirements

| Terminal size | Required behavior |
| --- | --- |
| 80x24 | Complete main menu; compact result table; scrollable long evidence |
| 100x30 | Comfortable reading width; more detail inline |
| 120x40 | Optional second detail column only if it adds useful information |
| 160x50 | Keep main content at a sensible width; do not stretch text into empty space |
| Smaller than 80x24 | Compact mode where possible, otherwise resize guidance with exit/back keys still functional |

Resize must preserve focus, route, input and scroll state; never restart a probe. Use Unicode display-cell width, not byte length. Test CJK, combining marks, emoji, invalid/control characters, very long URLs and session names. Truncate with an ellipsis (ASCII fallback `...`); provide a detail view for full sanitized values.

Use keyboard input as the primary interaction. No animation on menu selection, back navigation, field focus or modal opening. Status updates reflect actual work; no artificial dwell time. Do not rely on a spinner as the only progress signal. Disable decorative animation entirely.

## 8. Implementation notes

Use compatible Charm v2 libraries. In Bubble Tea v2 the alternate screen is declared via the returned view's `AltScreen` field, rather than v1's imperative options. Verify current API docs and dependency versions before implementation. Relevant references:

- [Charm v2 overview](https://charm.land/blog/v2/)
- [Bubble Tea v2 upgrade guide](https://github.com/charmbracelet/bubbletea/blob/main/UPGRADE_GUIDE_V2.md)
- [Full-screen example](https://github.com/charmbracelet/bubbletea/blob/main/examples/fullscreen/main.go)
- [Bubble Tea examples](https://github.com/charmbracelet/bubbletea/tree/main/examples)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- [Bubbles](https://github.com/charmbracelet/bubbles)
- [CLI Guidelines](https://clig.dev/) (apply to direct/headless commands; this guide is not a full-screen TUI spec)
- [NO_COLOR](https://no-color.org/)

Keep theme, components, routes, keyboard handling and network operations separate. The UI must not perform blocking I/O. Render only sanitized strings. Use bounded scrolling buffers and cancellable operations. No-color and headless output must not contain styling escapes; headless commands do not enter the alternate screen.

## 9. Visual acceptance gates

Before calling the UI complete:

1. Render and capture the main menu, target input, running trace, result, evidence, comparison, empty reports and error state.
2. Inspect all screens at 80x24, 100x30 and 120x40; additionally test 160x50 and a too-small viewport.
3. Verify that no row wraps or overlaps unexpectedly, numeric columns align, and footer keys remain visible or accessible.
4. Capture the dark Grid, light and monochrome themes. Test ANSI 16/256 and ASCII fallbacks.
5. Verify numbered keys, arrow selection, Escape/back, `0`, input precedence and Ctrl+C via a PTY integration test where practical.
6. Test resizing mid-probe, canceling, retrying and returning to the menu. Stale results must not replace current screens.
7. Inspect README screenshots for private network data; use only clearly labeled demo fixtures or sanitized authorized captures.
8. Compare the screenshots against the reference principles. Remove ornamental elements that communicate no data or affordance.
9. Provide screenshot paths and exact test commands. Distinguish native verification from simulated tests.

Do not ship screenshots of imagined screens as proof of implemented behavior. If screenshot tooling or native runtime testing is unavailable, document the gap rather than claiming success.
