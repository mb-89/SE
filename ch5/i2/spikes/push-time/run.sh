#!/bin/bash
# Times go test and Vale for the push-time spike. Usage: run.sh <module dir> <label> <file to change>
# Writes "label scenario seconds" lines to stdout. Cold: an empty Go build cache. The module cache stays (downloads
# are network waits). The OS page cache cannot be dropped in this container.
set -u
mod=$1; label=$2; change=$3
S=${SCRATCH:-/tmp}
here=$(cd "$(dirname "$0")" && pwd)
t() { local s e; s=$(date +%s.%N); "$@" >/dev/null 2>&1; local rc=$?; e=$(date +%s.%N); awk -v s="$s" -v e="$e" -v rc=$rc 'BEGIN{printf "%.2f%s", e-s, (rc?" FAIL":"")}'; }
row() { echo "$label $1 $2"; }
cd "$mod"
cp "$change" "$S/orig.go"
export GOFLAGS=-mod=mod
row reftask "$("$S/bin/reftask" | awk '{print $2}')"
cache=$(mktemp -d "$S/gocache.XXXX")
export GOCACHE=$cache
row test-cold "$(t go test ./...)"
row test-warm-cached "$(t go test ./...)"
row test-warm-count1 "$(t go test -count=1 ./...)"
printf '\n// SpikeChange is a one-file change of the push-time spike.\nfunc SpikeChange() int { return %s }\n' "1$(date +%N)" >> "$change"
row test-onefile "$(t go test ./...)"
cp "$S/orig.go" "$change"; go test ./... >/dev/null 2>&1
printf '\n// SpikeChange is a one-file change of the push-time spike.\nfunc SpikeChange() int { return %s }\n' "1$(date +%N)" >> "$change"
out=$(go test ./... 2>&1)
row onefile-reran "$(echo "$out" | grep '^ok' | grep -vc '(cached)')"
row onefile-cached "$(echo "$out" | grep -c '(cached)')"
row vet-onefile "$(t go vet ./...)"
cp "$S/orig.go" "$change"
row test-onefile-revert "$(t go test ./...)"
# emulated managed machine: SCAN_MS per process start (compiler, linker, every test binary)
cache2=$(mktemp -d "$S/gocache.XXXX")
export GOCACHE=$cache2 SCAN_MS=${SCAN_MS:-100}
row test-cold-scan "$(t go test -toolexec "$here/scan.sh" -exec "$here/scan.sh" ./...)"
go test -toolexec "$here/scan.sh" ./... >/dev/null 2>&1
printf '\n// SpikeChange is a one-file change of the push-time spike.\nfunc SpikeChange() int { return %s }\n' "1$(date +%N)" >> "$change"
row test-onefile-scan-toolexec "$(t go test -toolexec "$here/scan.sh" ./...)"
cp "$S/orig.go" "$change"
rm -rf "$cache" "$cache2"
