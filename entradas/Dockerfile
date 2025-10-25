FROM golang:1.24.9-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest

RUN apk --no-cache add ca-certificates
RUN addgroup -g 65532 nonroot && adduser -D -u 65532 nonroot -G nonroot
USER nonroot:nonroot

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 8081

CMD ["./main"]