# syntax=docker/dockerfile:1

FROM denoland/deno:debian-2.6.6 AS frontend
WORKDIR /src
COPY frontend/development ./frontend/development
COPY internal/ui ./internal/ui
RUN cd frontend/development && deno task build:css && deno task build:js

FROM golang:1.26.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=frontend /src/static ./static
RUN go tool templ generate && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/ahadi ./cmd/ahadi

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/ahadi /usr/local/bin/ahadi
COPY --from=frontend /src/static ./static
COPY data/processed ./data/processed
ENV AHADI_ADDR=:8080
ENV AHADI_DATA_DIR=/app/data
EXPOSE 8080
CMD ["ahadi", "serve"]
