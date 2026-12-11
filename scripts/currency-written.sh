#!/usr/bin/env bash
# Prints `<where>: <item> <pin> -> <latest>` for each pin of what the CLI writes that trails its
# latest, the pins scripts/currency.sh doesn't scan, and exits 1 if any; prints nothing when all
# are current. mise run currency runs it after scripts/currency.sh. Reads the network and writes
# only a scratch directory it removes; diagnostics go to stderr.
#
# The service-app kind's pins, its template and gonew's x/tools, are read from their constants by
# scripts/service-pins.sh and checked against their modules' latest. The starter's package pins and
# layer tags are checked by the starter's own scripts/currency.sh, with its holds, in a project the
# CLI writes to a scratch directory; its mise lines repeat the CLI's pins, which
# scripts/currency.sh checks, so only its package.json lines are kept, and a failure of that
# script fails this one. Each scan captures its command's output in a variable before reading it,
# so under set -e a scan command that fails fails currency instead of reporting nothing.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

trailing=""
report() {
  trailing+="$1"$'\n'
}

pins=$(scripts/service-pins.sh)
while read -r _ pin; do
  [[ -n $pin ]] || continue
  latest=$(go list -m -json "${pin%@*}@latest" | jq -r .Version)
  [[ ${pin#*@} == "$latest" ]] || report "internal/serviceapp: ${pin%@*} ${pin#*@} -> $latest"
done <<<"$pins"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go run ./cmd/webappgen new standalone "$work/project" >/dev/null
starter_status=0
starter=$(MISE_TRUSTED_CONFIG_PATHS="$work/project" "$work/project/scripts/currency.sh") ||
  starter_status=$?
while read -r line; do
  [[ $line != "package.json: "* ]] || report "internal/starter/files/${line/package.json:/package.json.tmpl:}"
done <<<"$starter"

if [[ -n $trailing ]]; then
  printf '%s' "$trailing"
  exit 1
fi
exit "$starter_status"
