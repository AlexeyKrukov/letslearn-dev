FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations

RUN CGO_ENABLED=0 GOOS=linux go build -o pi-web-server ./cmd/api

FROM node:22-slim
WORKDIR /app

RUN npm install -g --ignore-scripts @earendil-works/pi-coding-agent

COPY --from=builder /src/pi-web-server .
COPY web ./web
COPY roles ./roles

EXPOSE 8086
CMD ["./pi-web-server"]
