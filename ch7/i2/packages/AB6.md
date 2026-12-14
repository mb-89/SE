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

- When you type `/se:cfg`, `/se:note` or `/se:cockpit` in a session, SE runs it at once. You see the result under
  the prompt; the model spends no turn and no tokens. On its next turn the agent is told what you did.
- A typed command is SE's proof that you, not the agent, asked. So `/se:cfg set … --project` and a guard switch
  work from the chat.
- Choice: only commands with no judgement in them run this way. `/se:help`, `/se:next`, `/se:retro` and
  `/se:benchmark` still go to the agent, because the agent answers or proposes there. Rejected: every `/se:`
  command before the model.
- SE refuses a `/se:` line in a scheduled task or a message of the agent. So the agent cannot send one as if you
  typed it.
- Risks taken: an agent that starts a second Claude in its shell can still pass as you (accepted in DEC-U42). It
  needs Claude Code 2.1.346 or newer; with an older one, a typed command goes to the agent and a reserved act is
  refused.

## What the package does

It catches a typed `/se:<command>` before the model sees it (SP7). The hook client of AB1.2 gets the
`UserPromptExpansion` event with `command_name` `se:<command>` and `command_args`. AB6 finds the command in the
registry (RG1.1). If the command runs before the model, AB6 parses the arguments with the session place's parser.
It sends the command's request on the hub as the person, with the proof "typed command" and the session's id. The
answer or the refusal is the hook's block reason, which the harness shows to the person. AB6 keeps a short note,
and the next `UserPromptSubmit` gives it to the agent as context, once. A `PreToolUse` check refuses a `/se:` line
in a tool that sends a prompt (SP7 finding 1).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | A command runs before the model only when its manifest says `typed: run` on the command. Today: `cfg get`, `cfg set`, `note`, `cockpit`. Every other `/se:` command passes to the model unchanged. | DEC-U2: a command exists only where it has a mechanical part. Help, next step, retro and benchmark ask the agent to judge or propose (their session places say "the agent ..."). One field in the manifest keeps the list where the command is. | Every `/se:` command before the model: help would answer with no agent, against DEC-U1. A list in AB6's code: it drifts from the manifests. |
| T2 | The arguments are parsed by the generated parser of RG1.2 (L4), for the place `session`. `command_args` is split with `cli.Fields`, never run as shell. | One parser for the shell and the session. The old `state.Typed` split words the same way (C33). | A second parser for the chat. |
| T3 | The request goes as the instance `agent`, with `actor: person`, `proof: typed command` and `session` from the event. The wait is AB1.2's 2 s. | DEC-U22: the proof travels with the request; the responder's guard checks it. `wiring.yaml` gives `agent` the callers `cfg-get`, `cfg-set`, `note` and `cockpit`. | Run the command inside the hook: the element logic would move into the client. |
| T4 | The answer is a block: `{"decision":"block","reason":…}` with exit 0. A refusal gives the Q5 parts in the reason. "Not built yet" and "starting, ask again" (DEC-U41) are shown the same way. | SP7 t7: the reason shows on every surface tested. A block costs no model turn. | Exit 2 with stderr: it works too (SP7), but the JSON form carries the text unchanged on the ACP route (t12). |
| T5 | The agent's note: one line per typed command, written to the state folder under the session's id. The next `UserPromptSubmit` gives it as context and removes it. | SP7 t6 and t7: without it, the model does not know of the change. The hook process ends at once, so a hub value of its own would die with it (AB1.2 finding). | Tell the agent nothing: the agent would work on old settings. A hub value: no long-lived writer. |
| T6 | `PreToolUse` refuses a call of a tool that sends a prompt when any string in its input starts a line with `/se:`. The list is in `typed/senders.go`: `CronCreate`, `ScheduleWakeup`, `SendMessage`, `RemoteTrigger`, and the MCP tools `send_message`, `send_later`, `create_trigger`. The check runs in the client before `guard/check`. | SP7 t10 and t11: a local scheduled task passes as typed; this check closed it. One list in one place, for AB4 to read (SP7 finding 1). | Leave it to AB4.1: until AB4.1 runs, the proof would be open. |
| T7 | The nested `claude -p "/se:…"` route stays open. | DEC-U42: accepted risk, like `se cfg set` and the y/N prompt. | A parent process check: `setsid` hides it (SP7 finding 2). |
| T8 | The minimum version is not checked here. The install check of the Claude Code version (DEC-U42) belongs to Installation. With an older version no `UserPromptExpansion` fires. The command then reaches the agent as a skill, and a reserved act is refused there for lack of proof. | One place checks versions. The failure is safe: nothing is changed without proof. | A version check in every hook call: a program run per call, against AB1.2's budget. |
| T9 | Outside an SE project, the `/se:` commands still run. A project's own command (no `se:` prefix) passes with no message. | `cfg get` and `note` work in a foreign project too. Old SE's rule CR-9 K1 is kept for the project's own commands. | Pass every command outside an SE project. |

## Ports and message types

- Instance `agent` of `wiring.yaml`: caller of `cfg/get`, `cfg/set`, `notes/add` and `pages/open` (asks `request`,
  answers `answer`), through `sio.Hub` of HUB1.2. No other name.
- Uses the registry of RG1.1 and the parser of RG1.2; the harness adapter's event kind `typed-command`; the files
  port for the agent's note.
- The manifest format (`manifest/1`, MF1.1) gets the optional field `typed: run` on a command.
- Contract rows: `cfg/set` from a typed line (story 3.1 example, `proof: typed command`) and `notes/add` from
  `/se:note` (story 3.2, story 7). AB6 sends them; it does not answer them.

## Tests

In memory, on the fake hub, with SP7's recorded hook inputs (`ch5/i2/spikes/typed-commands/results/`) as fixtures.
Each can fail:

- Y1 `TestTypedCfgRunsWithNoModelTurn` (card): SP7's t1 input of `/se:cfg set guard.tests off --project --why
  probe` gives one `cfg/set` call. The call has `scope: project`, actor person and proof "typed command". The hook
  answers block with the answer's text. A block means no model turn (SP7 verdict).
- Y2 `TestTypedNoteIsNoted`: `/se:note check the climate chamber` gives one `notes/add` call; the reason holds
  "noted".
- Y3 `TestJudgementCommandsPass`: `/se:help`, `/se:next` and `/se:retro` give no call and no block.
- Y4 `TestRefusalIsShown`: a refusing `cfg/set` gives a block whose reason has cause, expectation and remedy.
- Y5 `TestNoHubIsShown`: with the hub port failing, the block's reason names the cause and the remedy; nothing
  runs.
- Y6 `TestAgentIsToldOnce`: after Y1, the next `UserPromptSubmit` carries the note as context; the one after it
  does not.
- Y7 `TestScheduledLineRefused`: the t10 `CronCreate` input with a `/se:cfg` line is refused at `PreToolUse`; a
  `CronCreate` without one passes on to `guard/check`.
- Y8 `TestSendersListed`: each tool of T6 with a `/se:` line in a nested field is refused. `Bash` with the same
  text is not refused by this check.
- Y9 `TestBadArgs`: `/se:cfg set` with no key gives the parser's refusal; no call is made.
- Y10 `TestOnlyMarkedCommandsRun`: every command with `typed: run` declares a session place and a request. A
  manifest that marks a command without them is refused.
- Y11 `TestProjectCommandPasses`: `/build` (no `se:` prefix) gives no message and exit 0.
