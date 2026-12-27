---
template: work-item
template_version: 2
kind: change
element: Checks
serves: [C13, F15.b]
blocked_by: ["#3042", "#2558", "#2511", "#3028"]
where: [.github/workflows/check.yml, .github/workflows/battery.yml, .github/workflows/windows-install.yml, flow.yaml, se/internal/checks/check.go, se/internal/testsel/golang.go]
refs: ["branch provisional/check-noop, commit 253f7fed8", "#2918: it changes the same workflows"]
corrects:
inherited:
guidance: [work agent]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: the check on GitHub is green after seconds and says nothing about the code; the full tests run only for a release
design_model:
implementation_model:
estimate_min: 30
---
# CI1.7 GitHub runs no test, and the full tests run only for a release

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-27 | Card |  | Your word of 27 December about the check on GitHub. |

## Overview

**The price, first:** after this, a merge rests on a check that is always green. That includes finished work that goes in without your yes, because you would not notice it.

Outcome: the check on GitHub passes at once and runs no test, and every test runs only for a release.

It rests on your words of 27 December: "we don't rely on ci. So GitHub shouldn run anything. Make the check in ci smaller or a noop".

What is different afterwards:

- The job `check` stays, because a merge asks for it by its name. It is empty, so its green says nothing about the code.
- Its former tests, on Linux and Windows, and the install test on Windows run on GitHub only when something is pushed to the branch `release`.
- Before that, only the tests that an agent or `se push` runs look at a change.

What you should know before a yes:

- Two changes that each pass alone can break each other on `main`. Nothing sees it before the next release.
- What should take the place of the check is `se test`, run by the worker before it hands in. SE's rules tell agents to run it, and the worker writes the result into the issue. Nothing enforces that today: the flow tool neither runs the tests nor compares the text with their result. `se push` does run the tests that a change needs, but work that goes through the flow does not pass by it.
- A fault that shows only on Windows shows only at a release.

It goes in only after these four: #3042 (SE starts a test only when it is wanted), #2558, #2511 and #3028. They still use the full check.

What is not in it: the tests that SE itself runs do not change.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | GitHub runs the tests of SE only for a release. |
| O2 | Which checks show it is done? | yes |  | A pull request gets a green `check` with no test in its log (C13). A push to `release` starts `battery.yml` with the former jobs (F15.b). `TestEachRunOfTheWorkflowsHasItsTest` passes: each test that a workflow names exists (F15.b). |
| O3 | Do the run flags follow the criteria? | yes |  | Not trivial: a green check loses its meaning. API: the change is written and needs nothing from the person but the yes. |

Bottom line: GitHub costs no time any more, and a release is the first place where every test runs.
