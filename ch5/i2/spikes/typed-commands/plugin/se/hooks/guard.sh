#!/bin/bash
# SP7 probe guard: refuse a tool call that would send a line starting with /se: into a session.
in=$(cat)
printf '%s\n' "$in" >> "${SP7_LOG:-/tmp/sp7.log}"
if printf '%s' "$in" | jq -r '.tool_input|..|strings' | grep -qE '^[[:space:]]*/se:'; then
  echo "SE refuses: a /se: command must be typed by the person, not sent by a tool." >&2; exit 2
fi
exit 0
