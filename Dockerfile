FROM golang:1.25-alpine AS builder
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o pi-web-server ./cmd/api

# Этап 2: Финальный образ с Node.js 22 Slim и Pi
FROM node:22-slim
WORKDIR /app

RUN npm install -g --ignore-scripts @earendil-works/pi-coding-agent

COPY --from=builder /src/pi-web-server .
COPY web ./web
COPY roles ./roles

EXPOSE 8086
CMD ["./pi-web-server"]
