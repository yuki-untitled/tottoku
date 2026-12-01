# tottoku（とっとく）

サーバーで録画したファイルを一元管理するライブラリです。カット編集もできます。

録画サーバー（denpa など）で録った番組を、どのプレーヤーでも見られる普通のファイルとして手元に「とっとき」、整理して、スマホでも見られるようにします。開発予定で、いまは構想（[docs/spec/](docs/spec/)）を書いている段階です。

## 動かし方（開発中）
Linux（amd64）の Docker で動かします。イメージは公開していないので、このリポジトリから作ります。

```sh
git clone https://github.com/yuki-untitled/tottoku.git
cd tottoku
docker compose up -d --build
```

録画は `./library`、設定は `./config` に置かれます。ポートやファイルの持ち主（`PUID`・`PGID`）は `compose.yaml` で変えられます（[docs/spec/deploy.md](docs/spec/deploy.md)）。いまは起動と動作の確認（`/healthz`）までで、画面はまだありません。

イメージには FFmpeg（GPL）を入れます。取得先と SHA-256 は [tools/ffmpeg.json](tools/ffmpeg.json) に固定しています。

## 兄弟ツール
| | 内容 |
|---|---|
| **[kittoku](https://github.com/yuki-untitled/kittoku)**（切っとく） | PC で、AVCHD・TS・M2TS を無劣化でカット編集するソフト |
| **tottoku**（このリポジトリ） | サーバーで録画したファイルを一元管理するライブラリ。カット編集もできます |

kittoku で切っとく、tottoku でとっとく。tottoku のカット編集には、kittoku のコアを使います。
