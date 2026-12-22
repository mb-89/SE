---
id: CK1.6
title: One tree read per check run
group: CK1
kind: fix
serves: [F29.d, DEC-U38]
in: [CK1.3]
where: [se/internal/checks/check.go, se/internal/checks/rules.go]
estimate_min: 60
---
# CK1.6 One tree read per check run

Outcome: a check run reads the file tree and the items in it once, whatever number of files it checks, so
`se check --all` costs about as much as reading the tree.

Bottom line: today `trc-001` calls `known()` for each file it checks, and `known()` lists the whole tree and reads
every Markdown file in it. A run over n files reads the tree n times: on this repository, the cause of the slow
and memory-hungry `se check` seen while checking MS1.1. `tst-002` does the same for code files. One `treeIndex`,
built at the first need in a run, holds the tree, the item IDs, the modules and the served contract uses; both rules
read it.

## For the person

1. **Why it matters now:** CK3.3's rework runs `se check --all` at the start of each session. With the tree read
   once per file, that run is quadratic in the number of files. This package makes it linear.
2. **The card names `ids-001`**, which does not exist. The other rule that reads the whole tree is `tst-002`
   ("untested contract uses"). I take `trc-001` and `tst-002`.
3. **No point needs you.**

**Replaced:** the rules `trc-001` and `ids-001` ask the item index now (`items/ids`, IT1.1 "Connected"). A run still
keeps its findings with one write.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | A `treeIndex` per run holds the tree's paths, the item IDs of its Markdown files, the modules and the `serves:` IDs of its code files. It is built lazily at the first rule that needs it, and lives only for the run. | One read per run (the card); nothing kept across runs, so no stale cache. | A cache across runs: needs invalidation for no gain in one run. |
| T2 | `paths()` makes the index and passes it to the rules through the rule's call; `known()` and the walk in `untested()` read the index. Their results do not change. | The findings must not change (the card). | A package-level variable: two runs at once would share it. |
| T3 | Files the index reads are read once; a rule that needs a file's bytes and the index has them takes them from there. | The second read was the other half of the cost. | |
| T4 | The cost test counts instructions (DEC-U38) on a sample project of 50 and of 500 files. The run on 500 costs at most 12 times the run on 50 (linear, with slack). | Quadratic gives about 100 times. | A wall-clock benchmark. |

## Interfaces

None outside the checks: `se check` and the findings stay as they are.

## Tests

- T1 `TestTreeReadOnce` (card): a run over a sample project counts the `Tree` calls of the VCS fake (one) and the
  reads of each Markdown file (one each).
- T2 `TestFindingsUnchanged` (card): the findings of `se check --all` on the sample project are the same before and
  after, compared as a set.
- T3 `TestCheckCostLinear`: T4's instruction counts.
- T4 `TestTwoRunsDoNotShare`: two runs at once, on two fakes, give each its own findings.

## Open

- The card's `ids-001` is `tst-002` in the code. → mb-89/SE#2726

## Red

- T1 `TestTreeReadOnce`: `the tree was read 31 times; want once per run`, and `reqs/R0.md was read 32 times; want once`.
- T3 `TestCheckCostLinear`: `reads: 4328 for 50 items, 380753 for 500; want at most 12 times`.
- T5 `TestOneFindingsWritePerRun` (added after the live check): `the findings set was written 51 times; want once
  per run`.
- T2 and T4 passed on the old code; they guard the findings and the separation of runs.

## Design output

### For the person

- **Outcome reached on the live path.** `se check --all` on this repository (556 Markdown files): before, killed for
  lack of memory after about 180 s (3.5 GB after 40 s); after, done in 17 s, peak 353 MB, exit 0.
- Built as designed (T1 to T3), plus one change the live check showed: each file's findings were kept with one read
  and write of the whole findings set on the hub, which made the run quadratic too. A run now keeps its findings with
  one write at its end.

### What was built

- `se/internal/checks/treeindex.go`: `treeIndex` (the run): built once before the first file a tree rule reads; holds
  the bytes of the Markdown and code files, the item IDs and module names (`known`), the `serves:` uses (`serves`);
  `read` gives a file's bytes from it; `keep` notes a file's findings, `flush` writes them all with one `change`.
- `se/internal/checks/check.go`: `paths` makes the run and flushes it; `prose` and `checkFile` read and keep through it;
  `rule.findTree` for the tree rules. `rules.go`: `untraced` and `untested` read the run; `known` is removed.
- `se/internal/checks/findings.go`: `replace`, shared by `keep` and the run's `flush`.

### Differences from the design input

- T3 counts file reads, not instructions: the reads are the cost, and they count exactly with no Valgrind. Numbers
  now: 429 reads for 50 items, 4254 for 500 (9.9 times).
- T5 and the batched findings write are new (above).

### Findings

1. The card names `ids-001`, which does not exist; built for `trc-001` and `tst-002`. → mb-89/SE#2726
2. The findings of `se check --all` on this repository are many `trc-001` warnings (use cases and items that trace to
   nothing). → no issue: true findings of this repository, for the person to read.

### Decided without a person

- One findings write per run. Sure: high (same set as before, T2 and T5).

### Time

- **Work:** 40 min. **Overhead:** 10 min. **Lost:** 10 min (two runs killed for memory).
