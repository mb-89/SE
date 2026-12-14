---
id: MSG1.4
title: Contracts checked by CUE
group: MSG1
serves: [DEC-U57, Q11.c]
in: [MSG1.3, PS1.1]
where: [se/internal/msg/]
estimate_min: 180
---
# MSG1.4 Contracts checked by CUE

Outcome: a change to a message rule in `contracts.cue` holds for SE at once: no Go rule must be written again, and
no copy of the contracts can drift from the source unnoticed.

## For the person

- **What SE will do:** SE checks each message against `contracts.cue` itself, compiled once per process. The
  hand-written Go rules (`msg/check.go`) go. Every bad message of today's tests gets the same refusal, word for word.
- **Question for you: no generated Go types.** The card says to generate `msg/types.go` with `cue exp gengotypes`.
  A probe on today's `contracts.cue` gives an empty `Verdict`, `Step` as `any`, names like `Id` and `Needs_person`,
  and 6,700 lines. Making it work needs `@go` attributes in `contracts.cue`, a contract change. I propose: keep
  `types.go` by hand, and replace the text-parsing field test with one that reads the fields from compiled CUE.
  Rejected: generation with a contract change (more churn than the 15 small types are worth).
- **The hook stays free of CUE.** `se-hook` runs once per tool call. Compiling `contracts.cue` costs about 40 ms
  and 9 MB, so the hook does not link CUE. It relies on the long-running side (the `se` daemon, which answers it)
  to check what it sends and receives. A test fails if `se-hook` ever imports CUE.
- **One JSON copy stays, generated and tested.** The hook still needs the names and defaults without CUE. So SE
  keeps one `contracts.json` inside `se/`, written by a Go generator from the CUE, and a test fails when it is not
  the export of `contracts.cue` (the known gap). Removed: the copy in `ch6/i2/contracts/` and the Python export
  step. Rejected: no JSON at all (the hook would then need CUE).
- **Risk taken:** a message between two hook-like processes with no CUE is not rule-checked. Today none exists;
  with the hub switched off (benchmark only) the hook's own bus checks nothing.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Build the checker | the `se` daemon at start; a module process at start; the test kit; the fake hub | Go call `contract.New() (*contract.Checker, error)` in `se/internal/msg/contract` | none: the `contracts.cue` embedded in the package | a checker that holds the compiled CUE value; an error only if the embedded file does not compile |
| Check one message | the bus of a process that has a checker, on each message it encodes and decodes | Go call `(*Checker).Check(data []byte) error` | one encoded message (JSON): `type`, `v` and the fields of its type | `nil`, or `*msg.Refusal` with `cause`, `expectation`, `remedy`, `link` (the same text as today's `check.go`) |
| Give a bus the checker | whoever opens a bus | the new field `hub.Options.Check func([]byte) error` | the checker's `Check`, or nil in `se-hook` | the bus refuses a bad message on write, ask, answer and read |
| The contract fields | the field test; MSG1.5 later | Go call `(*Checker).Fields(typ string) map[string]bool` | a message type name | its fields, each with "optional" |
| Write the JSON export | a person or an agent after a change of `contracts.cue` | `go run ./internal/msg/contract/export` in `se/` | the embedded `contracts.cue` | `se/internal/hub/contracts/contracts.json`, the concrete view, as `cue export` writes it |
| Read the names | the hub's `load` in every process, the hook included | file `se/internal/hub/contracts/contracts.json` (embedded) | | as today: `names`, `values` with `default`, `requests` |

No NATS subject, MCP tool, CLI command of `se` or HTTP route is added. The message types are those of MSG1.1:
all 15 types pass through `Check`.

## What the package does

It moves the message rules from Go to CUE. A new package `se/internal/msg/contract` embeds a copy of
`contracts.cue`, compiles it once, and checks an encoded message by unifying it with the definition of its type.
It turns the first CUE error into today's refusal. `msg.Encode` and `msg.Decode` keep the structure (type,
version, unknown field, lists not null); the rules move to the bus. Then `check.go`, the `Check` methods and the
text-parsing field test go (DEC-U52).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Package `se/internal/msg/contract`: `New`, `Checker.Check`, `Checker.Fields`. It embeds `contracts.cue`, a copy of `ch6/i2/contracts/contracts.cue`; a test fails when the copy differs. | `msg` must stay free of CUE, because `se-hook` imports `msg` (C3). An embed cannot reach outside `se/`. The hub's copies already use a copy test. | CUE in `msg` itself: every importer of `msg` would link CUE. |
| C2 | The checker is a value its owner builds and passes on, with no package-level state. | `TestNoGlobalState` (PS1.1's finding). | A `sync.Once` global. |
| C3 | `se-hook` does not import CUE. The bus takes `Options.Check`; the daemon and modules set it, `se-hook` leaves it nil. A test walks the imports of `cmd/se-hook` and fails on `cuelang.org/`. | The card. A hook runs per tool call; a 40 ms compile and 9 MB would break its budget. The daemon answers the hook, so each message of the hook is checked on the daemon's side. | Load CUE in the hook; a cached compile on disk (a new state file). |
| C4 | `Check` unifies the JSON with `#types[type]` (closed), validates it concrete, and maps the first error by field order to today's text: empty or missing text, value not in an enum, entry empty, null or missing list, number under its bound. The wanted value comes from the CUE schema at the error's path. | The card: the same refusal as today. Field order gives the same "first broken rule" as `check.go`. | CUE's own error text: not Q5, and it repeats itself (PS1.1 M4). |
| C5 | Port first: a golden table of every seeded bad message and today's refusal is written from `check.go` before it goes. The CUE check must give the same table. | DEC-U52: port the old behaviour, then remove it. The golden table proves "the same". | Compare by eye. |
| C6 | `types.go` stays hand-written. The field test reads the fields from compiled CUE (`Checker.Fields`), not by parsing text. `TestVersionsMatchContracts` reads the versions from CUE too. | The `gengotypes` probe (For the person). The test keeps the Go fields equal to CUE with no generator in the build. | Generation (needs a contract change); no field test (drift found only at run time). |
| C7 | One `contracts.json` stays: `se/internal/hub/contracts/contracts.json`, written by `go run ./internal/msg/contract/export`. A test compares it with the export of the embedded CUE. `ch6/i2/contracts/contracts.json` goes; `tests/contracts` reads the hub's copy. `contracts63.py` loses its export step. | The hook needs names and defaults without CUE (C3). One generated copy with a test closes the known gap. | No JSON (the hook would need CUE); keep two copies. |
| C8 | `Encode` and `Decode` drop the rule check and keep the structure check. `checks.Publish` and `clock.Check` stop calling `Check`; the bus checks what they write. | A rule lives in one place (DEC-U57). | Keep `Check` as a wrapper of CUE: `msg` would link CUE. |
| C9 | The kit (`msg/kit`) and the fake hub build a checker, so every contract test checks the rules in CUE. | Q11.c: the contract tests keep their teeth after `check.go` goes. | |
| C10 | The cost of a check is counted in instructions (DEC-U38) against a budget, with the compile counted apart. | No wall clock in a normal test. | |

## Ports and message types

No hub port is called. All 15 message types pass through `Check`. `Options.Check` is a new field of the bus, not
a port.

## Tests

`se/internal/msg/contract/contract_test.go` (in memory):

- K-1 `TestSameRefusalAsToday` (the card): each seeded bad message of the golden table gives the same `Refusal`
  (cause, expectation, remedy, link).
- K-2 `TestGoodMessagesPass`: every kit fixture and every sample passes; an allowing verdict needs no cause.
- K-3 `TestUnknownFieldRefused`: a field the type lacks is refused by CUE with the field's name.
- K-4 `TestFieldsMatchGoTypes`: the fields and their optionality of each CUE type equal the Go struct tags
  (replaces the text-parsing `TestFieldsMatchContracts`).
- K-5 `TestEmbeddedCopyIsTheSource`: the embedded `contracts.cue` equals `ch6/i2/contracts/contracts.cue`.
- K-6 `TestJSONIsTheExport`: `hub/contracts/contracts.json` equals the export of the embedded CUE (the gap).
- K-7 `TestCheckCost`: the instruction count of one check stays under its budget; the compile is counted apart.

`se/cmd/se-hook/nocue_test.go`:

- K-8 `TestHookDoesNotLoadCUE` (the card): no package that `cmd/se-hook` imports, directly or through others,
  is under `cuelang.org/`.

`se/internal/hub/route_test.go`:

- K-9 `TestBusRefusesABadMessage`: a bus with a checker refuses a finding with an empty cause on write and on
  answer; a bus without one passes it (the hook's case).

Removed with their code (DEC-U52): `TestCheckRules`, `TestEncodeChecks` and `TestFieldsMatchContracts` in
`msg_test.go`; K-1 and K-4 carry their cases.
