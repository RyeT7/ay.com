FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o email-service ./internal/app/main.go
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/email-service .
EXPOSE 7988
CMD ["./email-service"]