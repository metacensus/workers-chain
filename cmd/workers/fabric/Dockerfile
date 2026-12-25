# syntax=docker/dockerfile:1

# The build stage is the same in all three worker Dockerfiles and compiles every
# worker, so `docker buildx bake workers` solves it once for the three images.
# Build natively and cross-compile: no QEMU per target architecture.
# CGO_ENABLED=0 is what golang:alpine already did (it ships no C compiler).
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS buildstage
WORKDIR /src
ARG TARGETOS TARGETARCH VERSION
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags "-X github.com/metacensus/workers-chain/lib/workers/config.Version=${VERSION}" -o /out/ ./cmd/workers/...

FROM alpine:3.25
COPY --from=buildstage /out/fabric /bin/fabric-worker
ENTRYPOINT ["/bin/fabric-worker"]
