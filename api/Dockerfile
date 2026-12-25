FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go test ./...

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

FROM alpine:3.25

WORKDIR /app

COPY --from=builder /app/api ./api

EXPOSE 8080

CMD ["./api"]