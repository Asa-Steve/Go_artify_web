# stage 1: Builder
FROM golang:tip-alpine3.22 AS builder

WORKDIR /app

COPY . .
RUN go build -o goartify

# stage 2: Final Runtime
FROM alpine:3.22
COPY --from=builder /app/goartify /goartify

RUN chmod +x /goartify

ENTRYPOINT [ "/goartify" ]