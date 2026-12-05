# Implementation decisions

## Feasibility and plan

- `dig` is useful for inspecting DNS protocol responses, but the application's system resolver path is the one that matters here (hosts files and split DNS can differ). Use Go's normal resolver. `curl` distinguishes lookup, connect and TLS timing; borrow that measurement boundary, not its output parser. `openssl s_client` offers chain inspection but has different trust behavior by default; use Go TLS with native trust roots and no insecure retries. Traceroute hops are not part of a connection trace and are deferred.
- Verified current stable module versions via the Go module proxy; followed Bubble Tea's v2 fullscreen example for declarative alternate-screen handling. Use Bubbles for editing and Lip Gloss for semantic styling; leave line breaks and layout under application control.
- Build and verify the authorized single-target trace and local record/export first. Then reuse the same engine for certificates, profiles and general diagnostics; implement comparison, settings and deterministic offline demos. Finish by verifying local fixtures, terminal input, visual layout and packaging.
- Use pure-Go SQLite plus versioned JSON records so storage needs neither a system SQLite command nor CGo. Keep measured evidence and interpretations separate; preserve only structured, allowlisted findings by default rather than trying to scrub arbitrary error strings.

## Interface research

- [GMUNK Board Room](https://gmunk.com/TRON-Board-Room) and [TRON: Legacy](https://gmunk.com/TRON-Legacy): disciplined grid and restrained linework. The terminal adapts the hierarchy with one rule, fixed columns and sparse cyan focus, not projected imagery.
- [GMUNK Ares Computer Vision](https://gmunk.com/TRON-Ares-Computer-Vision) and [Cisco Torres Ares](https://ciscotorres.tv/ui-work/tron-ares): technical telemetry and layered response states. TRACR applies that only to live stage and evidence changes. Red and amber are semantic rather than ornamental.
- [lazygit](https://github.com/jesseduffield/lazygit), [btop](https://github.com/aristocratos/btop) and [Crush](https://github.com/charmbracelet/crush) inform keyboard-first interaction and readout density; no external assets are included.

## Measurement limits

- A trace is one HTTP HEAD request per endpoint, with no redirects, credentials, cookies or body capture. Certificate mode uses the same verified TLS handshake. The declared HEAD request supports the HTTP(S) proxy path and does not retry around trust errors.
- Direct checks resolve once with the system resolver, then connect in resolver order within a shared stage timeout. This makes DNS and TCP timing independent, but does not replicate browser address racing or HTTP/3.
- Destination DNS/TCP are unavailable when delegated to a proxy. Native macOS proxy and PAC configurations are detected but not evaluated; checks stop rather than assuming direct routing. Linux honors the process HTTP(S) environment proxy; desktop-specific proxy configuration is not discovered.
- Retention is enforced at startup. Sessions are checkpointed as partial before dialing and after completed observations; completion is committed only when the engine returns. Default exports omit comparison keys and identifying metadata.
- Network Policy Survey uses the standard library except for pure-Go [quic-go v0.66.0](https://github.com/quic-go/quic-go/releases/tag/v0.66.0), pinned for a real verified HTTP/3 handshake and HEAD over UDP 443. Alt-Svc from a listed HTTPS test is evidence only; the survey neither follows the advertisement nor assumes absence means a blocked UDP path. Native trust verification, timeouts and cancellation still apply.
- A survey is an explicit list of destination/test pairs. It never tests ports or alternate routes discovered during the survey. Compare changes in outcomes rather than latencies, and treat missing observations as incomparable. The result does not infer policy intent from DNS anomalies, failed trust or transport errors.

## Release preparation

The name TRACR is not unique. [Google DeepMind's Tracr](https://github.com/google-deepmind/tracr) is an interpretability library, and [Tracr](https://www.tracr.com) is a diamond provenance platform. They are separate projects. This cursory review is not trademark clearance; review naming before publishing packages or a release.
