FROM golang:1.26.1-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /app

ENV GOSUMDB=off

COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/balance-server ./


FROM alpine:3.20

RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /out/balance-server /app/balance-server

USER app

EXPOSE 8080
ENTRYPOINT ["/app/balance-server"]
