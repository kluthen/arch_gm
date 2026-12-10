# arch_gm on the VPS

The game image served at **https://arch.upsilon-hub.com**, behind the VPS's
shared Caddy (`~/README_SHARED_CADDY.md` on the VPS: its rules bind us).
For online testing: the server has no accounts, and every visitor shares
every game (issue ISS-004).

| Item | Value |
| --- | --- |
| SSH | `ssh vps` (override with `ARCHGM_VPS`) |
| On the VPS | `~/arch_gm/compose.yaml`, `~/arch_gm/.env` (`ARCHGM_TAG`), this file as `~/arch_gm/README.md` |
| Container | `archgm-web`, the image `arch_gm:<commit>`, port 8765 (no host port) |
| Network | `caddy_archgm`, shared by Caddy and `archgm-web` only |
| Data | volume `archgm-data` (`/data`: the games' saves) |
| Site file | `~/caddy/conf/sites/archgm.caddy`, from `deploy/vps/archgm.caddy` |
| DNS | Route 53, zone `upsilon-hub.com`: `arch` A `51.210.178.153` |

## Deploying

```bash
deploy/vps/deploy.sh            # HEAD's committed tree
deploy/vps/deploy.sh v0.3       # any commit or tag
```

It builds the image on this host from `git archive <ref>` (uncommitted
changes never ship), sends it with `docker save | docker load` (no
registry), restarts `archgm-web` (SIGTERM: the server writes its saves,
then reloads unfinished games on start), installs the site file (backup,
validate, reload, restore on failure), and checks: the API answers over
HTTPS, the own https origin is accepted, a foreign one refused, and every
site of the shared Caddy still answers. It keeps the running image and the
one before it.

A save written by a newer engine may not load in an older one: before
going back a version, look at the games in `archgm-data`.

## Going back

```bash
ssh vps 'docker images arch_gm'                       # the kept tags
ssh vps 'cd ~/arch_gm && sed -i "s/^ARCHGM_TAG=.*/ARCHGM_TAG=<tag>/" .env && docker compose up -d'
```

## Taking it down

```bash
ssh vps 'cd ~/arch_gm && docker compose down'          # games kept in archgm-data
```

The site then answers 502. To remove the site too: delete
`~/caddy/conf/sites/archgm.caddy`, validate and reload (the shared
README's §4), and follow its "Removing an app".

## The Origin mapping

The server accepts only the http origin of its public address
(`rule_host_and_origin_checked`); behind TLS the browser sends
`https://arch.upsilon-hub.com`. The site file rewrites exactly that origin
to its http form; any other origin reaches the server as sent and is
refused. Issue ISS-005 holds the engine side.

## One-time registration (done 2026-12-10)

Per the shared README's §3: `docker network create caddy_archgm`,
`docker network connect caddy_archgm caddy`, the network added to
`~/caddy/compose.yaml` (backup `compose.yaml.bak_20261210_archgm`), the
DNS record, and an entry in the shared README's history.
