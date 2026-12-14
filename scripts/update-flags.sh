#!/bin/sh
set -eu
key=${YOHAKU_UPDATE_PUBLIC_KEY:-}
if [ -n "$key" ]; then
    echo "-X github.com/egoist/mygo.packageUpdateFeed=https://github.com/topit/yohaku/releases -X github.com/egoist/mygo.packageUpdateKey=$key -X yohaku/internal/updates.publicKey=$key"
fi
