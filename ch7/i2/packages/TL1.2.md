---
id: TL1.2
title: Standalone and declared systems
group: TL1
serves: [F62.b, F62.d]
in: [TL1.1]
where: [se/internal/tools/systems.go]
estimate_min: 60
---
# TL1.2 Standalone and declared systems

Outcome: When a side tool cannot run, the person sees at once an error with an ID, a description and a remedy. An
unsupported operating system is one such error. A test proves that a side tool runs with no session and no agent.

## For the person

- Answer to your note: smaller scope. No declared systems in `shell.yaml`, no new schema. A tool checks what it
  needs first, before any work, and fails at once with a DEC-U81 error: ID, description, remedy.
- Example, on Linux: `se tool call-listener start` prints one line and exits 2:
  `call-listener: error call-listener-unsupported-system: the call listener runs on Windows only, and this system
  is linux; it records the Windows audio devices. Remedy: run it on a Windows computer.`
- Where the check runs: in the tool itself, as the first thing its `main` does. Its `main` package builds on every
  system, so the check runs before anything that is Windows only. The launcher passes the line and the exit code
  through unchanged. TL2.1 writes this check for the call listener.
- The launcher's own errors get IDs too: `tool-not-built`, `tool-no-go`, `tool-build-failed`. A search of the code
  for an ID finds the one place that gives it.
- Rejected: systems declared in the manifest, and the launcher reading Go's "build constraints exclude all Go
  files" (it cannot say why).
- Risk taken: each tool writes its own error line, because a tool is its own Go module and cannot import SE's
  code. The format is a rule in the tools package's documentation, not a shared library.

## Changes after send-back

- The person: "lets not overdo it. on failure, tools should throw understandable error messages ... every error has
  an ID ..., a description, a remedy if possible. Unsupported os is just one of them, and it should pop up early."
  Recorded as DEC-U81.
- Removed: the `tools` list in the manifest, the CUE schema `systems.cue`, the OS door in the launcher, and the tests
  S-2 to S-7 of the first version. Kept: the test that a tool runs with no session and no agent (F62.b).
- New: IDs on the launcher's errors, the error line for tools, and an ID field on `msg.Refusal`.

## Interfaces

- **Person or agent, in a shell:** `se tool <name> [words]`, unchanged from TL1.1. No request message and no answer
  message (`not_commands`).
- **A side tool's early error (its own stderr, exit 2):** one line
  `<tool>: error <id>: <description>. Remedy: <remedy>.` The ID is lower-case words with hyphens, prefixed by the
  tool's name, and is written once in the tool's code. "Remedy" is left out only where no remedy exists.
- **The launcher's errors (`se`'s stderr, exit 2 or 3):** `*msg.Refusal` with a new field `ID` (Go only, JSON
  `id`, left out when empty). The command line prints `se: refused: <id>: <cause>; expected: <expectation>; remedy:
  <remedy>`. IDs: `tool-not-built` (exit 3), `tool-no-go`, `tool-build-failed`.
- **The launcher to the Programs door:** unchanged from TL1.1 (`Run` for `go`, `Tool` for the program).
- **Hub, NATS, MCP, session, agent:** none.

## What the package does

It writes down the rule of DEC-U81 for side tools: check what you need first, and fail at once with one line that
holds an ID, a description and a remedy. It gives the launcher's three errors their IDs, and `msg.Refusal` an `ID`
field that the refusal line prints. It adds the test that a side tool runs with no session and no agent.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| E1 | A side tool checks what it needs first, in its own `main`, and fails at once with one line and exit 2. | The tool knows what it needs and why (DEC-U81). It stays one fact in one place. | Systems declared in the manifest (the first version): the person found it too much. |
| E2 | A tool's `main` package builds on every system SE supports; code for one system sits behind build tags below it. | Else Go fails with a build error before the check can run. | The launcher reading Go's "build constraints exclude all Go files": it cannot say why. |
| E3 | The error line format is a rule in the doc of package `tools`, not shared code. | A tool is its own Go module (TL1.1 L1) and cannot import `se/internal`. Three lines of code per tool. | A shared module for tools: more to install for one line of output. |
| E4 | `msg.Refusal` gets `ID string` (JSON `id`, omitted when empty); the refusal line prints it first. | DEC-U81 names the Q5 refusal shape. The launcher's refusals never cross the hub, so the closed `#Refusal` of `contracts.cue` does not see them. | Put the ID inside the cause text: a search would find it, but no code could read it. |
| E5 | The launcher's IDs are `tool-not-built`, `tool-no-go`, `tool-build-failed`, each a constant written once. | A search of the code finds one place. | Codes as numbers: a search finds unrelated numbers. |
| E6 | The launcher adds nothing to a tool's error line and keeps its exit code. | The tool's line is already complete; a second line is noise (DEC-U62). | Wrap it in a refusal of `se`. |

## Ports and message types

- No hub name and no message type.
- Changes `msg.Refusal` by one optional field `ID`. `#Refusal` in `contracts.cue` does not change in this package:
  see Open.

## Tests

In memory, with the fake Programs and files doors. Each can fail:

- E-1 `TestRunsWithNoSessionNoAgent` (card, F62.b), in `se/internal/app`: no session variables, and a harness, an
  agent and a hub port that fail the test on any use. `se tool undo` reaches its built program with its arguments,
  and its exit code passes through.
- E-2 `TestFakedSystemNamesWhy` (card, F62.d): the fake tool answers like a tool on a system it does not support:
  the error line and exit 2. `se` shows exactly that line, adds no line, and exits 2.
- E-3 `TestLauncherErrorsHaveIDs`: no source, no Go and a failed build each give a refusal with its ID, a cause and
  a remedy; the refusal line starts with the ID.
- E-4 `TestIDsAreWrittenOnce`: each launcher ID appears exactly once as a literal in the package's code.
- E-5 `TestRefusalWithID` (msg): the line and `Error()` print the ID first when set, and nothing new when empty.
- TL1.1's T1 to T11 keep passing, with the IDs in their expected lines.

## Changes at bless

- The person blessed the reworked design input with no change. The integrator approved Open 1 as a small contract
  change (DEC-U75): `#Refusal` gets `id?: #Text`.

## Red

- E-1 `TestRunsWithNoSessionNoAgent`: green at once. TL1.1's launcher already runs a tool with no session, no agent
  and no hub. The test now guards this.
- E-2 `TestFakedSystemNamesWhy`: green at once. TL1.1's launcher already passes a tool's line and exit code
  through unchanged. The test now guards this.
- E-3 `TestLauncherErrorsHaveIDs` (first a build failure: `ref.ID undefined`; then, with the bare field):
  `tool-no-go: &msg.Refusal{ID:"", Cause:"Go is needed to build the side tool undo, ..."}; want a refusal with that
  ID, a cause and a remedy`, the same for `tool-not-built` and `tool-build-failed`.
- E-4 `TestIDsAreWrittenOnce`: `"tool-not-built" is written 0 times in the code of package tools; want once`, the
  same for the other two.
- E-5 `TestRefusalWithID`: `Error() = "refused: c. Expected: e. Remedy: r."; want the ID first`;
  `TestRefusedLineWithID`: `"se: refused: c; expected: e; remedy: r"; want the ID after se: refused:`.

## Design output

Outcome: When a side tool cannot run, the person sees at once an error with an ID, a description and a remedy. An
unsupported operating system is one such error. A test proves that a side tool runs with no session and no agent.
Reached: for the launcher's errors, and as the rule each tool follows. The first tool to apply the rule is the call
listener (TL2.1).

### For the person

- The errors of `se tool` now start with an ID: `se: refused: tool-no-go: Go is needed ...`. The other IDs are
  `tool-not-built` and `tool-build-failed`. A search of the code for an ID finds the one place that gives it.
- The rule for side tools is written in package `tools`: check what you need first, and fail at once with one line
  `<tool>: error <id>: <description>. Remedy: <remedy>.` and exit 2. `se tool` passes that line on unchanged.
- Every refusal can now carry an ID: `msg.Refusal` has the field `ID`, and the contract `#Refusal` has `id?`. Only
  the launcher sets it so far.
- As designed. No change from the design input.

### What was built

- `se/internal/tools/systems.go`: the rule for a tool's early error (package documentation), and the three IDs as
  constants. `launch.go` sets them on its refusals.
- `se/internal/msg`: `Refusal.ID` (JSON `id`, left out when empty). `Error()` gives the ID first.
- `se/internal/cli/line.go`: the refusal line gives the ID first, also in the "not built yet" line.
- `ch6/i2/contracts/contracts.cue`: `id?: #Text` in `#Refusal`. `contracts63.py` ran with 0 errors. `contracts.json`
  does not change, because a definition is not exported.
- Tests: E-1 in `se/internal/app/tool_test.go`, E-2 to E-4 in `se/internal/tools/systems_test.go`, E-5 in
  `se/internal/msg/msg_test.go` and `se/internal/cli/line_test.go`. TL1.1's test of exit 3 now expects the ID.
- `gofmt -l .`, `go vet ./...` and `go test ./...` in `se/` pass; `SE_REAL=1` for the Programs door and the tools
  pass.

### Findings for later packages

- DEC-U81, no grandfathering (DEC-U52): every other refusal of SE has no ID yet. That includes the command line's
  own refusals (`noHub`, a wrong place, "this run of se has no launcher") and every element's refusals. A later
  package gives each one an ID, and the contract tests could ask for one.
- TL2.1: the call listener's `main` must build on Linux and check the system first, with the ID
  `call-listener-unsupported-system` and the line of the rule in `se/internal/tools/systems.go`.
- UN1: undo's "nothing to undo: not a repository" (TL1.1 L-9) is not an error (exit 0). Any real error of undo
  follows the rule.
- The base had `se/internal/hub/contracts/contracts.json` out of step with `ch6/i2/contracts/contracts.json` (the
  `holds` text of `items/changed`), so `TestEmbeddedContractsEqual` failed. I copied it again, as the test says.
  The package that changed the contract should copy it in the same commit.
- The name of the card's file `systems.go` now holds the rules for errors, not systems. A later rename to
  `errors.go` costs nothing.

### Open

- None.

### Port to night

- Night removed `se tool undo` (DEC-U83). E-1 now runs `se tool call-listener start`, and E-3 builds the tool `demo`.
- Night already had `id?` in `#Refusal` and `Refusal.ID` in the generated Go types (MSG1.4). The port keeps
  night's `contracts.cue` and drops `types.go` and the `contracts.json` copy.

### Time

- **Work:** 35 minutes (second design input, tests, code, output).
- **Overhead:** 25 minutes (reading in, two merges of the base, installing `cue`, reports).
- **Lost:** 25 minutes (the first design input, dropped at the send-back; the red first failed at build level; the
  contract copy of the base).
