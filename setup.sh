#!/usr/bin/env bash
TARGET="$1"
PORT="$2"

ssh -p "$PORT" "$TARGET" ls /usr/lib/x86_64-linux-gnu/libnvoptix.so.1
scp -P "$PORT" ./run.sh "$TARGET":run.sh
scp -P "$PORT" ./render "$TARGET":render

#echo ssh -p "$PORT" "$TARGET"
