FROM golang:1.26-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/server \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/migrate \
    ./cmd/migrate


FROM alpine:3.23 AS runtime

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder --chmod=755 /app/migrate .
COPY --from=builder --chmod=755 /app/server .
COPY --from=builder /app/migrations ./migrations


FROM runtime AS server

EXPOSE 8000

CMD ["./server"]


FROM runtime AS migration

CMD ["./migrate", "--path", "./migrations", "up"]