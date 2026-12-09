# check=skip=FromPlatformFlagConstDisallowed
# @spec-link [[req_game_image]]
# @spec-link [[specification_game_image]]
# The game image (MS §5.7): the whole game, built locally and served with
# one command. Never pushed to any registry.
#
#   docker build -t arch_gm .
#   docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
#
# Each FROM is pinned by its linux/amd64 digest, the tag kept before the @
# so that make check-env reads the golang version. The image is
# linux/amd64 only, hence the constant --platform (the check skipped above).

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
RUN make build

# The references, generated here by this stage's archgm with make
# generate's arguments: byte for byte the committed ones, and nothing of
# .claude/ in the build context.
RUN mkdir -p /out/reference /out/data \
	&& bin/archgm catalog --audience gm --format md > /out/reference/catalog.md \
	&& bin/archgm catalog --audience player --format md > /out/reference/reference.md \
	&& cp -r schema /out/reference/schema

FROM --platform=linux/amd64 gcr.io/distroless/static-debian13:nonroot@sha256:89e00a7e78df216bcbf495e7f43135f03ddbd3e98024a4104731872d6c8cf3c6

COPY --from=build /src/bin/archgm /usr/local/bin/archgm
COPY scenarios/ /game/scenarios/
COPY --from=build /out/reference/ /game/reference/
# The server's data directory, owned by the image's user (nonroot).
COPY --from=build --chown=65532:65532 /out/data /data

USER 65532:65532
VOLUME /data
EXPOSE 8765
# The address clients reach the server at, behind the published port
# (MS §14.6); another host port needs it set to that port.
ENV ARCHGM_PUBLIC_ADDR=127.0.0.1:8765
CMD ["/usr/local/bin/archgm", "serve", "--addr", "0.0.0.0:8765", "--data", "/data", "--scenarios", "/game/scenarios"]
