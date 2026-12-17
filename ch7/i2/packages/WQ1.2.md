---
id: WQ1.2
title: What next
group: WQ1
kind: port
serves: [F7.a, F7.f]
in: [WQ1.1]
do: "Answer the earliest out-of-date step, or done, without changing state; run WQ1.1's state Writer in the Work module and build its hub adapter (vc/read, items/changed) (WQ1.1 finding)."
out: next answer
where: [se/internal/work/next.go]
names: [next/get]
estimate_min: 120
---
# WQ1.2 What next

Outcome: the person or an agent asks `se next` (or `/se:next`) and gets the earliest out-of-date step, or "done",
or the name of what SE cannot place; asking twice gives the same answer and changes nothing.

## For the person

1. `se next` and `/se:next` answer with one step: the earliest out-of-date step, why it is out of date, and the
   steps that stay unknown until it is green. With nothing out of date, the answer is "done".
2. A state that SE cannot place is named, never guessed: a checkpoint for a step the process does not know, a step
   definition that is missing, or a step that reads from itself. The answer says what is broken and the remedy,
   and gives no next step.
3. The answer writes nothing: no file, no commit, no value. Two calls give the same text.
4. The Work module now keeps `work/state` (the status summary behind the band and `se status`) up to date by
   itself, after each changed item, commit or step definition. Today only `se state` computes it on demand.
5. Main choice: `next/get` reads `work/state` and `steps/resolved` from the hub, not Git. Rejected: derive the
   states again at each ask; that doubles the work and two answers could differ from the band.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | `work.Next(st state.States, steps []state.Step) Answer` is a pure function. It gives `Next` (id, label, reason: the changed files or the changed inputs), `Then` (the unknown steps that read from it) or `Done`, or `Broken`. | One rule, tested without a hub (R6.22: next is computed from the position each time). | Next stored in a value: a stored "next" goes stale. |
| N2 | Broken (F7.f) is any of: a `Strange` trailer (a checkpoint names no step, also after `renamed_from`); `steps/resolved` unknown (no writer); a step whose `inputs` name no step; a cycle in `inputs`. Each gives a line with cause and remedy; a broken state gives no next step. | F7.f: "a state it cannot place is said out loud". A next step on a broken model can send the agent to the wrong work. | Skip the strange trailer and answer anyway: today's `se state` does that silently. |
| N3 | The Work module answers `next/get`: it reads `work/state` (its own value) and `steps/resolved`, and calls `Next`. The text is `#Answer.text`. | The contract (`next/get`, "computed, nothing written"). Reading its own value keeps the band and `se next` equal. | Read Git in the answer: slower, and can differ from the band. |
| N4 | The Work module runs WQ1.1's `Writer`. It watches `items/changed` and `steps/resolved`, and checks the head commit through `vc/read` (`head`) at each change; on any change it calls `state.Read` and writes `work/state`. | The WQ1.1 finding. A commit changes the checkpoints; an item change changes the files. | A timer: work with no change, and a late band. |
| N5 | The hub adapter for `state.Read`: `sio.VersionControl` over `vc/read` (the log with trailers, `show`); `sio.Files` over the working tree, read only, as `items` uses it. | The card. The Work module owns no Git door; the files are read as items reads them. | Read the files through `items/get`: one hub round trip per input file. |
| N6 | `se next` is a new command in the shell; `/se:next` is the typed command of the harness. Both go to `next/get`; the hook only forwards (DEC-U84). | The contract's `commands: ["next"]`. | Extend `se state`: the contract names `next`. |
| N7 | No role yet: the answer is for whoever asks. WQ1.3 adds roles, WQ1.4 the closing line. | Card split. | |

## Interfaces

- **Person or agent → Work (new).** Who: the person (`se next`), an agent (`/se:next`, typed command through the
  hook and the daemon). Through: hub request `next/get`.
  - Request `#request{args: {}, actor, proof, session}`.
  - Answer `#Answer{text}`. Text lines: `next: <id> <label>: out of date (<reason>)`, `then: <ids> unknown until
    <id> is green`; or `done: every step is green`; or `broken: <cause>` and `remedy: <remedy>`, one pair per fault.
- **Work → hub (new reads and writes).** Who: the Work module. Through: its ports in `wiring.yaml`.
  - Watch `items/changed` (`work.items`) and `steps/resolved` (`work.steps`).
  - Call `vc/read` (`work.vc-read`): `{op: "head"}`, `{op: "log"}`, `{op: "show", ref, path}`.
  - Write `work/state` (`work.status`), the WQ1.1 `state` message.
- **Removed.** Nothing. `se state` keeps its output.

## Tests

In memory, on the fake hub and fake Git. The contract cases `next/get` (4, `verification.md`) are claimed.

- N-T1 `two calls give the same answer` (F7.a): two `next/get` calls; equal text; the fake files, refs and values
  are unchanged.
- N-T2 `the earliest out-of-date step` (F7.a): a changed step 3.1; the answer names 3.1 and lists 3.2 and 3.3 as
  unknown; the rest green.
- N-T3 `done`: every step green gives `done`.
- N-T4 `a broken state is named` (F7.f): a checkpoint for step `9.9`; the answer is `broken`, names `9.9`, and has
  no `next:` line. Also a cycle and a missing `steps/resolved`, one case each.
- N-T5 `the writer follows a change`: an `items/changed` write makes the Work module write `work/state` again with
  the new state.
- N-T6 `nothing is written by next/get`: the value revisions of the bucket are unchanged after the ask.
- Contract cases: "/se:next in story 3", "se next", "/se:next with CR-4".

## Open

1. **The story case with CR-4** expects `trace/current` as a given. I read it only to name suspects in `then:`;
   if the case needs more, I write a finding.

## Changes at bless

None: blessed with no change text.

## Red

Run against a stub `next.go`, `module.go` and `vcread.go` with the types and empty functions, so each test compiled
and failed on behaviour:

- N-T1, N-T6, N-T4 (no steps): `module_test.go: next/get: refused: no responder answers next/get`
- N-T5 (change and commit): `module_test.go: work/state: {... Provided:false ...}` (nothing written)
- N-T2: `next_test.go:77: text = "", want "next: 3.1: out of date (changed: 3.1.md)\nthen: ..."`;
  `next_test.go:87: answer {Next: Reason: Then:[] Done:false Broken:[]}`
- N-T3: `next_test.go:96: text = ""`
- N-T4 (strange, cycle, missing input): `next_test.go: want a broken answer that names 9.9 | 3.1 -> 3.3 -> 3.2 -> 3.1
  | 3.7, got {Next: Reason: Then:[] Done:false Broken:[]}`
- The arg refusal: `module_test.go:257: got <nil>`
- Contract cases 1 to 3: `contract_test.go: next/get: [], refused: no responder answers next/get`; case 4:
  `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`

N-T2 and N-T5 then failed once for a wrong expectation of mine, not of the code: WQ1.1 makes a reader of a changed
file out of date, not unknown (its S-1). The `then:` line now lists every reader that is not green.

## Design output

Outcome: the person or an agent asks `se next` (or `/se:next`) and gets the earliest out-of-date step, or "done",
or the name of what SE cannot place; asking twice gives the same answer and changes nothing. **Reached**: `se next`
in the shell and the agent's tool `se_next` (through `se mcp`) answer from the Work module on the hub.

### For the person

1. `se next` prints, for example, `next: kickoff: out of date (no checkpoint yet)` and `then: 6.1 6.2 6.3 wait until
   kickoff is green`. With nothing out of date: `done: every step is green`. Two asks give the same text.
2. Changed from the design input: the second line says "wait until", not "unknown until". A step that reads a
   changed file is out of date itself (WQ1.1), so the line lists every reader that is not green.
3. A broken state gives `broken:` and `remedy:` lines and no next step: a checkpoint of an unknown step, an input that
   names no step, a cycle, no `steps/resolved`, or version control that does not answer.
4. The Work module now writes `work/state` by itself: at start, after each `items/changed` or `steps/resolved`, after
   a new commit (checked each minute of `clock/minute`), and after a change of a value it counts (findings, notes,
   trace, packages).
5. Risk taken: until the elements run in the hub, `se next` and `se mcp` also host `vc/read` and write
   `steps/resolved` themselves, in `se/internal/app/work.go`. They go when the Version control and Process elements
   run in the hub.

### What was built

- `se/internal/work/next.go`: `Next(st, steps) Answer` (pure), `Answer.Text`, the checks of N2 (strange
  checkpoint, missing input, cycle).
- `se/internal/work/module.go`: `Module` with `Serve` (answers `next/get`), `Run` (the writer loop), `Refresh`,
  `Ask` and `Raw`. Its private state is the last derived states, the head commit and the fault of the last derivation.
- `se/internal/work/vcread.go`: `HubGit`, the hub adapter of `state.Read`: `Log`, `Show` and `Changed` over
  `vc/read`.
- `se/internal/work/state/state.go`: `Read` and `Holds` take the narrow interface `state.Git` (log, show, changed),
  so the adapter fits. The Git door still fits.
- `se/internal/app/work.go`: `serveNext` (the module, the `vc/read` host, `writeSteps`); `se mcp` answers
  `next/get` too; `se/internal/app/app.go`: `se next` runs `serveNext` for its one ask.
- Fixtures: `step/cr-4-at-chapter-3.yaml`, `trace/cr-4-suspects.yaml` (the contract example named them; they did
  not exist).
- Tests: `se/internal/work/next_test.go`, `module_test.go`, `contract_test.go` (claims `CT.work.next/get.1` to `.4`),
  `se/internal/app/next_test.go` (`se next` and the tool `se_next`).

### How it differs from the design input

- **No `head` op.** `vc/read` has the ops `log`, `show`, `files`, `changed`, `remotes`. The module reads the head
  from `log`. It checks the head each minute of `clock/minute`: a commit changes no file, so no `items/changed` comes.
- **`then:` lists out-of-date readers too** (above), and says "wait until".
- **The answer comes from the module's private state** (the states it derived last, with the reasons). It reads
  `work/state` only when it derived nothing yet, and then gives no reason, as `work/state` holds none.
- **The contract examples give no `work/state`**, so cases 1 and 2 answer `broken: the step states are not derived
  yet`. Case 3 also writes `work/state` and checks `next: 3.1` and `then: 3.2 3.3`. `trace/current` is not read.
- **The module also watches the counted values**, so the counts of the band stay current.
- **`se next` hosts `vc/read` and writes `steps/resolved`** (above). Not in the design input.

### Findings for later packages

1. Version control: a `head` op of `vc/read` (one commit, not the whole log) would make the minute check cheap.
2. Process steps: write `steps/resolved` in the hub; then remove `writeSteps` and the `vc/read` host from
   `se/internal/app/work.go`. `msg.Step` has no `repeatable` and no `renamed_from`, so the module cannot map a
   renamed step or skip a repeatable one. A strange trailer from a rename is then named as broken.
3. The writer does not fill `project`, `iteration` or `foreign` yet (WQ1.1 finding 1): the module needs
   `settings/effective`. In a foreign project the module still derives states.
4. WQ1.3 and WQ1.4: build on `Answer`; `Next` is pure and takes the states and the steps.
5. `verification.md` and `contracts.md` give `next/get` 4 cases for work and 3 each for agent and shell; the agent and
   shell caller cases stay pending (AT1.2).

### Time

- **Work:** 45 min (tests and red about 15, the module, adapter and app wiring about 25, design output 5).
- **Overhead:** 30 min (reading the brief, card, WQ1.1, PS1.2, the hub, fake hub, vc and app code; the merge; the
  full test run; the report).
- **Lost:** 5 min (a wrong `then:` expectation in two tests; a helper name clash in the test files).
