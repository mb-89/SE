#!/usr/bin/env bash
# Prune the remote branches of this repository.
#   Run it in a clone of mb-89/SE. Without --yes it only prints what it would do.
#   1. A branch whose tip is in a kept branch is deleted: nothing is lost.
#   2. A child session's report branch (one report file, its findings already applied) is kept as
#      the tag archive/<branch>, then deleted. To get it back: git push origin archive/<b>:refs/heads/<b>
#   3. Every other branch stays and is listed.
set -euo pipefail
KEEP="main claude/happy-tesla-va0d5i claude/happy-tesla-va0d5i-night"
REPORTS="claude/check-62 claude/contract-language-research claude/keen-newton-fko91v
claude/project-thread-e64949 claude/project-thread-ulmpyl claude/review-63 gate5-round2-review
claude/gate5-review claude/project-thread-12xpm0 claude/project-thread-19d4l3 claude/project-thread-1mg5ye
claude/project-thread-a8bquq claude/project-thread-atth1d claude/project-thread-ftwpjt claude/project-thread-i067s6
claude/project-thread-q58tqz claude/project-thread-qq6n5e claude/project-thread-yp0eok
claude/round2-delta-1797154404 claude/scoring-9a-delta claude/project-thread-4aj5ek"
yes=0; [ "${1:-}" = "--yes" ] && yes=1

git fetch -q --prune origin '+refs/heads/*:refs/remotes/origin/*'
merged=(); archive=(); other=()
for b in $(git for-each-ref --format='%(refname:strip=3)' refs/remotes/origin/ | grep -v '^HEAD$'); do
  case " $KEEP " in *" $b "*) continue;; esac
  m=0
  for k in $KEEP; do git merge-base --is-ancestor "origin/$b" "origin/$k" 2>/dev/null && { m=1; break; }; done
  if [ $m = 1 ]; then merged+=("$b")
  elif printf '%s\n' $REPORTS | grep -qx "$b"; then archive+=("$b")
  else other+=("$b"); fi
done

echo "Delete, fully merged: ${#merged[@]}"; printf '  %s\n' "${merged[@]}"
echo "Tag as archive/<branch>, then delete: ${#archive[@]}"; printf '  %s\n' "${archive[@]}"
echo "Keep, not merged (iteration 1 and benchmark work; your call): ${#other[@]}"; printf '  %s\n' "${other[@]}"

if [ $yes = 0 ]; then echo; echo "Dry run. Run again with --yes to do it."; exit 0; fi
for b in "${archive[@]}"; do git tag -f "archive/$b" "origin/$b" >/dev/null; done
[ ${#archive[@]} -gt 0 ] && git push -q origin $(printf 'refs/tags/archive/%s ' "${archive[@]}")
del=("${merged[@]}" "${archive[@]}")
[ ${#del[@]} -gt 0 ] && git push -q origin --delete "${del[@]}"
git fetch -q --prune origin
echo "Done. Remote branches now: $(git ls-remote --heads origin | wc -l)"
