FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /shortener ./cmd/shortener

FROM alpine:3.20
COPY --from=build /shortener /usr/local/bin/shortener
ENV DB_PATH=/data/links.db
VOLUME /data
EXPOSE 8080
CMD ["shortener"]
