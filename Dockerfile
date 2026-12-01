# tottoku の Docker のイメージ（amd64）。
# 仕様: docs/spec/deploy.md#docker-のイメージ

# ffmpeg を、tools/ffmpeg.json に固定した取得先から取り、SHA-256 を照合して取り出す。照合できなければ止める。
FROM --platform=$BUILDPLATFORM debian:trixie-slim AS ffmpeg
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl jq xz-utils \
 && rm -rf /var/lib/apt/lists/*
COPY tools/ffmpeg.json /tmp/ffmpeg.json
RUN set -eu; \
    url="$(jq -r '."linux-amd64".url' /tmp/ffmpeg.json)"; \
    sum="$(jq -r '."linux-amd64".sha256' /tmp/ffmpeg.json)"; \
    member="$(jq -r '."linux-amd64".member' /tmp/ffmpeg.json)"; \
    curl -fsSL --retry 3 -o /tmp/ffmpeg.tar.xz "$url"; \
    echo "$sum  /tmp/ffmpeg.tar.xz" | sha256sum -c -; \
    mkdir /tmp/ffmpeg; \
    tar -xJf /tmp/ffmpeg.tar.xz -C /tmp/ffmpeg; \
    path="$(find /tmp/ffmpeg -type f -path "*/$member" | head -1)"; \
    test -n "$path"; \
    install -m 0755 "$path" /usr/local/bin/ffmpeg

# Go のビルドは手元の CPU のまま行い、amd64 向けに作る（Mac などでもエミュレーションせずに速く作れる）
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o /out/tottoku ./cmd/tottoku

# 初版は amd64 だけ。compose.yaml の platform、または docker build --platform linux/amd64 で作る
FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata \
 && rm -rf /var/lib/apt/lists/*
COPY --from=ffmpeg /usr/local/bin/ffmpeg /usr/local/bin/ffmpeg
COPY --from=build /out/tottoku /usr/local/bin/tottoku
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh
ENV TZ=Asia/Tokyo \
    PUID=1000 \
    PGID=1000 \
    TOTTOKU_ADDR=:8080 \
    TOTTOKU_LIBRARY=/library \
    TOTTOKU_CONFIG=/config
VOLUME ["/library", "/config"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD ["tottoku", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["tottoku"]
