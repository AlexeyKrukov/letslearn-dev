# Этап 1: Компилируем Go-бэкенд
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY cmd/api/main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o pi-web-server cmd/api/main.go

# Этап 2: Финальный образ с Node.js 22 Slim и Pi
FROM node:22-slim
WORKDIR /app

# Ставим Pi глобально
RUN npm install -g --ignore-scripts @earendil-works/pi-coding-agent

# Копируем скомпилированный сервер, фронт и промпты ролей
COPY --from=builder /src/pi-web-server .
COPY web/index.html .
COPY roles ./roles

EXPOSE 8086
CMD ["./pi-web-server"]