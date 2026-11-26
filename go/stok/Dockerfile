FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
COPY . .
RUN go mod tidy && go build -o /go-stok .

FROM alpine:3.20
COPY --from=builder /go-stok /usr/local/bin/go-stok
EXPOSE 8081
CMD ["go-stok"]
