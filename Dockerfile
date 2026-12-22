# check=skip=FromPlatformFlagConstDisallowed
# @spec-link [[req_game_image]]
# @spec-link [[specification_game_image]]
# @spec-link [[specification_hardware_directory]]
# The game image (MS §5.7): the whole game, built locally and served with
# one command. Never pushed to any registry.
#
#   docker build -t arch_gm .
#   docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
#
# Each FROM is pinned by its linux/amd64 digest, the tag kept before the @
# so that make check-env reads the golang and node versions. The image is
# linux/amd64 only, hence the constant --platform (the check skipped above).
#
# Three stages (v0.2 MS §11.4): web builds the UI, build builds archgm with
# it inside, and the runtime holds archgm alone: no Node reaches the image.

# The UI's build, on the pinned Node with npm at web/package.json's version
# installed over it, as in the development container; its dependencies
# installed with npm ci from the committed lockfile, under web/.npmrc's
# rules. It writes internal/webui/dist, beside web/.
FROM --platform=linux/amd64 node:26.15.1-trixie-slim@sha256:a74d637856659a6f5bb7e8e815a0c9c0be1901711ae0d0279c1e8a53e8d0c27e AS web

RUN npm install --global --ignore-scripts --no-audit --no-fund npm@12.2.3

WORKDIR /src/web
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
# The design tokens, which the UI's styles import from beside web/.
COPY ui_ux/ui_common.css /src/ui_ux/
RUN npm run build

FROM --platform=linux/amd64 golang:1.27.5-trixie@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8 AS build

# Static, through the Makefile (so make check-env applies), for the one
# target.
ENV GOTOOLCHAIN=local \
	CGO_ENABLED=0 \
	GOOS=linux \
	GOARCH=amd64 \
	GOAMD64=v1

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# The UI from the web stage, embedded under the webui tag by build's Go half
# (so make check-env's Go part applies).
COPY --from=web /src/internal/webui/dist internal/webui/dist
RUN make build-go

# The references, generated here by this stage's archgm with make
# generate's arguments: byte for byte the committed ones, and nothing of
# .claude/ in the build context.
RUN mkdir -p /out/reference /out/data \
	&& bin/archgm catalog --audience gm --format md > /out/reference/catalog.md \
	&& bin/archgm catalog --audience player --format md > /out/reference/reference.md \
	&& bin/archgm catalog --audience hardware --format md --hardware hardware --out /out/reference \
	&& cp -r schema /out/reference/schema

FROM --platform=linux/amd64 gcr.io/distroless/static-debian13:nonroot@sha256:89e00a7e78df216bcbf495e7f43135f03ddbd3e98024a4104731872d6c8cf3c6

COPY --from=build /src/bin/archgm /usr/local/bin/archgm
COPY scenarios/ /game/scenarios/
# The hardware catalogue, read at load beside the scenarios (MS v0.4 §7.2).
COPY hardware/ /game/hardware/
COPY --from=build /out/reference/ /game/reference/
# The server's data directory, owned by the image's user (nonroot).
COPY --from=build --chown=65532:65532 /out/data /data

USER 65532:65532
VOLUME /data
EXPOSE 8765
# The address clients reach the server at, behind the published port
# (MS §14.6); another host port needs it set to that port.
ENV ARCHGM_PUBLIC_ADDR=127.0.0.1:8765
CMD ["/usr/local/bin/archgm", "serve", "--addr", "0.0.0.0:8765", "--data", "/data", "--scenarios", "/game/scenarios", "--hardware", "/game/hardware"]
