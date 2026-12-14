#!/usr/bin/env sh
# SessionStart hook of SE's status band (AB5.3, DEC-U61). It writes .se/status.json, which the mod
# .claude/skills/se-band reads. It needs nothing built: the version comes from the repository, and every
# value it cannot know is absent, so the band shows ??. Where a built se is on the PATH, se status gives the counts.
# It never fails the session: every error leaves the slot ??.
root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel 2>/dev/null || pwd)}"
out="$root/.se/status.json"
mkdir -p "$root/.se" 2>/dev/null || exit 0

# The SE version this repository builds: const This = "7.2.0" in the releases door.
version="$(sed -n 's/^const This = "\([0-9][0-9.]*\)".*/\1/p' "$root/se/internal/io/releases/releases.go" 2>/dev/null | head -n 1)"

# se status prints "[where: ]Q 3 N ? S 4 I ? W ? E ? C ?". A number becomes a count; "?" stays absent (??).
counts=""; step=""
if command -v se >/dev/null 2>&1; then
  line="$(cd "$root" && se status 2>/dev/null | head -n 1)"
  case "$line" in *": "*) step="${line%%: *}"; line="${line#*: }";; esac
  counts="$(printf '%s\n' "$line" | awk '{
    s = ""
    for (i = 1; i < NF; i += 2) if ($i ~ /^[QNSIWEC]$/ && $(i+1) ~ /^[0-9]+$/) s = s (s ? ", " : "") "\"" $i "\": " $(i+1)
    print s }')"
fi

esc() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'; }
{
  printf '{\n'
  [ -n "$version" ] && printf '  "version": "%s",\n' "$(esc "$version")"
  [ -n "$step" ] && printf '  "step": "%s",\n' "$(esc "$step")"
  printf '  "counts": {%s}\n}\n' "$counts"
} > "$out.tmp" 2>/dev/null && mv -f "$out.tmp" "$out" 2>/dev/null
exit 0
