# Issue: A server exposed beyond loopback has no access control and no limits

**ID:** `ISS-004_20261210_public_server_has_no_access_control`
**Ref:** `ISS-004`
**Date:** 2026-12-10
**Severity:** High
**Status:** Open
**Component:** `internal/httpapi/server.go`
**Affects:** `internal/httpapi/guards.go`, `internal/cli/serve.go`, the server data directory (`/data`), the VPS deployment (`deploy/vps/`, https://arch.upsilon-hub.com)
**Seen on:** VPS deployment of 6643905 (v0.3), 2026-12-10, behind the shared Caddy
**Reported by:** found while coding (deploying v0.3 to the VPS)

---

## Summary

The server was designed for one local player on loopback (api.md §"no
accounts in v0.1"). Deployed on the VPS at a public name, every visitor
shares one server: anyone can list every game, join, act on, change the
speed of or delete another visitor's game, and create games without limit
(each one a running simulation and a save in `/data`).

---

## What happens

### Expected

Not specified: the spec only knows the loopback server, the container
published on the host's loopback, and the playtest server's `--max-games`.

### Observed

`POST /v1/games` from any client with the right Host/Origin creates a game;
`GET /v1/games` lists all of them; `DELETE /v1/games/{id}` removes any.
Verified over https://arch.upsilon-hub.com on 2026-12-10 (create, join,
stream, delete of `first-server-1`).

### How to reproduce

1. `curl -X POST -H 'Origin: https://arch.upsilon-hub.com' -H 'Content-Type: application/json' -d '{"scenario":"first-server"}' https://arch.upsilon-hub.com/v1/games`
2. From another client, `GET /v1/games`: the game is listed; `DELETE` it.
3. Repeat step 1 in a loop: nothing refuses; CPU and `/data` grow.

---

## Cause

**Confirmed**: by design. Host/Origin checks (`internal/httpapi/guards.go:42`)
stop other web pages, not other people; there is no notion of a player, and
no cap on games outside `--playtest`.

### Where this pattern exists today

Every route in `internal/httpapi/guards.go:55-77`.

---

## Spec and intent

- Specs and decisions: `specs/api.md` (the server's guards, "no accounts in
  v0.1"), `specs/repository-and-build.md` §7 (the game image).
- Intent records: `rule_server_loopback_by_default`, `rule_host_and_origin_checked`,
  `req_game_image`.
- Verdict: **spec gap**: hosting for more than one player is unspecified;
  its owner settles who may reach a hosted server and what each visitor may
  touch before the code changes.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Medium: the name is not advertised and is `noindex`, but public |
| Impact | Medium: games of others lost or disturbed; resource exhaustion on a VPS shared with other apps |
| Detectability | Low: nothing logs who did what |
| Current mitigation | none at the proxy; the container has no CPU/memory limit |

---

## Recommended fix

**Short term:** at the proxy, either restrict access (basic auth whose hash
lives in a file imported from outside `sites/`, the shared Caddy forbidding
secrets in site files) or take the site down between test sessions; add
CPU/memory limits to `deploy/vps/compose.yaml`.

**Medium term:** a cap on live games and on games created per client.

**Long term:** a hosting mode in the spec: per-visitor games (a session or
player token owning each game), the game list scoped to its owner.

**Test:** an HTTP test that a game created by one session is neither listed,
joined nor deleted by another.

---

## References

- `internal/httpapi/guards.go:42`, `internal/cli/serve.go:60`
- `deploy/vps/archgm.caddy`, `deploy/vps/compose.yaml`
- `specs/api.md` (the server's guards)

---

## Change log

- **2026-12-10**: filed.
