---
id: AB6
title: Typed commands
group: AB6
serves: [IF4.f, DEC22]
in: [SP7, RG1.1]
where: [se/internal/agent/typed/]
---
# AB6 Typed commands

For the person:

- When you type an SE command in the chat, such as `/se:cfg set guard.git.force-push off --why "hotfix"`, SE runs it
  before the model sees it and shows you the result. No model turn runs and no tokens are spent.
- A command you type counts as your own act (proof "typed command", DEC-U22); the same command sent by the agent
  does not.
- The agent is told on its next turn what you ran and what came of it, once, so it does not work on stale facts.
- The agent cannot pass a command off as typed through a scheduled task, a message to another session or a similar
  tool: such a tool call with a `/se:` line is refused. Accepted risk (DEC-U42): an agent that starts a second
  Claude in its own shell can still pass a command as yours.
- This needs Claude Code 2.1.346 or newer; an older one gets one critical finding that says so.
- Left out: the `/se:` command files themselves (the generated plugin, AB1.1).

## What the package does

It handles Claude Code's `UserPromptExpansion` hook for `/se:` commands: it runs the command through the command
line of RG1.2 as the person, with proof "typed command", and blocks the prompt with the result as the reason. It keeps
a note for the model, and it refuses forged `/se:` lines in prompt-sending tools.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | `typed.Run(event, line)` in `se/internal/agent/typed/`: for `command_name` `se:<cmd>` with `command_args`, it builds the words `<cmd> <args>` and runs them through RG1.2's `Line` with `actor: person`, `proof: typed command`. The hook answer blocks the prompt (`decision: block`) with the result as `reason`; a refusal is its Q5 line. | SP7 answer 1: the block shows the reason and no model turn runs. One command line for shell and chat (RG1.2). | Let the model run the command: a turn, and no proof of a person. |
| T2 | AB1.2's hook client routes `UserPromptExpansion` to `typed.Run`. Other events stay as they are. | AB1.2 passed it with no message (its finding). | A second hook program. |
| T3 | The note for the model: `typed.Run` keeps the line and its result in the session's state folder; the next `UserPromptSubmit` adds them once as `additionalContext` and clears them. | SP7 finding 4: a blocked line leaves nothing the model reads. | No note: the model would act on stale facts. |
| T4 | Forged lines: a `PreToolUse` of a prompt-sending tool (`CronCreate`, `ScheduleWakeup`, `SendMessage`, `RemoteTrigger`, and MCP tools named `send_message`, `send_later`, `create_trigger`) whose input has a line that starts with `/se:` is refused as guard `harness.typed-forge`. The tool list is one table in `typed/senders.go`, with a test. The check runs in the hook client before `guard/check`; the guard is registered in the Agent binding's manifest, so a person can switch it off. | SP7 finding 1: one list in one place, tested. | Leave it to PS3.1's block list: its matcher reads command words, not tool inputs. |
| T5 | The shell route (`claude -p "/se:…"` from the agent's shell) is an accepted risk (DEC-U42); nothing is built for it. | The record. | |
| T6 | Version: on SessionStart, the hook reads Claude Code's version (the harness door's `Version`). Older than 2.1.346 gives one critical finding: "typed /se: commands are not caught; update Claude Code to 2.1.346 or later". | DEC-U42; SP7 finding 5. | Refuse to start: the rest of SE still works. |
| T7 | The hook trusts no sender field in the event (`origin`, `isSynthetic`). | SP7 finding 3. | |

## Ports and message types

- Through RG1.2's `Line`: the request of the typed command (any `request` the registry names), as the instance
  `shell` with `proof: typed command`. Through AB1.2's client: the harness answers.
- No contract row for AB6.

## Tests

`se/internal/agent/typed/typed_test.go` (recorded `UserPromptExpansion` payloads of SP7, fake hub):

- T-1 `TestTypedCfgRunsWithNoModelTurn` (the card): `/se:cfg set …` runs `cfg/set` with proof `typed command`; the
  answer blocks the prompt with the result.
- T-2 `TestRefusalShownAsReason`.
- T-3 `TestNoteReachesModelOnce`.
- T-4 `TestForgedLineInSenderRefused`: a `CronCreate` input with `/se:cfg` is refused; a line in the middle of text
  that does not start with `/se:` is not.
- T-5 `TestSenderListHasEachKnownTool`.
- T-6 `TestOldClaudeCodeGivesCritical`.
- T-7 `TestSenderFieldsIgnored`.
