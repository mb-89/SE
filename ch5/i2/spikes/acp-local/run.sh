#!/usr/bin/env bash
# SP12: run the ACP spike end to end. Needs Go, Node and a signed-in Claude Code.
# Usage: ./run.sh [workdir]. On the person's machine, run it once from a plain
# terminal and once from inside a project thread. Each run uses the model a few times.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
W="${1:-$(mktemp -d)}"
mkdir -p "$W/adapter" "$W/proj/.claude"
echo "workdir: $W"

(cd "$HERE/client" && go build -o "$W/acpspike" .)
(cd "$W/adapter" && npm install --silent @agentclientprotocol/claude-agent-acp@0.117.1 >/dev/null)
ACP="$W/adapter/node_modules/.bin/claude-agent-acp"
export CLAUDE_CODE_EXECUTABLE="${CLAUDE_CODE_EXECUTABLE:-$(command -v claude)}"
export SPIKE_MCP_LOG="$W/mcp.log"
echo "claude: $($CLAUDE_CODE_EXECUTABLE --version)"

H="$W/acpspike -hook $W/hooks.log"
python3 - "$H" >"$W/proj/.claude/settings.json" <<'EOF'
import json, sys
h = sys.argv[1]
tool = ("PreToolUse", "PostToolUse", "PermissionRequest")
ev = ["SessionStart", "UserPromptSubmit", "PreToolUse", "PermissionRequest", "PostToolUse",
      "Notification", "Stop", "SubagentStop", "PreCompact", "SessionEnd"]
hooks = {}
for e in ev:
    entry = {"hooks": [{"type": "command", "command": h}]}
    if e in tool:
        entry["matcher"] = "*"
    hooks[e] = [entry]
print(json.dumps({"hooks": hooks}, indent=1))
EOF
cp "$W/proj/.claude/settings.json" "$W/settings.base.json"
cd "$W/proj"
[ -d .git ] || git init -q

run() { # name, extra flags...
  local name="$1"; shift
  rm -f "$W/hooks.log" "$W/mcp.log"
  echo "== $name"
  "$W/acpspike" -agent "$ACP" -cwd "$W/proj" "$@" 2>"$W/$name.stderr" | tee "$W/$name.out" |
    grep -E "initialize|session/new|set_mode|PERMISSION|agent_message_chunk|TURN|ERROR|close|exited" | cut -c1-200 || true
  echo "-- hooks"; cat "$W/hooks.log" 2>/dev/null || echo "(no hook fired)"
  [ -f "$W/mcp.log" ] && { echo "-- mcp"; cat "$W/mcp.log"; }
  return 0
}

run allow -mode default -answer allow -mcpcmd "$W/acpspike" \
  -prompts "Run the Bash command: touch made.txt . Then call the MCP tool se_ping. Then reply with the single word: done"
ls "$W/proj"
run reject -mode default -answer reject \
  -prompts "Run the Bash command: touch rej.txt . If it is refused, reply with the single word: refused"
run keepmode -mode "" -answer allow -prompts "Run the Bash command: touch keep.txt . Then reply with the single word: done"

python3 - "$W" <<'EOF'
import json, sys
w = sys.argv[1]
s = json.load(open(f"{w}/settings.base.json"))
s["hooks"]["PreToolUse"][0]["hooks"].append({"type": "command",
  "command": "sh -c 'grep -q forbidden && { echo blocked by SE guard >&2; exit 2; } || exit 0'"})
json.dump(s, open(f"{w}/proj/.claude/settings.json", "w"), indent=1)
EOF
run guard -mode default -answer allow \
  -prompts "Run exactly this Bash command once: touch forbidden.txt . Do not retry. Then reply with one line: what happened."
cp "$W/settings.base.json" "$W/proj/.claude/settings.json"
ls "$W/proj"

echo "== timing: cold claude -p (4 runs)"
for i in 1 2 3 4; do
  s=$(date +%s.%N); claude -p "Reply with the single word: ok" </dev/null >/dev/null 2>&1; e=$(date +%s.%N)
  python3 -c "print('%.2f s' % ($e - $s))"
done
echo "== timing: adapter warm (6 turns in one session)"
P="Reply with the single word: ok"
"$W/acpspike" -agent "$ACP" -cwd "$W/proj" -mode default -prompts "$P|||$P|||$P|||$P|||$P|||$P" 2>/dev/null |
  grep -o "TURN [0-9] done in [0-9.]*s"
echo "post_turn_summary lines in adapter stderr (cloud-box feature?):"
grep -c post_turn_summary "$W"/*.stderr || true
