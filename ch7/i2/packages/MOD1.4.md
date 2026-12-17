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

- P1 to P3 above.
