# 動かし方 — Linux の Docker で動かす

## Issue
なし

## 目的（Why）
tottoku は、録画サーバー（denpa など）と同じ機械でも、別の機械（NAS など）でも、同じ手順で動かせるようにしたい。MP4 の変換に使う ffmpeg の版で結果が変わらないよう、ffmpeg も一緒に入った形で動かす。

## 実現内容（What）

### Docker のイメージ
- tottoku と ffmpeg を 1 つのイメージに入れる。ffmpeg は kittoku と同じ版（FFmpeg 9.1。BtbN の Linux 用ビルド）を、取得先と SHA-256 を固定して入れる。照合できなければイメージを作らない
- 初版は amd64（Intel・AMD の CPU）だけに対応する
- 初版はイメージを公開しない。使う人が、リポジトリの `Dockerfile` と `compose.yaml` から作る（`docker compose up -d --build`）。公開するときは、ffmpeg が GPL なので、FFmpeg のソースも一緒に置く

### 置き場所と設定
| | 既定 | 中身 |
|---|---|---|
| 画面のポート | 8080 | ブラウザで開く。`TOTTOKU_ADDR` で変えられる |
| 保存先 | `/library` | 録画・番組情報・サムネイル（[storage.md](storage.md)）。`TOTTOKU_LIBRARY` で変えられる |
| 設定のフォルダ | `/config` | 設定・ルール・シリーズの決め方・処理の状況。`TOTTOKU_CONFIG` で変えられる |
| 取り込むフォルダ | なし | 使う人が好きな場所に読み取りだけで付け、画面で設定する（[ingest.md](ingest.md#フォルダから取り込む)） |
| 時間帯 | Asia/Tokyo | `TZ` で変えられる（[storage.md](storage.md)） |
| ファイルの持ち主 | 1000:1000 | `PUID`・`PGID` で変えられる。保存先に作るファイルの持ち主を、機械の利用者に合わせる（NAS のファイル共有から読み書きできるように） |

- Docker を使わずに、tottoku のプログラムを直接動かすこともできる（上の環境変数で場所を決める。`PUID`・`PGID` は Docker のときだけ）

### 起動したとき
- 保存先と設定のフォルダが無ければ作る。作れない・書き込めないときは、理由を出して止まる
- ffmpeg が見つからないときは、理由を出して止まる
- 動いているかを確かめる口（`/healthz`）を持ち、Docker の healthcheck に使う

## 受入基準
1. **作って動かす**: amd64 の Linux で、リポジトリの `compose.yaml` のまま `docker compose up -d --build` すると、tottoku が起動し、healthcheck が healthy になる
2. **ffmpeg の固定**: `tools/ffmpeg.json` の SHA-256 を 1 文字変えてイメージを作ると、作るのが失敗する
3. **ffmpeg の版**: 動いているイメージの中の ffmpeg が、FFmpeg 9.1 である
4. **ファイルの持ち主**: `PUID=1001`・`PGID=1001` で動かすと、保存先と設定のフォルダに作られるファイルの持ち主が 1001:1001 になる
5. **書き込めない保存先**: 保存先を読み取りだけで付けて起動すると、保存先に書き込めないことを出して止まる

## 制約・関連機能
- 全体像は [overview.md](overview.md#6-動かす場所)
- ffmpeg の固定のしかたは kittoku の `tools/ffmpeg.json` と同じにする（kittoku の [release.md](https://github.com/yuki-untitled/kittoku/blob/main/docs/spec/release.md)）
- arm64（Raspberry Pi・ARM の NAS）への対応と、イメージの公開は初版より後

## 変更理由
- なし: 利用者と決めた（2026-12-01）。amd64 だけ、イメージは使う人が作る、ポート 8080・保存先 /library・設定 /config・PUID/PGID で持ち主を合わせる
