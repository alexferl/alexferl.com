# syntax=docker/dockerfile:1

# Build stages run on the build host and cross-compile to the target platform,
# so an arm64 host does not produce an amd64 binary (or vice versa).

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS builder
WORKDIR /build

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /build/server .

# Autocert caches certificates here. Create it in the builder stage so the
# distroless runtime has a directory the nonroot user can write to.
RUN mkdir -p /var/cache/certs && chown 65532:65532 /var/cache/certs

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=builder /build/server /server
COPY --from=builder --chown=nonroot:nonroot /var/cache/certs /var/cache/certs

# 80 and 443 for HTTP/HTTPS, 443/udp for HTTP/3.
EXPOSE 80 443 443/udp

USER nonroot:nonroot

ENTRYPOINT ["/server"]
