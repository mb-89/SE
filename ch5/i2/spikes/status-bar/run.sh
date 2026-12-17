#!/usr/bin/env bash
# SP6: repeat the status-row cases. Needs a signed-in Claude Code 2.1.346 or later, jq and python3.
# Usage: ./run.sh [workdir]     SP6_RED=1 ./run.sh  runs the same checks with no probe (each case must fail).
# Cases C1 to C7 and C11 run here. C8 to C10 need the person (see note.md).
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
W="${1:-$(mktemp -d)}"; C="${CLAUDE:-/opt/claude-code/bin/claude}"; export CLAUDE="$C"
P="$HERE/plugin/se-statusbar-probe"; RED="${SP6_RED:-0}"
echo "workdir: $W  claude: $($C --version)  red: $RED"
rm -rf "$W"; mkdir -p "$W/proj/.claude/skills" "$W/cfg" "$W/log"; (cd "$W/proj" && git init -q)
python3 - "$W" <<'PY'
import json, os, sys
W = sys.argv[1]; src = os.path.expanduser('~/.claude.json')
d = json.load(open(src)) if os.path.exists(src) else {}
d.setdefault('projects', {})[W + '/proj'] = {'hasTrustDialogAccepted': True, 'hasCompletedProjectOnboarding': True}
d['hasCompletedOnboarding'] = True
json.dump(d, open(W + '/cfg/.claude.json', 'w'))
PY
cp "$HERE/statusline.sh" "$W/proj/.claude/"
PD="$P"; ST='{ "statusLine": { "type": "command", "command": "sh .claude/statusline.sh", "refreshInterval": 1 } }'
if [ "$RED" = 1 ]; then PD="-"; ST='{}'; fi
echo "$ST" > "$W/proj/.claude/settings.json"
pass=0; fail=0
ok() { if eval "$2"; then echo "PASS $1"; pass=$((pass+1)); else echo "FAIL $1: $3"; fail=$((fail+1)); fi; }
writer() { pkill -f "$HERE/writer.sh" 2>/dev/null; rm -f "$W/proj/.se/status.txt"; ("$HERE/writer.sh" "$W/proj" "$1" >/dev/null 2>&1 &); sleep 1; }
sj() { jq -nc --arg c "$1" '{type:"user",message:{role:"user",content:$c}}'; }

echo "== C1, C2, C3, C6: terminal UI, route A (project statusLine) and route B (mod), one prompt"
writer 20; export SP6_LOG="$W/log/statusline.log"
python3 "$HERE/tui.py" "$W" "$PD" tui 32 "Reply with the single word OK." >/dev/null
ok C1-terminal-statusline "grep -q 'tick' '$W/log/statusline.log' 2>/dev/null && grep -aq 'SE 0.2' '$W/log/tui.txt'" "no row on screen"
ok C2-terminal-refresh "[ \$(sort -u '$W/log/statusline.log' 2>/dev/null | wc -l) -ge 5 ]" "the status line printed fewer than 5 counter values"
T=$(ls "$W"/cfg/projects/*/*.jsonl 2>/dev/null | head -1)
ok C3-no-tokens "[ -n '$T' ] && [ \$(jq -s '[.[]|select(.type==\"assistant\")]|length' '$T') -eq 1 ] && ! grep -q 'tick [0-9]' '$T' && [ \$(sort -u '$W/log/statusline.log' 2>/dev/null | wc -l) -ge 10 ]" "more than one model turn, the row text in the transcript, or fewer than 10 refreshes"
ok C4-mod-loads "grep -aq 'se-statusbar-probe: SE 0.2' '$W/log/tui.txt'" "the mod's pinned line is not on screen"
ok C6-links-terminal "python3 -c \"import re,sys;b=open('$W/log/tui.raw','rb').read();sys.exit(0 if re.search(rb'\\x1b\\]8;[^;]*;https?://',b) else 1)\"" "no OSC 8 link in the terminal output"

echo "== C5: a fresh session with only the project's files (the mod in .claude/skills, no install)"
[ "$RED" = 1 ] || cp -r "$P" "$W/proj/.claude/skills/"
writer 6; rm -rf "$W/cfg/projects"
( sj "Reply with the single word OK."; sleep 10 ) | (cd "$W/proj" && CLAUDE_CONFIG_DIR="$W/cfg" timeout 40 $C -p --input-format stream-json --output-format stream-json --verbose) >"$W/log/c5.jsonl" 2>/dev/null
ok C5-project-turns-on "jq -e 'select(.subtype==\"init\")|.plugins[]|select(.source==\"se-statusbar-probe@skills-dir\")' '$W/log/c5.jsonl' >/dev/null" "the mod did not load from the project's .claude/skills"

echo "== C7: the stream channel of the SDK and the apps"
ok C7-stream-json "[ \$(jq -s '[.[]|select(.subtype==\"ui_status\" and .plugin==\"se-statusbar-probe\")|.text]|unique|length' '$W/log/c5.jsonl') -ge 3 ] && [ \$(jq -s '[.[]|select(.type==\"result\")][0].num_turns' '$W/log/c5.jsonl') -eq 1 ]" "fewer than 3 distinct ui_status events, or more than one turn"

echo "== C11: disableAllHooks in user settings stops both routes"
echo '{ "disableAllHooks": true }' > "$W/cfg/settings.json"; writer 8; export SP6_LOG="$W/log/c11.statusline.log"
python3 "$HERE/tui.py" "$W" "$PD" c11 12 >/dev/null; rm -f "$W/cfg/settings.json"
ok C11-disableAllHooks-blocks "! grep -aq 'SE 0.2' '$W/log/c11.txt' && [ ! -s '$W/log/c11.statusline.log' ]" "a row showed although all hooks are off"
pkill -f "$HERE/writer.sh" 2>/dev/null
echo "pass $pass fail $fail (logs: $W/log)"
