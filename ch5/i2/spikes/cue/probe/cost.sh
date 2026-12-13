#!/usr/bin/env bash
# Cost of the CUE dependency: binary size, cold build time, start time. Run from the probe folder.
set -euo pipefail
export GOTOOLCHAIN=local GOFLAGS=-trimpath
for p in base withcue; do
  c=$(mktemp -d)
  s=$(date +%s.%N); GOCACHE=$c go build -o /tmp/cost-$p ./cost/$p; e=$(date +%s.%N)
  cold=$(echo "$e - $s" | bc)
  s=$(date +%s.%N); go build -o /tmp/cost-$p ./cost/$p; e=$(date +%s.%N)
  warm=$(echo "$e - $s" | bc)
  rm -rf $c
  size=$(stat -c %s /tmp/cost-$p)
  /tmp/cost-$p >/dev/null
  s=$(date +%s.%N); for i in $(seq 100); do /tmp/cost-$p >/dev/null; done; e=$(date +%s.%N)
  start=$(echo "($e - $s) * 10" | bc)
  printf '%-8s size=%.1f MB cold_build=%.1f s warm_build=%.2f s run=%.2f ms (mean of 100, includes the check)\n' \
    $p $(echo "$size/1000000" | bc -l) $cold $warm $start
done
# What the se module itself is now, for scale.
c=$(mktemp -d)
s=$(date +%s.%N); (cd ../../../../../se && GOCACHE=$c go build -o /tmp/cost-se ./cmd/se 2>/dev/null || GOCACHE=$c go build ./...); e=$(date +%s.%N)
printf 'se now:  size=%s bytes cold_build=%.1f s\n' "$(stat -c %s /tmp/cost-se 2>/dev/null || echo n/a)" $(echo "$e - $s" | bc)
rm -rf $c
