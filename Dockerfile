# syntax=docker/dockerfile:1.6

FROM golang:1.27-alpine AS builder

WORKDIR /src

# Кэш слоёв: сначала только go.mod/go.sum, затем весь код.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 — статическая линковка (нужно для distroless/scratch).
# -ldflags="-s -w" — убрать debug-инфу, бинарник меньше.
# -trimpath — убрать абсолютные пути из бинарника (воспроизводимость).
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/server .

# ---------- Stage 2: runtime ----------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder /out/server /server

# Distroless nonroot: уже есть пользователь nonroot (65532), ca-certificates.
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/server"]