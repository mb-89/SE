#!/usr/bin/env sh
# SP6: put the probe into this checkout's .claude/skills, for the person's check on one surface.
# Then type /reload-plugins (or start a new session in this folder). Remove it with: try.sh off
# The probe shows a sample row with its own counter. To feed it from a file, run writer.sh <checkout> as well.
set -e
here="$(cd "$(dirname "$0")" && pwd)"; root="$(git -C "$here" rev-parse --show-toplevel)"
dst="$root/.claude/skills/se-statusbar-probe"
if [ "${1:-}" = off ]; then rm -rf "$dst"; echo "removed $dst; type /reload-plugins"; exit 0; fi
mkdir -p "$root/.claude/skills"; rm -rf "$dst"; cp -r "$here/plugin/se-statusbar-probe" "$dst"
echo "installed $dst; type /reload-plugins. Do not commit it."
