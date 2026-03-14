FROM golang:1.23 AS builder 

WORKDIR /app

COPY . .

RUN go build -o forum .

FROM alpine:latest

EXPOSE 8080

COPY --from=builder /app/forum /app/forum

CMD ["./app/forum", "8080"]
