FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o logflow-server ./cmd/server

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/logflow-server .
EXPOSE 8080 50051
CMD ["./logflow-server"]