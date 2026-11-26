FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
COPY . .
RUN go mod tidy && go build -o /go-ekspor .

FROM alpine:3.20
COPY --from=builder /go-ekspor /usr/local/bin/go-ekspor
EXPOSE 8084
CMD ["go-ekspor"]
