# Build stage
FROM golang:1.21 AS builder

WORKDIR /app

# Copy go.mod and download dependencies
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o service .

# Runtime stage
FROM alpine:3.18

WORKDIR /app

COPY --from=builder /app/service .

EXPOSE 8080

CMD ["./service"]
