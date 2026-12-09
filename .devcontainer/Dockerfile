# check=skip=FromPlatformFlagConstDisallowed
# The development environment (MS §5.6, §11.3): the pinned Go toolchain for
# linux/amd64, with the Debian security updates the pinned image lacks, and
# the UI's toolchain: Node copied from the pinned node image, npm installed
# over it at web/package.json's version, and Playwright's Chromium and
# Firefox, at the version web/package-lock.json pins, with their system
# packages. Built from the repository's root:
#
#   docker build --platform=linux/amd64 -f .devcontainer/Dockerfile .
#
# Its golang version moves together with go.mod's toolchain line and the
# game image's build stage, its node version with .node-version, its npm
# version with web/package.json's engines.npm; make check-env checks them.
FROM --platform=linux/amd64 node:26.14.0-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS node

FROM --platform=linux/amd64 golang:1.27.5-trixie@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8

RUN apt-get update \
	&& DEBIAN_FRONTEND=noninteractive apt-get upgrade -y \
	&& rm -rf /var/lib/apt/lists/*

COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/npm
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
	&& ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
	&& npm install --global --ignore-scripts --no-audit --no-fund npm@12.2.3 \
	&& rm -rf /root/.npm

# The browsers live outside the workspace, which is bind-mounted over
# /workspace, and outside any user's home, so that every user finds them.
ENV PLAYWRIGHT_BROWSERS_PATH=/opt/ms-playwright

COPY web/package.json web/package-lock.json web/.npmrc /tmp/web/
RUN cd /tmp/web \
	&& npm ci --no-audit --no-fund \
	&& npx playwright install --with-deps chromium firefox \
	&& chmod -R a+rX "$PLAYWRIGHT_BROWSERS_PATH" \
	&& cd / && rm -rf /tmp/web /root/.npm /var/lib/apt/lists/*

ENV GOTOOLCHAIN=local \
	GOAMD64=v1
