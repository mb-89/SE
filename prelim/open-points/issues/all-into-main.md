---
template: work-item
template_version: 2
kind: change
element: Repository
serves: [F26.a, C13]
blocked_by: 
where: ["se/", "stories/", "use-cases/", "requirements/", "raid/", "board-export/"]
refs: ["pull request #3045: the newest flow tool", "whole-looks.md: each open look with its place", "decisions-2026-12-24.md: the 65 answers of that day, by their IDs"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: the SE that you install has all that stands below "Done without you"
design_model:
implementation_model:
estimate_min: 180
---
# provisional/all goes into main

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What you do.** First merge the newest flow tool with GitHub's own button: https://github.com/mb-89/SE/pull/3045. Then press Bless here.

**What this is.** The work of the last week stands on one branch, `provisional/all`, and not in `main`. Its pieces are the rows of "Done without you" in the cockpit. Your yes brings the whole branch into `main`.

**One yes, and not issue by issue.** On 24 December you wanted it the other way: a trial branch does not become `main` in one piece (answer t1). That was said of an earlier branch. Now it is one yes, for you want one state from which a fresh agent goes on. Each piece keeps its name in "Done without you", and a no to one takes that one out afterwards. If you want it by parts after all, send this back with one sentence.

**What is in it:** SE's process in all seven chapters, word for word from your canvas; SE's own requirements and its register, one file for each; and what the rows say.

**What is done.** The branch is joined with the newest `main`, and SE's tests of the joined state passed; the result names the run.

**What is not done.** No wide run with the real programs: named tests ran with them, and one is red, for it wants a line in a workflow of GitHub that was left out (#3030). No real agent went through all chapters, and nobody typed a yes.

### After the merge, for the agent that comes next

1. **The next session gets the new SE.** Propose the setup script of the environment anew, with the tool `update_environment`: only its line with the date changes. The person allows it in the prompt. A session that runs keeps the old SE.
2. **Join `main` into `provisional/all` once, and leave that branch where it is.** The cockpit reads "Done without you" from it.
3. **What the person said on the rows** comes first. A no is changed as the row itself says after "if no".
4. **The finished builds that waited,** each joined anew and tested: #2760, #2914, #2904, #3028, #2543, #2559, #2560, #2717. Each has a comment on what to take.
5. **The overtaken issues close,** from a session with the new SE. An issue of its own has the list.
6. **The rest, in this order:** the joined state is tested before each merge; the small faults; the looks; the guards that warn; the vision and the terms. Then chapter 8 and the walk with the person.

### Looks that are still open

A look is a place whose requirement got another text since somebody read the place. SE lists 85 as open on this branch: 28 fit, and SE cannot close them one by one; 37 are settled by a later decision; 20 are open for the person, in 8 questions, and stand in the rows SE1 and LOOKS1 of "Done without you". **After the merge SE lists none of them,** for it compares with `main`. The file `whole-looks.md` of the project names each with its place. An issue of its own repairs this.

Outcome: `main` holds what `provisional/all` holds, and the tests of the joined state are green.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | One branch goes into main. |
| O2 | Which checks show it is done? | yes |  | F26.a: no error or critical finding is open on the joined state. C13: SE itself ran each check on that state before the push, and the result names the run. |
| O3 | Do the run flags follow the criteria? | yes |  | The yes is the person's. The implementation runs in a session: it needs the real programs. Neither is trivial: the branch is large. |

Bottom line: what is built becomes the SE that everybody installs.
