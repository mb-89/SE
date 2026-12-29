---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [F31.a, F37.c]
blocked_by: ["#3059"]
where: ["se/internal/checks/ripple.go", "se/internal/checks/ripple_test.go", "se/internal/state/"]
refs: ["whole-looks.md: the 84 looks, their places and their readings", "#2996: an agent does the look"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: SE still names after a merge what does not fit your text
design_model:
implementation_model:
estimate_min: 180
---
# A look that nobody took stays open

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** A look is a place that somebody has to read again, for its requirement changed.

**What changes for you.** SE still names after a merge what does not fit your text.

**What you decide.** Nothing now.

### For the builder

**What a look is.** When a requirement changes, SE lists each text and each test that rests on it, until somebody has read the place. Two faults make such looks disappear.

**1. After a join into main they are all gone,** read or not. In a copy of the project with 92 open looks, `se check --trace` showed none after the branch had become `main`. SE compares with the last push, and that is then `main` itself.

**2. A word for one place closes others too.** `se fits` closes all looks of a place at once. For a test it closes the looks at all tests of the same requirement: one word for one test of the call listener closed 24, and three of those did not fit.

**What it should do.**

1. `se fits` takes one place and one requirement, or one test. Every other look stays open, and the answer names each look that it closed.
2. `se fits <place> --open "<the reading that we hold for now>"` records an open look in the history, with the place, the text that it was read against, and the reading.
3. Such a look lasts after a join. `se check --trace`, the status and the cockpit name it with its reading, and it never counts as done.
4. It ends when the place changes, or when somebody says that it fits. When the text changes again, the look is an error again.
5. A push names such looks and goes on. A look that nobody read stays an error. A release stops for both.

**Then the 84 looks go back in.** They were open when `provisional/all` was joined, and the file `whole-looks.md` has each with its place and its reading:

- 28 fit, and close with the words that stand there.
- 29 are settled, 26 by a word of the person and 3 by our reading: close each with that word.
- 1 is a place where SE is behind its text, and has work of its own.
- 19 are open for the person in 7 questions, and are recorded as open.
- 7 are lines of plans and old designs that an answer overtook: ST1.4, PS3.4, AB3.1, WQ5.5, IN1.5, SP7 and PS3.8. Change these lines; by answer q11 the design follows the requirement.

**And eight more, which no list shows after the merge.** SE names eight requirements whose tests were written for another text: F4, F15, F37, F60, Q9, Q12, Q17 and Q20. In most of them only sentences were cut in another way; F15 and Q12 changed by a decision. No test is red for it. Read the tests of each against the text of today.

Outcome: a look stays until somebody took it, also after a join, and a word closes only its own.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Open looks stay. |
| O2 | Which checks show it is done? | yes |  | F37.c: a branch with three open looks is joined into main; all three are still named. A word for one of three tests of a requirement leaves two open. F31.a: the answer of `se fits` names each look that it closed. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: it changes what SE compares with. |

Bottom line: no difference between your text and the work goes unseen.
