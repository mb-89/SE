# The recorded session of the hook client

`session.jsonl` holds one Claude Code hook event per line. The order of the events is the order that spike SP12
recorded in its first container run (`ch5/i2/spikes/acp-local/results/container-run.txt`, case one): SessionStart,
UserPromptSubmit, PreToolUse, PermissionRequest and PostToolUse of Bash, ToolSearch and `mcp__se__se_ping`, then
Stop. A PreCompact, the SessionStart after it, and a SessionEnd are added. SP12 logged only the event and the tool
name. The other fields follow `se/tests/events/claude/` and the Claude Code hooks reference. Replace the file with a
full recording when one exists.
