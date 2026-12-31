# MetaCensus Temporal server with compile-time Authorizer / ClaimMapper.
#
# The temporalio/server tag must equal the go.temporal.io/server version in
# go.mod: the binary we build is linked against that library, and it has to run
# on the matching upstream image (config schema, admintools, SQL schema).
# `make check` holds the two equal.

FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /temporal-server ./cmd/server

FROM temporalio/server:1.32.3@sha256:58396de462cc6bba5fc9590412ca1a1e7a112f2a1ae048b1db93b0ca5d8aa3a3
# Upstream never rebuilds a release image, so Alpine's fixes are taken here.
USER root
RUN apk upgrade --no-cache
USER temporal
# Replace the stock binary; keep upstream ENTRYPOINT/CMD (expects `start`, TEMPORAL_* env).
COPY --from=build /temporal-server /usr/local/bin/temporal-server
