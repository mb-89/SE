---
id: MSG1.9
title: One owning I/O module for forge
group: MSG1
kind: fix
serves: [IF6, DEC-U67]
in: [MSG1.7]
where: [ch6/i2/contracts/, se/internal/work/module.yaml, se/internal/vc/module.yaml]
estimate_min: 30
---
# MSG1.9 One owning I/O module for forge

Outcome: contracts63.py reports no element with two owning I/O modules.

Bottom line: the version control module owns the forge: it answers `host/issues`, the one request that reads and
writes the forge's issues (IF6). The Work queue already calls `host/issues` in the wiring, so it drops the forge from
its `io`. contracts63.py now gives 0 errors.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | `vc` owns the forge; `work` declares `io: []`. In both copies: the chapter 6 record (`ports.yaml`) and the module manifests (`work/module.yaml`, `vc/module.yaml`, which now holds the forge's description). | `vc` answers `host/issues`; `work` calls it (`work.issues` in the wiring). | `work` owns it: then `host/issues` would answer for a thing it does not own. `forge read-only` for work: work also writes issues (plan publish). |
| F2 | The example "a dry run" of `plan/publish` reads the issues through a call of `host/issues`, not as an outside thing of `work`. | An example names only what its responder owns (contracts63.py). | |

## Red

`contracts63.py` before: "error: outside thing 'forge' has 2 owning I/O modules: ['work', 'vc']". After F1 alone:
"plan/publish example "a dry run": outside thing forge is not in the io of work".

## Design output

### For the person

1. contracts63.py runs with 0 errors for the first time in this iteration.
2. The forge belongs to version control. The Work queue reaches it through `host/issues`.
3. The code does not follow that yet: the daemon's queue part and `plan publish` open the forge door themselves.
   That is a new card.

### What was built

- `ch6/i2/contracts/ports.yaml`: `work` has `io: []`.
- `ch6/i2/contracts/contracts.cue` and `se/internal/work/examples.cue`: the `plan/publish` example calls
  `host/issues`.
- `se/internal/work/module.yaml`: `io: []`; `se/internal/vc/module.yaml`: the forge's description.
- Written again: `contracts.md`, `cases.json`, the manifest fixture.

### Findings

- The daemon's queue part (`se/cmd/se/queue.go`) and `plan publish` (`se/internal/app/work.go`) use the forge door
  directly, not `host/issues`. → new card: Work's forge calls go through host/issues

### Decided without a person

- F1 and F2.

### Time

estimate_min: 30 (my guess). I did not measure the time.
