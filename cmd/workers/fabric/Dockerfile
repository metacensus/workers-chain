# syntax=docker/dockerfile:1

# The build stage is the same in all three worker Dockerfiles and compiles every
# worker, so `docker buildx bake workers` solves it once for the three images.
# Build natively and cross-compile: no QEMU per target architecture.
# CGO_ENABLED=0 is what golang:alpine already did (it ships no C compiler).
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS buildstage
WORKDIR /src
ARG TARGETOS TARGETARCH VERSION
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags "-X github.com/metacensus/workers-chain/lib/workers/config.Version=${VERSION}" -o /out/ ./cmd/workers/...

FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
RUN apk upgrade --no-cache
COPY --from=buildstage /out/fabric /bin/fabric-worker
USER 65532:65532
ENTRYPOINT ["/bin/fabric-worker"]
