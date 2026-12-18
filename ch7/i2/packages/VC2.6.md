---
id: VC2.6
title: Agents take an ID
group: VC2
kind: feature
serves: [F8.d, F37.a, DEC-U85, DEC-U88]
in: [VC2.5]
where: [se/internal/vc/ids.go, se/internal/registry/manifests/, se/cmd/se/, se/internal/checks/, ch6/i2/contracts/contracts.cue]
estimate_min: 120
---
# VC2.6 Agents take an ID

Outcome: an agent or a person takes a unique ID through SE, in the shell or as an MCP tool, and every item writer
of SE takes its IDs the same way; an ID made by hand shows as a finding.

Bottom line: VC2.5 built the ID service (`vc.Take`, prefix plus five Crockford base32 characters). Nothing calls it
from outside Go yet. This package adds the command `se id <prefix> [n] [--for "<description>"]`, the hub request
`ids/take` answered by a `vc` part of the daemon, and the MCP tool from the registry. The writers of requirements,
risks and notes call `Take`. A new check rule finds an item ID that `Take` did not give.

## For the person

1. **What you get:** `se id REQ` prints a new ID such as `REQ-7K3MQ`. The agent gets the same through its SE tool.
   `se id RSK 3` gives three. A new prefix needs `--for "<what it names>"` (VC2.5 U6).
2. **Contract change (decision P1):** `ids/take` is a new request: ask `{prefix, n, description?}`, answer the list of
   IDs. Rejected: only the command, which an element could not call through the hub.
3. **Finding an ID made by hand (decision P2):** how can SE tell? `Take` records each ID it gives in a local ledger
   (`.se/ids.local`, machine-local, like the other `.se` files). The rule `ids.not-taken` (warning) names an item ID
   of a known prefix that the ledger does not hold and that is no older than the ledger. Rejected: a check of the ID's
   form only: a hand-made `REQ-ABCDE` has the right form.
4. **Order:** VC2.5 is blessed but not yet on night; this package builds on its branch.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | Hub request `ids/take` {prefix, n (1 to `MaxTake`, default 1), description?} → a list of IDs; refusals `ids.prefix.unknown`, `ids.n.range` with their remedies (ER1 shape). Contract change. | The card. | A value: an ID is taken once, not read. |
| I2 | A `vc` part of the daemon answers `ids/take` per SE workspace with `vc.Take`. It shares one `*vc.IDs`, so two takers in one daemon never get one ID. | VC2.5's `IDs` makes takes atomic per process; the daemon is the one process. | Each `se` process its own `IDs`: VC2.5's random check still holds, but the daemon is the natural place. |
| I3 | The command `se id <prefix> [n] [--for <text>]`, registered in the process manifest with places shell, tool, session; it calls `ids/take`. With no daemon it calls `vc.Take` in its own process. | VC2.5: "works with no hub". | A command that needs the hub. |
| I4 | The writers that make item IDs (requirements, risks, notes: `learn/notes`, `vc/records`) call `vc.Take` (or `ids/take`). | The card. | |
| I5 | `Take` appends each given ID to `.se/ids.local`. The rule `ids.not-taken` (checks) finds an ID of a known prefix in an item's front matter that the ledger does not hold. IDs older than the ledger's first line are not checked. | P2. | Form only. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Take an ID | an agent | MCP tool from the registry (`se_id`) | `ids/take` {prefix, n, description?} | the IDs, or a refusal |
| Take an ID | a person, an agent in the shell | `se id <prefix> [n] [--for <text>]` | the same | the IDs, one per line |
| Take an ID | an element | hub request `ids/take` | the same | the same |
| The ledger | `vc.Take` writes; the rule reads | file `.se/ids.local` (machine-local) | - | one ID per line |
| A hand-made ID | the person | finding `ids.not-taken`, warning | - | path, line, the ID, remedy "take an ID with se id <prefix>" |

## Tests

- T1 `TestAgentTakesAnID` (card): the MCP tool and `ids/take` on a fake hub each give a new ID of the prefix's form.
- T2 `TestCommandTakesAnID`: `se id REQ 2` prints two different IDs; `se id XYZ` is refused; `se id XYZ --for
  "experiments"` adds the prefix.
- T3 `TestHandMadeIDFinding` (card): a requirement with `id: REQ-ABCDE` that the ledger does not hold gives one
  `ids.not-taken` finding; one taken through `se id` gives none.
- T4 `TestWritersTake`: a new note and a new decision record get IDs that the ledger holds.
- T5 `TestNoDaemonStillTakes`: with no daemon, `se id` gives an ID from its own process.

## Open

- P1: `ids/take`, a contract change. → mb-89/SE#2725
- P2: the local ledger and the rule `ids.not-taken`. → mb-89/SE#2725
- Builds on VC2.5's branch until it is on night. → mb-89/SE#2669

## Red

- T1 and T2 before the build: `se id` is no command, and `se_id` is no tool.
- T3: there is no rule `ids-002`. T4: `Taken` does not exist. T5: with the hub off, no part answers `ids/take`.

## Design output

### For the person

1. `se id REQ` prints a new ID such as `REQ-AA606`; `se id RSK 3` gives three; a new prefix needs `--for "<what it
   names>"`. The agent's tool `se_id` gives the same. Live, a real `claude -p` took `RSK-X2GX2` through it.
2. Each ID that SE gives goes into `.se/ids.local` (machine-local). A changed item whose ID is not there shows the
   warning `ids-002`: "REQ-ABCDE was not taken from the ID service on this machine".
3. Contract change (P1, authorized): the request `ids/take` {prefix, n, for}.

### What was built

- `se/internal/vc/ids.go`: `Take` writes each ID to the ledger `.se/ids.local`, which vc owns as a local file; `Taken`
  reads it; `TakeAsk` answers `ids/take`; `ItemID` and `TakenPrefix` serve the rule.
- `se/internal/vc/module.yaml`: the command `id`, the port `take`, the owned ledger. The agent and the command line
  call `ids/take`.
- `se/cmd/se/vcread.go`: the vc part answers `ids/take` with one set of given IDs per daemon; with the hub off, `se`
  runs it itself.
- `se/internal/checks`: the rule `ids-002` (warning), on the tree index (read once per run).
- The contract in both copies, its example and error case; the chapter 6 cut has VC2.6 owning `ids/take`; the
  generated lists and goldens are written again.
- Tests: T1, T2 in `se/internal/app/id_test.go`; T3 in `se/internal/checks/ids_test.go`; T4 in
  `se/internal/vc/ids_test.go`; T5 in `se/cmd/se/id_test.go`.

### Differences from the design input

- I1: the argument for a new prefix is `for`, as the command's flag, not `description`.
- I3: the command is in the vc manifest, the module that answers it, not in the process manifest.
- I4: notes keep their own IDs (`n-` and a hash of the text), which find a note written twice; they take no ID.
  Records take their IDs since VC2.5. Requirements and risks have no writer in SE yet: an agent takes their IDs with
  `se id`.
- I5: the rule checks only files changed since `HEAD`. A committed file was checked when it changed, and another
  machine's IDs are in that machine's ledger. So the ledger needs no start time.

### Findings

- Requirements and risks have no writer in SE that could take an ID itself. → no issue: the item templates of
  SET1.4 (#2765) bring them

### Decided without a person

- The four differences above.

### Time

estimate_min: 120 (my guess at design time). I did not measure the time.
