---
id: PS3.6
title: Warnings reach the actor through every door
group: PS3
kind: feature
serves: [F51.a, PS3.1 R10]
in: [PS3.1, PS3.7]
where: [se/internal/cli/, se/internal/mcp/, se/internal/agent/typed/]
estimate_min: 75
---
# PS3.6 Warnings reach the actor through every door

Outcome: when a sentinel rule warns, the actor reads its reason, whether it acts through the hook, an MCP tool, a
typed `/se:` command or the shell.

Bottom line: one function makes the warning line from a verdict that allows with a cause. The MCP server, the typed
commands and the command line print it, as the hook already does. Two doors are not built yet, ACP and the page's
own actions; their cards get the same rule.

## For the person

1. **What you see:** a warning never disappears. In the shell: `se: warning: git.no-verify: <reason>` on standard
   error, and the command goes on. Through MCP: a line "warning: …" in the tool's text, and the call is no error.
2. **Which doors:** the hook (done in PS3.1), MCP, typed `/se:` commands and the shell. The ACP door does not exist
   yet (AB2.2); the cockpit pages do not ask the sentinel yet. Their cards take the rule (see Open).
3. **No point needs you.** One open choice was the text, and it follows the command line's existing
   `se: warning:` form.

## What the package does

The hook door asks `guard/check` and shows a warn verdict as context (PS3.1 R10). The other doors do not ask the
sentinel themselves. Their tool calls reach it through the hook (an MCP tool call is a `PreToolUse` too), and an
element's answer may carry a verdict of its own, for example the checks' verdict on a tree. Today the MCP server
shows a refusing verdict and drops an allowing one; the command line and the typed commands show neither reason.

The package adds `cli.Warning(v *msg.Verdict) string`. It gives `warning: <guard>: <reason>` for a verdict that
allows with a cause, and "" otherwise. Each door prints it in its own place.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | `cli.Warning` gives the line; a verdict is a warning when `Allow` is true and `Cause` is set (PS3.1's warn verdict). `Guard` is left out of the line when empty. | One rule, the same as the bridgehead's (`v.Guard != "" && v.Cause != ""`), made one function. | Each door writes its own text. |
| V2 | MCP (`mcp/server.go`): a warning is one more line of the tool's text; `isError` stays false. | The agent reads the tool's text; the call succeeded. | `isError: true`: the agent would retry a call that worked. |
| V3 | The command line: `se: warning: <guard>: <reason>` on standard error, exit code unchanged. | The existing `se: warning:` form (`cli/line.go`). | Standard output: a script would read it as a result. |
| V4 | Typed `/se:` commands (`agent/typed`): the warning goes into the answer's context, as the hook does. | Typed commands answer through the hook route. | A system message: shown to the person, not the agent. |
| V5 | The bridgehead uses `cli.Warning` too, instead of its own test. | One rule (DEC-U52). | |

## Interfaces

| Door | Who | Through what | What the actor gets |
|---|---|---|---|
| Hook | the agent | `hookSpecificOutput.additionalContext` (PS3.1) | the reason |
| MCP | the agent | the tool's text content | a line `warning: <guard>: <reason>` |
| Typed `/se:` | the agent | the answer's context | the same line |
| Shell | a person or an agent | standard error of `se` | `se: warning: <guard>: <reason>` |
| ACP, page | not built | AB2.2; the page cards | the same rule, later |

## Tests

- T1 `TestWarningLine` (`cli`): a warn verdict gives the line; a refusing verdict and a plain allow give "".
- T2 `TestMCPShowsAWarning` (`mcp`, card): a request whose answer holds a warn verdict gives a text with the warning
  line and `isError` false.
- T3 `TestShellShowsAWarning` (`cli`, card): the same answer on the command line prints the warning on standard
  error and exits 0.
- T4 `TestTypedShowsAWarning` (`agent/typed`, card): the answer's context holds the line.
- T5 the bridgehead's `TestAWarningReachesTheAgent` stays green on `cli.Warning`.

## Open

- The ACP door is not built; its card shows a warn verdict the same way. → mb-89/SE#2548
- The cockpit pages do not ask the sentinel before a person's action; when they do, they show a warning the same
  way. → new card: Page actions ask the sentinel
