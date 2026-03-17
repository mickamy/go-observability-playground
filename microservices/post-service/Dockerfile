FROM golang:1.26.1-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /post-service ./post-service

FROM alpine:3
RUN apk add --no-cache ca-certificates
COPY --from=builder /post-service /post-service
ENTRYPOINT ["/post-service"]
