FROM golang:1.26.1-alpine

RUN apk add --no-cache ca-certificates git

WORKDIR /app/server

ENV GOPROXY=direct
ENV GOSUMDB=off

COPY server/go.mod server/go.sum ./
RUN go mod download

RUN GOPROXY=direct GOSUMDB=off go install github.com/air-verse/air@latest
ENV PATH="/go/bin:${PATH}"

COPY server/ ./

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]
