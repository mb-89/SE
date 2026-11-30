#!/bin/sh
# RUNME: installs what se.toml beside it declares and this machine lacks, then runs the tool
# with every argument, in the caller's folder. It owns no option and no help: --help is the tool's.
# This file is the same in every project. se.toml's [runme] lines, the project's own, hold one entry
# a string, each a TOML string on one line ('literal' or "basic" with \" and \\):
#   path <dir>                  appended to PATH before any check
#   need <name> command <cmd>   present where <cmd> is on PATH (several need lines: any one)
#   need <name> file <path>     present where <path> or <path>.exe exists
#   get <name> <way> <what>     winget <id>, apt|dnf|brew <packages>, or unix|windows|any <command>
#                               run by sh in this folder; tried in order until <name> is present
#   run <command>               the tool, a shell command line; the arguments follow it
# A path starting ~/ is in the home; another relative one is in this folder.
# On Windows RUNME.ps1 installs Git from the entry "get git winget <id>"; the name must be git.
set -eu
export RUNME_ROOT="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
toml="$RUNME_ROOT/se.toml"
[ -f "$toml" ] || { echo "RUNME: no se.toml in $RUNME_ROOT" >&2; exit 2; }
conf=$(awk 'function no(why) { print "RUNME: se.toml [runme] lines, line " NR ": " why >"/dev/stderr"; exit 2 }
  !on && /^[ \t]*\[/ { t = $0; sub(/#.*/, "", t); gsub(/[ \t\r]/, "", t); table = t; next }
  !on && table == "[runme]" && /^[ \t]*lines[ \t]*=[ \t]*\[/ { on = 1; sub(/^[^[]*\[/, "") }
  on { for (i = 1; i <= length($0); i++) { c = substr($0, i, 1)
    if (q == "\"" && c == "\\") { c = substr($0, ++i, 1); if (c != "\"" && c != "\\") no("RUNME reads no escape in a string but \\\" and \\\\"); s = s c }
    else if (q != "" && c == q) { print s; q = "" } else if (q != "") s = s c
    else if (c == "\"" || c == "\047") { q = c; s = "" } else if (c == "]") { on = 0; next } else if (c == "#") break }
    if (q != "") no("a string does not end on its line") }' "$toml") || exit 2
at() { case $1 in "~/"*) echo "$HOME/${1#??}" ;; /* | ?:*) echo "$1" ;; *) echo "$RUNME_ROOT/$1" ;; esac; }
case $(uname -s) in
  MINGW* | MSYS* | CYGWIN*) os=windows pm=winget ;; Darwin) os=unix pm=brew ;;
  *) os=unix pm=; if command -v apt-get >/dev/null 2>&1; then pm=apt; elif command -v dnf >/dev/null 2>&1; then pm=dnf; fi ;; esac
sudo=""; [ "$os" = windows ] || [ "$(id -u)" = 0 ] || { sudo="sudo -n "; [ -t 0 ] && sudo="sudo "; }
for dir in $(printf '%s\n' "$conf" | awk '$1 == "path" { print $2 }'); do PATH="$PATH:$(at "$dir")"; done; export PATH
present() { # <name>: one of its need lines holds
  printf '%s\n' "$conf" | (while read -r kind n how what; do
    [ "$kind:$n" = "need:$1" ] || continue
    case $how in command) command -v "$what" >/dev/null 2>&1 && exit 0 ;;
      file) f=$(at "$what"); { [ -e "$f" ] || [ -e "$f.exe" ]; } && exit 0 ;; esac
  done; exit 1)
}
way() { # <way> <what>: the command that installs it on this machine, or nothing
  case $1:$pm in
    winget:winget) echo "winget install --id $2 -e --source winget --accept-package-agreements --accept-source-agreements" ;;
    apt:apt) echo "${sudo}apt-get update -q && ${sudo}apt-get install -y -q $2" ;;
    dnf:dnf) echo "${sudo}dnf install -y $2" ;;
    brew:brew) echo "brew install $2" ;;
    any:* | "$os":*) echo "$2" ;;
  esac
}
refresh() { # on Windows, the PATH an installer left for the next terminal, in this one
  [ "$os" = windows ] || return 0
  PATH="$PATH:$(cygpath -p "$(powershell -NoProfile -Command "[Environment]::GetEnvironmentVariable('Path','Machine')+';'+[Environment]::GetEnvironmentVariable('Path','User')" </dev/null | tr -d '\r')")"
}
for name in $(printf '%s\n' "$conf" | awk '$1 == "need" && !seen[$2]++ { print $2 }'); do
  present "$name" && continue
  first=""
  while read -r kind n w what; do
    [ "$kind:$n" = "get:$name" ] && cmd=$(way "$w" "$what") && [ -n "$cmd" ] || continue
    first=${first:-$(printf '%s' "$cmd" | sed 's/sudo -n /sudo /g')}
    echo "RUNME: installing $name: $cmd" >&2
    (cd "$RUNME_ROOT" && sh -c "$cmd") </dev/null >&2 && refresh && present "$name" && break
  done <<EOF
$conf
EOF
  present "$name" && continue
  echo "RUNME: $name is missing; run: ${first:-what installs it here (se.toml [runme] names no way)}" >&2
  exit 1
done
run=$(printf '%s\n' "$conf" | sed -n 's/^run[[:space:]][[:space:]]*//p')
[ -n "$run" ] || { echo "RUNME: se.toml [runme] lines hold no run line" >&2; exit 2; }
eval "exec $run \"\$@\""
