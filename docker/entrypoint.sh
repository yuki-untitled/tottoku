#!/bin/sh
# 保存先と設定のフォルダを用意し、PUID・PGID の利用者として tottoku を動かす。
# 作るファイルの持ち主を、機械の利用者に合わせるため（NAS のファイル共有から読み書きできるように）。
# 仕様: docs/spec/deploy.md#置き場所と設定
set -eu

PUID="${PUID:-1000}"
PGID="${PGID:-1000}"

if [ "$(id -u)" = "0" ]; then
  for dir in "$TOTTOKU_LIBRARY" "$TOTTOKU_CONFIG"; do
    mkdir -p "$dir" 2>/dev/null || true
    # Docker が作ったばかりのフォルダ（root の持ち物）だけを渡す。利用者のフォルダの中身には手を付けない
    if [ -d "$dir" ] && [ "$(stat -c %u "$dir")" = "0" ]; then
      chown "$PUID:$PGID" "$dir" 2>/dev/null || true
    fi
  done
  exec setpriv --reuid="$PUID" --regid="$PGID" --clear-groups "$@"
fi
exec "$@"
