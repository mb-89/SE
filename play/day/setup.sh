# sh play/day/setup.sh <rig> <player> [middle], from the top of the repository: the rig /tmp/se-day-<rig> with one player, whose project has seven
# issues. SE is the commit that is checked out. middle: a session of yesterday left issue 14 half done.
set -e
D=$(cd "$(dirname "$0")" && pwd); top=$(dirname "$(dirname "$D")"); P=/tmp/se-day-$1; N=$2
[ -d "$P" ] || { git -C "$top" branch -f day-head HEAD; PLAY=$P sh "$top/play/setup.sh" day-head; }
cp "$top"/se/tests/stories/testdata/flow/g*.js "$P/flow/"; python3 -I "$D/gitfix.py" "$P"
python3 -I "$D/session.patch.py" "$top/play/session.py" "$P/session.py" "$P"; python3 -I "$D/sync.py" "$P/session.py"
cp "$D/show.js" "$P/"
printf 'export PLAYER=%s; . %s/env.sh; . %s/flow/env.sh; . %s/flow/rig.sh; s() { python3 %s/session.py "$@"; }\n' "$N" "$P" "$P" "$P" "$P" > "$P/day.sh"
sed "s#RIG#$P#g; s#NAME#$N#g" "$D/BRIEF.md" > "$P/BRIEF.md"; rm -f "$P/card-build-day.md"
export PLAYER=$N; . "$P/env.sh"
[ -d se ] || { git clone -q "$P/SE.git" se; se/RUNME.cmd setup install; }
printf 'export PATH=$HOME/.se/bin:$PATH\n' > ~/.bashrc; . ~/.bashrc; . "$P/flow/env.sh"; . "$P/flow/rig.sh"
printf 'module rig\n\ngo 1.24\n' > go.mod; node .flow/flow.html setup --write > ~/setup.txt 2>&1
[ -d ~/rig.git ] || git init -q --bare -b main ~/rig.git
git config --global url."file://$HOME/rig.git".insteadOf https://github.com/mb-89/rig.git
git add -A; git commit -qm "the agents of the flow"; git push -q origin main
node "$P/flow/seed.js" 10=ready 11=design 12=commented 13=sent-back 14=blessed 15=output 16=blessed; node "$D/day-seed.js"
mkdir -p ~/w; s() { python3 "$P/session.py" "$@"; }
if [ "$3" = middle ]; then
  export SESSION=session_of_yesterday; git clone -q https://github.com/mb-89/rig.git ~/w/y; cd ~/w/y; s start > ~/start.txt; s tool flow/how '{"role":"agent"}' > ~/how.txt; s tool flow/claim '{"card":"14"}' > ~/claim.txt
  git fetch -q; git switch -q -c work/WP-14 origin/work/WP-14; mkdir -p parts/14
  printf '// Package temperature reads a PT100.\npackage temperature\n\n// Celsius gives the temperature for a resistance in ohms.\nfunc Celsius(ohms float64) (float64, error) {\n\t// TODO: the range, and the error\n\treturn (ohms - 100) / 0.385, nil\n}\n' > parts/14/temperature.go
  git add -A; git commit -qm "WP-14: the formula; the range and the tests are missing"; git push -q origin work/WP-14; s stop > ~/stop.txt
  node "$GITHUB_JS" dies session_of_yesterday; cd ~/rig; rm -rf ~/w/y ~/.claude/projects ~/.session-*.json ~/start.txt ~/how.txt ~/claim.txt ~/stop.txt; git fetch -q
fi
node "$D/yesterday.js"; node "$P/show.js" | grep '^1' | cut -c1-90
