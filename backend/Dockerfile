# --- Builder ---
FROM golang:1.25-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/seo-checker ./cmd/server

# --- Runner ---
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 1001 -S seo && adduser -S seo -u 1001 -G seo
WORKDIR /app
COPY --from=builder /out/seo-checker /app/seo-checker
USER seo
EXPOSE 8080
ENV APP_PORT=8080
CMD ["/app/seo-checker"]