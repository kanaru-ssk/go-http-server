# syntax=docker/dockerfile:1

# ビルドはホストのアーキテクチャで行い、Go のクロスコンパイルで対象のアーキテクチャ向けにビルドする。
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
RUN --mount=type=bind,target=. \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 実行用のイメージにはシェルなどを含まない distroless を使い、非 root ユーザーで実行する。
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
