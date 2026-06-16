FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /out/channel-gateway ./cmd/server

FROM scratch

WORKDIR /app
COPY --from=build /out/channel-gateway /usr/local/bin/channel-gateway
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY migrations ./migrations
COPY configs ./configs

EXPOSE 8080
CMD ["channel-gateway"]
