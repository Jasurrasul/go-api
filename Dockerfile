FROM golang:alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 go build -o go-api .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/go-api .

EXPOSE 8080

ENTRYPOINT ["./go-api"]