#!/usr/bin/env bash
# The check's client step: the web client's own build, into its dist/, which the service embeds,
# then the client's own check, each through the client's mise tasks. mise run check runs it
# before scripts/check.sh.
set -eu
cd "$(dirname "$0")/../.."
mise -C client run build
mise -C client run check
