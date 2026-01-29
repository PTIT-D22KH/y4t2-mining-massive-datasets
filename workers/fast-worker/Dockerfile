# Builder
FROM golang:1.20-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
COPY go ./
RUN cd go && go build -o /out/fast-worker ./

# Final
FROM alpine:3.18
RUN apk add --no-cache ca-certificates docker-cli
WORKDIR /app
COPY --from=builder /out/fast-worker /app/fast-worker
RUN mkdir -p /work
VOLUME ["/work"]
ENTRYPOINT ["/app/fast-worker"]