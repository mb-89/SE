#!/usr/bin/env sh
# AB5 try kit: put the try mod into this checkout and feed it VC2.2's real status bar words.
#   sh ch5/i2/spikes/status-bar/try-real.sh          real words: vc.Resume on this checkout, again every 15 s
#   sh ch5/i2/spikes/status-bar/try-real.sh cases    the seven sample cases, a new one every 5 s
#   sh ch5/i2/spikes/status-bar/try-real.sh off      stop the writer, remove the mod and the words files
# It also puts the slash command plugin `se` (/se:status [filter]) into .claude/skills/se and builds se into
# .se/bin/se where Go is there. Then type /reload-plugins in the session (or start a new session in this folder).
# The words writer needs git, Go 1.24 and network to fetch the VC2.2 branch once. Where it cannot be built (a cloud
# session without Go), the script writes the words file by hand, so the band still draws. The version and the counts are sample values
# (status-mock.json), as nothing produces them yet. Nothing here is committed; the files are in .git/info/exclude.
set -e
here="$(cd "$(dirname "$0")" && pwd)"; root="$(git -C "$here" rev-parse --show-toplevel)"
mod="$root/.claude/skills/se-try"; cmds="$root/.claude/skills/se"; se="$root/.se"; pidf="$se/try.pid"
ref="${VC_REF:-claude/happy-tesla-va0d5i-night-vc2-2}"
stop() { [ -f "$pidf" ] && kill "$(cat "$pidf")" 2>/dev/null || true; rm -f "$pidf"; }
if [ "${1:-}" = off ]; then
  stop; rm -rf "$mod" "$cmds" "$se/status.json" "$se/status-mock.json" "$se/bin"
  echo "removed the try mod, the slash commands and the words; type /reload-plugins"; exit 0
fi
ex="$(git -C "$root" rev-parse --git-path info/exclude)"; mkdir -p "$(dirname "$ex")"; touch "$ex"
for p in /.se/ /.claude/skills/se-try/ /.claude/skills/se/; do grep -qxF "$p" "$ex" || echo "$p" >> "$ex"; done
mkdir -p "$root/.claude/skills" "$se"; rm -rf "$mod"; cp -r "$here/plugin/se-try" "$mod"
cp "$here/status-mock.json" "$se/status-mock.json"
rm -rf "$cmds"; cp -r "$here/plugin/se" "$cmds"
# /se:status runs se status; build se from this checkout where Go is there.
if (cd "$root/se" && go build -o "$se/bin/se" ./cmd/se) >/dev/null 2>&1; then echo "se built: $se/bin/se"
else echo "se could not be built here: /se:status runs se only where it is on the PATH"; fi
# Build the words command inside an export of the VC2.2 code (se/internal/vc is importable from the se module only).
work="${TMPDIR:-/tmp}/se-try-build"; rm -rf "$work"; mkdir -p "$work"
build() {
  if git -C "$root" cat-file -e HEAD:se/internal/vc/resume.go 2>/dev/null; then src=HEAD
  else git -C "$root" fetch -q origin "$ref" || return 1; src=FETCH_HEAD; fi
  git -C "$root" archive "$src" se | tar -x -C "$work" || return 1
  mkdir -p "$work/se/cmd/sewords" && cp "$here/words/main.go" "$work/se/cmd/sewords/" || return 1
  (cd "$work/se" && go build -o "$work/sewords" ./cmd/sewords)
}
stop
if build >"$work/build.log" 2>&1; then
  flag=""; [ "${1:-}" = cases ] && flag="-cases"
  nohup "$work/sewords" -dir "$root" -out "$se/status.json" $flag >"$work/sewords.log" 2>&1 &
  echo $! > "$pidf"; sleep 2
else
  echo "the words writer could not be built here (see $work/build.log); writing the words file by hand"
  cat > "$se/status.json" <<'EOF'
{
  "row": "SE · words written by hand",
  "step": "words written by hand: the words writer could not be built here",
  "lines": [
    "the words writer needs Go 1.24 and the VC2.2 branch"
  ],
  "link": "",
  "case": "static",
  "tick": 1
}
EOF
fi
echo "words now: $(sed -n 's/.*"step": "\(.*\)",/\1/p' "$se/status.json")"
echo "mod in $mod, slash commands in $cmds. Type /reload-plugins. Stop with: sh $0 off"
