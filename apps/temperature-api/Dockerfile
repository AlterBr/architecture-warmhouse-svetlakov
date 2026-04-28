FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init temperature-api && go build -o temperature-api main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/temperature-api .
EXPOSE 8081
CMD ["./temperature-api"]