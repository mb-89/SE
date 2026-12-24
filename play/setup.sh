# Makes the play rig: sh play/setup.sh [<branch of this repository that the players install>] from the top of the repository. The rig is the
# folder /tmp/se-play, or $PLAY. Run it again for another branch: the homes of the players stay.
set -e
P=${PLAY:-/tmp/se-play}; B=${1:-provisional/dev}; here=$(cd "$(dirname "$0")" && pwd); top=$(dirname "$here")
mkdir -p "$P/bin" "$P/flow" "$P/runs"
for f in BRIEF.md session.py colleague.js nonet.js env.sh card-build-day.md; do sed "s#/tmp/se-play#$P#g" "$here/$f" > "$P/$f"; done
cp "$top"/se/tests/stories/testdata/flow/* "$P/flow/"; cp "$top/.flow/flow.html" "$P/flow/flow.html"
sed "s#/tmp/se-play#$P#g" "$here/rig.sh" > "$P/flow/rig.sh"; sed "s#/tmp/se-play#$P#g" "$here/github.sh" > "$P/flow/env.sh"
sed "s#path.join(__dirname, 'flow')#__dirname#" "$here/seed.js" > "$P/flow/seed.js"
(cd "$top/se" && go build -o "$P/bin/claude" ./tests/fake); echo '2.1.0 (Claude Code)' > "$P/bin/claude.version"
[ -d "$P/SE.git" ] || git init -q --bare -b main "$P/SE.git"
git -C "$P/SE.git" fetch -q -f --update-shallow "$top" "$(git -C "$top" rev-parse -q --verify "refs/heads/$B" || git -C "$top" rev-parse -q --verify "refs/remotes/origin/$B"):refs/heads/tmp"
for b in main release; do git -C "$P/SE.git" update-ref "refs/heads/$b" refs/heads/tmp; done; git -C "$P/SE.git" update-ref -d refs/heads/tmp
git -C "$P/SE.git" log --oneline -1 main
sh "$here/probe.sh" "$P"
