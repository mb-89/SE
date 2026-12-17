#!/usr/bin/env bash
# SP4 write probes. They write issues, so they run ONLY on the throwaway sandbox repository.
set -euo pipefail
R=mb-89/se-sandbox
[ "${1:-}" = "$R" ] || { echo "refused: give $R as the only argument" >&2; exit 2; }
h() { tr -d '\r' | grep -iE '^(HTTP|x-ratelimit-used|etag)' | tr '\n' ' '; echo; }
mk() { gh api "repos/$R/issues" -f title="$1" -f body="${2:-probe}" --jq '{number,id}'; }
# A body goes in as JSON on stdin: a 2-byte body of 65,537 characters is too long for one argument.
patchbody() { python3 -c "import json,sys; print(json.dumps({'body': sys.argv[2]*int(sys.argv[1])}))" "$1" "$2" \
  | gh api -X PATCH "repos/$R/issues/$3" --input - --jq '.body|length' 2>&1 | tail -1; }

echo "== W1 blocked-by: set, read, open-blocker count, remove"
A=$(mk "sp4 blocker"); B=$(mk "sp4 blocked")
AN=$(jq .number <<<"$A"); AID=$(jq .id <<<"$A"); BN=$(jq .number <<<"$B")
gh api -i -X POST "repos/$R/issues/$BN/dependencies/blocked_by" -F issue_id="$AID" | h; s=$(date +%s.%N)
gh api "repos/$R/issues/$BN/dependencies/blocked_by" --jq '[.[].number]'
i=0; until [ "$(gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary.blocked_by)" = 1 ] || [ $i -ge 300 ]; do i=$((i+1)); done
echo "summary shows the link after $(echo "$(date +%s.%N) - $s" | bc) s"
gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary
gh api -X PATCH "repos/$R/issues/$AN" -f state=closed --jq .state
gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary
gh api -i -X DELETE "repos/$R/issues/$BN/dependencies/blocked_by/$AID" | h
gh api "repos/$R/issues/$BN" --jq .issue_dependencies_summary

echo "== W2 body limit: the length in the write's reply, then the length read back"
for n in 65536 65537 262144 262145 1000000; do for c in a é; do
  printf '%s %s: reply %s, read back %s\n' "$n" "$c" "$(patchbody "$n" "$c" "$BN")" \
    "$(gh api "repos/$R/issues/$BN" --jq '.body|length')"
done; done

echo "== W3 conditional write: PATCH with a stale If-Match"
ET=$(gh api -i "repos/$R/issues/$BN" | tr -d '\r' | grep -i '^etag' | sed 's/^[^:]*: //')
gh api -X PATCH "repos/$R/issues/$BN" -f body="change by another writer" --jq .updated_at
gh api -i -X PATCH -H "If-Match: $ET" "repos/$R/issues/$BN" -f body="write on a stale read" 2>&1 | h || true
gh api "repos/$R/issues/$BN" --jq .body

echo "== W4 staleness: seconds from a write until the list head ETag changes"
H="repos/$R/issues?state=all&sort=updated&direction=desc&per_page=1"
ET=$(gh api -i "$H" | tr -d '\r' | grep -i '^etag' | sed 's/^[^:]*: //')
gh api -X PATCH "repos/$R/issues/$AN" -f body="tick" --jq .updated_at; s=$(date +%s.%N)
i=0; until gh api -i -H "If-None-Match: $ET" "$H" 2>&1 | grep -q '^HTTP/[0-9.]* 200' || [ $i -ge 300 ]; do i=$((i+1)); done
echo "head changed after $(echo "$(date +%s.%N) - $s" | bc) s"

echo "== W5 who wrote a comment: user.login and performed_via_github_app"
C=$(gh api "repos/$R/issues/$BN/comments" -f body="sp4 probe comment from an agent session" --jq .id)
gh api "repos/$R/issues/comments/$C" --jq '{login:.user.login, type:.user.type, app:(.performed_via_github_app|if .==null then null else {slug,name,owner:.owner.login} end), author_association}'
gh api "repos/$R/issues/$BN" --jq '{login:.user.login, type:.user.type, app:(.performed_via_github_app|if .==null then null else {slug,name} end)}'
