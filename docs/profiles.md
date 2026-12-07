# Profiles

TRACR supports two versioned local JSON profile formats (max 64 KiB, 1–8 endpoints, 1–30 s per-check timeout). Both list every destination and check on the confirmation screen before any network traffic is sent.

## Network survey profiles

Start from [testdata/network-policy.survey.json](../testdata/network-policy.survey.json). In the TUI, open **Network survey** (`1`) and press `P` on the scope screen to load a custom JSON file, or run:

```sh
./tracr survey --profile ./my-survey.json
```

If you skip loading a file, the built-in default survey checks `google.com` plus your saved default target (if distinct).

### Supported tests

| Test | Target URL requirement | What it measures |
| --- | --- | --- |
| `dns` | Any valid target | System resolver lookup (flags NXDOMAIN or private/unspecified answers as `inconclusive`) |
| `proxy` | Any valid target | Checks whether system routing or environment selects an HTTP(S) proxy (configuration only) |
| `ipv4` | Any valid target | Direct TCP connect to resolved IPv4 addresses on the listed port (skipped when a proxy applies) |
| `ipv6` | Any valid target | Direct TCP connect to resolved IPv6 addresses on the listed port (skipped when a proxy applies) |
| `http` | `http://` | Single `HEAD` request; no redirects, cookies or credentials |
| `https` | `https://` | Single `HEAD` request with strict TLS verification and passive `Alt-Svc` `h3` check |
| `tls_validation` | `https://` | Direct TCP + TLS handshake checking chain trust and hostname match |
| `http3` | `https://` on port `443` | Real verified QUIC/HTTP/3 `HEAD` over UDP 443 (does not follow `Alt-Svc` automatically) |
| `websocket` | `ws://` or `wss://` | HTTP `GET` WebSocket Upgrade handshake (no frames sent) |
| `app_endpoint` | `http://` or `https://` | Single `HEAD` request matched against optional `expected_http_status` (200–599) |

### Outcome definitions

| Outcome | Meaning |
| --- | --- |
| `available` | The check succeeded as defined (e.g. HTTP 2xx or matching expected status, valid Upgrade `101`, verified TLS/QUIC). |
| `explicitly denied` | HTTP `401`, `403`, `407`, or `451`, or proxy `CONNECT` `403`/`407`. Does not identify whether the origin or an intermediary denied it. |
| `unreachable` | TCP connection refused/reset or no route/address. Treated as a transport failure, not proof of intentional blocking. |
| `timed out` | Probe exceeded its configured timeout. Silence does not prove intentional filtering. |
| `unsupported` | Check cannot run safely in the current environment (e.g. no IPv6 address/route, IP literal for DNS, or direct-only check behind a proxy). |
| `inconclusive` | Unexpected HTTP status, failed TLS trust/identity, NXDOMAIN, private DNS answer, or mixed per-address failures. |

## Application profiles

Use **Test profile** (`5` in the menu) or `./tracr profile run <profile.json>` to verify a set of service endpoints and expected HTTP status codes. Start from [testdata/self-hosted.profile.json](../testdata/self-hosted.profile.json):

```json
{
  "version": 1,
  "name": "Self-hosted service template",
  "description": "Replace the example URL and expected status with an endpoint you administer.",
  "timeout_seconds": 5,
  "endpoints": [
    { "url": "https://service.example:443/health", "expected_http_status": 204 }
  ]
}
```

Every endpoint runs `DNS`, `TCP`, `TLS trust` (for HTTPS), and `HTTP HEAD` without redirects or credentials.
