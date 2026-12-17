#!/usr/bin/env bash
# Checks formatting, vet and tests. Run from anywhere: ./scripts/check.sh
set -euo pipefail
cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "These files need gofmt:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
go test -race ./...
