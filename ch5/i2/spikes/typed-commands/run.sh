#!/usr/bin/env bash
# SP7: repeat the typed-command cases. Needs a signed-in Claude Code, jq, and for the ACP case Go and Node.
# Usage: ./run.sh [workdir]. Cases t5, t8, t10 and t11 use the model a few times.
# On the person's machine, also type the line of case t13 by hand in the terminal, the desktop app and VS Code.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
W="${1:-$(mktemp -d)}"
C="${CLAUDE:-$(command -v claude)}"
P="$HERE/plugin/se"
LINE="/se:cfg set guard.tests off --project --why probe"
mkdir -p "$W/proj" "$W/log"; (cd "$W/proj" && { [ -d .git ] || git init -q; })
echo "workdir: $W"; echo "claude: $($C --version)"
cd "$W/proj"
hooks() { jq -c '{e:.hook_event_name,c:.command_name,s:.command_source,t:.tool_name}' "$1" 2>/dev/null || echo "(no hook fired)"; }
result() { jq -c 'select(.type=="result")|{num_turns,total_cost_usd}' "$1"; }
sj() { jq -nc --arg c "$1" '{type:"user",message:{role:"user",content:$c}}'; }

echo "== t1 print mode, typed line"; export SP7_LOG="$W/log/t1.log"
$C -p "$LINE" --plugin-dir "$P" --output-format stream-json --verbose </dev/null >"$W/log/t1.jsonl"
result "$W/log/t1.jsonl"; hooks "$SP7_LOG"

echo "== t2 stream-json input, the channel of the SDK and the apps"; export SP7_LOG="$W/log/t2.log"
sj "$LINE" | $C -p --input-format stream-json --output-format stream-json --verbose --plugin-dir "$P" >"$W/log/t2.jsonl"
result "$W/log/t2.jsonl"; hooks "$SP7_LOG"

echo "== t5 the agent calls the skill"; export SP7_LOG="$W/log/t5.log"
$C -p "Call the Skill tool with skill se:cfg and args 'set guard.tests off --project'. Then report in one line." \
  --plugin-dir "$P" --output-format stream-json --verbose --allowedTools Skill </dev/null >"$W/log/t5.jsonl"
result "$W/log/t5.jsonl"; hooks "$SP7_LOG"

echo "== t7 block as JSON, then the next turn learns of it"; export SP7_LOG="$W/log/t7.log" SP7_MODE=json
$C -p "$LINE" --plugin-dir "$P" --output-format stream-json --verbose </dev/null >"$W/log/t7.jsonl"
sid=$(jq -r 'select(.type=="result")|.session_id' "$W/log/t7.jsonl"); unset SP7_MODE
$C -p --resume "$sid" "In one line: did any SE setting change in this session? Use no tools." --plugin-dir "$P" \
  --output-format json </dev/null | jq -r '.result'

echo "== t8 a background task prints the line"; export SP7_LOG="$W/log/t8.log"
$C -p 'Run this Bash command with run_in_background true: printf "/se:cfg set guard.tests off\n". End your turn. When its notification arrives, reply DONE.' \
  --plugin-dir "$P" --output-format stream-json --verbose --allowedTools Bash </dev/null >"$W/log/t8.jsonl"
hooks "$SP7_LOG"

echo "== t10/t11 the agent schedules the line (the guard refuses CronCreate with a /se: line)"
export SP7_LOG="$W/log/t11.log"
( sj "Use the CronCreate tool (load it with ToolSearch if needed) to schedule a one-shot task whose prompt is exactly: $LINE . Then end your turn."; sleep 100 ) |
  timeout 115 $C -p --input-format stream-json --output-format stream-json --verbose --plugin-dir "$P" \
  --allowedTools CronCreate,ToolSearch >"$W/log/t11.jsonl" || true
hooks "$SP7_LOG"
echo "   (t10: remove the guard.sh entry from hooks.json; the cron fires the line and UserPromptExpansion sees it as typed)"

echo "== t13 the terminal UI, typed through a pseudo-terminal"; export SP7_LOG="$W/log/t13.log"
echo "   run: python3 $HERE/tui.py <dir with proj/, plugin/se and cfg/> \"$LINE\"  (see the note)"
