FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -tags nogui -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" -o /out/openwises-gateway . \
    && mkdir -p /config/home /config/cache /config/data /config/state

# A shell for the container's terminal: NAS panels (Synology, 1Panel,
# Portainer) open /bin/bash or /bin/sh, and distroless has neither, so a
# terminal there failed with "stat /bin/bash: no such file or directory".
# Debian 12's bash (with the libtinfo it links), which runs on the glibc of
# distroless's own Debian 12, and busybox for ls, cat and the like.
FROM debian:12-slim AS shell
RUN mkdir -p /out/bin /out/lib \
    && cp /bin/bash /out/bin/bash \
    && cp -L "$(ldd /bin/bash | awk '/libtinfo/ {print $3}')" /out/lib/

FROM busybox:1.37-uclibc AS busybox

# cc, not static: plugins run on Bun, which openwises-gateway downloads on first use
# and which needs glibc (static has no libc at all, and Bun's musl build
# would need musl). cc is static plus glibc, libgcc and libstdc++.
FROM gcr.io/distroless/cc-debian12:nonroot

COPY --from=build /out/openwises-gateway /openwises-gateway
COPY --from=busybox /bin/busybox /bin/busybox
COPY --from=shell /out/bin/bash /bin/bash
COPY --from=shell /out/lib/ /usr/lib/
# busybox's commands, and openwises-gateway on PATH, so `openwises-gateway accounts add …` works
# in that terminal
USER root
RUN ["/bin/busybox", "sh", "-c", "/bin/busybox --install -s /bin && mkdir -p /usr/local/bin && ln -s /openwises-gateway /usr/local/bin/openwises-gateway"]
USER nonroot
COPY --from=build --chown=65532:65532 /config /config

# Everything openwises-gateway and the sign-ins it manages write goes into the volume:
# its own files (/config/openwises-gateway), sign-ins kept where an agent keeps them
# (~/.codex, ~/.claude…, under HOME), and the cache holding Bun and the
# model catalog. openwises-gateway makes the folders a volume from an older image
# lacks.
ENV HOME=/config/home \
    XDG_CONFIG_HOME=/config \
    XDG_CACHE_HOME=/config/cache \
    XDG_DATA_HOME=/config/data \
    XDG_STATE_HOME=/config/state \
    OPENWISES_GATEWAY_ADDR=0.0.0.0:3425

VOLUME /config

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/openwises-gateway", "healthcheck"]

EXPOSE 3425 3430

ENTRYPOINT ["/openwises-gateway"]
CMD ["serve"]
