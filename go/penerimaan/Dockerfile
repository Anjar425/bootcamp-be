FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
COPY . .
RUN go mod tidy && go build -o /go-penerimaan .

FROM alpine:3.20
COPY --from=builder /go-penerimaan /usr/local/bin/go-penerimaan
EXPOSE 8082
CMD ["go-penerimaan"]
