# TRACR — Implementation Brief

## Mission

Build TRACR, an open-source, cross-platform terminal application for network connectivity diagnostics, certificate inspection and network policy analysis.

TRACR helps users determine where a connection fails, understand observed network restrictions, investigate application compatibility and generate evidence-backed diagnostic reports.

The application must run natively on macOS and Linux.

The primary interface is a persistent, full-screen terminal application with guided, numbered menus. Users should not need to memorize commands or understand advanced networking terminology before performing a diagnosis.

- **Product name:** TRACR
- **Executable:** tracr
- **Repository:** tracr
- **Description:** Interactive network diagnostics.

Read the accompanying `design.md` before implementing any interface. Treat it as the authoritative visual and interaction specification.

## 1. Execution

Act as a senior systems engineer and terminal interface designer with expertise in networking, cybersecurity, Go and cross-platform development.

Own the implementation from feasibility research through testing and release preparation.

Start by:

1. Inspecting the workspace.
2. Reading design.md.
3. Reviewing the linked visual references.
4. Investigating existing network diagnostic tools.
5. Verifying current dependency versions and platform capabilities.
6. Establishing a concise implementation plan.

Proceed with implementation after establishing the plan.

Do not spend the entire task producing specifications, mockups or architectural documentation.

Work iteratively. Implement functionality, run it, inspect the results, identify deficiencies and fix them.

Make reasonable engineering decisions independently. Document significant deviations from this specification.

Do not fabricate test results, network observations, screenshots or platform compatibility claims.

## 2. Product principles

TRACR must be:

- Local-first.
- Privacy-conscious.
- Open-source.
- Cross-platform.
- Keyboard-first.
- Fast to launch.
- Easy to understand.
- Accurate about uncertainty.
- Useful without elevated privileges.
- Visually distinctive without sacrificing usability.

Do not introduce accounts, subscriptions, analytics, telemetry, cloud dependencies or unnecessary background services.

Keep the project independent of existing proprietary applications and infrastructure.

TRACR is an authorized diagnostic tool. It must respect network access controls and must not implement firewall circumvention, traffic disguise, unauthorized scanning, interception of other users' traffic, credential collection, proxy relays or tunneling functionality.

## 3. Technology stack

Preferred implementation:

- Go for networking and application logic.
- Bubble Tea v2 for the terminal application.
- Lip Gloss v2 for styling.
- Bubbles v2 for input fields, lists and viewport components.
- Cobra for optional non-interactive commands.
- SQLite for persistent diagnostic recordings.
- GoReleaser for release packaging.
- GitHub Actions for CI.

Verify current stable dependency versions.

Use compatible Charm v2 APIs and module paths. Do not mix v1 examples with v2 implementations.

Prefer pure-Go dependencies and straightforward platform adapters where practical.

Use Go's standard networking, HTTP, TLS and certificate libraries wherever they adequately support the required functionality.

Avoid unnecessary abstractions and large dependency trees.

Do not introduce a browser-based frontend, Electron, React, Node.js or a graphical desktop application.

## 4. Primary user experience

Running:

    tracr

Must open the persistent terminal interface.

The application occupies the alternate screen buffer and remains open while the user navigates between screens, performs diagnostics, inspects evidence and exports reports.

Restore the original terminal when exiting.

The interface must not repeatedly print menus into terminal scrollback.

Use Bubble Tea v2's declarative alternate-screen support. Consult its current documentation rather than relying on deprecated v1 methods.

The main menu must not automatically perform external network requests.

Before a diagnostic begins, display the intended targets and planned checks and allow the user to confirm.

Purely local inspection does not require repeated confirmations.

## 5. Main menu

Implement the following navigation structure:

    TRACR                                      v0.1.0
    Network diagnostics
    --------------------------------------------------

     > 1  Network Policy Survey
       2  Diagnose network
       3  Trace connection
       4  Inspect certificates
       5  Test application
       6  Compare recordings
       7  Saved reports
       8  Settings
       0  Exit

    --------------------------------------------------
    [1-8] Select   [Up/Down] Navigate   [?] Help

Pressing a number immediately opens its corresponding mode.

Arrow keys and Enter provide an alternative navigation mechanism.

Keep menu labels short and descriptive.

Avoid unnecessary subtitles, decorative statistics, cards and introductory paragraphs.

Every submenu must provide a clear way to return to the main menu.

### Mode 1 — Network Policy Survey

The survey is the primary workflow for observing restrictions across an authorized network. Support reusable local JSON profiles specifying destinations and explicit DNS, HTTP, HTTPS, TLS validation, WebSocket, HTTP/3, proxy configuration, IPv4, IPv6, and application endpoint tests. Show destinations and tests in scope before probing. Use a real, verified QUIC handshake for HTTP/3 over UDP 443.

Show Test, Outcome, Evidence, and Interpretation in the terminal. Distinguish available, explicitly denied, unreachable, timed out, unsupported, and inconclusive. Never infer intentional firewall filtering from failure alone. Support row detail, repeat with scope confirmation, local saves, redacted Markdown/JSON exports, and outcome comparison across authorized networks. Do not scan unlisted endpoints, evade filtering, or try alternate routes around proxies.

## 6. Keyboard interaction

Standardize keyboard behavior across the application.

- 1–7: Select displayed numbered menu options.
- Up/Down: Navigate.
- Enter: Confirm or submit.
- Escape: Back or cancel.
- 0: Return to main menu, or exit when already on the main menu.
- ?: Context-sensitive help.
- Q: Quit when not editing text.
- Ctrl+C: Safely cancel operations and exit.

Text input must take precedence over global navigation shortcuts.

For example, entering a hostname containing numbers must not activate menu options. Pasted content must not be interpreted as navigation commands.

Use one centralized key-binding system to prevent discrepancies between implemented shortcuts and displayed hints.

Do not animate keyboard navigation.

## 7. Mode 2 — Diagnose network

Run a guided general diagnostic suite using explicitly selected, authorized targets.

Collect available local network configuration and perform relevant connectivity checks.

### Local inspection

- Active network interfaces.
- Default route information.
- Configured DNS resolvers.
- Available IPv4 and IPv6 configuration.
- Explicit proxy settings.
- Relevant operating-system networking capabilities.

Clearly distinguish local configuration from externally observed behavior.

### Connectivity checks

- System DNS resolution.
- Connection establishment to the selected service.
- HTTPS availability and normal TLS trust validation.
- HTTP response status.
- Evidence consistent with a captive portal, where supported by a known expected response.
- Application-specific protocol availability where appropriate.

Use normal system resolution and configured network routes.

Respect configured proxies and network policies.

Do not silently switch to alternate resolvers, proxies or routes after a failed diagnostic.

### Results

Return a structured summary of:

- Successful checks.
- Failed checks.
- Observed denials.
- Timeouts.
- Unsupported checks.
- Inconclusive findings.
- Measurement limitations.

Do not calculate an arbitrary network security score.

Do not label every failed connection as firewall filtering.

## 8. Mode 3 — Trace connection

This is TRACR's primary feature.

Guide users through diagnosing an individual authorized website or service.

### Workflow

1. Enter a hostname or supported URL.
2. Validate the target.
3. Show the normalized destination and intended protocol.
4. Explain which connection stages will be checked.
5. Run diagnostics after confirmation.
6. Display progress and results.
7. Allow the user to inspect evidence, save or export the result.

### Connection stages

Inspect the normal connection path, where applicable:

- DNS resolution.
- TCP connection establishment.
- TLS handshake.
- Certificate trust validation.
- HTTP request and response.

Account for configured proxies. Do not imply that a local DNS or TCP stage occurred if the selected application connection delegated it to a proxy.

Use appropriate stage labels and explicitly describe unavailable observations.

Collect actual measurements for each stage, including:

- Elapsed time.
- Outcome.
- Error category.
- Relevant protocol information.
- Evidence source.
- Applicable limitations.

Example results:

    TRACR / Trace connection                  COMPLETE
    example.com:443
    --------------------------------------------------

    Stage                    Time              Result
    DNS                     12 ms                PASS
    TCP                     18 ms                PASS
    TLS                     42 ms                PASS
    HTTP                    68 ms                 403

    Finding

    HTTP access denied. DNS, TCP and TLS succeeded.
    The source of the denial is unconfirmed.

    1  View evidence
    2  Export report
    3  Repeat diagnosis
    0  Main menu

All example measurements in this specification are synthetic.

The application must never substitute fabricated measurements for unavailable data.

### Diagnostic interpretation

Distinguish between:

- DNS resolution failure.
- Connection timeout.
- Connection refusal.
- Connection reset.
- TLS handshake failure.
- Certificate validation failure.
- HTTP access denial.
- Application-layer error.
- Missing or unsupported observations.

Use deterministic, documented interpretation rules.

For example, HTTP 403 establishes that a request was denied, but does not independently establish whether the origin server, application policy or intermediary caused the denial.

Similarly, a TLS certificate error does not independently establish interception.

Never present an inferred cause as a confirmed observation.

## 9. Mode 4 — Inspect certificates

Provide an interactive certificate inspection workflow.

For a selected authorized HTTPS destination, display available information about the certificate presented during the normal connection.

Include:

- Subject.
- Issuer.
- Validity dates.
- Certificate chain.
- Subject alternative names.
- Fingerprint.
- Trust validation result.
- Hostname validation result.
- Negotiated TLS version.
- Negotiated application protocol, where available.
- Expiration warnings.

Explain certificate errors in understandable language.

Use the operating system's normal trust configuration where supported.

Do not automatically disable certificate verification, install certificates, modify trust stores or retry requests insecurely.

Where a previously trusted, user-provided baseline exists, allow comparison of certificate observations.

Treat differences as evidence requiring interpretation, not automatic proof of interception.

Include explanatory context about managed-network TLS inspection, while clearly distinguishing possibilities from verified behavior.

## 10. Mode 5 — Test application

Provide reusable application connectivity profiles.

A profile describes the endpoints an application legitimately requires and the checks necessary to assess basic connectivity.

Support user-defined profiles containing:

- Profile name.
- Description.
- Authorized endpoints.
- Expected protocol.
- Expected port.
- Expected response characteristics, where known.
- Timeout configuration.

Use a versioned JSON or YAML format.

Profiles must be easy to inspect and edit.

Before execution, display the destinations and tests included in the profile.

Do not execute arbitrary shell commands from profile definitions.

Do not collect authentication credentials or require users to disclose API tokens.

The result should explain:

- Which required endpoints responded.
- Which connections failed.
- Which responses were unexpected.
- Which checks were inconclusive.
- Which failures may prevent application functionality.

An endpoint being reachable does not prove that the entire application functions correctly.

Include this limitation in reports.

Initially ship a synthetic profile and a template suitable for a user's own self-hosted application.

Avoid maintaining large lists of third-party services without verified documentation and a maintenance strategy.

## 11. Mode 6 — Compare recordings

Allow users to select two previously saved diagnostic sessions.

Compare relevant observations, including:

- DNS outcomes.
- Connection success or failure.
- Certificate observations.
- HTTP response statuses.
- Protocol availability.
- Observed proxy configuration.
- Response timing.

Example:

    TRACR / Compare recordings

    Baseline:    Session 001
    Comparison:  Session 004

    Check                  Baseline       Comparison
    DNS                    PASS           PASS
    TLS trust              PASS           FAIL
    HTTP status            200            N/A

    2 observations changed.
    1 check could not be completed.

Only compare genuinely comparable observations.

Warn when differences in targets, protocols, probe configuration, platform capabilities or probe versions make direct comparisons unreliable.

Do not infer that every difference represents a policy change.

Support exporting comparison results as Markdown and JSON.

## 12. Mode 7 — Saved reports

Implement local diagnostic session management.

Users should be able to:

- View previous sessions.
- Rename session labels.
- Inspect diagnostic results.
- View recorded evidence.
- Export a session.
- Delete a session.
- Select sessions for comparison.

Store session metadata, individual probe results, evidence, interpretation rules and relevant configuration.

Use a versioned SQLite schema.

Persist completed stages incrementally where practical.

Interrupted sessions must be marked as partial rather than silently discarded or reported as complete.

Support configurable retention and explicit deletion.

Do not store raw network identifiers by default.

Use platform-appropriate application data and configuration directories.

Use owner-only file permissions where supported.

## 13. Mode 8 — Settings

Provide guided configuration categories:

    1  Diagnostic targets
    2  Probe timeouts
    3  Privacy
    4  Appearance
    5  Storage and retention
    0  Back

Show current values and validate user changes.

Provide useful defaults without excessive configuration complexity.

Do not modify operating-system network settings.

The settings interface should use the same navigation conventions as the rest of the application.

## 14. Measurement architecture

Build a reusable diagnostic engine independent of the terminal interface.

Suggested data model:

    Session
      ID
      Label
      StartedAt
      CompletedAt
      Status
      Platform
      Configuration
      ProbeResults
      Findings

    ProbeResult
      ProbeID
      TargetReference
      Stage
      Status
      StartedAt
      Duration
      Evidence
      ErrorCategory
      MeasurementSource
      Limitations

    Finding
      Summary
      ObservationReferences
      Interpretation
      Confidence
      Limitations

Use typed status values such as:

- PASS
- FAIL
- DENIED
- TIMEOUT
- UNAVAILABLE
- SKIPPED
- CANCELED
- INCONCLUSIVE

Keep evidence separate from inferred findings.

Do not represent missing data as zero.

Use monotonic timing for operation durations.

Bound concurrent network requests.

Use context cancellation and reasonable timeouts.

Never block the terminal rendering loop with network operations.

Apply sensible request, response size and redirect limits.

Require explicit approval before expanding a diagnostic beyond its declared destinations. Do not automatically follow cross-origin redirects.

Reject unsupported URL schemes, embedded credentials and malformed inputs.

Do not perform broad port scans, subnet enumeration or hidden background probes.

## 15. Cross-platform implementation

Support:

- macOS ARM64.
- macOS x86-64.
- Linux ARM64.
- Linux x86-64.

Prefer shared networking logic and narrow operating-system-specific adapters.

### macOS

Investigate supported mechanisms for accessing:

- Network interfaces.
- Routing information.
- System DNS configuration.
- System proxy configuration.
- System certificate trust.

Use documented operating-system interfaces where practical.

### Linux

Investigate supported mechanisms for accessing:

- Network interfaces.
- Routing information.
- System DNS configuration.
- Proxy environment settings.
- Available system trust stores.

Support common modern distributions.

Do not assume all Linux systems use NetworkManager or systemd-resolved.

### Shared requirements

Recognize that environment proxy settings and operating-system proxy settings may differ.

Go's default HTTP transport does not automatically implement every operating system's proxy configuration or PAC behavior.

Document which proxy configurations are observed, respected or unsupported.

If TRACR cannot faithfully use a managed system's configured connection path, mark the affected check unavailable or inconclusive. Do not silently fall back to a direct connection.

Handle:

- Missing dependencies.
- VPN interfaces.
- Multiple interfaces.
- IPv4-only environments.
- IPv6-only environments.
- DNS failures.
- Offline devices.
- Restricted permissions.
- Unsupported platform capabilities.

Do not require administrator privileges for normal operation.

Produce a capability matrix based on actual testing.

## 16. Design system

The authoritative visual specification is design.md.

Read it in full and implement it consistently.

The visual identity is inspired by TRON: Legacy and TRON: Ares, but must be adapted into a practical terminal application.

Primary references:

### TRON: Legacy

GMUNK's production portfolio:

https://gmunk.com/TRON-Legacy

Board-room projection and light-table interface graphics:

https://gmunk.com/TRON-Board-Room

Study:

- Grid-based composition.
- Precise alignment.
- Thin linework.
- Compact technical readouts.
- Restrained information hierarchy.

### TRON: Ares

GMUNK's Computer Vision production portfolio:

https://gmunk.com/TRON-Ares-Computer-Vision

Cisco Torres' HUD and UI production work:

https://ciscotorres.tv/ui-work/tron-ares

Study:

- Structured diagnostic information.
- Data-driven visual changes.
- Technical typography.
- Geometric consistency.
- The relationship between data and visual presentation.

Do not copy film assets, branding, logos or exact interface compositions.

### Terminal application references

lazygit:

https://github.com/jesseduffield/lazygit

btop:

https://github.com/aristocratos/btop

Charm Crush:

https://github.com/charmbracelet/crush

Study their actual terminal interactions, keyboard handling, responsiveness and information density.

Do not simply reproduce their layouts.

### Default theme

Use the semantic tokens specified in design.md.

- Canvas: #080B10
- Selection surface: #10242D
- Foreground: #DCECF2
- Muted text: #94A3B8
- Separators: #304752
- Accent cyan: #55DDF5
- Success: #65CFA0
- Warning: #FFB547
- Failure: #FF3545

Cyan is the primary visual identity.

Red is reserved for confirmed failed operations, not speculative security findings.

Amber represents warnings, observed denials and uncertainty.

Centralize all theme tokens.

Provide light, monochrome and ANSI-compatible alternatives.

Respect NO_COLOR, TERM=dumb, terminal color capabilities and explicit user preferences.

Support ASCII fallback rendering.

Do not require a particular terminal font.

## 17. Anti-slop requirements

TRACR must look like a professionally designed networking instrument.

Avoid:

- Giant ASCII logos.
- Fake boot sequences.
- Glitch effects.
- Excessive uppercase headings.
- Decorative gradients.
- Multiple competing accent colors.
- Emoji.
- Unnecessary cards.
- Nested borders.
- Random hexadecimal strings.
- Artificial loading sequences.
- Fake telemetry.
- Animated menu navigation.
- Arbitrary security ratings.
- Redundant screen descriptions.
- Hollywood hacking terminology.
- Generic AI-generated marketing language.

Use:

- Precise character-cell alignment.
- Stable numeric columns.
- Concise labels.
- Consistent spacing.
- Thin separators.
- Functional typography.
- Visible keyboard focus.
- Real operation progress.
- Evidence-backed conclusions.
- Clear error and empty states.

Information must justify its presence on the screen.

Do not add ornamental elements purely to make the application appear futuristic.

TRON-inspired, not TRON-themed.

## 18. Responsive terminal layout

Support at minimum:

- 80 × 24.
- 100 × 30.
- 120 × 40.
- 160 × 50.

The main menu must fit within an 80 × 24 terminal.

At smaller dimensions, simplify the layout or display clear resize guidance while preserving keyboard navigation.

At larger dimensions, introduce additional information only where useful.

Handle resize events without restarting diagnostics, losing input or resetting the selected screen.

Use display-cell-aware Unicode width calculations.

Test:

- Very long URLs.
- Long certificate subjects.
- Long session names.
- CJK text.
- Combining Unicode characters.
- Emoji in external strings.
- Narrow terminals.
- Small terminal heights.

Never allow untrusted strings to corrupt the terminal layout.

## 19. Report exports

Markdown export is a core feature.

Also support structured JSON exports.

Avoid implementing additional export formats until these two are reliable.

A Markdown diagnostic report should contain:

1. Session label and recording time.
2. Diagnostic scope.
3. Platform and supported capabilities.
4. Connection-stage results.
5. Significant observations.
6. Findings and interpretation.
7. Evidence references.
8. Measurement limitations.

Example:

    # TRACR Diagnostic Report

    Session: Application connectivity test
    Status: Complete

    ## Results

    | Stage | Result | Duration |
    |-------|--------|----------|
    | DNS   | PASS   | 12 ms    |
    | TCP   | PASS   | 18 ms    |
    | TLS   | PASS   | 42 ms    |
    | HTTP  | 403    | 68 ms    |

    ## Finding

    The HTTPS connection was established successfully,
    but the HTTP request was denied.

    The source of the denial is unconfirmed.

    ## Limitations

    An HTTP 403 response does not independently establish
    whether an origin server or intermediary denied access.

The example uses synthetic measurements.

Generate findings using deterministic rules, not an LLM.

Escape Markdown syntax in untrusted values.

Do not include executable HTML, embedded remote resources or terminal control sequences.

JSON output must have a documented, versioned schema.

Protect existing files from accidental overwrite.

## 20. Privacy and security

TRACR must be safe to use with private network infrastructure.

By default, redact or pseudonymize identifying network information in saved sessions, logs and shareable exports.

Examples include:

- SSIDs and BSSIDs.
- MAC addresses.
- Internal IP addresses.
- Public IP addresses.
- Internal hostnames.
- Identifying certificate metadata.
- Proxy addresses.
- User-specific network labels.

Preserve enough structural information to understand diagnostic results.

Provide an explicit opt-in for retaining relevant raw network metadata when the user needs it for authorized troubleshooting.

Explain that raw reports may contain sensitive information.

Never collect or persist:

- Passwords.
- Authentication tokens.
- Cookies.
- Proxy credentials.
- Private certificate keys.
- Authorization headers.
- Unnecessary response bodies.

Sanitize:

- Terminal escape sequences.
- Control characters.
- Untrusted URLs.
- Filenames.
- Markdown content.
- External error messages.

Use bounded network responses and secure file creation.

Do not upload recordings.

Do not introduce telemetry.

Do not contact external services without clearly documenting their purpose and allowing the user to select the targets.

Do not add TLS verification bypasses, traffic relays, network restriction circumvention or concealed diagnostic modes.

## 21. Optional direct CLI commands

The guided interface is the primary product.

Provide direct commands for automation and experienced users without requiring them for normal use.

Suggested interface:

    tracr
    tracr diagnose
    tracr trace example.com
    tracr cert example.com
    tracr profile run <profile>
    tracr sessions list
    tracr sessions inspect <id>
    tracr compare <session-a> <session-b>
    tracr export <session-id> --format markdown
    tracr export <session-id> --format json
    tracr doctor
    tracr demo
    tracr version

Use explicit target and scope arguments for non-interactive diagnostics.

Non-interactive commands must not enter alternate-screen mode or request input.

Provide useful help output and documented exit codes.

Write machine-readable output to stdout and operational errors to stderr.

Do not include ANSI styling in JSON output.

Support flags for theme, color and ASCII rendering.

## 22. Suggested architecture

Use a structure similar to:

    tracr/
    ├── cmd/
    │   └── tracr/
    ├── internal/
    │   ├── cli/
    │   ├── tui/
    │   │   ├── screens/
    │   │   ├── components/
    │   │   ├── navigation/
    │   │   └── theme/
    │   ├── diagnostics/
    │   ├── probes/
    │   │   ├── dns/
    │   │   ├── tcp/
    │   │   ├── tls/
    │   │   └── http/
    │   ├── platform/
    │   │   ├── darwin/
    │   │   └── linux/
    │   ├── profiles/
    │   ├── evidence/
    │   ├── findings/
    │   ├── sessions/
    │   ├── storage/
    │   ├── reports/
    │   ├── privacy/
    │   └── config/
    ├── docs/
    ├── testdata/
    ├── design.md
    ├── AGENTS.md
    ├── README.md
    ├── LICENSE
    └── go.mod

This structure is guidance, not a requirement to create empty packages.

Keep the architecture proportional to the application.

Separate networking, evidence, interpretation, persistence and presentation.

Create AGENTS.md with actual project conventions, dependency choices, build commands, test commands and privacy requirements.

Reference design.md from AGENTS.md so future coding agents preserve the visual identity.

Do not duplicate the entire design specification into other files.

## 23. Demo mode

Implement:

    tracr demo

Use deterministic synthetic fixtures to demonstrate:

- Successful connections.
- DNS failures.
- TLS validation errors.
- HTTP access denials.
- Partial recordings.
- Comparison results.

Demo mode must be visibly identified on every screen and in exported reports.

Use demo mode for public screenshots and documentation.

Never silently substitute demo data for real measurements when a diagnostic fails.

## 24. Testing

Implement meaningful unit, integration and terminal interaction tests.

### Diagnostic tests

Use controlled local test fixtures wherever practical.

Test:

- Successful DNS resolution.
- DNS errors.
- Connection refusal.
- Connection timeout.
- TLS validation success.
- TLS validation failure.
- Expired test certificates.
- Hostname mismatch.
- HTTP success responses.
- HTTP 403 responses.
- Unexpected responses.
- Proxy-related limitations.
- Redirect restrictions.
- Cancellation.
- Missing measurements.

Use locally controlled HTTP and TLS servers for repeatable tests.

Do not depend on changing public websites for automated tests.

### Interpretation tests

Verify that:

- HTTP 403 is not automatically labeled as firewall filtering.
- A timeout is not automatically labeled as intentional blocking.
- A changed certificate is not automatically labeled as interception.
- Missing data remains unavailable.
- Every finding references actual observations.
- Partial sessions are not represented as complete.
- Incompatible recordings are not compared as equivalent.

### Privacy tests

Verify that sensitive identifiers do not leak into:

- Default session storage.
- Markdown exports.
- JSON exports.
- Logs.
- Terminal error output.

Test control characters, terminal escape sequences and maliciously formatted response metadata.

### Terminal tests

Test:

- Numbered menu navigation.
- Arrow keys.
- Enter and Escape.
- Main menu navigation.
- Text-input shortcut precedence.
- Cancellation.
- Ctrl+C.
- Terminal state restoration.
- Window resizing.
- Long strings.
- Light and dark themes.
- ANSI fallback.
- Monochrome mode.
- Empty and error states.

Use golden tests for important terminal views.

Where practical, use pseudo-terminal integration tests to verify real keyboard input and alternate-screen behavior.

### Platform verification

Build and test natively on available macOS and Linux systems.

Use CI runners for supported platforms.

Clearly distinguish cross-compilation, native execution, simulated tests and physical network verification.

Do not claim that a platform works merely because its binary compiles.

## 25. Performance targets

Use measurable engineering goals:

- Main menu usable within one second on a documented reference machine.
- No UI blocking during diagnostics.
- Menu navigation responds immediately.
- Cancellation interrupts active probes promptly.
- No unbounded memory growth.
- Idle CPU usage below 1% of one logical core on a documented reference system.
- Ordinary memory usage below 75 MB where practical.
- Large saved session collections remain responsive.

Measure actual results.

Do not fabricate benchmarks.

If targets are missed, investigate the cause and document the remaining limitation.

## 26. Implementation milestones

### Milestone 1 — Feasibility

- Research existing tools.
- Inspect visual references.
- Verify current dependencies.
- Validate networking APIs.
- Identify cross-platform limitations.
- Create a small working diagnostic engine.

### Milestone 2 — Vertical slice

Complete the following workflow:

Launch TRACR → select Trace connection → enter target → confirm scope → perform real diagnostics → inspect evidence → save session → export Markdown.

Verify the entire workflow end to end.

This is the highest-priority milestone.

### Milestone 3 — Core functionality

Implement:

- General diagnosis.
- Certificate inspection.
- Application profiles.
- Persistent sessions.
- Recording comparison.
- Settings.
- JSON exports.
- Privacy controls.

### Milestone 4 — Visual refinement

Implement and refine:

- Centralized theme.
- Numbered navigation.
- Consistent screen structure.
- Responsive layouts.
- Progress and result presentation.
- Error and empty states.
- Alternative terminal color profiles.

Capture actual terminal screenshots.

Compare them against design.md.

Remove visual elements that do not improve functionality or clarity.

### Milestone 5 — Verification

Complete:

- Automated tests.
- Terminal interaction tests.
- Native platform verification.
- Security and privacy review.
- Performance measurements.
- Documentation.
- Packaging.

Prioritize completing reliable core functionality over expanding scope.

## 27. Explicitly deferred features

Do not implement these in the initial release:

- AI-generated diagnostic explanations.
- Cloud-based analysis.
- Full packet capture.
- Intrusion detection systems.
- Continuous background monitoring.
- Decorative session replay.
- Browser dashboards.
- Arbitrary security scoring.
- Automated infrastructure modification.

An optional self-hosted diagnostic server may be considered later for controlled, known-response testing. It must not relay general traffic or function as a proxy or tunnel.

NetWatch integration may also be considered later.

Do not build either integration until TRACR's standalone functionality is complete.

## 28. Public release preparation

Prepare a credible open-source repository.

Include:

- Professional README.
- Concise product description.
- Installation instructions.
- Usage examples.
- Real terminal screenshots using demo or sanitized data.
- Example Markdown report.
- Supported platform capability matrix.
- Troubleshooting documentation.
- Privacy documentation.
- Security disclosure policy.
- Contribution guidelines.
- Changelog.
- MIT license, subject to dependency compatibility.
- GoReleaser configuration.
- GitHub Actions CI.

Prepare distribution for macOS and Linux on ARM64 and x86-64.

Provide reproducible build instructions.

Research potential repository, executable and project naming conflicts before publication.

Do not publish releases, create remote repositories or push changes without explicit approval.

## 29. Primary technical references

Consult official documentation rather than relying on remembered or outdated APIs.

Go:

https://go.dev/doc/

https://pkg.go.dev/net

https://pkg.go.dev/net/http

https://pkg.go.dev/net/http/httptrace

https://pkg.go.dev/crypto/tls

https://pkg.go.dev/crypto/x509

Charm:

https://charm.land/blog/v2/

https://github.com/charmbracelet/bubbletea

https://github.com/charmbracelet/bubbletea/blob/main/UPGRADE_GUIDE_V2.md

https://github.com/charmbracelet/bubbletea/blob/main/examples/fullscreen/main.go

https://github.com/charmbracelet/lipgloss

https://github.com/charmbracelet/bubbles

CLI conventions:

https://clig.dev/

https://no-color.org/

https://github.com/spf13/cobra

Release engineering:

https://goreleaser.com/

Visual references:

https://gmunk.com/TRON-Legacy

https://gmunk.com/TRON-Board-Room

https://gmunk.com/TRON-Ares-Computer-Vision

https://ciscotorres.tv/ui-work/tron-ares

https://github.com/jesseduffield/lazygit

https://github.com/aristocratos/btop

https://github.com/charmbracelet/crush

Inspect the references directly.

Document any significant architectural decisions and the sources informing them.

Do not copy unrelated code or visual assets.

## 30. Definition of done

TRACR is ready for its initial public release when:

1. The application builds for supported macOS and Linux architectures.
2. Running tracr opens the persistent numbered-menu interface.
3. Every primary menu option has implemented functionality.
4. Users can diagnose an authorized connection without memorizing CLI commands.
5. Connection-stage results use real measurements.
6. Findings distinguish observations from hypotheses.
7. Users can inspect certificate information.
8. Users can create and run application connectivity profiles.
9. Diagnostic sessions persist across restarts.
10. Sessions can be compared meaningfully.
11. Markdown and JSON reports are accurate and portable.
12. Sensitive information is protected by default.
13. Unavailable platform capabilities are clearly explained.
14. Network operations do not block the interface.
15. Ctrl+C restores the terminal and cancels active operations.
16. Terminal layouts pass the design.md acceptance criteria.
17. The interface visibly follows the intended TRON-inspired design system.
18. Automated tests pass.
19. Performance measurements are documented.
20. No core functionality depends on placeholder implementations.

## 31. Required final verification

Run the project's actual build and test commands, including equivalents of:

    go fmt ./...
    go vet ./...
    go test ./...
    go test -race ./...
    go build ./cmd/tracr
    govulncheck ./...

Verify the complete interactive workflow using controlled test fixtures and authorized real measurements.

Capture screenshots of:

- Main menu.
- Diagnostic target entry.
- Running diagnosis.
- Successful results.
- Failed connection results.
- Evidence detail.
- Certificate inspection.
- Session comparison.
- Saved reports.
- Empty and error states.

Inspect these screenshots against design.md at the required terminal sizes.

Fix visual defects rather than merely documenting them.

## 32. Final deliverables

At completion, provide:

- Working implementation.
- Repository structure.
- Installation instructions.
- Supported platform capability matrix.
- Actual terminal screenshots.
- Example Markdown and JSON reports.
- Automated test results.
- Exact verification commands and outcomes.
- Measured performance results.
- Security and privacy review.
- Known limitations.
- Remaining native platform verification requirements.

Clearly distinguish implemented, verified, partially implemented and deferred functionality.

Do not claim completion if the core workflow is broken.

## Final instruction

Start by reading design.md and inspecting the visual references. Establish a concise implementation plan, then build the working vertical slice.

TRACR should be a real network diagnostic instrument with an original, restrained TRON-inspired identity, guided terminal navigation and reliable evidence-backed results.

Do not stop at planning. Implement, test, inspect and refine.
