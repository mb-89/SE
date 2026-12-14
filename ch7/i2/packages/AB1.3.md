---
id: AB1.3
title: Identify at start
group: AB1
serves: [F1.b]
in: [AB1.2]
where: [se/internal/agent/start/identify.go]
estimate_min: 120
---
# AB1.3 Identify at start

Bottom line: SE's status bar is the identification. Where SE's bar shows, the session start adds nothing to the
first message. Only where the bar cannot show does the first message name SE, its version, help and its
documentation.

For the person:

- Where SE's status bar shows, you see the bar and nothing else at start. The bar shows only in Claude Code's
  terminal, and only when SE's status line is turned on in the Claude Code settings.
- Everywhere else, the first message names SE: a cloud session followed in the Claude app, the desktop app, VS Code,
  a headless run, another harness (Copilot), and a terminal without SE's status line. Then the start shows one line
  and the agent says it in its first answer.
- How SE knows: the hook reads `CLAUDE_CODE_ENTRYPOINT` (`cli` is the terminal) and the `statusLine` in force in
  the Claude Code settings. When it cannot tell, it names SE in the first message: a missing identity is worse than
  a repeated one.
- Choice: the documentation is the README in SE's installed folder, so it opens with no network. Rejected: a web
  address, because the documentation is not hosted yet.
- Risk taken: the status bar (AB5) is not built and its spike (SP6) has not run. Until AB5 turns SE's status line
  on, every session takes the first-message path. The rule for "SE's status line" (a `statusLine` command whose
  program is `se`) is a demand on AB5.

## Changes at bless

The person blessed it with changes: "only if the statusbar doesnt work. otherwise, the fact that the bar shows is
enough indication. i prefer the bar (strongly)".

- The status bar is the identification. Where it shows, the hook adds no notice and no context (new I0, I9).
- The notice and the context of I1 are now the fallback only: where the bar cannot show.
- I7 changes: the agent file no longer asks for the identity in every first answer. It says it only when the
  session start asks for it.
- New tests T9 and T10 (the bar path, the cases with no bar); T1, T2, T4 and T7 now run on the no-bar path.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Session start | Claude Code (the harness), once per SessionStart | `se-hook` on standard input (AB1.2) | Claude Code SessionStart JSON: `session_id`, `cwd`, `hook_event_name`, `source` (`startup`, `clear`, `resume`, `compact`) | Bar path or `compact`: exit 0, no output. No-bar path: exit 0 and JSON `systemMessage` (the notice for the person) and `hookSpecificOutput.additionalContext` (the identity and the ask to say it, for the agent) |
| Bar check | `se-hook`, in process | Go call `start.BarShows(dialect, env, files)` | dialect (`claude`), the environment (`CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_CONFIG_DIR`, `HOME`), the files port | `bool` |
| Identity | `se-hook`, in process | Go call `start.Identify(version, install, files)` | SE's version (`releases.This`), the installed folder (`~/.se`), the files port | `Identity{Line, Notice, Context}` |
| Settings read | `start.BarShows` | files port (`sio.Files.Read`) | `.claude/settings.local.json` and `.claude/settings.json` of the project, `settings.json` of the Claude config folder | the `statusLine` object: `type`, `command` |
| README check | `start.Identify` | files port (`sio.Files.Read`) | `<install>/README.md` | present or not |
| Answer to the harness | `se-hook` | `sio.Answer` of the harness adapter, new field `Notice` | `Event`, `Context`, `Notice` | Claude Code JSON as above |
| Agent file | the agent, at start | `se.md` (AB1.1 installs it) | the line "say that you are SE when the session start asks for it" | |

No hub name, no NATS subject, no MCP tool, no HTTP route. `session/events` stays AB1.2's.

## What the package does

It answers F1.b: "the first message or the status bar shows both". When the hook client of AB1.2 gets a
SessionStart, it asks `start.BarShows`. Yes: SE's bar shows SE, and the hook adds nothing. No: `identify.go` makes
the identity of SE, and the hook gives it twice. The person sees it as a notice from the harness, with no model
turn. The agent gets it as start context and says it in its first answer. The text needs no hub, so it shows also
when the hub does not answer.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I0 | The status bar is the identification. Where it shows, the start adds nothing to the first message. | The person's change at bless: the bar shows SE is there. | Both the bar and the line (the first design): a repeated identity on every start. |
| I9 | The bar shows when three things hold. The dialect is `claude`. `CLAUDE_CODE_ENTRYPOINT` is `cli` (the interactive terminal). The `statusLine` in force is a command whose program is `se` (base name, `.exe` cut). In force: the first of project `.claude/settings.local.json`, project `.claude/settings.json`, and `settings.json` in `CLAUDE_CONFIG_DIR` (else `~/.claude`) that has a `statusLine`. | Claude Code draws a `statusLine` only in its terminal interface. Other entry points (`remote`, `sdk-*`, `claude-vscode`, `claude-desktop`) and Copilot have no row SE can fill. An unknown value or an unreadable file counts as no bar. | A mark that the bar has run: the status line runs after SessionStart, so the first start could never see it. Managed settings: not read; a finding for AB5. |
| I1 | No-bar path: two channels in one answer. Claude Code: `systemMessage` for the person and SessionStart context for the agent. | The notice needs no model turn. The context lets the agent say it in its first answer, which is F1.b's wording. | The agent's first answer only: it depends on the model. The notice only: a cloud session may not show it. |
| I2 | The line: `SE <version>, systematic engineering agent. Help: /se:help. Documentation: <path>`. | Short; it names exactly what F1.b asks, plus help (EX1). | The mode and the next step of old SE's start: that is the status (AB5), not identity. |
| I3 | The documentation is the `README.md` of SE's installed folder (`~/.se`). With no README there, the line names `/se:help` only. | The docs are not hosted yet. A local file opens offline. A line must never point to a missing file. | A web address of the repository: not hosted as pages, and the repository may be private. |
| I4 | No hub call. The version comes from `releases.This`; the paths from the environment through the files port. | The identity must show also with no hub. A round trip adds cost to every start. | Read `install/record` from the hub: it fails exactly when SE is broken. |
| I5 | SessionStart `startup`, `clear` and `resume` identify on the no-bar path. `compact` does not, on either path. | A new or resumed conversation is a "first message". After a compaction the session goes on. | Identify on every SessionStart: a compaction would repeat the line in the middle of work. |
| I6 | `sio.Answer` gets a field `Notice` (text for the person). The Claude adapter writes it as `systemMessage`. | One field, used by the harness adapter only. Each adapter maps it to what its harness has. | A Claude-specific answer in `se-hook`. |
| I7 | The identity text is in `identify.go` only. The agent file's line now reads: say that you are SE when the session start asks for it. | One place makes the text. With the bar, the agent must not repeat the identity. | Keep "say it in your first answer" always: it breaks I0. |
| I8 | The cost of `BarShows` and `Identify` together is counted with the Cachegrind helper of the test kit, against 1 ms. | DEC-U38: tests count instructions. 1 ms is small beside AB1.2's 50 ms per call. | A wall-clock assert. |

## Ports and message types

- Uses the files port (`sio.Files.Read`) for the README and the three settings files, and `sio.Answer` of the
  harness adapter (adds `Notice`).
- Uses no hub name and writes no message.
- Gives `start.BarShows(dialect, env, files) bool` and `start.Identify(version, install, files) Identity`.

## Tests

In memory, with the fake files port, in `se/internal/agent/start/identify_test.go` (I) and
`se/cmd/se-hook/identify_test.go` (H). Each can fail:

- T1 (H) `TestStartupNamesSEAndDocs` (card, no-bar path): a `startup` with entry point `remote` gives exit 0. Its
  JSON has a `systemMessage` with "SE", the version and the README path, and a context with the same.
- T2 (H) `TestClearAndResumeIdentify`: `clear` and `resume` give the same line.
- T3 (H) `TestCompactIsSilent`: `compact` gives no notice and no identity context.
- T4 (H) `TestIdentifyWithNoHub`: a hub whose port fails; the answer has the identity and AB1.2's critical finding.
- T5 (I) `TestNoReadmeNoPath`: with no README in the installed folder, the line names `/se:help` and no path.
- T6 (I) `TestCopilotHasNoBar`: dialect `copilot` with SE's status line in its settings: no bar.
- T7 (I) `TestNoticeIsOneLine`: the notice has no line break and at most 120 characters; a long install path is cut
  in the middle.
- T8 (I) `TestIdentifyCost`: `BarShows` and `Identify` run within their instruction budget (I8).
- T9 (H) `TestBarShowsNothingAdded` (card, bar path): entry point `cli` and SE's `statusLine` in the user settings:
  `startup` gives exit 0 and no output. With the hub failing, only the critical finding.
- T10 (I) `TestWhenTheBarShows`: the table of I9. `cli` with SE's line: bar. Each other entry point, an empty one, no
  `statusLine`, another program's `statusLine`, a project `statusLine` over the user's, a broken settings file,
  `CLAUDE_CONFIG_DIR`: no bar or bar as I9 says.
- T11 (I) `TestAgentFileAsksOnlyWhenTold`: the agent file asks for the identity only when the session start asks.
- The recorded session of AB1.2 (T1 there) still passes.
