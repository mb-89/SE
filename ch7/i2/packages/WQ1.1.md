---
id: WQ1.1
title: Step states
group: WQ1
serves: [F7.b, F4.f, DEC-6c]
in: [PS1.1, VC2.1]
where: [se/internal/work/state/]
estimate_min: 210
---
# WQ1.1 Step states

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | |
| 2 | Changed after the person's answers | The three questions are answered; the Work queue owns the step states, and the contract change for it is added. |
| 3 | Design implemented | Built as blessed; a checkpoint made by hand, with no SE-Inputs, compares no definition hash. |

Outcome: when a step's definition, inputs or output change, SE shows that step out of date and the steps that read
from it unknown, from Git and the files alone. It also writes the status summary that the band, `se status` and
the cockpit read.

## For the person

- Answer to your note (GN5-4, part 1): uncommitted edits count as changed inputs, as today (about 37 ms a read
  on a large project). Rejected: committed content only.
- Answer to your note (GN5-4, part 2): the lock file of PS1.2 is not stored state and not an input. The
  definition hash covers what the lock pins. Rejected: hash the lock file (one re-pin would make every step out
  of date).
- Answer to your note (owner of the step states): the Work queue owns them. Process steps holds only the static
  definitions; the Work queue asks for them and derives every state. Small contract change (DEC-U75), built here:
  `steps/resolved` loses its state and gets each step's `inputs`, `owns` and `def_hash`; `work/state` gets a
  `steps` map with each step's state, so the process view reads the states from one owner.
- Each step is green, unknown or out of date. SE computes this at each read from the checkpoints' `SE-Inputs`
  trailer and the files now. Nothing is stored, so a restart gives the same states (F4.f).
- New: a step's input hash also covers its own definition (PS1.1's definition hash). A changed default of `#Gate`
  makes every gate out of date, and the steps after them unknown (F43). Rejected: a separate trailer for the
  definition (two values to compare, and old checkpoints would need both).
- The status summary `work/state` is written here: the seven counts from findings, notes, the trace and the
  queue, the step in work, each step's state and the out-of-date steps. A count with no source is `?`. Q counts the
  packages that wait for you. The contract example "se status" gets `work/packages` as an input (DEC-U75).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Read the states | `state.ReadStatus` (so `se state`, the step targets, `se checkpoint`, the handover, `se explain`), later the Work queue's module | Go call `state.Read(steps []Step, g sio.VersionControl, f sio.Files)` in package `se/internal/work/state` | `Step`: `ID`, `Inputs`, `Owns`, `DefHash`, `Repeatable`, `RenamedFrom` | `States`: `Of` (step id to `green`, `unknown` or `out of date`), `Green`, `Unknown`, `OutOfDate`, `Done`, `Open` with `Changed` files, `Inputs` (each step's last `SE-Inputs`), `Early`, `Next`, `Strange` (trailer ids no step knows) |
| The input hash of a step | `se checkpoint` today; the step's end (PS) with `vc.Commit` later | Go call `state.InputHash(steps []Step, s Step, f sio.Files)` | the model and the step | the input paths and the hash: SHA-256 of `definition <def_hash>` (when the step has one) and one line per input file, `<path> sha256=<hex>` or `<path> missing` |
| Write the status summary | the Work queue's module (not built yet); the tests | Go call `Writer{Port, States, Project, Iteration}.Write()` | values read from the hub port: `findings/checks`, `findings/items`, `findings/process`, `findings/install`, `notes/open`, `trace/current`, `work/packages`; the states from `States` | value `work/state`: one `state` message, `kind: status`, `values`: `Q N S I W E C` (int or `?`), `project`, `iteration`, `step`, `out_of_date`, `steps` (step id to `green`, `unknown` or `out of date`) |
| Read the status summary | the shell (`se status`), the agent's band, the pages (the process view, PG8) | hub value `work/state` | | as above |
| Ask for the step definitions | the Work queue | hub value `steps/resolved` (Process steps writes it) | | one `step` message per step: `id`, `kind`, `guidance`, `tools`, `parameters`, `templates`, and new `inputs`, `owns`, `def_hash`; no `state` |

No CLI command, NATS subject, MCP tool or HTTP route is added. `se state` keeps its output.

### The contract change (DEC-U75)

In `ch6/i2/contracts/contracts.cue`, then `contracts.json` exported again and the contract cases written again:

- `#Step`: `state` is allowed only on a gate (`steps/gates` keeps its gate states). A step of kind `step` has no
  state. New optional fields `inputs`, `owns` (lists of text) and `def_hash` (text).
- `steps/resolved`: the examples lose `state: "in work"` and `state: "out of date"`; "CR-4 at chapter 3" keeps
  `changes`. Its `holds` names the static definitions only.
- `work/state`: new optional `values.steps`, a map of step id to `green`, `unknown` or `out of date`. The `step` in
  work comes from the Work queue's own derivation (the open step), not from `steps/resolved`.
- `work/state` example "se status": `work/packages` is added to `given`, fixture `package/three-waiting.yaml`.
- `msg.Step`'s check and the step fixtures follow. Readers of a step's state in `steps/resolved` (pages, agent)
  read `work/state` instead; none reads it in code today, I check this in the build.

## What the package does

It ports the derivation of `se/internal/state/status.go` and `inputs.go` into `se/internal/work/state`. It reads the
checkpoints with VC2.1's `vc.Read`, adds the definition hash to the input hash, and writes `work/state`. The old
derivation in `state` is removed; `state.ReadStatus` calls the new one (DEC-U52).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Package `se/internal/work/state`: `Read`, `InputHash`, `Writer`. Pure over the ports `sio.VersionControl`, `sio.Files` and `sio.HubPort`; no hub of its own. | The card's `where`. The Work queue has no I/O of its own (`ports.yaml`); the ports come in. | A Work module with NATS wiring: no module of the Work queue exists yet. |
| W2 | The rules stay as today (C42): out of date when not done, its output changed after its checkpoint, or its input hash differs; else unknown when an input step is not green; else green. A repeatable step never blocks. Next is the earliest out-of-date step. | A port. 196 old cases hold these rules. | New rules: no requirement asks for them. |
| W3 | The input hash starts with a line `definition <def_hash>` when the step has one. | F43: a changed definition makes every use out of date. PS1.1 made the hash for this. A project's `model.toml` has no hash, so its old hashes stay. | A trailer `SE-Definition`: a second compare, and VC2.1's trailer set changes. |
| W4 | Uncommitted edits count, as today (GN5-4, the person's answer). | The person: an edit is more likely to stay than to be reverted. | Committed content only. |
| W5 | The lock file (PS1.2) is no input and no state (GN5-4; the person kept the proposal). | It pins a definition; W3 covers the definition. | Hash it as an input. |
| W6 | Checkpoints are read with `vc.Read`; a commit with an `SE-Step` and no `SE-Version` still counts, as today. | Old projects' checkpoints carry no `SE-Version`. DEC-U66 forbids readers for old formats, but these commits are today's format of `se checkpoint`. | Only `vc.Read`'s checkpoints: every old checkpoint of today would turn out of date. |
| W7 | `work/state` counts: I, W, E, C are the open findings of the four `findings/*` values by severity; N the open notes; S the trace's errors, suspects and unneeded items; Q the packages in `input waiting` or `output waiting`. A count whose values are all not provided is `?`. `step` is the open step of the derivation. `project` and `iteration` come from the caller. | DEC-U17, DEC-U61, story 3 ("Q3: the items that wait for you"). | Q from gates: the person's queue is packages (DEC-U27). |
| W8 | The Work queue owns the step states. Process steps keeps only static definitions; `steps/resolved` gives what the derivation needs (`inputs`, `owns`, `def_hash`) and no state. `work/state` carries every step's state. | The person: "The state is owned by the work queue. The process is something static." | Process steps writes the states: two owners of one fact. |

## Ports and message types

Ports: `sio.VersionControl` (`Log`, `Changed`, `Show`), `sio.Files` (`Read`, `List`), `sio.HubPort` (read values,
write `work/state`). Message types: `msg.State`, `msg.Finding`, `msg.Note`, `msg.Trace`, `msg.Step`,
`msg.Package`. Contract rows: `work/state` 3. No other row is listed for WQ1.1.

## Tests

`se/internal/work/state/state_test.go`, on the Git and file fakes:

- S-1 `TestChangedStepAndItsReaders` (the card): after a change of step 2's output, step 2 is out of date, step 3
  that reads it unknown, step 1 green.
- S-2 `TestDefinitionChangeMakesUsesOutOfDate` (F43): a new definition hash makes the step out of date and its
  readers unknown; the files did not change.
- S-3 `TestUncommittedEditCounts` (W4): an edit not committed makes the reader out of date.
- S-4 `TestSameStatesAfterRestart` (F4.f): two reads with nothing kept between them give equal states; no file is
  written and no commit made.
- S-5 `TestRepeatableNeverBlocks`, S-6 `TestRenamedAndStrangeTrailers`: ported cases.
- S-7 `TestCheckpointHashGivesGreen`: the hash `InputHash` gives at a checkpoint makes the step green on the
  next read.

`se/internal/work/state/contract_test.go`, on the fake hub (`work/state` 3):

- C-1 writes example "se status": the five given fixtures (three waiting packages give Q).
- C-2 writes the default: with no input provided, every count is `?`.
- C-3 writes within the invariant: the kit checks every message written.

New fixtures: `step/brake-test-rig-iteration-2-step-3.2.yaml`, `finding/i2-w1.yaml`, `note/two-open.yaml`,
`trace/four-issues.yaml`, `package/three-waiting.yaml`.

`se/internal/msg`: a `step` of kind `step` with a `state` is refused; a gate keeps its states.

The old tests of `se/internal/state` stay green; they now run through the new derivation.

## Changes at bless

None: blessed with no change text.

## Red

Run against a stub `state.go` and `writer.go` with the types and empty functions, so each test compiles and fails on
behaviour:

- S-1: `state_test.go:82: green|out of date|unknown|next = "|||", want "|a b c||a"`
- S-2: `state_test.go:108: green|out of date|unknown|next = "|||", want "a|b|c|b"`
- S-3: `state_test.go:120: green|out of date|unknown|next = "|||", want "|a b c||a"`
- S-4: `state_test.go:145: no out-of-date step: {Of:map[] Green:[] ...}`
- S-5: `state_test.go:157: green|out of date|unknown|next = "|||", want "|a b||a"`
- S-6: `state_test.go:178: done [], strange []`
- S-7: `state_test.go:196: inputs "", hash "", state ""`
- C-1 and C-2: `contract_test.go: work/state after Write: {... Provided:false ...}` (nothing written)
- Q reader cases: `contract_test.go:102: Q = <nil> <nil>, want ?`; `Q = <nil>`; `kit: want a refusal with cause,
  expectation and remedy (Q5), got no refusal`

S-3 first failed for a wrong reason (`a.md is owned by no element`: the fake's write rules). The test now edits the
tree with `Seed`, and failed on the states.

## Open

Nothing for the person.

## Output

Outcome: when a step's definition, inputs or output change, SE shows that step out of date and the steps that read
from it unknown, from Git and the files alone. It also writes the status summary that the band, `se status` and
the cockpit read. **Reached** in Go: `se state` and every other caller of `state.ReadStatus` use the new derivation.
The status summary is written by `Writer`; no Work module runs it yet (finding 1).

### For the person

- Each step is green, unknown or out of date, derived at each read; nothing is stored. Two reads give the same
  states, and a read writes no file and no commit (F4.f).
- A changed definition makes the step out of date and its readers unknown (F43). Uncommitted edits count.
- One narrowing: a checkpoint made by hand with no `SE-Inputs` compares no definition hash. A chapter 6 case (S3.r1)
  commits `SE-Step` alone and expects the step green. `se checkpoint` and `se step done` always write `SE-Inputs`, so
  the definition counts for them.
- The contract change is in: `steps/resolved` has no step state but `inputs`, `owns` and `def_hash`; `work/state`
  has `steps`; the Work queue reads `work/packages` for Q (a new port `queue`).

### What was built

- `se/internal/work/state/state.go`: `Read`, `InputHash`, `Holds`, `Step`, `States`. Ported from
  `se/internal/state/status.go` and `inputs.go`.
- `se/internal/work/state/writer.go`: `Writer.Write` (work/state) and `Queue` (Q from work/packages).
- `se/internal/state`: `ReadStatus` and `Inputs` call the new package; `inputs.go`, the old `states`, `holds` and
  `ready` are removed (DEC-U52). `state.Step` has `DefHash`, set from the installed CUE process.
- The contract: `contracts.cue` (`#Step`, `steps/resolved`, `work/state`), `ports.yaml` and `wiring.yaml` (work's
  port `queue`), `contracts.json`, `contracts.md` and their copies in `se/internal/hub/contracts/`;
  `se/tests/contracts/cases.json` written again (571 cases). `msg.Step`: `inputs`, `owns`, `def_hash`; a step with a
  state is refused.
- Fixtures: `step/brake-test-rig-iteration-2-step-3.2.yaml`, `finding/i2-w1.yaml`, `note/two-open.yaml`,
  `trace/four-issues.yaml`, `package/three-waiting.yaml`; `step/step-6.3-in-work.yaml` lost its state.
- Tests: `state_test.go` S-1 to S-7, `contract_test.go` (claims `CT.work.work/state.1` and `.2`,
  `CT.work.work/packages.4` to `.7`).
- `gofmt -l .`, `go vet ./...` (also `GOOS=windows`) and `go test ./...` in `se/` pass after the merge of night.

### Differences from the design input

- W3 narrowed (above): with no `SE-Inputs` on the checkpoint, a step with no inputs has nothing to compare.
- W6: the checkpoints are read from the trailers with `vc`'s trailer names, not with `vc.Read`, which refuses a
  commit with no `SE-Version`.
- `work/state` has 2 writer cases, not 3: "writes within the invariant" is an always-on check of the kit. The writer
  checks each message it writes (`State.Check`) in both cases.
- The Q reader of `work/packages` is a new port, so 4 new reader cases are generated and built here.
- S-1 shows that a changed output of b makes c out of date, not unknown: c's input hash changes with b's file,
  uncommitted included. A changed definition of a leaves b and c unknown.

### Findings for later packages

1. The Work module package: run `Writer` with `States` from `Read`, and fill `Project` and `Iteration` from the
   settings. A hub-only Work queue reads `steps/resolved` (now with `inputs`, `owns`, `def_hash`), `vc/read` and
   `items/changed`; that adapter is not built.
2. Process steps (the writer of `steps/resolved`): write `inputs`, `owns` and `def_hash` from `process.Use`, and no
   step state.
3. PG8, AB5, WQ7.6: read each step's state from `work/state.steps`, never from `steps/resolved`.
4. All installed steps share one definition hash (they all use `#Step`). A change to `#Step` makes every step out of
   date; a change to one step's own values does not. PS1.2 may want the resolved hash in `SE-Inputs` too.
5. `verification.md` lists `work/state` 3 for WQ1.1; the generator gives 2 cases plus the always-on check.

### Time

- **Work:** 30 min (design input and its update about 20, build about 10).
- **Overhead:** 15 min (reading the card, records, contracts and old code; the merges; the reports).
- **Lost:** 2 min (a test filter that skipped S-1, so it never ran; S3.r1 after the definition hash).
