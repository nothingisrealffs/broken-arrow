# Multi-stage Dockerfile: small final image

FROM golang:1.21-alpine AS builder
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod .
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /fileserver ./main.go

FROM alpine:3.18
# Create an unprivileged user
RUN addgroup -S app && adduser -S -G app app
COPY --from=builder /fileserver /usr/local/bin/fileserver
USER app
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/fileserver"]
CMD ["-addr", ":8085", "-root", "/app"]
