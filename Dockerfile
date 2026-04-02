FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/aegis-api ./cmd/aegis-api

FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/aegis-api /app/aegis-api
COPY config /app/config

ENV AEGIS_HTTP_ADDR=:8080

EXPOSE 8080

ENTRYPOINT ["/app/aegis-api"]
