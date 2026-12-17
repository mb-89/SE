#!/usr/bin/env sh
# SP6 throw-away writer: stands in for SE. It writes the row file every 2 s with a counter.
# Usage: writer.sh <project dir> [count]
d="$1/.se"; mkdir -p "$d"; n=0; max="${2:-1000000}"
while [ "$n" -lt "$max" ]; do
  n=$((n+1))
  printf 'SE 0.2 · Q 2 · N 1 · S 0 · I 3 W 1 E 0 C 0 · WP-12 · ? · tick %d\n' "$n" > "$d/status.tmp"
  mv "$d/status.tmp" "$d/status.txt"
  sleep 2
done
