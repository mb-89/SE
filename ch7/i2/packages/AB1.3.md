---
id: AB1.3
title: Identify at start
group: AB1
serves: [F1.b]
in: [AB1.2]
where: [se/internal/agent/start/identify.go]
---
# AB1.3 Identify at start

For the person:

- When a session starts, you see one line from SE before you type anything. It names SE, its version, how to get
  help (`/se:help`) and where the documentation is on your machine.
- The agent gets the same facts and says them in its first answer, so the identity also shows where that line
  does not.
- Choice: the documentation is the README in SE's installed folder, so it opens with no network. Rejected: a web
  address, because the documentation is not hosted yet.
- Risk taken: I test the line only in the hook's answer, not on each app's screen. If an app hides the line, the
  agent's first answer still carries it. The status bar (AB5) shows it later where that row works.
- Not in this package: the status bar and the state of the work at start.

## What the package does

It answers F1.b: the first message says "SE agent" and where its documentation is. When the hook client of AB1.2
gets a SessionStart, `identify.go` makes the identity of SE. It gives it twice in the hook's answer. The person sees
it as a notice from the harness, with no model turn. The agent gets it as start context and names it in its first
answer, as the old agent file asks (`internal/install/release/agents/se.md`). The text needs no hub, so it shows
also when the hub does not answer.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | Two channels in one answer. Claude Code: `systemMessage` for the person and SessionStart context for the agent. | The notice needs no model turn and shows before the person types. The context lets the agent say it in its first answer, which is F1.b's wording. | The agent's first answer only (old SE): the person sees nothing until a turn runs, and it depends on the model. The notice only: the agent does not know it is SE's agent. |
| I2 | The text is one line: `SE <version>, systematic engineering agent. Help: /se:help. Documentation: <path>`. | Short; it names exactly what F1.b asks, plus help (EX1). | The mode and the next step of old SE's start: that is the status (AB5, WQ7.6), not identity. |
| I3 | The documentation is the `README.md` of SE's installed folder: the folder above the program's own folder. With no README there, the line names `/se:help` only. | The docs are not hosted yet (HANDOVER backlog). A local file opens offline. A line must never point to a missing file. | A web address of the repository: not hosted as pages, and the repository may be private. |
| I4 | No hub call. The version comes from `state.Version`; the path from the program's location through the files port. | The identity must show also with no hub, beside AB1.2's critical finding. A round trip adds cost to every start. | Read `install/record` from the hub: it fails exactly when SE is broken, the case where the person most needs to know SE is there. |
| I5 | SessionStart `startup`, `clear` and `resume` identify. `compact` does not. | A new or resumed conversation is a "first message". After a compaction the session goes on; AB4.3 restates the state there. | Identify on every SessionStart: a compaction would repeat the line in the middle of work. |
| I6 | `sio.Answer` gets a field `Notice` (text for the person). The Claude adapter writes it as `systemMessage` on any event. The Copilot adapter has no such channel and drops it; the context still carries the identity. | One field, used by the harness adapter only. Harness-neutral: each adapter maps it to what its harness has. | A Claude-specific answer in `se-hook`: the client would know the harness's format. |
| I7 | The identity is text from `identify.go` only. `se-hook` calls `start.Identify` and puts the result in the answer. The agent file keeps its line "In your first answer, say that you are SE". | One place makes the text. AB1.1 generates the agent file from the registry; its text is not this package's. | Text in two places (hook and agent file): they drift. |
| I8 | The cost of `Identify` is counted with the Cachegrind helper of the test kit, against 1 ms times the conversion factor. | DEC-U38: tests count instructions. 1 ms is small beside AB1.2's 50 ms per call. | A wall-clock assert. |

## Ports and message types

- Uses the files port (`sio`) to find the README, and `sio.Answer` of the harness adapter (adds `Notice`).
- Uses no hub name and writes no message. `session/events` stays AB1.2's.
- Gives `start.Identify(version, programPath, files) Identity` with `Notice` and `Context`.

## Tests

In memory, with a fake files port. Each can fail:

- T1 `TestStartupNamesSEAndDocs` (card): a SessionStart `startup` through `se-hook` gives exit 0. Its JSON has a
  `systemMessage` with "SE", the version and the README path, and a context with the same three facts.
- T2 `TestClearAndResumeIdentify`: `clear` and `resume` give the same line.
- T3 `TestCompactIsSilent`: `compact` gives no notice and no identity context.
- T4 `TestIdentifyWithNoHub`: a hub whose port fails; the answer has the identity and AB1.2's critical finding.
- T5 `TestNoReadmeNoPath`: with no README in the installed folder, the line names `/se:help` and no path.
- T6 `TestCopilotContextOnly`: the Copilot adapter writes no `systemMessage`; the context has the identity.
- T7 `TestNoticeIsOneLine`: the notice has no line break and at most 120 characters with a long install path cut
  in the middle.
- T8 `TestIdentifyCost`: `Identify` runs within its instruction budget (I8).
- The recorded session of AB1.2 (T1 there) still passes; its SessionStart answer now carries the identity.
