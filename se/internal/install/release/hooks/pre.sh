#!/bin/sh
# The shell door (C29): each tool call of the agent goes to se first. When se cannot run, the call passes (C25).
out="$("$(dirname "$0")/../bin/se" hook PreToolUse)"
code=$?
[ -n "$out" ] && printf '%s\n' "$out"
case $code in
0 | 2) exit $code ;;
*) echo "critical: SE is not running (exit $code); remedy: RUNME setup repair" ;;
esac
