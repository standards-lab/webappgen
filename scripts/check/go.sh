#!/usr/bin/env bash
# The check's Go step: the gates in order (build, vet, gofmt, fix, tidy, test, lint), stopping at
# the first that fails. Vet, fix, and lint take the integration suite too; no gate writes. Gate
# names given as arguments run only those gates, in the order given.
# See README.md
set -euo pipefail
cd "$(dirname "$0")/../.."
scripts/preflight.sh
gates="build vet gofmt fix tidy test lint"
[[ $# -eq 0 ]] || gates="$*"
for gate in $gates; do
  echo "check: go $gate"
  case $gate in
    build) go build ./... ;;
    vet) go vet -tags integration ./... ;;
    gofmt)
      unformatted=$(gofmt -l .)
      if [ -n "$unformatted" ]; then echo "gofmt: unformatted files:"; echo "$unformatted"; exit 1; fi
      ;;
    fix) go fix -diff ./... && go fix -tags integration -diff ./... ;;
    tidy) go mod tidy -diff ;;
    test) go test -race ./... ;;
    lint) golangci-lint run ./... && golangci-lint run --build-tags integration ./... ;;
    *) echo "FAIL: no Go gate named $gate" >&2; exit 2 ;;
  esac
done
