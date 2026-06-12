FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/api/api ./api/courier.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates gettext

WORKDIR /app/api
COPY --from=builder /app/api/api .
COPY api/etc/ ./etc/
COPY api/entrypoint.sh ./
RUN chmod +x entrypoint.sh

EXPOSE 8889

ENTRYPOINT ["./entrypoint.sh"]
