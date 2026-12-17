#!/usr/bin/env sh
# Checks .claude/se-status.sh with no se, with a se that knows nothing, and with a se that gives counts.
# Run: sh .claude/se-status-test.sh   It works in a scratch copy and touches nothing in the checkout.
set -e
here="$(cd "$(dirname "$0")" && pwd)"; root="$(dirname "$here")"
t="$(mktemp -d)"; trap 'rm -rf "$t"' EXIT
mkdir -p "$t/p/.claude" "$t/p/se/internal/io/releases" "$t/bin"
cp "$here/se-status.sh" "$t/p/.claude/"
cp "$root/se/internal/io/releases/releases.go" "$t/p/se/internal/io/releases/"
v="$(sed -n 's/^const This = "\(.*\)".*/\1/p' "$t/p/se/internal/io/releases/releases.go")"
run() { env PATH="$1:/usr/bin:/bin" CLAUDE_PROJECT_DIR="$t/p" sh "$t/p/.claude/se-status.sh"; cat "$t/p/.se/status.json"; }
fail() { echo "FAIL: $1"; exit 1; }

out="$(run /nonexistent)"
echo "$out" | grep -q "\"version\": \"$v\"" || fail "no se: the version from the repository"
echo "$out" | grep -q '"counts": {}' || fail "no se: no counts (the band shows ??)"
echo "$out" | grep -q '"step"' && fail "no se: no state text"

printf '#!/bin/sh\necho "Q ? N ? S ? I ? W ? E ? C ?"\n' > "$t/bin/se"; chmod +x "$t/bin/se"
run "$t/bin" | grep -q '"counts": {}' || fail "se knows nothing: no counts"

printf '#!/bin/sh\necho "SE, iteration 2: Q 3 N ? S 4 I 0 W 1 E ? C 120"\n' > "$t/bin/se"
out="$(run "$t/bin")"
echo "$out" | grep -q '"counts": {"Q": 3, "S": 4, "I": 0, "W": 1, "C": 120}' || fail "se counts: $out"
echo "$out" | grep -q '"step": "SE, iteration 2"' || fail "se: the state text"

printf '#!/bin/sh\nexit 3\n' > "$t/bin/se"
run "$t/bin" | grep -q '"counts": {}' || fail "a failing se: no counts"
echo "ok: se-status.sh"
