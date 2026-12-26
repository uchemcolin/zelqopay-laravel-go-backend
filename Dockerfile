# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/zelqopay .

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata wget \
	&& adduser -D -H -u 10001 zelqo
COPY --from=build /out/zelqopay /app/app
COPY public ./public
COPY storage ./storage
RUN mkdir -p storage/app/private storage/logs storage/framework \
	&& chown -R zelqo:zelqo /app
USER zelqo
EXPOSE 8000
ENV SERVER_HOST=0.0.0.0
ENV SERVER_PORT=8000
HEALTHCHECK --interval=10s --timeout=3s --retries=10 CMD wget -qO- http://127.0.0.1:8000/up || exit 1
CMD ["./app"]
