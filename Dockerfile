# syntax=docker/dockerfile:1

# --- builder ---
FROM golang:1.25.6 AS builder

# Set destination for COPY
WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY internal ./internal
COPY cmd ./cmd

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api/


# --- runner ---
FROM alpine:3.22 

COPY --from=builder /api /api

EXPOSE 8080

# Run
CMD ["/api"]