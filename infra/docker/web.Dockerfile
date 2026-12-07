FROM golang:1.27.4-alpine AS builder

ARG BUILD_PKG=./services/web/cmd/web
ARG BUILD_BIN=web

WORKDIR /src

COPY go.work go.work.sum ./
COPY shared ./shared
COPY services ./services

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /out/${BUILD_BIN} ${BUILD_PKG}

FROM gcr.io/distroless/static-debian13

ARG BUILD_BIN=web

WORKDIR /app

COPY --from=builder /out/${BUILD_BIN} /app/service
COPY --from=builder /src/services/web/static /static

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/app/service"]
