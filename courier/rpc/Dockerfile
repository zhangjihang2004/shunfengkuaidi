FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/rpc/rpc ./rpc/courier.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates gettext

WORKDIR /app/rpc
COPY --from=builder /app/rpc/rpc .
COPY rpc/etc/ ./etc/
COPY rpc/entrypoint.sh ./
RUN chmod +x entrypoint.sh

EXPOSE 9001

ENTRYPOINT ["./entrypoint.sh"]
