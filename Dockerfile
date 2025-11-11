# Многоступенчатая сборка
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем файлы модулей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники из папки app
COPY app/ ./

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o orgon-map .

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем собранное приложение
COPY --from=builder /app/orgon-map .

EXPOSE 8080

CMD ["./orgon-map"]

