#!/usr/bin/env bash
# Deploys the game image to the shared VPS, behind its shared Caddy, at
# https://arch.upsilon-hub.com.
#
#   deploy/vps/deploy.sh [<git-ref>]      (default HEAD)
#
# Builds the game image on this host from the committed tree at <ref> (a
# git archive: no uncommitted file reaches it), carries it over with
# docker save | docker load (never through a registry), installs
# ~/arch_gm/compose.yaml and .env (ARCHGM_TAG), starts archgm-web, then
# installs the site file ~/caddy/conf/sites/archgm.caddy: backup, write,
# validate, reload, the backup put back on failure. Touches nothing of the
# other tenants. Ends by checking every site of the shared Caddy answers.
#
# Needs once, by hand (README.md here): the network caddy_archgm, Caddy
# connected to it and listed in ~/caddy/compose.yaml, and the DNS record.
#
# SSH host: $ARCHGM_VPS (default vps).
set -euo pipefail
cd "$(dirname "$0")/../.."

vps=${ARCHGM_VPS:-vps}
host=arch.upsilon-hub.com
ref=${1:-HEAD}

say() { printf '== deploy: %s\n' "$*"; }
die() { echo "deploy: FAILED: $*" >&2; exit 1; }

sha=$(git rev-parse --short=12 "$ref^{commit}") || die "no commit $ref"
tag=arch_gm:$sha
if [ "$ref" = HEAD ] && [ -n "$(git status --porcelain)" ]; then
	say "the working tree has uncommitted changes: they are NOT deployed ($sha only)"
fi

# 0. The one-time registration is in place.
ssh "$vps" 'docker network inspect caddy_archgm >/dev/null 2>&1' \
	|| die "network caddy_archgm missing on $vps (README.md, registration)"
ssh "$vps" 'docker inspect -f "{{json .NetworkSettings.Networks}}" caddy | grep -q caddy_archgm' \
	|| die "caddy is not connected to caddy_archgm (README.md, registration)"
ssh "$vps" 'grep -q caddy_archgm ~/caddy/compose.yaml' \
	|| die "caddy_archgm is not listed in ~/caddy/compose.yaml (README.md, registration)"

# 1. The image, from the committed tree.
if docker image inspect "$tag" >/dev/null 2>&1; then
	say "image $tag already built"
else
	src=$(mktemp -d)
	trap 'rm -rf "$src"' EXIT
	git archive "$sha" | tar -x -C "$src"
	say "building $tag"
	docker build --platform linux/amd64 -t "$tag" "$src"
fi

# 2. Carried to the VPS.
if ssh "$vps" "docker image inspect $tag >/dev/null 2>&1"; then
	say "image $tag already on $vps"
else
	say "sending $tag to $vps"
	docker save "$tag" | gzip -1 | ssh "$vps" 'gunzip | docker load'
fi

# 3. The app.
say "starting archgm-web ($sha)"
ssh "$vps" 'mkdir -p ~/arch_gm'
scp -q deploy/vps/compose.yaml "$vps:arch_gm/compose.yaml"
scp -q deploy/vps/README.md "$vps:arch_gm/README.md"
ssh "$vps" "cd ~/arch_gm && printf 'ARCHGM_TAG=%s\n' $sha > .env && docker compose up -d --wait --wait-timeout 60 2>&1 | tail -3"
ok=
for _ in $(seq 30); do
	if ssh "$vps" "docker exec caddy wget -q -O /dev/null --header 'Host: $host' http://archgm-web:8765/v1/scenarios" 2>/dev/null; then
		ok=1
		break
	fi
	sleep 1
done
[ -n "$ok" ] || { ssh "$vps" 'docker logs --tail 40 archgm-web' >&2; die "archgm-web does not answer from caddy"; }

# 4. The site file: backup, write, validate, reload, restore on failure.
say "installing the site file"
scp -q deploy/vps/archgm.caddy "$vps:/tmp/archgm.caddy.new"
ssh "$vps" bash -s <<'REMOTE'
set -u
cd ~/caddy
site=conf/sites/archgm.caddy
bak=/tmp/archgm.caddy.bak
rm -f "$bak"
[ -f "$site" ] && cp "$site" "$bak"
cat /tmp/archgm.caddy.new > "$site"
if ! docker exec caddy caddy validate --config /etc/caddy/Caddyfile >/tmp/archgm.validate 2>&1; then
	cat /tmp/archgm.validate >&2
	if [ -f "$bak" ]; then cat "$bak" > "$site"; else rm -f "$site"; fi
	echo "site file invalid: previous state restored" >&2
	exit 1
fi
docker exec caddy caddy reload --config /etc/caddy/Caddyfile 2>&1 | grep -v -i 'not formatted' || true
REMOTE

# 5. Checks: ours, then every tenant.
say "checking"
code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 60 "https://$host/v1/scenarios") || true
[ "$code" = 200 ] || die "https://$host/v1/scenarios answered $code"
if curl -s --max-time 20 -X DELETE -H "Origin: https://$host" "https://$host/v1/games/none" | grep -q forbidden_origin; then
	die "the browser's origin is refused: the Origin mapping is not in effect"
fi
curl -s --max-time 20 -X DELETE -H "Origin: https://evil.example" "https://$host/v1/games/none" | grep -q forbidden_origin \
	|| die "a foreign origin is not refused"
for h in $(ssh "$vps" "grep -h -o -E '^[a-z0-9.,: -]+\{' ~/caddy/conf/sites/*.caddy | tr -d '{,' | tr ' ' '\n' | grep -E '^[a-z0-9-]+(\.[a-z0-9-]+)+$' | sort -u"); do
	printf '   %-28s %s\n' "$h" "$(curl -sI --max-time 10 "https://$h" | head -1 | tr -d '\r' || echo 'NO ANSWER')"
done

# 6. Old images: keep the running one and the one before it.
ssh "$vps" "docker images arch_gm --format '{{.Tag}}' | grep -v -x $sha | tail -n +2 | xargs -r -I{} docker image rm arch_gm:{}" >/dev/null || true
say "done: https://$host ($sha)"
