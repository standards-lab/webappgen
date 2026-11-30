#!/usr/bin/env bash
# Prints `<where>: <item> <pin> -> <latest>` for the go directive's minor and any toolchain line,
# each direct Go requirement, each module the service-app kind pins, each mise tool, each of the
# starter's package pins and layer tags, and each GitHub Actions pin behind its latest, and exits 1
# if any; prints nothing when all are current. Reads the network and writes only a scratch
# directory it removes; diagnostics go to stderr.
#
# Each scan captures its command's output in a variable before reading it, so under set -e a scan
# command that fails (a go list missing a go.sum entry) fails currency instead of reporting
# nothing. The go directive follows the current Go minor, with no toolchain line, as the mise pin
# selects the toolchain. Go requirements are checked within their major. The service-app kind's
# pins, its template and gonew's x/tools, are read from their constants by scripts/service-pins.sh
# and checked against their modules' latest. The mise tools include the starter's shared pins, so
# a tool reported here trails in a written project too; mise runs at error level, as it warns on
# every run that a GitHub release has no assets. The starter's package pins and layer tags are
# checked by the starter's own scripts/currency.sh, with its holds, in a project the CLI writes to
# a scratch directory; its mise lines repeat the shared pins checked here, so only its package.json
# lines are kept, and a failure of that script fails currency. Each workflow's actions, the
# release workflow's included, are checked against their repositories' latest releases.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

trailing=""
report() {
  trailing+="$1"$'\n'
}

go_latest=$(MISE_LOG_LEVEL=error mise latest go)
go_minor=$(cut -d. -f1,2 <<<"$go_latest")
gomod=$(go mod edit -json)
directive=$(jq -r .Go <<<"$gomod" | cut -d. -f1,2)
[[ $directive == "$go_minor" ]] || report "go.mod: go $directive -> $go_minor"
toolchain=$(jq -r '.Toolchain // empty' <<<"$gomod")
[[ -z $toolchain ]] || report "go.mod: toolchain $toolchain -> none"

updates=$(go list -m -u -f \
  '{{if and (not .Main) (not .Indirect) .Update}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all)
while read -r line; do
  [[ -z $line ]] || report "go.mod: $line"
done <<<"$updates"

pins=$(scripts/service-pins.sh)
while read -r _ pin; do
  [[ -n $pin ]] || continue
  latest=$(go list -m -json "${pin%@*}@latest" | jq -r .Version)
  [[ ${pin#*@} == "$latest" ]] || report "internal/serviceapp: ${pin%@*} ${pin#*@} -> $latest"
done <<<"$pins"

outdated=$(MISE_LOG_LEVEL=error mise outdated --bump --no-global --json |
  jq -r 'to_entries[] | "\(.key) \(.value.requested) -> \(.value.bump)"')
while read -r line; do
  [[ -z $line ]] || report "mise.toml: $line"
done <<<"$outdated"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go run ./cmd/webappgen new standalone "$work/project" >/dev/null
starter_status=0
starter=$(MISE_TRUSTED_CONFIG_PATHS="$work/project" "$work/project/scripts/currency.sh") ||
  starter_status=$?
while read -r line; do
  [[ $line != "package.json: "* ]] || report "internal/starter/files/${line/package.json:/package.json.tmpl:}"
done <<<"$starter"

uses=$(grep -ho 'uses: *[^ ]*@[^ ]*' .github/workflows/*.yml | sed 's/uses: *//' | sort -u)
while read -r action; do
  [[ -n $action ]] || continue
  repo=$(cut -d/ -f1,2 <<<"${action%@*}")
  latest=$(gh api "repos/$repo/releases/latest" --jq .tag_name)
  [[ ${action#*@} == "$latest" ]] || report ".github/workflows: ${action%@*} ${action#*@} -> $latest"
done <<<"$uses"

if [[ -n $trailing ]]; then
  printf '%s' "$trailing"
  exit 1
fi
exit "$starter_status"
