#!/usr/bin/env bash
# SE's hook for one session event, the launcher: it finds the project's se binary and execs it as
# `se session-hook <event> --scripts <this folder>`, the host's hook JSON on its stdin. Every
# decision is the binary's, in Go (components/hook): the host's payload, the late checkout, the
# claim's beat, the template gate, kern's answer and stop-check's.
#
#   se_hook.sh <event>     run by the plugin's hooks (scripts/se_plugin.py)
#
# The binary is the one bootstrap.sh named for the project at the session's start, in
# <project>/.se/.runtime/kern.path (the project: the first of hosts.sh's SE_PROJECT_VARIABLES that
# is set, else the working directory), else ~/.se/bin/se, where bootstrap.sh links it. Builtins
# only up to the one exec, so a hook costs the binary's own start; docs/start.md "Kern" owns the
# measurements.
#
# Without a binary (docs/start.md "Kern": the session's start then said SE cannot start), Stop and
# SubagentStop go to work_tickets.py stop-check through uv, with the host's JSON as given, and every
# other event passes: no gate, no beat and no core.
event="${1:-}"
here="${BASH_SOURCE[0]%/*}"
[ "$here" = "${BASH_SOURCE[0]}" ] && here=.
# shellcheck source=hosts.sh
. "$here/hosts.sh"
project="$PWD"
for name in "${SE_PROJECT_VARIABLES[@]}"; do
  if [ -n "${!name:-}" ]; then
    project="${!name}"
    break
  fi
done
bin=""
read -r bin 2>/dev/null <"$project/.se/.runtime/kern.path"
[ -n "$bin" ] || {
  if [ -f "$project/.se/.runtime/kern.root" ]; then
    read -r bin 2>/dev/null <"$here/../.se/.runtime/kern.path"
  fi
}
[ -n "$bin" ] && [ -x "$bin" ] || bin="$HOME/.se/bin/se"
[ -x "$bin" ] && exec "$bin" session-hook "$event" --scripts "$here"
case "$event" in
Stop | SubagentStop)
  PATH="$HOME/.local/bin:$PATH" exec uv run --no-project --python ">=3.11" python "$here/work_tickets.py" stop-check
  ;;
esac
exit 0
