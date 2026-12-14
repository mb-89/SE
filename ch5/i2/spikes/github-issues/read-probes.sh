#!/usr/bin/env bash
# SP4 read probes. Read only: every call is a GET on the repository named in $1 (default mb-89/SE).
# Prints the status and X-RateLimit-Used of each call. The token is shared with other sessions,
# so compare "used" between neighbouring lines, not over the whole run.
set -euo pipefail
R=${1:-mb-89/SE}
h() { tr -d '\r' | grep -iE '^(HTTP|x-ratelimit-used|etag)' | tr '\n' ' '; echo; }
etag() { tr -d '\r' | grep -i '^etag' | sed 's/^[^:]*: //'; }

echo "== P1 conditional list: 1 x 200, then 20 x If-None-Match"
H="repos/$R/issues?state=all&sort=updated&direction=desc&per_page=1"
ET=$(gh api -i "$H" | etag)
gh api -i "$H" | h
for i in $(seq 20); do gh api -i -H "If-None-Match: $ET" "$H" 2>&1 | h; done
gh api -i "$H" | h

echo "== P2 full list, 100 per page, sorted by creation: pages, items, bytes, seconds"
mkdir -p "${TMPDIR:-/tmp}/sp4pages"; D="${TMPDIR:-/tmp}/sp4pages"
L="repos/$R/issues?state=all&sort=created&direction=asc&per_page=100"
p=1
while :; do
  s=$(date +%s.%N); gh api -i "$L&page=$p" > "$D/$p.txt"; e=$(date +%s.%N)
  body=$(awk 'b{print} /^\r?$/{b=1}' "$D/$p.txt")
  n=$(echo "$body" | jq length); echo "page $p items $n bytes $(echo "$body" | wc -c) s $(echo "$e - $s" | bc)"
  [ "$n" -lt 100 ] && break; p=$((p+1))
done

echo "== P3 poll of the first 5 pages (500 items) with their ETags"
s=$(date +%s.%N)
for p in 1 2 3 4 5; do gh api -i -H "If-None-Match: $(etag < "$D/$p.txt")" "$L&page=$p" 2>&1 | h; done
e=$(date +%s.%N); echo "5 conditional pages: $(echo "$e - $s" | bc) s"

echo "== P4 changed since: one call returns only issues updated since a time"
LAST=$(gh api "$H" --jq '.[0].updated_at'); SINCE=$(date -u -d "$LAST - 2 days" +%Y-%m-%dT%H:%M:%SZ)
gh api -i "repos/$R/issues?state=all&since=$SINCE&per_page=100" | h
gh api "repos/$R/issues?state=all&since=$SINCE&per_page=100" --jq length

echo "== P5 dependencies: the summary in the list, and the link read of one issue"
for f in "$D"/*.txt; do awk 'b{print} /^\r?$/{b=1}' "$f"; done | jq -s 'add' > "$D/all.json"
jq -c '[.[]|select(.pull_request==null)] | {issues:length,
  with_links:(map(select(.issue_dependencies_summary.total_blocked_by>0))|length),
  open_blockers:(map(select(.issue_dependencies_summary.blocked_by>0))|length),
  max_body:(map(.body//""|length)|max)}' "$D/all.json"
N=$(jq '[.[]|select(.pull_request==null and .issue_dependencies_summary.total_blocked_by>1)][0].number' "$D/all.json")
gh api -i "repos/$R/issues/$N/dependencies/blocked_by" | h
gh api "repos/$R/issues/$N/dependencies/blocked_by" --jq '[.[]|{number,state}]'
jq -c ".[]|select(.number==$N)|.issue_dependencies_summary" "$D/all.json"
