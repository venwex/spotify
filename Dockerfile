FROM golang:1.25.10-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o app ./cmd/api

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/app ./

CMD ["./app"]