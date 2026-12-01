FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o /gateway-email .

FROM alpine:3.20
COPY --from=builder /gateway-email /usr/local/bin/gateway-email
EXPOSE 8090
CMD ["gateway-email"]
