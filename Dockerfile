FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/bin/server /app/server
COPY config.yaml /app/config.yaml

EXPOSE 8080
CMD ["/app/server", "-config", "/app/config.yaml"]
