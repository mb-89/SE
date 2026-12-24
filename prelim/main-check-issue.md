---
id: CI1.7
template: work-item
template_version: 2
group: CI1
kind: fix
element: Checks
serves: [Q11.a, C13]
blocked_by:
where: [.github/workflows/check.yml, se/internal/testkit/parts/, se/internal/testkit/real/named/]
refs: ["#2918 (CI1.6): it changes check.yml too, so the second of the two joins the first"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed:
design_model:
implementation_model:
estimate_min: 180
---
# CI1.7 A merge waits about 10 minutes for its check

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | <YYYY-MM-DD> | Card |  | The design, with the build of it on the branch main-check. |

## Overview

**A merge waits about 10 minutes in place of 32.** The new check still finds each fault that the check finds today.

Your words: "Why does that take so long if we have impact based testing? Only full batteries should take that long. Limit full battery to 15
minutes, find out why the rest is so slow."

- **Your yes** brings the new check into main. The first merge after it shows the real times.
- **Your no** leaves main as it is: each merge waits about 32 minutes.

Why it is slow today: one machine runs all tests with real programs, one after the other. On Windows that takes 30 minutes. Most of these tests
need no real program, and another machine runs them too.

What you will see:

- The list of a pull request has about 17 lines, such as "real 2 of 5". The line `check` decides, as today.
- A red Windows still holds up no merge, and the comment of the merge names it, as today.
- A check that works for more than 15 minutes says so on its page, with the job that ended last.

What this does not do yet: a small change still runs all tests. Three later pieces stand below, each an issue of its own.

Outcome: a full check of main ends within 15 minutes.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "The tests of the check are shared out over several machines." |
| O2 | Which checks show it is done? | yes |  | `TestMakeGivesEachTestItsKind`, `TestJudgeIsRedForWhatIsMissing` and `TestSlowNamesTheLongestJob` (Q11.a). SE still checks before each push (C13). |
| O3 | Do the run flags follow the criteria? | yes |  | No API session: it writes a workflow file, which the runner may not push. Not trivial: it decides what is tested. |

Bottom line: the same tests, on fourteen machines in place of three.

## Design

1. **Sharing out.** Package `parts` gives the tests to seven machines on Linux and seven on Windows, by the times of the last run. Package `named`
   finds the tests that ask for real programs. On Linux only these run with them, and all others run once.
2. **The judge.** The job `check` compares the results with the plan. A test that failed, or that has no result, makes it red.
3. **The files.** The job `still` runs the checks of the files that `work` and `real` run today.
4. **Limits.** A package has 10 minutes and a machine 14, so a test that hangs ends in time.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The job `check` (`runner_check_jobs` in `flow.yaml`), and `parts plan`, `run`, `judge` and `slow`. |
| D2 | Does it change a contract? | no |  | The merge asks for the same job of the same workflow. |
| D3 | Which traps could sink the implementation? | yes |  | A test that no machine runs: the judge is red for it. A run tried again keeps old results: each part first takes back that it passed. |
| D4 | Will the implementation be trivial? | no |  | It decides what is tested. |
| D5 | Can the implementation run in an API session? | no |  | It writes a workflow file. It needs nothing from the person. |
| D7 | Does the module state only things about itself? | yes |  | The tests say in their code whether they ask for the real modules; package `named` reads it. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | The new check of the development branch, with its words. | A check of its own for main. | Both lines join later. If no: main waits for that join. |
| CH2 | Windows stays in the check. | A workflow of its own. | It ends about a minute after Linux. If no: see the first later piece. |
| CH3 | Each test with real programs runs on Linux once, with them. | A second run without them. | The rule "no test runs twice". If no: `parts` gives them to both. |

### Later pieces

| ID | Piece | Gain | What stands in the way |
| --- | --- | --- | --- |
| L1 | Windows as a workflow of its own | About one minute for each merge | A red one must then reach you in another way, such as a comment on the issue. |
| L2 | A change of texts alone runs no test | About 5 minutes for such a change | Tests read more texts than it seems: `TestTodaysTree` reads each file, and `TestCases` fails without the chapters. |
| L3 | The same files are not tested again at the merge | About 5 minutes where nothing else came in | It counts the result of an earlier run. It also needs a mark that nobody can forge. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: the check of the development branch comes to main first, and nothing else with it.

## Implementation

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? |  |  | Open: it has not run on GitHub yet. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### After the merge, for the agent

Start the workflow `check` by hand once on main. The merges of the flow tool start no run there, so the caches of main would stay empty. Each new
branch would then install the browser again, and a machine on Windows could come close to its 14 minutes.

Bottom line: built on the branch, and not yet run on GitHub.
