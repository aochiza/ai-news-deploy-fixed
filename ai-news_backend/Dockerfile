FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной код
COPY . .

# Собираем приложение
RUN go build -o main cmd/api/main.go

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем скомпилированный бинарник
COPY --from=builder /app/main .

# Копируем миграции (если есть)
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./main"]