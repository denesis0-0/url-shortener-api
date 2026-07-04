FROM golang:1.26.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o url-shortener-api ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/url-shortener-api .

EXPOSE 8080

CMD ["./url-shortener-api"]