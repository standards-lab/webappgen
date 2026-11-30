#!/usr/bin/env bash
# The dev loop, which mise run dev runs after building the web client: the client's vite build
# --watch beside air, which rebuilds and restarts the server on each Go, JS, and CSS change
# (.air.toml). Interrupting it stops both.
set -eu
cd "$(dirname "$0")/.."
trap 'kill 0' EXIT INT TERM
(mise -C client exec -- pnpm exec vite build --watch) &
air &
wait
