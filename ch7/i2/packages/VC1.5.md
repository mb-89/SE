---
id: VC1.5
title: Read one commit
group: VC1
kind: feature
serves: [DEC-U11, DEC-U38]
in: [VC1.1, WQ1.2]
where: [se/internal/vc/serve.go, se/internal/io/vcs/, se/internal/work/module.go, ch6/i2/contracts/contracts.cue]
estimate_min: 60
---
# VC1.5 Read one commit

Outcome: What next's minute check reads one commit, so its cost does not grow with the history of the project.

Bottom line: `vc/read` gets the op `head`: the newest commit of a ref, with the same fields as one entry of `log`
but no file list. The VCS port gets `Head(ref)`; Git answers it with one `git log -1`. The Work module's minute
check (`moved()`) uses it. This is a contract change of the `vc/read` op list.

## For the person

1. **Why:** today each minute of a session runs `git log` over the whole history, with the file names of every
   commit, to read one ID. On this repository that is thousands of commits each minute.
2. **Contract change (decision P1):** `op: "head"` joins `vc/read`'s `assume`. Rejected: `log` with a count limit,
   which every caller of `log` would then have to think about.
3. **No other point needs you.**

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | `vc/read` op `head` {ref?} answers an item with `fields.head`: `{id, date, author, message, trailers}`, no `files`. No ref means `HEAD`. A ref with no commit is a refusal `vc.ref.unknown` with its remedy. | One commit, the fields of a `log` entry the callers use. | Files too: the minute check does not need them. |
| H2 | The VCS port: `Head(ref string) (sio.Commit, error)`. The Git door runs `git log -1 --format=... <ref> --` with no `--name-only`; the fake gives its newest commit. | The smallest Git call. | `rev-parse` only: the date and trailers are wanted by other callers. |
| H3 | `work.Module.moved()` calls `HubGit.Head("HEAD")`. | The card. | |
| H4 | The cost test counts instructions (DEC-U38). The minute check costs the same within 5 % on a fake repository of 10 and of 10 000 commits. | "its time stays in budget", measured as the standard says. | A wall-clock benchmark. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| One commit | the Work module; any reader | hub request `vc/read` | `{op: "head", ref?}` | item with `fields.head`; or `vc.ref.unknown` |
| The port | `vc.Serve` | Go: `sio.VersionControl.Head(ref)` | ref | `sio.Commit` |

## Tests

- T1 `TestHeadNewestCommit` (card): on the fake and on a real repository (`SE_REAL=1`), `head` of a branch gives its
  newest commit's ID, date, author and message, and no files.
- T2 `TestHeadUnknownRef`: a ref with no commit gives `vc.ref.unknown`.
- T3 `TestMinuteCheckUsesHead` (card): the minute check sends `op: head`, never `op: log`.
- T4 `TestMinuteCheckCostFlat` (card): the instruction count is the same for 10 and 10 000 commits, within 5 %.
- Contract: the `vc/read` example "the newest commit" is added to the catalog with the contract change.

## Open

- P1: `head` in `vc/read`, a contract change. → mb-89/SE#2722

## Red

- T1 and T2 on the old serve: "vc/read has no op "head"".
- T3 with the old `moved()`: "the minute check asked [log]; want one head".
- T4 with the old `moved()`: 10 000 commits cost 2 544 331 049 instructions, 10 commits 4 589 583: a ratio of 554.

## Design output

### For the person

1. The minute check of What next now reads one commit: `vc/read` op `head`. With 10 000 commits it costs what it costs
   with 10 (about 1.9 million instructions each, within 2 %); before, 10 000 commits cost 554 times more.
2. The contract change (P1, authorized): `head` joins `vc/read`'s ops, with the example "the newest commit" and the
   error case "a ref with no commit" (`vc.ref.unknown`).

### What was built

- `sio.VersionControl.Head(ref)`; `vcs.Real.Head` runs one `git log -1` with no file list, and an unknown ref gives
  `sio.ErrNotFound`; `vcs.Fake.Head` gives the newest commit.
- `se/internal/vc/serve.go`: the op `head` answers `fields.head` {id, date, author, message, trailers}; an unknown
  ref is the refusal `vc.ref.unknown` with its remedy.
- `se/internal/work`: `HubGit.Head`; `Module.moved()` uses it.
- The contract in both copies (catalog and chapter 6 record), with its example and error case; `cases.json` (611),
  `contracts.md` and the refusals golden (20 error cases).
- Tests: T1 and T2 in `se/internal/vc/head_test.go` (T1 also on real git with `SE_REAL=1`), T3 and T4 in
  `se/internal/work/head_test.go`.

### Differences from the design input

- T4 counts with the collector off and takes the smaller of two counts per size. A collection during the count marks
  the fake's 10 000 commits, which is the test's memory, not the check's work; one count varies by about 2 %.

### Findings

- None.

### Decided without a person

- How T4 keeps the count to the check's own work (above).

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
