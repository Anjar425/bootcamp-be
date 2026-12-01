FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
COPY . .
RUN go mod tidy && go build -o /go-notifikasi .

FROM alpine:3.20
COPY --from=builder /go-notifikasi /usr/local/bin/go-notifikasi
EXPOSE 8083
CMD ["go-notifikasi"]
