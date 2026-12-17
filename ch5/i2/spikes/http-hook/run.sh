#!/bin/bash
# run.sh MODE SETTINGS (absolute path): one claude -p run with timing and hook debug lines.
cd "${PROJ:?set PROJ to a git folder}"
P="Run the shell command: echo hello-sp13 . Then reply in one line with exactly what happened, quoting any error you got."
s=$(date +%s.%N)
SE_TOKEN=tok123 timeout 200 claude -p --debug hooks --settings "$2" --allowedTools "Bash" -- "$P" < /dev/null 2>&1 | tail -3
e=$(date +%s.%N); echo "wall: $(echo "$e - $s" | bc) s"
grep -i "http hook\|PreToolUse\|timed out\|abort\|ECONN" ~/.claude/debug/latest | grep -v "Matched\|Getting matching" | head -12
