---
template: work-item
template_version: 2
kind: change
element: Work
serves: [F26.b, C13]
blocked_by: ["#3059"]
where: ["se/internal/testsel/", "tools/", "flow.yaml"]
refs: ["branch provisional/merge-test-on-package, commit df6475ff1", "#3029: the flow tool with the setting merge_test"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: main stays green also when two agents finish at the same time
design_model:
implementation_model:
estimate_min: 180
---
# Nothing goes into main before the joined state is tested

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** A session tests exactly the joined state before it goes into main.

**What changes for you.** Main stays green also when two agents finish at the same time.

**What you decide.** Nothing now.

### For the builder

**What happens today.** The flow tool joins a finished branch with `main` and pushes. GitHub runs no tests any more, so nobody tests the joined state. Two branches that are green alone can be red together, and `main` shows it only at the next run.

**What you want on record:** this test, and no tests on GitHub. So a session has to join, test and push, one issue after the other. That is the third decision in the row SE1 of "Done without you".

**What is built.** `provisional/merge-test-on-package` has a script that the flow tool can call before a merge, and `se test --since <commit>`, which chooses the tests of exactly the joined change. By impact 347 tests passed and none failed. A second agent read it; its last repairs were read by nobody.

**What is left.**

1. Join the branch with today's state: it is older than the new choice of tests.
2. Switch on the setting `merge_test` of the flow tool (#3029 brings the tool that has it).
3. Say what happens to an issue whose joined state is red: it goes back to its worker with the failed tests.

Outcome: an issue reaches `main` only when the tests of the joined state passed.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The joined state is tested before each merge. |
| O2 | Which checks show it is done? | yes |  | F26.b: two branches that are green alone and red together: the second one is refused, and its issue names the failed test. C13: the run is SE's own, with no job of GitHub. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. The implementation runs in a session, for it changes a setting of the flow. Neither is trivial. |

Bottom line: main is never red because two good changes met there.
