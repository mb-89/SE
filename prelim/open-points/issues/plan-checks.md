---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [F31.a]
blocked_by: ["#3059"]
where: ["ch6/i2/cut64.py", "ch6/i2/packages.yaml", "ch6/i2/packages.md", "ch6/i2/plan67.py", "ch6/i2/red68.py", "ch6/i2/it66.py", "ch6/i2/integration.yaml", "ch6/i2/contracts.md", "se/tests/stories/"]
refs: ["commit 98fb0599c: the repair of cut64.py", "#2739: the list of what goes"]
corrects:
inherited:
guidance: [work agent, Python]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: nothing
design_model:
implementation_model:
estimate_min: 180
---
# The checks of the plan run again and say the truth

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** Three checks compare the plan of the packages with your requirements. One names 23 errors that nobody took, and two no longer run.

**What changes for you.** Nothing that you would see.

**What you decide.** Nothing now.

### For the builder

#### The one cause

`ch6/i2/packages.md` is made by `cut64.py` from `packages.yaml`. The script stopped for a while, for `stories/` has a folder in it now, and packages such as MSG1.4 came into `packages.yaml` meanwhile. So `packages.md` is older than its source, and what reads it stops or names errors.

#### 1. cut64.py runs again and names 23 errors

It runs since commit 98fb0599c. With an error it makes no schedule, but it still writes `packages.md` with "0 rounds". Nobody commits that file. Proposed: with an error it writes nothing. The errors:

- Two packages are not named after their group: SP13 (group SP12) and DEP2 (group ST1).
- SET1.1 waits for MSG1.7, which is not in the plan.
- SET1.1 serves R1, R4, R6, R8 and R11, and these are risks.
- Ten names of the contracts belong to no package: files/changed, findings/se, findings/settings, cfg/undo, cfg/renew, doc/trust, checks/run, pages/import, items/ids, files/since.
- Four names in the plan are not in the contracts: plan/publish (MSG1.6), gate/verdict (PS5.2), findings/work (WQ5.1), notes/collect (LN1.4).
- The view of the queue is given to CP1, which is not of the kind page.

20 more come, 43 in all, once `trace56.py` writes `trace.json` anew: no package serves F4.g, F15.g, F31.f, F31.g, F65.a to F65.e, F66.a to F66.d, F67.a to F67.e, IF4.g and Q22.

#### 2. plan67.py stops, and red68.py with it

It ends with "KeyError: MSG1.4" in line 135; `red68.py` loads it and stops too. Two others run and name errors:

- `it66.py` ends with 19. Eleven integration tests need packages that are not in the schedule: PS2.7, PS2.8, LN1.6, PG1.6, MSG1.6, HUB1.5, HUB1.6, HUB1.7 and MSG1.4. Seven parts have none: F44.e, F56.a, F56.b, F56.c, IF4.e, Q11.b and Q17.a. And IT8 names F43 with no sentence.
- `trace56.py` names 17 that reach no element of the architecture: F4.g, F65.a to F65.e, F66.a to F66.d, F67.a to F67.e, C15 and Q22.

All but C15 were there at commit 1c9f71fe5 already.

#### 3. The numbers of the cases of two stories moved

A test names a case by the number of its row. New rows came in between:

- Story 3: S3.r2 is row 3 now, r3 row 4, r4 row 6 and r5 row 7; rows 2 and 5 are new.
- Story 3.1: S3.1.r3 is row 4 now and r4 row 5; row 3 is new.

Who counts by row takes a new row for tested, and an old one for untested. Stories 2, 4, 5 and 6 fit; nobody compared the others. Proposed: each row has a name that does not count, or a check compares the words of the case with the words of its row.

#### The order

First the errors of 1, then `packages.md` anew, then 2. Part 3 stands alone. Open looks name lines of `packages.md`, so a new one moves those line numbers. What #2739 says about `cut64.py` is settled with this.

Outcome: each of the scripts runs to its end with no error, `packages.md` is made from today's source, and each case of a story names its row.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The checks of the plan say the truth. |
| O2 | Which checks show it is done? | yes |  | F31.a: `cut64.py`, `plan67.py`, `red68.py`, `it66.py` and `trace56.py` end with no error, and a run of `cut64.py` with an error leaves `packages.md` as it was. F31.a: for each story the words of a case are those of its row. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: 43 errors, and each needs a reading of the plan. |

Bottom line: the plan names each requirement that nobody builds, and nothing else.
