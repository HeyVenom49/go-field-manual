# syntax=docker/dockerfile:1

# ---- build stage: the Go tools, used here and thrown away ----
FROM golang:1.27-alpine AS build
WORKDIR /src

# go.mod and go.sum change less often than the code, so this layer (the
# module download) is reused until they change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# VERSION is set by the release: docker build --build-arg VERSION=1.2.0 .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/dukaan ./cmd/dukaan

# ---- run stage: CA certificates, time zones, a nonroot user; no shell ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/dukaan /dukaan
USER nonroot:nonroot
# 8080: the API (DUKAAN_ADDR). 9090: Prometheus metrics (DUKAAN_METRICS_ADDR, Topic 47).
EXPOSE 8080 9090
# The exec form: dukaan is PID 1 and gets SIGTERM itself, so the graceful
# shutdown from Topic 39 runs.
ENTRYPOINT ["/dukaan"]
