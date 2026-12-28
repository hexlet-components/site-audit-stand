# Компилятор работает на архитектуре сборщика и сам собирает программу под нужную.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /site-audit-stand .

# Нужен образ с wget, им compose проекта проверяет готовность сайта.
FROM alpine:3.25
COPY --from=build /site-audit-stand /usr/local/bin/site-audit-stand
USER 65534
EXPOSE 8090-8095
CMD ["site-audit-stand"]
