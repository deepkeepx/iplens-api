# --- Build Stage ---
FROM golang:1.22-alpine AS builder

# 🔴 IMPORTANT: Install git, required for Go to download external dependencies inside the container
RUN apk add --no-cache git

WORKDIR /build

# Use Go proxy for faster downloading in some regions
ENV GOPROXY=https://goproxy.cn,direct

# Copy source code
COPY go.mod ./
COPY main.go ./

# Automatically resolve dependencies and generate go.sum
RUN go mod tidy

# Multi-architecture build arguments
ARG TARGETOS
ARG TARGETARCH

# Compile
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o iplens-api .

# --- Runtime Stage ---
FROM alpine:3.19

# Install timezone data and CA certificates, create a non-root user
RUN apk --no-cache add ca-certificates tzdata curl && addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /build/iplens-api /app/iplens-api

# Copy the data directory into the image (Zero-config deployment)
COPY data /app/data

# Change ownership to the non-root user
RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/iplens-api"]