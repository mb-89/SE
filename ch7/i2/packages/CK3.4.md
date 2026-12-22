---
id: CK3.4
title: se status lists the items of I, W, E and C
group: CK3
kind: feature
serves: [F10.a]
in: [HUB1.9]
where: [se/internal/cli/, ch6/i2/contracts/]
estimate_min: 60
---
# CK3.4 se status lists the items of I, W, E and C

Outcome: `se status C` (and I, W, E) lists each finding with its ID, its place and its remedy, not only the count.
A taken port shows as hub.port.taken with its remedy.

Bottom line: the command line reads the findings family (`findings/*`) and lists each finding under its count. A
taken port now shows in `se status C` with its remedy. The plain `se status` line does not change.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The command line gets the port `findings: in finding` on `findings/*`, in both copies (`cli/module.yaml` and the chapter 6 `ports.yaml`/`wiring.yaml`). | The agent reads the same family for its restate; every writer is present (MOD1 D13). | A new request to the Work queue: no writer of the list runs live yet. |
| D2 | Each finding is one line under its count: `<ID>  <place>; remedy: <remedy>`. The place is `path:line`, else the path, else the writer. | The person needs the ID to ask `se help <ID>`, and the remedy to act. | The cause too: the line gets long; `se help` gives it. |
| D3 | A finding count with no findings says "no findings". The count cell still comes from work/state. | The plain line stays as it is (the card's Do). | Counting the findings here: that is the Work queue's findings wire (WQ5.2). |

## Red

- T1 and T2 failed before the build: `se status C` printed "the items are not known yet" and no finding.

## Design output

### For the person

- `se status C` now lists each critical finding with its ID, its place and its remedy. I, W and E do the same.
- A taken port shows as `hub.port.taken  hub; remedy: run RUNME setup install --new-port; …`.

### What was built

- `se/internal/cli/line.go`: `readFindings` reads `findings/*`; `counts` lists the findings under I, W, E and C;
  `place` gives where a finding is.
- `se/internal/cli/module.yaml`: the port `findings`. The chapter 6 record (`ports.yaml`, `wiring.yaml`), the
  wiring golden, the manifest fixture and the generated contract tests are written again.
- Tests: T1 and T2 in `TestStatusListsTheFindings`; `TestStatusFilter` now has a warning finding.

### Differences from the design input

- None.

### Findings

- Live, the count cell shows `C??`, while the list holds one finding: no writer of work/state runs in a project
  without a queue. → mb-89/SE#2779
- The bus sets a finding's source to its writer, so a machine finding shows "hub" as its place. → no issue: the
  writer is a fair place for a finding that has no file

### Decided without a person

- D1 to D3.

### Live check

- A real daemon in its own home folder, with the port of `hook.json` held by another program: `se status C` printed
  `hub.port.taken` with its remedy.

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
