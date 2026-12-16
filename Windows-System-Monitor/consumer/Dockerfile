
# Этап сборки
FROM golang:1.26.5-alpine AS builder

WORKDIR /src

# Сначала копируем модули
COPY common/go.mod ./common/go.mod
COPY consumer/go.mod ./consumer/go.mod
COPY consumer/go.sum ./consumer/go.sum

# Загружаем зависимости
WORKDIR /src/consumer
RUN go mod download

# Копируем исходный код
WORKDIR /src
COPY common ./common
COPY consumer ./consumer

# Собираем Linux-версию Consumer
WORKDIR /src/consumer

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /app/consumer .

# Этап запуска
FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/consumer /app/consumer

ENTRYPOINT ["/app/consumer"]
