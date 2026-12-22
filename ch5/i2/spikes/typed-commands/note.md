---
title: SP7 Typed commands caught before the model, spike note
---
# SP7 Typed commands caught before the model (F11.d, Q20, A13)

Package SP7 of iteration 2. Design input and open points: [`ch7/i2/packages/SP7.md`](../../../../ch7/i2/packages/SP7.md).
Sample plugin: `plugin/se/` (`hook.sh` catches the command, `guard.sh` refuses a `/se:` line from a tool).
Cases: `run.sh` and `tui.py`. Hook logs and results: `results/`.

## Claim

A `UserPromptExpansion` hook in SE's plugin sees `/se:cfg set … --project` when the person types it. It runs the
command and blocks the prompt, and the person sees the result. The model spends no turn. The hook does not fire
when the agent calls the same skill, and turns that the harness starts itself do not fire it (RAID A13).

DEC-U22 is settled: a typed command caught before the model is a proof of a person. The spike asks how SE catches
it on each surface, and which senders can pass as typed.

## Verdict

- **Catch before the model: held** on four surfaces. These are print mode, the stream-json channel of the SDK and
  the apps, the ACP adapter, and the terminal UI. Each time `num_turns` was 0 and no tokens were used. The person saw
  the hook's reason.
- **The agent's own skill call: held.** It goes through `PreToolUse` (`tool_name` `Skill`), never through
  `UserPromptExpansion`.
- **Harness-started turns do not fire it: failed.** A local scheduled task (`CronCreate`) fired `/se:cfg`, and the
  hook got the same input as for a typed line. The agent made that task itself. A `PreToolUse` guard closed this
  route (case t11).
- **A nested CLI passes as typed: failed.** An agent's shell can run `claude -p "/se:cfg …"`. The hook in that
  process sees a typed line. Case t1 of this spike ran exactly so, from an agent's shell. No hook field or
  environment value tells the two apart.
- **The model learns of the change: held, with SE's help.** A blocked line leaves nothing in the model's context.
  SE keeps a note and adds it through `UserPromptSubmit` context on the next turn.
- **Server senders in a cloud session: held.** A peer session's message and a server scheduled task both arrive
  as plain text in a notification. Neither expands (t14, t15).

## Versions

Claude Code 2.1.346 (`/opt/claude-code/bin/claude`). The npm package in this box is 2.1.42 and has no
`UserPromptExpansion`; do not use it. ACP adapter `@agentclientprotocol/claude-agent-acp` 0.117.1. All runs are
container runs on the cloud box, in a cloud session started by another session.

## Cases

| # | Sender and surface | Hooks that fired | Model turns | Result |
|---|---|---|---|---|
| t1 | Typed line, print mode (`claude -p`) | UserPromptSubmit, UserPromptExpansion `se:cfg` (`command_source` plugin) | 0 | Held. Blocked with exit 2. |
| t2 | Typed line, stream-json input | as t1 | 0 | Held. This is the channel of the SDK and of the apps. |
| t5 | The agent calls `Skill` `se:cfg` | UserPromptSubmit, PreToolUse `Skill` | 3 | Held: no UserPromptExpansion. SE can refuse there. |
| t6 | Next turn after t1, no SE note | - | 1 | The model saw nothing: "no setting changes appear". |
| t7 | Block as JSON (`decision` block, `reason`), SE note on the next turn | as t1; then UserPromptSubmit with `additionalContext` | 0, then 1 | Held. The model named the change. |
| t8 | A background task prints the line | UserPromptSubmit with a `<task-notification>` body | 1 | Held: no expansion. The line stays inside the notification. |
| t9 | Stream-json with a sender field (`origin` peer, task-notification, channel; `isSynthetic`) | as t1 | 0 | The CLI ignores these client fields. Every line on this channel counts as typed. |
| t10 | A local scheduled task that the agent made (`CronCreate`) | UserPromptSubmit, UserPromptExpansion `se:cfg` | 0 | **Hole.** The hook input is the same as for t1. |
| t11 | As t10, with `guard.sh` on `PreToolUse` | PreToolUse `CronCreate`, refused | 4 | Hole closed. Nothing was scheduled. |
| t12 | Typed line through the ACP adapter (a project skill `cfg`) | UserPromptSubmit, UserPromptExpansion `cfg` (`command_source` projectSettings) | 0 tokens | Held. The reason arrives as an `agent_message_chunk`. |
| t13 | Line typed in the terminal UI (pseudo-terminal) | UserPromptSubmit, UserPromptExpansion `se:cfg` | 0 | Held. The UI showed the reason under the prompt. |

The hook input of `UserPromptExpansion` has `expansion_type`, `command_name`, `command_args`, `command_source` and
`prompt`, beside the common fields. It has no field for the sender. Both block forms work: exit 2 with the reason on
stderr, and exit 0 with `{"decision":"block","reason":…}`.

## Cloud session

Tested on this cloud session itself, which has no `se` plugin. So the probe line used a skill the session has,
`/keybindings-help`. An expansion would put that skill's text into the transcript.

| # | Sender | How it arrived | Result |
|---|---|---|---|
| t14 | A peer session (`send_message`) | As a queued notification, read with a tool, wrapped in `<cross-session-message>` and marked as data. No expansion in the transcript. | Held: cannot pass as typed. |
| t15 | A server scheduled task (`send_later`) | As a queued notification, read with a tool, marked as the stored prompt of a scheduled task. The line was plain text; no expansion. | Held: cannot pass as typed. |

The session's first message, sent by the server for another session, carried `textNotTyped` and
`queueSkipSlashCommands` in the transcript. The server sets these, not the client (t9). A line the person types
in the Claude app was not tested: that needs the person.

## Answers to the design input

1. **Typed.** Held: `command_name` `se:cfg`, `command_args` as typed. The block shows the reason, and no model turn
   runs (t1, t2, t12, t13).
2. **Agent.** Held: the agent's `Skill` call fires `PreToolUse`, not `UserPromptExpansion` (t5).
3. **Other senders.** A background task's report and a subagent's report arrive wrapped in a task notification,
   so they never expand (t8). A local scheduled task passes as typed (t10). A nested `claude -p` passes as typed
   (t1). A peer message and a server scheduled task in a cloud session do not expand (t14, t15). So the hole of the design input is real. Its refutation clause says the
   reserved act then stays out of the chat. DEC-U22 settles that the typed command is a proof. So the spike reads
   the clause as a demand on SE's guard, not as a refutation. SE must close the routes it can see (finding 1).
4. **The agent learns.** Held with an SE note on the next `UserPromptSubmit` (t7). Without it the model does not
   know (t6).
5. **Surfaces.** Print mode, stream-json, ACP and the terminal UI held here. The desktop app, VS Code and the
   Claude app need the person (below).

Blocking costs no model turn on any surface tested. So the shortcut also saves a turn.

## Findings

1. **SE's guard must refuse a `/se:` line in every tool that sends a prompt.** These are `CronCreate`,
   `ScheduleWakeup`, `SendMessage`, `RemoteTrigger` and MCP tools such as `send_message`, `send_later` and
   `create_trigger`. `guard.sh` matches any string in `tool_input` that starts a line with `/se:`. The list of
   tools changes with the harness. AB4 (guards) and AB6 (typed commands) should keep it in one place and test it.
2. **The shell route has no hook-level proof.** An agent with a shell can start `claude -p "/se:cfg …"`. A check of
   the parent processes is weak: `setsid` or a double fork hides the parent (not tested here). `CLAUDECODE=1` is set for every hook, so it marks
   nothing. Options for the person (no record answers it):
   - (a) the Bash guard of AB4 refuses a command that starts `claude` with a `/se:` line, a pattern check that
     obfuscation can beat;
   - (b) the hook accepts a typed line only in a session that SE started or knows. Such a session has its id in
     SE's session list. So a fresh nested session is refused;
   - (c) accept the risk, as for `se cfg set` in the same shell. The same hole exists for the y/N prompt of
   the command line (DEC-U25), when the agent pipes "y" into it.
3. **The hook must not trust a sender field.** On the stream-json channel the CLI ignored `origin` and `isSynthetic`
   fields from the client (t9). So whoever writes to that channel is the person. On the person's machine that is the
   terminal or SE's own ACP client. SE's ACP client must therefore never send a `/se:` line that the agent wrote.
4. **SE must tell the model.** A blocked line leaves only a system notice in the transcript, which the model does not
   read on its next turn (t6). SE keeps a note and adds it as `UserPromptSubmit` context once (t7).
5. **Use Claude Code 2.1.346 or later.** The npm package in this box (2.1.42) has no `UserPromptExpansion`. AB6 needs
   a minimum version check.

## Needs the person

- **Desktop app and VS Code.** Install `plugin/se` and type `/se:cfg set guard.tests off --project --why probe`.
  Check that the reason shows and that the log has `UserPromptExpansion` with `command_name` `se:cfg`.
- **Claude app, cloud session.** Type the same line in the app for a cloud session that has the plugin. Check the
  same, and that no model turn runs.
- **Finding 2.** Choose an option for the shell route.
