FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /app/afya-api ./cmd/api

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/afya-api /app/afya-api
COPY .env.example /app/.env.example
COPY .env.docker.example /app/.env.docker.example
COPY .env.production.example /app/.env.production.example

EXPOSE 8080

CMD ["/app/afya-api"]
