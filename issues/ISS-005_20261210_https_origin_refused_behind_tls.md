# Issue: Behind a TLS proxy the browser's https origin is refused

**ID:** `ISS-005_20261210_https_origin_refused_behind_tls`
**Ref:** `ISS-005`
**Date:** 2026-12-10
**Severity:** Medium
**Status:** Open
**Component:** `internal/httpapi/guards.go`
**Affects:** the UI's every write (`web/src/api/client.ts`), the VPS deployment (`deploy/vps/archgm.caddy`)
**Seen on:** found reading the code while deploying 6643905 (v0.3) behind Caddy; worked around before it showed
**Reported by:** found while coding
**Parallel to v0.6:** no, dormant until the owner reopens deployment (the owner, 2026-12-22). Then: after a decision — the owner (or spec-writer) chooses how the scheme is given (a `--public-origin` setting or a scheme on the public address); the fix then touches `internal/httpapi/guards.go` (`newHostCheck`), `internal/cli/serve.go`, `specs/api.md` and `docs/rule_host_and_origin_checked.atom.md`, none of which v0.6 changes; it must not touch the routes or their handlers

---

## Summary

The server accepts as `Origin` only `http://` + the public address (or
`http://localhost:<port>`). Served behind HTTPS, the browser sends
`Origin: https://<name>`, so every UI write would be refused
`forbidden_origin`, and the UI unusable.

---

## What happens

### Expected

The page served at `https://arch.upsilon-hub.com` drives its own server.

### Observed

Without the proxy's mapping, `DELETE` with `Origin: https://arch.upsilon-hub.com`
answers `forbidden_origin`. With `deploy/vps/archgm.caddy`'s
`request_header @ownorigin Origin http://arch.upsilon-hub.com` it works;
a foreign origin is still refused (checked by `deploy/vps/deploy.sh`).

### How to reproduce

1. `ARCHGM_PUBLIC_ADDR=example.test archgm serve`
2. `curl -X DELETE -H 'Host: example.test' -H 'Origin: https://example.test' http://127.0.0.1:8765/v1/games/x`
3. Answer: `forbidden_origin`.

---

## Cause

**Confirmed**: `internal/httpapi/guards.go:29`, the scheme fixed to http:

```go
c := hostCheck{hosts: map[string]bool{public: true}, origins: map[string]bool{"http://" + public: true}}
```

### Where this pattern exists today

Only here.

---

## Spec and intent

- Specs and decisions: `specs/api.md` (Host and Origin are checked), D194.
- Intent records: `rule_host_and_origin_checked` ("the http origin of the public address").
- Verdict: **spec gap**: the rule names http only; serving through TLS was
  never in scope. Its owner decides how the scheme is given (a public
  origin setting such as `--public-origin https://name`, or a scheme on the
  public address).

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | High for any hosted deployment |
| Impact | High without the workaround (UI cannot write), none with it |
| Detectability | High: every UI action fails with "Wrong address" |
| Current mitigation | the Caddy site file maps exactly the own https origin onto the http one |

---

## Recommended fix

**Short term:** the proxy mapping in `deploy/vps/archgm.caddy` (in place).

**Medium term:** accept a configured https public origin in `newHostCheck`.

**Long term:** same.

**Test:** an HTTP test that a write with the configured https origin is
accepted and with another scheme or host refused.

---

## References

- `internal/httpapi/guards.go:27-51`
- `deploy/vps/archgm.caddy`
- `docs/rule_host_and_origin_checked.atom.md`

---

## Change log

- **2026-12-10**: filed.
- **2026-12-22**: triage: still real at main e2a43d36: `newHostCheck` still accepts only `"http://" + public` (`internal/httpapi/guards.go:29`). Parallel to v0.6 annotated: after a decision.
- **2026-12-22**: the owner's word: dormant until deployment is reopened; the VPS stays as it is until v0.5.2 is tagged.
