---
id: UN1
title: Undo as plain Git
group: UN1
serves: [F4.e, Q19.b, DEC-4d]
in: [TL1.1]
where: [se/internal/install/release/agents/se.md, se/internal/registry/manifests/shell.yaml, se/internal/io/programs/run.go]
estimate_min: 45
---
# UN1 Undo as plain Git

Outcome: An agent takes back its last local Git step with a known, safe Git command from its guidance. SE has no
undo tool and no jj.

## Versions

- v1: `se tool undo`, a side tool on Git's reflog that logs each use.
- v2: no tool; plain Git in the agent guidance, a count in SE's hook (option A), after the person's send-back.
- v3: v2 without the count (the bless, DEC-U83).

## For the person

- Answer to your note: as blessed, there is no undo tool. The agent guidance names the Git commands, and SE does not
  count undos (DEC-U83).
- The guidance line, in the agent file that `se install` writes: look at `git reflog -5` first. `git switch -`
  takes back a checkout. `git reset --keep HEAD@{1}` takes back a commit, a merge, a reset or a pull. A pushed
  commit gets `git revert`.
- `se tool undo` is gone from the command line and its help. jj is gone from the programs SE runs.

## Changes at bless

- The person: "ok drop it: A. also: we dont need to log undos." Option A is built without the count: no hook rule,
  no Log line, no change in `se/internal/agent/hookclient/`. Tests T1 to T3 of v2 (the count) are dropped.
- The tool's shape (v2's option B) and its error IDs are dropped with the tool.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| U1 | The guidance line goes into the agent file `se/internal/install/release/agents/se.md`, under "How you work". | It is the one guidance every SE agent reads, and the installer writes it. | A help entry: an agent reads help only when it asks for it. |
| U2 | `tool undo` leaves `shell.yaml`; the term "side tool" sees only the call listener. The fixture follows by `go test ./internal/registry -update`. | DEC-U83, DEC-U52. | Keep the command as "not built yet". |
| U3 | `jj` leaves `programs.RunList`; programs/run refuses it like any program not on its list. | DEC-U83: jj still goes. DEC-U57. | Keep it for later. |
| U4 | Story 15 still has `se tool undo`. Three story tests skip that one line, through one `removed` map per test package, each naming DEC-U83. | A story is not this package's to change (the brief). The smallest step that keeps the tests green. | Change the story; leave the tests red. |

## Interfaces

- **Agent:** reads the agent file at session start; runs the Git commands in its own shell. No SE command.
- **Person or agent, in a shell:** `se tool undo` is no command: `se: refused: se tool needs a command; expected:
  one of se tool call-listener start, se tool call-listener stop; remedy: se tool -h lists them`, exit 2.
- **An element to programs/run:** `{program: "jj"}` is refused: `the program "jj" is not one programs/run runs`.
- **Hub, MCP, NATS, Log:** none.

## Tests

- T4 `TestNoToolUndo` (`se/internal/cli`): no command `tool undo`, no command needs jj, `se tool -h` names neither.
- T5 `TestRunListHasNoJJ` (`se/internal/io/programs`): programs/run refuses jj; `TestNoShellOnTheLists` wants the
  list without jj.
- T6 `TestAgentFileNamesUndo` (`se/internal/install`): the agent file names `git reflog -5`, `git switch -`,
  `git reset --keep HEAD@{1}` and `git revert`.

## Red

- T4: `line_test.go:500: tool undo is a command; want none (DEC-U83)`, `tool undo needs jj; want no jj (DEC-U83)`,
  `se tool -h names undo or jj: "... tool undo  undo the last operation, locally\n"`.
- T5: `RunList [go vale git-cliff jj]; want [go vale git-cliff]`; `kit: want a refusal with cause, expectation and
  remedy (Q5), got no refusal`.
- T6: `the agent file does not name git switch -`, the same for `git reset --keep HEAD@{1}` and `git revert`.

## Design output

Outcome: An agent takes back its last local Git step with a known, safe Git command from its guidance. SE has no
undo tool and no jj. **Reached.**

### For the person

- The agent file now says: "To take back your last local Git step, look at `git reflog -5` first. Then
  `git switch -` takes back a checkout, and `git reset --keep HEAD@{1}` takes back a commit, a merge, a reset or a
  pull. A pushed commit: `git revert` it."
- `se tool undo` is no command, and no help names undo or jj. SE does not run jj and does not count undos.
- Not done here: Story 15 still shows `se tool undo` and jj's operation log. The tests skip that one line until
  the story changes (see Open).

### What was built

- `se/internal/install/release/agents/se.md`: the two lines above, under "How you work".
- `se/internal/registry/manifests/shell.yaml`: `tool undo` removed; the term "side tool" sees only
  `tool call-listener start`. `se/internal/msg/kit/fixtures/item/manifests-built-into-se.yaml` regenerated.
- `se/internal/io/programs/run.go`: `RunList` is `go`, `vale`, `git-cliff`; the refusal's remedy follows.
- Tests: T4 in `cli/line_test.go`, T5 in `io/programs/run_test.go`, T6 in `install/install_test.go`.
- Old tests moved off `tool undo` (DEC-U52): `app/tool_test.go` (T3 and T7 of TL1.1 now use the call listener's
  start and stop), `cli/line_test.go` (L3), `tools/launch_test.go` (its fake tool is now `demo`).
  `run_test.go`'s missing-program case uses `vale`.

`gofmt -l`, `go vet ./...` (also `GOOS=windows`) and `go test ./...` in `se/` pass. `ch6/i2/verify65.py`: errors 0.

### How it differs from the design input

- The card's `where` is `tools/undo/`; nothing is there now. The front matter names the files changed.
- U4 (the story exception) was not in the design input. Three story tests needed it: `TestStoryCommandsRunWithHelp`
  (`cli`), `TestStoryToolsAreRegisteredOnce` and `TestStoryCommandsAreInOneManifest` (`registry`).

### Findings for later packages

- Story 15 (`stories/story-15-share-for-review-and-discuss-in-a-call.md`, lines 81 to 84) and `stories/README.md`
  (Story 15's summary) still name `se tool undo` and jj. Whoever owns the stories removes them, then removes the two
  `removed` maps (`cli/line_test.go`, `registry/stories_test.go`).
- The contracts still list jj: `contracts.cue` (programs/run's `args.program`, its `does` text), `contracts.json`
  and `ports.yaml` (the outside thing `jj` and the Programs element's `io`), in `ch6/i2/contracts/` and their copies
  in `se/internal/hub/contracts/`. The brief forbids this package to change them. A contract change removes jj.
- `testsel/contract_test.go` quotes the old enum with jj in a comment; it goes with the contract change.

### Time

- **Work:** 50 min: the v2 design input, the guidance line, the removals, three tests, the story exception, this
  write-up.
- **Overhead:** 35 min: reading in, two merges of the base, two full test runs of about 3 minutes, reports.
- **Lost:** 45 min: the v1 tool design, dropped at the send-back; the count of v2, dropped at the bless; one test
  that read a map in random order.

## Open

- Story 15 and the contracts still name undo and jj (findings above). This package may not change them. The
  integrator or the person decides who does.
