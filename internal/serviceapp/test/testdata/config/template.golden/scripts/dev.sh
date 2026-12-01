#!/usr/bin/env bash
# The dev loop, which mise run dev runs: air, which builds the web client, then the server, and
# restarts the server on each change to the client's sources or the service's Go (.air.toml).
set -eu
cd "$(dirname "$0")/.."
exec air
