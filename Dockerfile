# Build stage
FROM golang:1.26.11-alpine AS builder

WORKDIR /build

# CGO is on (the SQLite lineage store needs it), so the build needs a C toolchain.
RUN apk add --no-cache gcc musl-dev

COPY . .

RUN go mod download && \
    CGO_ENABLED=1 GOOS=linux go build -o /build/dimd ./cmd/dimd

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /build/dimd /usr/local/bin/dimd

# The config loader finds its JSON schemas on disk, relative to the working directory.
WORKDIR /opt/dim
COPY --from=builder /build/schemas ./schemas

ENTRYPOINT ["dimd"]
