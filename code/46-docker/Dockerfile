# syntax=docker/dockerfile:1
# Multi-stage build for the capstone (run from the code/ directory):
#   docker build -f 46-docker/Dockerfile -t shortener:v1.4.0 --build-arg VERSION=v1.4.0 .

# ---- build stage: full Go toolchain, never shipped ----
FROM golang:1.27 AS build
WORKDIR /src

# 1. Dependencies first: this layer is reused until go.mod/go.sum change.
COPY go.mod ./
RUN go mod download

# 2. Then the source. Editing main.go only invalidates layers from here down.
COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION}" \
      -o /out/shortener ./45-capstone/cmd/shortener

# ---- runtime stage: just the binary ----
# distroless/static has CA certificates, tzdata and a nonroot user, no shell.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/shortener /shortener
USER nonroot:nonroot
EXPOSE 8080
ENV ADDR=0.0.0.0:8080
ENTRYPOINT ["/shortener"]
