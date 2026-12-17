---
id: MOD1.4
title: Catalog only
group: MOD1
kind: contract change
serves: [DEC-U75, DEC-U88, MOD1 D1, MOD1 D13]
in: [MOD1.1, MOD1.3]
where: [se/internal/msg/contracts.cue, "<each module folder>/examples.cue", se/tests/contracts/, se/internal/hub/, se/internal/hub/contracts/wiring.yaml]
estimate_min: 240
---
# MOD1.4 Catalog only

Outcome: the catalog holds only names, their meaning and their message types. A module's examples live with the
module. A reader of `findings/*` gets every writer present.

Bottom line: `se/internal/msg/contracts.cue` keeps the types, the names, `does`/`holds`, invariants and defaults.
Each name's examples, error cases and story lists move to `examples.cue` in the folder of the module that answers
or writes the name. The family `findings/*` replaces the list of four names in three readers. Three points need
you: P1 to P3. Each has a recommendation.

## For the person

1. **P1 Which copy is the source.** Today `ch6/i2/contracts/contracts.cue` is the source and SE holds a copy.
   Chapter 6 must not change. **Recommended:** the chapter 6 file stays as the record of chapter 6, and the copy in
   `se/` becomes the source. `contracts63.py` keeps working on the record. Rejected: change the chapter 6 file.
2. **P2 Where the examples go.** **Recommended:** `examples.cue`, CUE package `msg`, in the module's folder (for
   example `se/internal/checks/examples.cue`). Examples use CUE constraints, so YAML cannot hold them. SE does not
   embed them: only the tests read them. Rejected: a field in `module.yaml`, which would lose the constraints.
3. **P3 Where the story lists go.** Each name lists its story commands and page actions. **Recommended:** they move
   with the examples, into the same `examples.cue`. Rejected: take them from the `request` field of `module.yaml`
   commands now. That field does not cover page actions, and MOD1.5 to MOD1.7 change `module.yaml` again.

## What moves

| Part of a name | Today | After |
|---|---|---|
| `type`, `asks`, `answers`, `many`, `key`, `reserved`, `act` | catalog | catalog |
| `does`, `holds` | catalog | catalog |
| `assume`, `guarantee`, `invariant`, `default` | catalog | catalog |
| `examples`, `errors` | catalog | `examples.cue` of the module that answers or writes the name |
| `commands`, `actions` | catalog | the same `examples.cue` |
| the four names `findings/checks`, `findings/items`, `findings/process`, `findings/install` | catalog, four entries | catalog, one family `findings/*`; each writer's example in its module |

The module of a name is the wiring instance that answers or writes it (`se/internal/hub/contracts/wiring.yaml`).
Its folder is the element folder of that instance, as MOD1.3 placed `module.yaml`. An instance with no folder
of its own keeps its examples in `se/internal/msg/examples/<instance>.cue` until its card makes the folder.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | The catalog shapes `#RequestContract` and `#ValueContract` lose `examples`, `errors`, `commands` and `actions`. A new definition `#Examples` holds them, keyed by name; the cross-name checks move with it. | MOD1 D1. | Keep the fields optional in the catalog: two places for one example. |
| C2 | SE embeds only the catalog. The checker (`msg/contract`) and the hub's names and defaults read only the catalog. | The examples are test data. | Embed both. |
| C3 | The contract test generator (`se/tests/contracts`) reads the catalog and every `examples.cue`, joined as one CUE source. It finds the files by the pattern `*/*/examples.cue` below `se/`, as MOD1.3 finds `module.yaml`. | One pattern, no list of modules (DEC-U88). | A list of example files. |
| C4 | `findings/*` is one catalog entry: type `finding`, a set keyed by `id`, default `#Unknown`. A write to `findings/<word>` is checked as a member of the family. Each member has one writer, as today. | MOD1 D13. | One name with four writers: breaks one writer per name. |
| C5 | A reader port bound to `findings/*` gets each member that is present, each as its own value, in name order. A member with no writer is not present; the reader shows no "?" for it. | A reader names no module. | Merge the members into one set: two writers could give the same id. |
| C6 | `wiring.yaml` binds `agent.findings`, `pages.findings` and `work.findings` to `findings/*`. The code of the three readers reads the family, not a list. | MOD1 P5. | |
| C7 | The table `se/tests/contracts/cases.json` and the list in `ch6/i2/contracts.md` stay equal, line for line (the test A-1). | The move changes no contract. | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| The catalog | SE | Go: `msg.ContractsCUE` (embedded `contracts.cue`) | - | types, names, meanings, invariants, defaults |
| The examples | the tests | Go: `contracts.Load(r)` reads the catalog and each `examples.cue` | - | `Source` as today |
| A family write | a writer | hub publish to `findings/<word>` | a finding set | as today |
| A family read | a reader | hub subscribe to `findings/*` | - | each present member, as `name → value` |

## Tests

- T1 `TestSameRefusals` (card): every error case and every seeded bad message of the contract tests gives the same
  refusal as before the move. A golden file holds the refusals, taken before the move.
- T2 `TestCatalogHoldsNoExample`: the catalog has no field `examples`, `errors`, `commands` or `actions`.
- T3 `TestEveryNameHasItsExamples`: each name of the catalog has at least one example in some `examples.cue`, and
  each example names a name of the catalog.
- T4 `TestFamilyReaderGetsEachWriter` (card, `hub`): with writers of `findings/checks` and `findings/items`, a
  reader of `findings/*` gets both. After a third writer starts, it gets three. A writer of `findings/x y` is
  refused.
- A-1 (existing): the generated contract tests equal `ch6/i2/contracts.md`, line for line.
- The checks of the three readers (`agent`, `pages`, `work`) pass with the family.

## Open

- None. P1 to P3 were blessed as recommended, with the contract change (DEC-U75).

## Red

- T2 on the catalog before the move: `gen_test.go:18: contracts.cue:267: examples: [string]: {; want it in the
  examples.cue of the name's module`, and one line for each field that moved.
- T3 with `se/internal/checks/examples.cue` taken away: `full_test.go:127: results/tests: no example`, and the
  same for each name of Checks.
- T4 with the wiring before the move: `route_test.go:81: Watch: refused: agent reads findings/*, but no port of
  agent is bound to it`.
- T1 with one cause changed in an examples file: `full_test.go:80: guard/check / an unknown actor or a missing
  proof: got cause: "the actor robot is not known"`.
- R1 with a family read that takes only the first member: `family_live_test.go:36: the restate after a compaction
  does not name items.unreadable of its member`.

## Design output

### For the person

- Outcome reached. The catalog `se/internal/msg/contracts.cue` holds only names, meanings, types, invariants and
  defaults. Each module's examples, error cases and story lists are in `examples.cue` in its own folder.
- A reader of `findings/*` gets every writer present. On the live path, the real daemon restated the findings of
  two writers after a compaction, through the agent's one port `findings/*` (R1).
- The full contracts, joined again, export the same JSON as before the move, except the family. Every error case
  gives the same reply (T1), and every seeded bad message gives the same refusal (K-1).
- One visible change: a refusal now names `se/internal/msg/contracts.cue` as the source, not the chapter 6 file.

### What I built

- `se/internal/msg/contracts.cue`: the catalog. 742 lines of examples moved out. The family `findings/*` replaces
  four names. The shapes keep optional hooks `examples?`, `errors?`, `commands?` and `actions?`.
- `se/internal/msg/examples.cue`: the shape of the examples, the cross-name checks and the view of the examples.
  A reference to a name's own contract goes through `#requests[N]` or `#values[N]`.
- 15 module files `examples.cue`, one per instance that answers or writes a name. Clock and Programs are in
  `se/internal/io/clock` and `se/internal/io/programs`, their door folders.
- `se/internal/msg/contract/examples.go`: `ExampleFiles`, `Full` and `CompileWith` join the catalog and the files.
  `fakehub.ContractsJSON` and `se/tests/contracts` read the joined contracts. SE embeds only the catalog.
- `se/internal/msg/wiring.go`: `Family`, `IsFamily`, `Names.Of`, `Wiring.Members` and `Wiring.Readers`. A writer
  binds a member; only a reader binds the family.
- `se/internal/hub/route.go`: each member with a writer is seeded with the family's default. `Read` and `Watch` of
  `findings/*` give the messages of every member, in name order. A reader of the family may read one member.
- The three readers (`agent/doors`, `work/state`, `work`) read `findings/*`.
- `se/internal/hub/contracts/wiring.yaml` is the source of the wiring now; the test that kept it equal to the
  chapter 6 copy checks the embedded copy instead.
- `se/tests/contracts/cases.json` written again: 568 cases (586 before). Each reader of the family owes 6 cases in
  place of 12.
- Tests: T1 `TestSameRefusals`, T3 `TestEveryNameHasItsExamples` (`msg/contract`), T2
  `TestCatalogHoldsNoExample` (`msg`), T4 in the bus suite and `TestOpenRefusesABadMember` (`hub`),
  `TestFamilyReaderCases` (`tests/contracts`), R1 `TestRealFamilyOnTheLivePath` (`cmd/se-hook`, `SE_REAL=1`).

### How it differs from the design input

- C1: the catalog keeps four optional fields of any value as hooks. Without them CUE refuses the fields that
  `examples.cue` adds to the closed shapes.
- C3: three patterns, not one: `internal/*`, `internal/io/*` and `tools/*`. Clock and Programs live under `io`.
- C5: a read of the family gives one value with the messages of every member. Each reader merged the four values
  before, so this keeps their code simple. A member with no write adds no messages; the family is "?" only while
  no member is written.
- C7: A-1 compares the list with the chapter 6 record, except the cases of the three readers of the family.
  `TestFamilyReaderCases` checks those.
- T1 compares the replies as sorted CUE lines: the order of the fields changed for one reply.
- The tests that read the chapter 6 wiring now read `se/internal/hub/contracts` (P1).

### Findings

- `not_commands`, `choices` and `open` stay in the catalog: they name no name. → no issue: MOD1.15 can move them
  with the story check if it needs to
- The live daemon runs no writer of a findings member and no work queue. So the band still shows "?" for I, W, E
  and C. → mb-89/SE#2678
- `contracts63.py` keeps reading the chapter 6 record, so it no longer checks the source. → no issue: the Go
  generator replaced it (AT1.4), and P1 keeps the record

### Time

- **Work:** 150 minutes: the split script, the shapes, the joined loader, the family in the wiring and the hub,
  the three readers, the tests and this file.
- **Overhead:** 40 minutes: three full suite runs, the red runs, the live test, the report.
- **Lost:** 25 minutes: CUE aliases across files, then the closedness of the moved shapes and of one reply.
