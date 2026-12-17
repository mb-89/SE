#!/usr/bin/env sh
# SP6 route A: Claude Code's statusLine command. It prints the row file SE writes, with links as OSC 8.
# Stdin carries the session JSON; the row ignores it.
cat >/dev/null
f="${CLAUDE_PROJECT_DIR:-.}/.se/status.txt"
[ -f "$f" ] || { echo "SE: no status file"; exit 0; }
row=$(cat "$f")
[ -n "$SP6_LOG" ] && echo "$row" >> "$SP6_LOG"
link() { printf '\033]8;;%s\033\\%s\033]8;;\033\\' "$1" "$2"; }
printf '%s  ' "$row"; link "https://code.claude.com/docs/en/statusline" "?"; printf '\n'
