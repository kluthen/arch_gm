# The development environment (MS §5.6): the pinned Go toolchain for
# linux/amd64, with the Debian security updates the pinned image lacks.
# Its golang version moves together with go.mod's toolchain line and the
# game image's build stage; make check-env checks all three.
# @spec-link [[specification_development_container]]
FROM --platform=linux/amd64 golang:1.27.4-trixie@sha256:e65b9442d27a8cbb2fde9128832d75154664528d8ab6b5b6e951800d613cc12a

RUN apt-get update \
	&& DEBIAN_FRONTEND=noninteractive apt-get upgrade -y \
	&& rm -rf /var/lib/apt/lists/*

ENV GOTOOLCHAIN=local \
	GOAMD64=v1
