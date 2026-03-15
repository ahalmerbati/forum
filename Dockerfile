FROM golang:1.23-alpine AS builder 

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./ 
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o forum-app .

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata sqlite-libs

WORKDIR /app

COPY --from=builder /app/forum-app .
COPY --from=builder /app/web ./web

VOLUME ["/app/db"]

EXPOSE 8080

CMD ["./app/forum", "8080"]
