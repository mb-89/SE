#!/usr/bin/env bash
# SP4 write probes. They write issues, so they run ONLY on the throwaway sandbox repository.
# Not run yet: mb-89/se-sandbox does not exist or is not attached to the session.
set -euo pipefail
R=mb-89/se-sandbox
[ "${1:-}" = "$R" ] || { echo "refused: give $R as the only argument" >&2; exit 2; }
h() { tr -d '\r' | grep -iE '^(HTTP|x-ratelimit-used|etag)' | tr '\n' ' '; echo; }
mk() { gh api "repos/$R/issues" -f title="$1" -f body="${2:-probe}" --jq '{number,id}'; }
body() { python3 -c "import sys; print(sys.argv[2]*int(sys.argv[1]), end='')" "$1" "${2:-a}"; }

echo "== W1 blocked-by: set, read, open-blocker count, remove"
A=$(mk "sp4 blocker"); B=$(mk "sp4 blocked")
AN=$(jq .number <<<"$A"); AID=$(jq .id <<<"$A"); BN=$(jq .number <<<"$B")
gh api -i -X POST "repos/$R/issues/$BN/dependencies/blocked_by" -F issue_id="$AID" | h
gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary
gh api -X PATCH "repos/$R/issues/$AN" -f state=closed --jq .state
gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary

echo "== W2 body limit: 65,536 and 65,537 characters, ASCII and 2-byte characters"
for n in 65536 65537; do for c in a é; do
  printf '%s %s: ' "$n" "$c"
  gh api -X PATCH "repos/$R/issues/$BN" -f body="$(body $n $c)" --jq '.body|length' 2>&1 | tail -1
done; done

echo "== W3 conditional write: PATCH with a stale If-Match"
ET=$(gh api -i "repos/$R/issues/$BN" | tr -d '\r' | grep -i '^etag' | sed 's/^[^:]*: //')
gh api -X PATCH "repos/$R/issues/$BN" -f body="change by another writer" --jq .updated_at
gh api -i -X PATCH -H "If-Match: $ET" "repos/$R/issues/$BN" -f body="write on a stale read" 2>&1 | h

echo "== W4 staleness: seconds from a write until the list head ETag changes"
H="repos/$R/issues?state=all&sort=updated&direction=desc&per_page=1"
ET=$(gh api -i "$H" | tr -d '\r' | grep -i '^etag' | sed 's/^[^:]*: //')
gh api -X PATCH "repos/$R/issues/$AN" -f body="tick" --jq .updated_at; s=$(date +%s.%N)
until gh api -i -H "If-None-Match: $ET" "$H" 2>&1 | grep -q '^HTTP/[0-9.]* 200'; do :; done
echo "head changed after $(echo "$(date +%s.%N) - $s" | bc) s"
