#!/usr/bin/env bash
# The check's integration step: the integration tier against the built CLI, the full proof of a
# written project included, reading the caches mise run install fills and no network.
set -euo pipefail
cd "$(dirname "$0")/../.."
scripts/preflight.sh
echo "check: integration"
go test -race -count=1 -tags integration ./integration/
