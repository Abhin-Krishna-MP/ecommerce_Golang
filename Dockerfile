# syntax=docker/dockerfile:1

# ---- builder ----
FROM golang:1.24-alpine AS builder

# Install ca-certificates for https access (if needed)
RUN apk add --no-cache ca-certificates git

WORKDIR /app

# copy go.mod and go.sum first to take advantage of Docker cache
COPY go.mod go.sum ./
RUN go mod download

# copy the rest of the source
COPY . .

# build statically (disable cgo)
ENV CGO_ENABLED=0
RUN go build -o /app/server ./main.go    # adjust path if your main is elsewhere

# ---- final image ----
FROM alpine:3.18
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# copy the binary from builder
COPY --from=builder /app/server .

# optional: create non-root user (recommended for security)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

# expose port (match what your app listens on)
EXPOSE 8080

# default command
ENTRYPOINT ["./server"]
