# SP12: ACP locally, in a project thread, and the hooks under ACP

Spike SP12 repeats spike 1 (`ch5/i2/spikes/acp.md`) for Gate 5 note GN5-3. It serves DEC-3c and DEC-3e. AB2.2
waits on it.

## Claim

SE, as a Go ACP client, can drive Claude Code through the ACP adapter in three places. These are on the person's
machine, inside a project thread, and with the project's harness hooks firing as without ACP.

## Where it ran

The card asks for runs on the person's machine. That machine was not available for this run. All results below are
**container results**: a cloud box, in a child session that another cloud session started. That session is not in
a project thread (its session record names no project).

- Go 1.24.7 client, plain JSON-RPC over stdio, no SDK (`client/main.go`, about 330 lines with the MCP stub and the
  hook logger).
- Adapter `@agentclientprotocol/claude-agent-acp` 0.117.1 (Claude Agent SDK 0.3.341). This is still the newest
  version on npm.
- Claude Code 2.1.346 for both paths (`CLAUDE_CODE_EXECUTABLE`). No API key.
- A project with a hook on ten events: SessionStart, UserPromptSubmit, PreToolUse, PermissionRequest, PostToolUse,
  Notification, Stop, SubagentStop, PreCompact, SessionEnd. Each hook appends its event and tool to a log.
- A stub MCP server (`se`, tool `se_ping`) passed in `session/new`.
- Copilot CLI 1.0.125 (`@github/copilot`), for the Copilot part of GN5-3.

`run.sh` repeats the whole run. The person can run it on their machine and in a project thread. The full output of
the last container run is in `results/container-run.txt`.

## Verdicts

| # | Card item | Verdict | Evidence |
|---|---|---|---|
| 1 | A local run | **Open.** Not run: the person's machine was not available. In the container it held again, as in spike 1 run 2. | `run.sh` ran all four cases without an API key. The adapter reported "Claude subscription, OAuth token", then "Claude API" as the plan. |
| 2 | A run in a project thread | **Open.** Not run: this session is not in a project thread, and no tool here starts one. | A simulation did not reproduce run 1's failure (see below), so it gives no answer. |
| 3 | The harness hooks fire under ACP | **Held for Claude Code** (container). **Open for Copilot CLI**: it cannot authenticate here. | See "Hooks under ACP" and "Copilot". |

### Hooks under ACP (Claude Code, container)

- SessionStart, UserPromptSubmit, PreToolUse, PermissionRequest, PostToolUse and Stop fired in each run where their
  event occurred. Tools seen: Bash, ToolSearch and `mcp__se__se_ping`.
- The PermissionRequest hook fired once for each `session/request_permission` the client got. The two logs use
  different clocks, so this run gives no delay between them.
- On a rejected request, PostToolUse did not fire, and the tool call ended `failed`. The agent replied "refused".
- **A blocking hook works under ACP.** A PreToolUse hook that exits 2 stopped `touch forbidden.txt`. The client got
  no permission request. The tool call ended `failed`, and the agent reported the hook's message. So SE's guards
  (AB4) can stop a tool before SE's page sees it.
- **SessionEnd is not reliable.** After `session/close` and stdin close, it fired in 25 of 28 runs. The three
  misses were all in runs with a tool call and no wait before stdin close. With a 1 to 2 s wait, it fired in 11 of
  11 runs. The cause is not isolated. The adapter exits 7 to 13 ms after stdin close.
- Notification, SubagentStop and PreCompact did not occur in these short turns, so they were not tested.

### Permission mode

`session/new` returns mode `auto` in this box. In `auto`, no permission request reached the client (case
`keepmode`: Bash ran, PreToolUse and PostToolUse fired, no PermissionRequest). After `session/set_mode` to
`default`, each Bash and MCP call asked. This confirms spike 1: SE must set the mode itself.

### MCP stub

The stub got `server/discover`, then `initialize`, `notifications/initialized`, `tools/list` and `tools/call`.
`server/discover` is new since spike 1. The stub answered it with an empty result, and the session went on.

### Copilot (GN5-3, second harness)

Copilot CLI starts under `--acp --stdio` and answers `initialize`. It offers one auth method, `copilot-login`.
`session/new` fails with `{"code":-32000,"message":"Authentication required"}`. The debug log says why: the box's
`GH_TOKEN` and `GITHUB_TOKEN` are proxy placeholders, and Copilot logs `Unsupported token type, ignoring.` No
session started, so no Copilot hook could fire. Whether Copilot's hooks (`.github/hooks/*.json`) fire under
`--acp` stays open. It needs a real Copilot login, so it needs the person's machine.

### Project thread simulation (no answer)

Spike 1 run 1 failed in a project thread. There the box did not set `CLAUDE_SESSION_INGRESS_TOKEN_FILE`. Here the
run was repeated without that variable. The turn ran: the CLI found the token file at its default path. So the
missing variable alone does not explain run 1. A real project thread is needed.

## Numbers (container, one-line prompt "Reply with the single word: ok")

| Measure | Plain Claude Code | Adapter | Spike 1 run 2 |
|---|---|---|---|
| Cold start to end of turn | `claude -p`: 1.29 to 1.56 s (8 runs) | 2.3 to 2.7 s to end of turn, 3.0 to 3.4 s to process exit (4 runs) | 1.2 s and 3.0 to 3.6 s |
| Warm turn, end to end | stream-json: 1.31 to 2.00 s (6 turns) | 1.87 to 3.07 s (12 turns) | 1.1 to 1.3 s and 2.2 to 2.7 s |
| Warm turn, time to answer | 0.45 to 0.89 s | 0.44 to 0.78 s (prompt to first chunk) | 0.36 to 0.47 s |
| Tool turn (Bash, MCP tool, reply) | not measured | 4.4 to 5.8 s | not measured |

The adapter path costs about 0.7 to 1 s more per turn. The answer arrives equally fast. As in spike 1, the CLI
sends a `post_turn_summary` before the turn ends, and the adapter logs it as "Unexpected case" on stderr. It
appeared in each adapter run here too.

## What only the person's machine can show

1. Does the adapter run a turn on the person's local sign-in, and which account kind does it report?
2. Does `post_turn_summary` (and so the extra second) exist outside the cloud box?
3. Does `session/set_mode default` still win over a `defaultMode` in the person's user settings?
4. Do the project's hooks fire under the adapter there, with the same order and SessionEnd rate?
5. Do Copilot CLI's hooks fire under `copilot --acp`, with a real Copilot login?
6. In a project thread: does a nested run authenticate now (bug #114455), and do the hooks fire there?

`run.sh` answers 1 to 4 on the person's machine, and item 6 when it runs inside a project thread. Item 5 needs a
Copilot variant of the run, with a hooks file in `.github/hooks/`.

## For AB2.2

- Call `session/set_mode` with `default` after `session/new`. The box's mode is `auto`.
- Do not use the SessionEnd hook as the end signal. Use the `session/close` answer and the process exit.
- Wait about 1 s after `session/close` before stdin close, if SessionEnd hooks matter.
- Log the adapter's stderr. It carries timing phases and "Unexpected case" lines that are not errors.
- SE's MCP server must answer or ignore unknown methods such as `server/discover`.
- Guards as PreToolUse hooks work under ACP and act before the permission request.
