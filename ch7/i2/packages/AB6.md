---
id: AB6
title: Typed commands
group: AB6
serves: [IF4.f, DEC22]
in: [SP7, RG1.1]
where: [se/internal/agent/typed/]
estimate_min: 120
---
# AB6 Typed commands

**Bottom line.** Commands that need the agent go through the agent. Others don't. A typed `/se:` command that needs
the agent (its judgement or its context) goes to the agent. Every other typed command runs directly, before and
without a model turn. The manifest says which side a command is on, with the field `needs-agent: true`.

For the person:

- The rule, in your words: commands that need the agent go through the agent; others don't. `/se:cfg` runs without
  the agent. The judgement it needs belongs to the one who sets the value, not to the agent.
- Direct (no model turn, no tokens): `/se:cfg get`, `/se:cfg set`, `/se:note`, `/se:cockpit` and `/se:release`.
  You see the result under the prompt. On its next turn the agent is told what you did.
- Through the agent: `/se:help`, `/se:next`, `/se:retro` and `/se:benchmark`. Their manifests say
  `needs-agent: true`. A new session command runs directly unless its manifest says so.
- A typed command is SE's proof that you, not the agent, asked. So `/se:cfg set … --project` and a guard switch
  work from the chat. SE refuses a `/se:` line in a scheduled task or a message of the agent.
- Risks taken: an agent that starts a second Claude in its shell can still pass as you (accepted in DEC-U42). It
  needs Claude Code 2.1.346 or newer; with an older one, a typed command goes to the agent and a reserved act is
  refused.

## Changes at bless

The person blessed the design input with this change: "commands that need the agent go through the agent. others
dont. (se:cfg can also need judgement, by the one who sets the value, but not by the agent)".

- The rule is now stated in the person's words (bottom line, T1).
- T1 turned around. Before: a command ran directly only when its manifest said `typed: run`. Now: a command runs
  directly unless its manifest says `needs-agent: true`. The default is the direct side.
- `/se:release` moves to the direct side. The design input did not name it. It needs no judgement or context of the
  agent: it starts the release, and the person's yes comes later. `contracts.cue` has the same ask: `release/start`
  with `proof: "typed command"`.
- `/se:cfg` is direct, with the person's reason: its judgement belongs to the one who sets the value.
- Y10 changed with T1: a session command that runs directly must declare a request; `needs-agent` needs a session
  place.

## Which side each typed command is on

| Typed command | Side | Why | Manifest |
|---|---|---|---|
| `/se:cfg get` | direct | It reads values. No judgement. | `settings.yaml` |
| `/se:cfg set` | direct | The judgement belongs to the one who sets the value, not to the agent. | `settings.yaml` |
| `/se:note` | direct | It records the person's words as they are. | `learn.yaml` |
| `/se:cockpit` | direct | It gives a link. | `pages.yaml` |
| `/se:release` | direct | It starts the release. The yes comes from the person later. | `checks.yaml` |
| `/se:help` | agent | The agent shows the entry, or answers from the project. | `help.yaml`, `needs-agent: true` |
| `/se:next` | agent | The agent proposes the next step from its context. | `work.yaml`, `needs-agent: true` |
| `/se:retro` | agent | The agent writes proposals with their evidence. | `learn.yaml`, `needs-agent: true` |
| `/se:benchmark` | agent | The agent recommends a run or not, with its reasons. | `benchmark.yaml`, `needs-agent: true` |

SE knows the side from the manifest field `needs-agent` on the command (MF1.1 format, `manifest/1`). AB6 has no list
of commands in its code.

## What the package does

It catches a typed `/se:<command>` before the model sees it (SP7). The hook client of AB1.2 gets the
`UserPromptExpansion` event with `command_name` `se:<command>` and `command_args`. AB6 finds the command in the
registry (RG1.1). If the command does not need the agent, AB6 parses the arguments with the generated parser. It
sends the command's request on the hub as the person, with the proof "typed command" and the session's id. The
answer or the refusal is the hook's block reason, which the harness shows to the person. AB6 keeps a short note,
and the next `UserPromptSubmit` gives it to the agent as context, once. A `PreToolUse` check refuses a `/se:` line
in a tool that sends a prompt (SP7 finding 1).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | Commands that need the agent go through the agent; others don't. A command passes to the model only when its manifest says `needs-agent: true`. Every other session command runs directly. | The person's rule at bless. DEC-U2: a command exists only where it has a mechanical part. One field in the manifest keeps the side where the command is. | `typed: run` on the direct ones (the first design input): the person put the default on the direct side. A list in AB6's code: it drifts from the manifests. Every `/se:` command before the model: help would answer with no agent, against DEC-U1. |
| T2 | The arguments are parsed by the generated parser of RG1.2 (L4). `command_args` is split with `cli.Fields`, never run as shell. | One parser for the shell and the session. The old `state.Typed` split words the same way (C33). | A second parser for the chat. |
| T3 | The request goes as the instance `agent`, with `actor: person`, `proof: typed command` and `session` from the event. The wait is AB1.2's 2 s. | DEC-U22: the proof travels with the request; the responder's guard checks it. `wiring.yaml` gives `agent` the callers `cfg-get`, `cfg-set`, `note`, `cockpit` and `release-start`. | Run the command inside the hook: the element logic would move into the client. |
| T4 | The answer is a block: `{"decision":"block","reason":…}` with exit 0. A refusal gives the Q5 parts in the reason. "Not built yet" and "starting, ask again" (DEC-U41) are shown the same way. | SP7 t7: the reason shows on every surface tested. A block costs no model turn. | Exit 2 with stderr: it works too (SP7), but the JSON form carries the text unchanged on the ACP route (t12). |
| T5 | The agent's note: one line per typed command, written to the state folder under the session's id. The next `UserPromptSubmit` gives it as context and removes it. | SP7 t6 and t7: without it, the model does not know of the change. The hook process ends at once, so a hub value of its own would die with it (AB1.2 finding). | Tell the agent nothing: the agent would work on old settings. A hub value: no long-lived writer. |
| T6 | `PreToolUse` refuses a call of a tool that sends a prompt when any string in its input starts a line with `/se:`. The list is in `typed/senders.go`: `CronCreate`, `ScheduleWakeup`, `SendMessage`, `RemoteTrigger`, and the MCP tools `send_message`, `send_later`, `create_trigger`. The check runs in the client before `guard/check`. | SP7 t10 and t11: a local scheduled task passes as typed; this check closed it. One list in one place, for AB4 to read (SP7 finding 1). | Leave it to AB4.1: until AB4.1 runs, the proof would be open. |
| T7 | The nested `claude -p "/se:…"` route stays open. | DEC-U42: accepted risk, like `se cfg set` and the y/N prompt. | A parent process check: `setsid` hides it (SP7 finding 2). |
| T8 | The minimum version is not checked here. The install check of the Claude Code version (DEC-U42) belongs to Installation. With an older version no `UserPromptExpansion` fires. The command then reaches the agent as a skill, and a reserved act is refused there for lack of proof. | One place checks versions. The failure is safe: nothing is changed without proof. | A version check in every hook call: a program run per call, against AB1.2's budget. |
| T9 | Outside an SE project, the `/se:` commands still run. A project's own command (no `se:` prefix) passes with no message. | `cfg get` and `note` work in a foreign project too. Old SE's rule CR-9 K1 is kept for the project's own commands. | Pass every command outside an SE project. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A typed command, in | the person, in a session | Claude Code hook `UserPromptExpansion`, program `se-hook`, stdin JSON | `session_id`, `command_name` (`se:<command>`), `command_args` | stdout `{"decision":"block","reason":"<text>"}`, exit 0; or nothing, exit 0 (the command goes to the agent) |
| The command's request, out | AB6, as the instance `agent` | hub call `cfg/get`, `cfg/set`, `notes/add`, `pages/open`, `release/start` | `request`: `kind`, `args` (from the parser), `actor: person`, `proof: typed command`, `session` | `answer` (`text`, `lines`, `link`, `choices`) or `settings` (`key`, `value`, `origin`, `by`, `why`); or a refusal (`cause`, `expectation`, `remedy`) |
| The agent's note, out | AB6 | the state folder, file `typed-<session>.txt` (`statedir`) | one line per typed command: `the person typed /se:<command> <args>: <first line of the answer>` | none |
| The agent's note, in | the harness, on the next prompt | Claude Code hook `UserPromptSubmit`, program `se-hook` | `session_id`, `prompt` | stdout: the note as context, exit 0; the file is removed |
| The sender check | the harness, before a tool call of the agent | Claude Code hook `PreToolUse`, program `se-hook` | `tool_name`, `tool_input` | exit 2, stderr: cause, expectation and remedy; or on to `guard/check` (AB1.2) |
| The side of a command | the registry, from the manifests | manifest field `needs-agent: true` on a command (`manifest/1`) | none | `Tool.NeedsAgent` |

## Ports and message types

- Instance `agent` of `wiring.yaml`: caller of `cfg/get`, `cfg/set`, `notes/add`, `pages/open` and `release/start`
  (asks `request`, answers `answer` or `settings`), through `sio.Hub` of HUB1.2. No other name.
- Uses the registry of RG1.1 and the parser of RG1.2; the harness adapter's event kinds `typed-command`, `prompt`
  and `pre-tool`; the state folder door (`statedir`) for the agent's note.
- The manifest format (`manifest/1`, MF1.1) gets the optional field `needs-agent: true` on a command.
- Contract rows: `cfg/set` from a typed line (story 3.1 example, `proof: typed command`), `notes/add` from
  `/se:note` (story 3.2, story 7) and `release/start` from `/se:release`. AB6 sends them; it does not answer them.

## Tests

In memory, on the fake hub, with SP7's recorded hook inputs (`ch5/i2/spikes/typed-commands/results/`) as fixtures.
Each can fail:

- Y1 `TestTypedCfgRunsWithNoModelTurn` (card): SP7's t1 input of `/se:cfg set guard.tests off --project --why
  probe` gives one `cfg/set` call. The call has `scope: project`, actor person and proof "typed command". The hook
  answers block with the answer's text. A block means no model turn (SP7 verdict).
- Y2 `TestTypedNoteIsNoted`: `/se:note check the climate chamber` gives one `notes/add` call; the reason holds
  "noted".
- Y3 `TestAgentCommandsPass`: `/se:help`, `/se:next`, `/se:retro` and `/se:benchmark` give no call and no block.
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
- Y10 `TestSidesAreDeclared`: each session command without `needs-agent` declares a request; `help`, `next`,
  `retro` and `benchmark` say `needs-agent: true`. A manifest with `needs-agent` on a command with no session place,
  or a direct session command with no request, is refused.
- Y11 `TestProjectCommandPasses`: `/build` (no `se:` prefix) gives no message and exit 0.
- Y12 `TestHookRunsTyped`: `se-hook` given the t1 input answers the block JSON with exit 0 (the client wiring).

## Red

The tests ran against stubs: `Typed`, `Prompt` and `Sender` gave no answer, `Senders` an empty list, and
`Command.NeedsAgent` existed with no check and no manifest using it. `go test ./internal/agent/... ./cmd/se-hook`:

- Y1 `typed_test.go:112: want a block, got ok false, {Event: Refuse:false Reason: …}`
- Y2 `typed_test.go:124: want a block, got ok false, …`
- Y3 passed on the stub: "no answer" is the stub's default. It guards against a change that runs an agent command.
- Y4 `typed_test.go:148: want a block, got ok false, …`
- Y5 `typed_test.go:167: want a block, got ok false, …`
- Y6 `typed_test.go:181: the typed command was not run`
- Y7 `typed_test.go:212: t11: want a refusal with cause, expectation and remedy, got false …` and
  `t11: the harness gives 0 "", want exit 2 with the remedy`
- Y8 `typed_test.go:228: CronCreate: want a refusal with cause, expectation and remedy, got false …` (each of the
  seven senders), and `Senders: [], want the seven of T6`
- Y9 `typed_test.go:246: want a block, got ok false, …`
- Y10 `typed_test.go:259: /se:help: needs-agent false, want true` (and benchmark, next, retro);
  `typed_test.go:287: needs-agent with no session place: got <nil>, want a refusal`;
  `a direct session command with no request: got <nil>, want a refusal`
- Y11 passed on the stub, as Y3.
- Y12 `typed_test.go:26: t1: exit 0, stdout "", stderr ""; want exit 0 and the block JSON`;
  `fakehub: agent called guard/check, which is not in the script at this place (next: cfg/set)`;
  `CronCreate: exit 0, stderr ""; want exit 2 before guard/check`

Y7 uses SP7's t11 input, not t10: t10's log holds no `PreToolUse` of `CronCreate`, because no hook refused it there.

## Design output

**Built.** Commands that need the agent go through the agent; others don't. The manifests say which, with
`needs-agent: true`. `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass.

- `se/internal/agent/typed/typed.go`: `Hook.Typed` runs a typed `/se:` command that does not need the agent and
  answers a block. `Hook.Prompt` gives the agent's note on the next prompt, once. `Proof` is "typed command".
- `se/internal/agent/typed/senders.go`: `Senders` (the seven tools of T6) and `Sender`, the `PreToolUse` check.
- `se/internal/agent/typed/typed_test.go` (Y1 to Y11) and `testdata/` (SP7's t1 and t11 inputs, with a README).
- `se/cmd/se-hook/main.go`: `typedAnswer` runs before the session and guard handling. The note lives in the state
  folder of the project's workspace (`statedir`). `typed_test.go` holds Y12.
- `se/internal/registry/manifest.go`: the field `needs-agent` (`Command.NeedsAgent`) and its two rules. The
  manifests `help`, `work` (`next`), `learn` (`retro`) and `benchmark` set it. `testdata/example.yaml` shows it.
  The default fixture of `registry/manifests` is written again (`-update`).
- `se/internal/io/io.go` and `harness/harness.go`: `Answer.Block`. The Claude Code adapter gives it as
  `{"decision":"block","reason":…}` with exit 0.

**Differences from the design input.**

- `sio.Answer` got the field `Block`. A refusal stays exit 2, so the old `se hook` path of `/se-config` and its
  cases do not change. A typed command's answer is no refusal: it shows a result.
- A typed name that only starts command names, like `/se:cfg` alone, is answered with the list of its commands. A
  `-h` gives the command's help. A command with no session place, like `/se:benchmark run`, is refused with the
  place to use. Any other unknown `/se:` name goes to the agent.
- The note's file is `typed-<session>.txt` in the workspace's state folder. If the note cannot be written, the
  block says that the agent is not told.

**Findings for later packages.**

- Installation and the plugin: the hook settings need two more events for `se-hook`: `UserPromptExpansion` and
  `UserPromptSubmit`. AB1.2's settings lines do not have them yet.
- AB4.1: read `typed.Senders` for the guard of the agent's tools. The check here runs in the client before
  `guard/check`; it can move into the responder when AB4.1 runs.
- Element packages for `cfg/get`, `cfg/set`, `notes/add`, `pages/open` and `release/start`: until they answer,
  a typed command shows the hub's refusal in the block.
- A new session command runs directly unless its manifest says `needs-agent: true`. The manifest check refuses a
  direct one that has no request, so a forgotten mark cannot run as an empty command.

## Open

None for the person. The rule and the side of each command are blessed. `/se:release` on the direct side follows
from the rule and from the contract's `release/start` ask with `proof: "typed command"`.
