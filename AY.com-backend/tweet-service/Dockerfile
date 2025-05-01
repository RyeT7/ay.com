FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o tweet-service ./internal/app/main.go
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/tweet-service .
EXPOSE 7990
CMD ["./tweet-service"]