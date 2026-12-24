#!/bin/sh
# join-result.sh <branch> [<main>]: joins the newest main into the branch of a result, in a clean checkout of SE, and counts
# `most:` of se/cmd/se/testdata/unreached.yaml anew, for two results may both have changed it. It commits, and pushes nothing.
# Run it only while the issue has no yes: a commit after the yes costs that yes.
b=$1; m=${2:-origin/main}; T=se/cmd/se/reached_test.go::TestEveryPartIsReached; Y=se/cmd/se/testdata/unreached.yaml
[ -n "$b" ] || { echo "no branch given; expected work/<ID>; remedy: sh join-result.sh work/MSG2"; exit 2; }
cd "$(git rev-parse --show-toplevel)" || exit 1
[ -z "$(git status --porcelain --untracked-files=no)" ] || { echo "the checkout has changes; expected a clean one; remedy: use a worktree of its own"; exit 2; }
if [ "$m" = origin/main ]; then
  git fetch -q origin main && m=$(git rev-parse FETCH_HEAD) && git fetch -q origin "$b" && tip=$(git rev-parse FETCH_HEAD) || exit 1
else tip=$(git rev-parse "$b"); fi
git checkout -q --detach "$tip" || exit 1
if ! git merge -q --no-commit --no-ff "$m" >/dev/null 2>&1; then
  left=$(git diff --name-only --diff-filter=U)
  [ "$left" = "$Y" ] && [ "$(grep -c '^<<<<<<<' $Y)" = 1 ] && [ "$(sed -n '/^<<<<<<</,/^>>>>>>>/p' $Y | grep -vc '^[<=>]\{7\}\|^most: ')" = 0 ] \
    || { echo "more than the number conflicts, so do it by hand: $left"; git merge --abort; exit 1; }
  sed -i '/^=======$/,/^>>>>>>> /d; /^<<<<<<< /d' $Y; git add $Y
fi
bin=$(mktemp -d)/se
count() { (cd se && go build -o "$bin" ./cmd/se) || exit 1; rm -f .se/results/*failed.txt; "$bin" test $T > "$bin.log" 2>&1 && return 0; cat .se/results/*failed.txt >> "$bin.log" 2>/dev/null; return 1; }
if ! count; then
  n=$(grep -oE '[0-9]+ functions have no caller' "$bin.log" | tail -1 | cut -d' ' -f1)
  [ -n "$n" ] || { echo "the test fails for another reason:"; tail -20 "$bin.log"; exit 1; }
  echo "most: $(grep '^most: ' $Y | cut -d' ' -f2) becomes $n"; sed -i "s/^most: .*/most: $n/" $Y; git add $Y
  count || { echo "still red:"; tail -20 "$bin.log"; exit 1; }
fi
git commit -q -m "Join main into $b" || exit 1
echo "joined and green: $(git rev-parse HEAD) (was $(echo $tip | cut -c1-9)). Run the full suite, then: git push origin HEAD:$b"
