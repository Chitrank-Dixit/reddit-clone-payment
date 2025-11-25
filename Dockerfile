# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
# COPY go.sum ./ # Uncomment when go.sum exists
RUN go mod download

COPY . .

RUN go build -o /reddit-payments cmd/api/main.go

# Test stage
FROM builder AS tester
CMD ["go", "test", "-v", "./..."]

# Final stage
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /reddit-payments .
COPY .env .

EXPOSE 8080

CMD ["./reddit-payments"]
