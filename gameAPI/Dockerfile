## syntax=docker/dockerfile:1.7

# ---- Build stage ----
FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=auto

# Your module (go.mod) and sources live in ./src
WORKDIR /app/src

# Cache deps first
COPY src/go.mod src/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy rest of the source
COPY src/ ./

# Build the server
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/game-api .

# ---- Runtime stage ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

WORKDIR /app

# Copy binary
COPY --from=builder /out/game-api /gameAPI/src/main

# Ensure app user owns working dir so logs can be created
RUN chown -R app:app /app

USER app

ENV GIN_MODE=release \
    PORT=8080

EXPOSE 8080

ENTRYPOINT ["/gameAPI/src/main"]
