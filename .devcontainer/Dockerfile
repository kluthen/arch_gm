# The development environment (MS §5.6): the pinned Go toolchain for
# linux/amd64, with the Debian security updates the pinned image lacks.
# Its golang version moves together with go.mod's toolchain line and the
# game image's build stage; make check-env checks all three.
FROM --platform=linux/amd64 golang:1.27.5-trixie@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8

RUN apt-get update \
	&& DEBIAN_FRONTEND=noninteractive apt-get upgrade -y \
	&& rm -rf /var/lib/apt/lists/*

ENV GOTOOLCHAIN=local \
	GOAMD64=v1
