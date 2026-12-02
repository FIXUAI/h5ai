# syntax=docker/dockerfile:1
ARG GO_VERSION=1.27.4
FROM --platform=$BUILDPLATFORM node:24.19.0-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json tsconfig.json vite.config.ts ./
COPY web ./web
COPY scripts/embed-web.mjs ./scripts/embed-web.mjs
RUN mkdir -p internal/server && npm ci --ignore-scripts && npm run build

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=frontend /src/web/dist ./internal/server/assets
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /h5ai ./cmd/h5ai

FROM debian:13-slim
COPY --from=build /h5ai /usr/local/bin/h5ai
USER 65532:65532
EXPOSE 25025
ENTRYPOINT ["/usr/local/bin/h5ai"]
