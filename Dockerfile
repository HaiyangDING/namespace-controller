FROM golang:1.22-alpine AS builder

WORKDIR /workspace

# Install build tools
RUN apk add --no-cache ca-certificates git

# Copy go module files first to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build the controller binary
# Adjust -o name if you want a different binary name
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o namespaceclass-controller .

########################
# 2. Runtime stage
########################
FROM gcr.io/distroless/base-debian12

WORKDIR /

# Copy binary from builder
COPY --from=builder /workspace/namespaceclass-controller /namespaceclass-controller

# Use non-root user (optional but recommended)
USER 65532:65532

ENTRYPOINT ["/namespaceclass-controller"]