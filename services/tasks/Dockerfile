# ── Stage 1: сборка ────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Копируем только go.mod сначала — кэш зависимостей
COPY go.mod ./
RUN go mod download

# Копируем исходный код
COPY . .

# Сборка статического бинарника (CGO_ENABLED=0 — нет зависимости от libc)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bin/tasks ./services/tasks/cmd/tasks

# ── Stage 2: минимальный образ ─────────────────────────────────────────────
FROM gcr.io/distroless/static:nonroot

# Копируем только бинарник
COPY --from=builder /bin/tasks /tasks

EXPOSE 8082

ENTRYPOINT ["/tasks"]
