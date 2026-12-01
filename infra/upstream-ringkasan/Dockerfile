FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o /upstream-ringkasan .

FROM alpine:3.20
COPY --from=builder /upstream-ringkasan /usr/local/bin/upstream-ringkasan
EXPOSE 8095
CMD ["upstream-ringkasan"]
