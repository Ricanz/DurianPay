FROM golang:1.24-alpine AS build
WORKDIR /app

RUN apk add --no-cache git build-base

COPY go.mod go.sum ./
RUN go mod download
COPY . .


RUN set -eux; \
    MAIN_DIR="$(go env GOPATH >/dev/null 2>&1 || true)"; \
    
    TARGET="$(grep -R --line-number --include='*.go' '^package main' . | head -n 1 | cut -d: -f1 | xargs -I{} dirname {})"; \
    echo "Detected main package dir: ${TARGET}"; \
    CGO_ENABLED=1 GOOS=linux go build -o /app/server "${TARGET}"

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=build /app/server /app/server

ENV PORT=8080
EXPOSE 8080
CMD ["/app/server"]