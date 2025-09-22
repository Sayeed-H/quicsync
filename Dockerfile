# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the replication agent
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o quicsync-agent ./cmd/replication-agent

# Build the admin server
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o quicsync-admin ./cmd/admin-server

# Final stage for replication agent
FROM alpine:latest AS agent

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/quicsync-agent .

EXPOSE 8443

CMD ["./quicsync-agent"]

# Final stage for admin server
FROM alpine:latest AS admin

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/quicsync-admin .

EXPOSE 3000

CMD ["./quicsync-admin"]