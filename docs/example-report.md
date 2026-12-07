# TRACR Diagnostic Report

**DEMO — synthetic data; no network measurements.**

Session: Connected  
Recorded: 2026-01-01T12:00:00Z  
Status: COMPLETE  
Platform: Demo fixture

## Scope

Synthetic HEAD request; no network traffic\.

- https\://service\.example\:443 (Direct \(demo\))

Configured stage timeout: 5 s.

## Results

| Evidence | Endpoint | Stage | Result | Duration |
|---:|---:|---|---|---:|
| 1 | 1 | DNS | PASS | 12 ms |
| 2 | 1 | TCP | PASS | 18 ms |
| 3 | 1 | TLS | PASS | 42 ms |
| 4 | 1 | HTTP | PASS 200 | 68 ms |

## Findings

- HTTP 200 OK (evidence 4). Observed response.

## Evidence and measurement limitations

1. **DNS** — System resolver returned 2 addresses. Source: Synthetic fixture.

2. **TCP** — Connected to destination. Source: Synthetic fixture.

3. **TLS** — TLS negotiated; trust and hostname validated. Source: Synthetic fixture.
   TLS: TLS 1\.3; ALPN: h2; trust: validated; hostname: validated.
   Chain item 1: 2025-11-01T12:00:00Z to 2026-03-01T12:00:00Z. CN=service\.example CN=Demo issuing authority Synthetic example \(not a real certificate\) service\.example

4. **HTTP** — HTTP 200 OK. Source: Synthetic fixture.
   HEAD only; redirects are not followed\.
