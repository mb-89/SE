#!/bin/bash
# Counts process starts and file opens of one go test run under strace. Usage: count.sh <module dir> <cold|onefile> <file>
set -u
mod=$1; mode=$2; change=$3; S=${SCRATCH:-/tmp}
cd "$mod"; export GOFLAGS=-mod=mod
cp "$change" "$S/orig.go"
export GOCACHE=$(mktemp -d "$S/gocache.XXXX")
if [ "$mode" = onefile ]; then
  go test ./... >/dev/null 2>&1
  printf '\n// SpikeChange is a one-file change of the push-time spike.\nfunc SpikeChange() int { return %s }\n' "1$(date +%N)" >> "$change"
fi
strace -f -qq -e trace=execve,openat -o "$S/strace.out" go test ./... >/dev/null 2>&1
cp "$S/orig.go" "$change"
echo "$mode execve $(grep -c 'execve(' "$S/strace.out") openat $(grep 'openat(' "$S/strace.out" | grep -vc ENOENT)"
rm -rf "$GOCACHE" "$S/strace.out"
