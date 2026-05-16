# Stage 1: Build Go binary
FROM docker.io/library/golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o downloader .

# Stage 2: Runtime with yt-dlp + ffmpeg
FROM docker.io/library/python:3.12-alpine

RUN apk add --no-cache ffmpeg ca-certificates && \
    pip install --no-cache-dir yt-dlp

WORKDIR /app
COPY --from=builder /app/downloader .

RUN mkdir -p /downloads

ENTRYPOINT ["/app/downloader"]
