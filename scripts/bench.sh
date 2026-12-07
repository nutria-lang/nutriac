#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
umask 077
tmp="$(mktemp -d "${TMPDIR:-/tmp}/nutria-bench.XXXXXX")"
trap 'rm -rf -- "$tmp"' EXIT
export GOMAXPROCS=1 CGO_ENABLED=0
export NUTRIA_BENCH_BIN="$tmp/nutria"
printf '# interpreter checkout: %s\n' "$(git rev-parse HEAD)"
printf '# toolchain: %s\n' "$(go version)"
printf '# system: %s\n' "$(uname -sm)"
if [[ "$(uname -s)" == Darwin ]]; then
  printf '# macOS: %s\n' "$(sw_vers -productVersion)"
fi
printf '# GOMAXPROCS=1 CGO_ENABLED=0; CLI build excluded\n'
go build -o "$NUTRIA_BENCH_BIN" ./cmd/nutria
go test ./compiler -run '^$' -bench '^BenchmarkNutria$' -benchtime=250ms -count=7 -cpu=1 "$@"
