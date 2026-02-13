FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=$(git describe --tags --always 2>/dev/null || echo dev)" \
    -o /app/order ./app/order/cmd/server

# ---

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/order /app/order
COPY app/order/configs /app/configs

EXPOSE 8001 9001

ENTRYPOINT ["/app/order"]
CMD ["-conf", "/app/configs"]
