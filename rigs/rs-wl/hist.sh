#!/bin/bash
# The history run: bash hist.sh <worktree> [commits of dev-next, 150] [of main, 60]
# Builds a small driver with an overlay (nothing is written into the worktree), makes a clone that borrows the objects, and compares each commit
# with its first parent as a push to the default branch would (checks.Lost). Prints each chk-124 error. "keep" as 4th word keeps build and clone.
S=$(cd "$(dirname "$0")" && pwd); W=$(cd "$1" && pwd); D=${2:-150}; M=${3:-60}; G=/home/user/SE/.git
cd "$S"; mkdir -p bin home run; chmod 700 run
echo "{\"Replace\":{\"$W/se/cmd/lostrv/main.go\":\"$S/ov/main.go\"}}" > ov.json
(cd "$W/se" && go build -overlay "$S/ov.json" -o "$S/bin/lostrv" ./cmd/lostrv) || exit 1
rm -rf h; git init -q -b work h; echo $G/objects > h/.git/objects/info/alternates; [ -e $G/shallow ] && cp $G/shallow h/.git/shallow
for r in main provisional/dev-next; do git -C h update-ref refs/remotes/origin/$r $(git -C $G rev-parse origin/$r); done
git -C h symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main; git -C h remote add origin /nonexist
git -C h checkout -q --detach origin/provisional/dev-next
list() { git -C h log -$1 $3 --format='%P %H' origin/$2 | awk '{print $1,$NF,"main"}'; }
list $D provisional/dev-next --first-parent > dn.in; list $M main --first-parent > mn.in; list $D provisional/dev-next > dc.in
export HOME=$S/home XDG_RUNTIME_DIR=$S/run
for f in dn mn dc; do timeout 3000 bin/lostrv h < $f.in > $f.out 2> $f.err; echo "=== $f"; python3 sum24.py $f.out; done
[ "$4" = keep ] || rm -rf h bin home run ov.json *.in *.err
