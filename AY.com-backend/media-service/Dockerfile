FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o media-service ./internal/app/main.go
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/media-service .
EXPOSE 7988
CMD ["./media-service"]