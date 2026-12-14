#!/bin/bash
# SP7 probe hook: logs every input, catches a typed /se:cfg, tells the model at the next prompt.
in=$(cat)
ev=$(printf '%s' "$in" | jq -r .hook_event_name)
log="${SP7_LOG:-/tmp/sp7.log}"; pending="$log.pending"
printf '%s\n' "$in" >> "$log"
if [ "$ev" = "UserPromptExpansion" ] && [ "$(printf '%s' "$in" | jq -r .command_name)" = "se:cfg" ]; then
  args=$(printf '%s' "$in" | jq -r .command_args)
  msg="se cfg ran before the model: $args"
  echo "The person typed /se:cfg $args; SE applied it before the model." > "$pending"
  if [ "${SP7_MODE:-exit2}" = json ]; then
    jq -n --arg r "$msg" '{decision:"block",reason:$r}'; exit 0
  fi
  echo "$msg" >&2; exit 2
fi
if [ "$ev" = "UserPromptSubmit" ] && [ -f "$pending" ]; then
  jq -n --arg c "$(cat "$pending")" '{hookSpecificOutput:{hookEventName:"UserPromptSubmit",additionalContext:$c}}'
  rm -f "$pending"; exit 0
fi
exit 0
