---
id: MOD1.10
title: Type rules out of the hub
group: MOD1
kind: contract change
serves: [DEC-U88, DEC-U75, MOD1 P14]
in: [MOD1.4]
where: [se/internal/msg/contracts.cue, se/internal/msg/contract/, se/internal/hub/route.go]
estimate_min: 45
---
# MOD1.10 Type rules out of the hub

Outcome: a read-back log line keeps its stamp, and `route.go` names no message type.

Bottom line: the hub's `stamp` has two rules about types: a log line in an answer keeps its `at` and `source`,
and a settings message keeps its `source`. Both move into the catalog as a regular field `keeps:`. The hub asks
the compiled catalog which stamp fields a type keeps. It is a contract change (DEC-U75). One point needs you: P1.

## For the person

1. **P1 A contract change.** The catalog gets a new field; no name and no type changes. **Recommended:** allow it
   as a contract change. The record of chapter 6 stays as it is (MOD1.4 P1).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Y1 | `keeps: {settings: {always: ["source"]}, log: {answer: ["at", "source"]}}` in the catalog, beside `types:`. `always`: the hub keeps the field on every send; `answer`: only in an answer, and only when both fields are set. | The two rules as data. | A field inside each type definition: gengotypes would make Go fields of it. |
| Y2 | `contract.Checker.Keeps(type) (always, answer []string)` reads it once per compile. | The hub keeps no table. | |
| Y3 | `stamp` sets `at` and `source` except the fields the type keeps. | MOD1 P14. | |

## Tests

- T1 (card) `TestReadBackLogKeepsStamp`: a log line read back in an answer keeps its `at` and `source`; a new log
  line in an ask gets the bus's.
- T2 `TestSettingsKeepsSource`: a settings message keeps its `source`.
- T3 (card) `TestRouteNamesNoType`: `route.go` holds no string literal that is a message type.
- The existing tests of the hub's stamp pass.

## Open

- None. P1 was blessed, as a contract change.

## Red

- T3 on `route.go` before the change: `route.go:329:64: route.go names the message type "log"` and
  `route.go:333:22: route.go names the message type "settings"`.

## Design output

### For the person

- Outcome reached. A log line read back in an answer keeps the time and source it was written with, and a
  settings message keeps its source: both by the catalog's new field `keeps:`, not by code in the hub. `route.go`
  names no message type (T3). The bus suite on the real hub passes (`SE_REAL=1`).

### What I built

- `se/internal/msg/contracts.cue`: `keeps: {settings: always: ["source"], log: answer: ["at", "source"]}`.
- `contract.Checker.Keeps(type)`, read once per compile.
- `hub`'s `stamp` asks the checker which fields a type keeps.
- T3 `TestRouteNamesNoType` (`hub`). T1 and T2 are the bus suite's tests "a log answer keeps the times of its
  lines" and the settings stamp test; both pass unchanged.

### How it differs from the design input

- T1 and T2 were already there; I kept them, not new copies.

### Findings

- None.

### Time

- **Work:** 20 minutes: the field, the reader, the stamp, the test, this file.
- **Overhead:** 15 minutes: the full suite, the real bus suite, the report.
- **Lost:** none.
