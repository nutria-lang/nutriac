#!/bin/sh
set -eu
accelerated=false
if [ "${1:-}" = --accelerated ]; then
    accelerated=true
    shift
fi
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
if [ "$#" -ne 1 ]; then
    echo "usage: $0 [--accelerated] BINARY_DIRECTORY" >&2
    exit 2
fi
dir=$(CDPATH= cd -- "$1" && pwd)
export GOENV=off GOTOOLCHAIN=local GOWORK=off GOFLAGS='' GOEXPERIMENT=''
unset GOOS GOARCH
expected="go$(cat "$root/scripts/release-go-version.txt")"
actual=$(go env GOVERSION)
if [ "$actual" != "$expected" ]; then
    echo "Nutria size checks require $expected, got $actual" >&2
    exit 1
fi
cd "$root"
if [ "$accelerated" = true ]; then
    exec go run ./internal/cmd/checkbinaries -accelerated "$dir"
fi
exec go run ./internal/cmd/checkbinaries "$dir"
