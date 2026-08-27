# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/omni-gateway ./cmd/main.go

# Final scratch / distroless stage
FROM alpine:3.20

WORKDIR /root/
COPY --from=builder /app/omni-gateway /usr/local/bin/omni-gateway

EXPOSE 8080

ENTRYPOINT ["omni-gateway"]
CMD ["-port=8080"]
