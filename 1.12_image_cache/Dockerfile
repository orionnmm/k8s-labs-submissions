FROM golang:1.27 AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o image_cache .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=builder /app/image_cache .
COPY --from=builder /app/templates ./templates

CMD ["./image_cache"]
