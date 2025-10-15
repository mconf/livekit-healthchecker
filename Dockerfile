# Build stage
FROM golang:1.24 as builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . ./

RUN go build -o ./build/lk-healthcheck ./

# Running stage
FROM debian:bookworm-slim

COPY --from=builder /app/build/lk-healthcheck /usr/bin/lk-healthcheck

CMD ["/usr/bin/lk-healthcheck"]
