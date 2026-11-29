#!/usr/bin/env bash
# The launcher of SE's MCP door (`se mcp`, docs/start.md "The MCP door"): what a host's MCP configuration runs.
#
#   se_mcp.sh --root <project>
#
# It finds the binary and hands over, nothing else: SE_MCP_BIN, else the release this SE pins
# (components/release.toml) in ~/.se/bin, else the version in place there (~/.se/bin/se) where it
# knows the verb, runs as
# `se mcp-launch` with the host's arguments and environment, and the binary decides the rest
# (components/cmd/se/mcp_launch.go): the root, the log, a hand-over, the not-installed door.
# Where no binary is in place at all, it answers at once as a door of one tool, status, whose every
# call says "not installed" and names SE's start (bootstrap.sh), which fetches the binary; it
# fetches nothing itself, so the host never waits on a download. Its twin is se_mcp.ps1.
set -u
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
se_root="${here%/*}"
version="$(sed -n 's/^version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$se_root/components/release.toml" 2>/dev/null | head -n 1)"
suffix=""
case "$(uname -s 2>/dev/null)" in MINGW* | MSYS* | CYGWIN*) suffix=".exe" ;; esac
bins=~/.se/bin
wanted="${SE_MCP_BIN:-$bins/se-$version$suffix}"
# The version in place serves only where it has the verb: one from before it would refuse it.
for bin in "$wanted" "$bins/se$suffix"; do
  if [ -f "$bin" ] && [ -x "$bin" ] && { [ "$bin" = "$wanted" ] || "$bin" help mcp-launch >/dev/null 2>&1; }; then
    exec "$bin" mcp-launch --se "$se_root" --launcher sh --shell "${BASH:-bash}" "$@"
  fi
done

# No binary at all: answer as a door of one tool, logging in <root>/.se/.runtime.
root="$PWD"
while [ $# -gt 0 ]; do
  case "$1" in --root) root="${2:-$PWD}"; shift ;; --root=*) root="${1#--root=}" ;; esac
  shift
done
root="$(cd "$root" 2>/dev/null && pwd)" || root="$PWD"
json() { # <text>: the text as a JSON string's content
  local s="${1//\\/\\\\}"
  s="${s//\"/\\\"}"
  printf '%s' "${s//$'\t'/ }"
}
why="se $version is not in place at $wanted"
remedy="$(json "run setup in the project: cd '$root' && bash '$se_root/scripts/bootstrap.sh' --hook </dev/null, then restart the se MCP server")"
mkdir -p "$root/.se/.runtime" 2>/dev/null &&
  printf '%s se_mcp.sh: not installed: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$why" >>"$root/.se/.runtime/mcp.log" 2>/dev/null
why="$(json "$why")"
said="not-installed: $why. Remedy: $remedy."
answer() { printf '{"jsonrpc":"2.0","id":%s,%s}\n' "$1" "$2"; }
while IFS= read -r line || [ -n "$line" ]; do
  [[ $line =~ \"method\"[[:space:]]*:[[:space:]]*\"([^\"]+)\" ]] || continue
  method="${BASH_REMATCH[1]}"
  [[ $line =~ \"id\"[[:space:]]*:[[:space:]]*(\"[^\"]*\"|-?[0-9]+) ]] || continue # a notification
  id="${BASH_REMATCH[1]}"
  case "$method" in
    initialize)
      protocol="2025-06-18"
      [[ $line =~ \"protocolVersion\"[[:space:]]*:[[:space:]]*\"([^\"]+)\" ]] && protocol="${BASH_REMATCH[1]}"
      answer "$id" "\"result\":{\"protocolVersion\":\"$protocol\",\"capabilities\":{\"tools\":{}},\"serverInfo\":{\"name\":\"se\",\"version\":\"$(json "$version")\"},\"instructions\":\"$said\"}" ;;
    tools/list)
      answer "$id" '"result":{"tools":[{"name":"status","title":"status","description":"Whether SE'"'"'s core runs. SE'"'"'s binary is not installed here: every call says what to run.","inputSchema":{"type":"object","properties":{},"additionalProperties":false},"annotations":{"readOnlyHint":true}}]}' ;;
    tools/call)
      answer "$id" "\"result\":{\"isError\":true,\"content\":[{\"type\":\"text\",\"text\":\"$said\"}],\"structuredContent\":{\"error\":\"not-installed\",\"message\":\"$why\",\"remedy\":\"$remedy\"}}" ;;
    ping) answer "$id" '"result":{}' ;;
    *) answer "$id" "\"error\":{\"code\":-32601,\"message\":\"se_mcp.sh offers no $(json "$method") while SE's binary is not installed\"}" ;;
  esac
done
