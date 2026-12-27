---
id: LN1.5
template: work-item
template_version: 2
kind: feature
element: Learn
serves: ["F54.e"]
blocked_by: ["#2902"]
where: [se/internal/agent/agents/se.md, se/internal/learn/module.yaml, se/internal/checks/, se/internal/io/io.go, se/internal/items/ids.go, se/internal/process/module.yaml, se/internal/process/guards/shell/shell.go, se/internal/land/work.go, se/internal/land/work_test.go, se/internal/resolve/, se/internal/msg/kit/fixtures/]
refs: ["#2617 LN2.7: the retro lists the scripts", "commit d28055300: this issue in its simple form, built on the trial branch", "archive/provisional/LN1.5: the larger form, built before and taken out again", "#2902: the check of what goes to a public host"]
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: one-off scripts that made a result stand in docs/scripts/ of the project
estimate_min: 60
---

# LN1.5 Scripts committed

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-20 | Sweep |  | Moved into the template |
| v2 | 2026-12-21 | Design |  | Scratch folder and script record defined |
| v3 | 2026-12-22 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | A command commits the scripts |
| v4 | 2026-12-27 | Design | agent | Much smaller: the agent commits scripts |
| v5 | 2026-12-27 | Fix | | The opening is written anew. |
| v6 | 2026-12-27 | Build | agent | Built ahead of the yes, on a branch of its own. |

## Overview

**What it is.** Agents often write a small script to get a result, such as a count. It was lost with the chat. Now both stay in the project, for a later check.

**What changes for you.**

- Each project gets a folder of such files. Nothing clears it yet: sorting them at a retro, SE's look back, is a parked issue.
- An agent can forget a script: it is lost, and nothing tells you.
- Not yet: the check for private words before a public push. Until then scripts go out like other files.

**What you decide.** It is built and waits for that check. Then your yes puts it in and closes this issue. Nothing else to decide.

Outcome: a script that made a result stands in the repository beside its output, until a retro decides about it.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Keep a script that made a result, with its output, in one known place." |
| O2 | Which checks show it is done? | yes |  | F54.e: `TestPushTakesTheScripts`: `se push` takes a committed script and its output, and names one that is not committed. F54.e: a script in `docs/scripts/` that breaks a rule for code or prose stops no push. F54.e: each remedy of the shell rules names `.se/scratch/`, and a test compares it with the one constant. |
| O3 | Do the run flags follow the criteria? | yes |  | API in both phases: OP1 is settled by F54.e and F22.i. Not trivial: agents get a new habit, and a new folder comes into each project. |

Bottom line: the agent commits a script that made a result, like any other file, and the retro asks you about it.

## Design

**What is built.** `d28055300` on the trial branch has the simple form. It takes the larger form out, which `main` never had. So the build writes the few parts below into `main`, with the words of the trial branch, but for one line that is marked as new. I ran no test of it on `main`.

**The two folders.** `ScratchDir = ".se/scratch/"` and `ScriptsDir = "docs/scripts/"` stand in `se/internal/io/io.go`. The manifest of Learn owns the first as a local path, so Git ignores it. Its help has the entry `scratch`, which says what each folder is for.

**What the agent is told.** One line in `se/internal/agent/agents/se.md`: "A one-off script that made a result goes, with its output, into `docs/scripts/<branch>/`: `count.py`, and its small output `count.txt` beside it." In a project of the flow tool it also names them in F9 of the field report. New here, for q47: "A recording of a test does not go there."

**The remedies.** `FileRoute` in `se/internal/process/guards/shell/shell.go` and the remedies in `se/internal/process/module.yaml` say "the scratch folder .se/scratch/" in place of "the session's scratch folder".

**The checks.** No rule for the project's own code, prose or items reads `docs/scripts/`. An ID in such a script is no item (`se/internal/items/ids.go`).

**The push.** `se push` names each file that is not committed, as it does today. It commits nothing by itself.

**Tests.** In `se/internal/land/work_test.go`: `TestPushTakesTheScripts`. In the package of the checks: a script in `docs/scripts/` that breaks a rule gives no finding. In the package of the shell rules: the folder in each remedy is `ScratchDir`.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The constants `ScratchDir` and `ScriptsDir` in `se/internal/io/io.go`; the local path and the help entry in the manifest of Learn; `FileRoute`. No new command and no new request. |
| D2 | Does it change a contract? | no |  | No message changes. The manifest of Learn gets one local path and one help entry. |
| D3 | Which traps could sink the implementation? | yes |  | 1) A check of the project may read an old script and stop a push: a test pushes one that breaks a rule. 2) A script can hold a private word: the check of #2902 reads it at a push to a public host, as any other file. 3) The same remedy stands in `shell.go` and several times in the manifest: a test compares them. 4) A large output: the old limit of 1 MB goes, and nothing in `main` stops a big file. The line for the agent says "a small output". |
| D4 | Will the implementation be trivial? | no |  | It changes what each agent does, and which files the checks read. |
| D5 | Can the implementation run in an API session? | yes |  | Every test runs on the fakes. |
| D7 | Does the module state only things about itself? | yes |  | Learn states its path and its help entry; the registry collects them. |

### For the builder

- CH1: The agent commits the script with its work. Instead of: The command `se scripts`, and `se push` that moves and commits the files, as this text said before (its CH1, CH4, CH5, CH7). Why: One way for all files. The other way took 469 lines, with checks of links, names, sizes, private words and ignored files.
- CH2: The remedies of the shell rules name `.se/scratch/`. Instead of: Leaving that to another issue. Why: An agent can only follow a folder that it knows.
- CH3: No warning when a script runs from the temp folder, as this text wanted before. Instead of: A new rule `scripts.scratch`. Why: It would warn at normal work. A script that made a result is a matter of the agent's text.
- CH4: No list `scripts.md`. The agent names the scripts in F9 of the field report, as F54.e says. Instead of: A list for each branch, which SE writes. Why: The folder is the list, and the retro reads it.
- CH5: One folder for each branch. Instead of: One for each package or chat. Why: A session works on one branch.
- CH6: The collector of notes is not used. Instead of: Calling it here. Why: It goes with #2517, for no program starts it. The commit `79363a62c` there says that this issue connects `notes/list`. Nothing here needs that request, so it stays with #2517.
- OP1: Do a one-off script and its output stay in the repository until a retro decides? Settled as yes: F54.e says already that a session commits each script that made a step's output, with that output, and F22.i that the retro decides about it. Both are requirements of the person. The price: small files in each project until the retro. Instead of: `only the script`, and the output stays on this machine; or `no`, neither stays, and F54.e and F22.i change. The answer counts for #2617 too.
- What the retro does (#2617): the person sees each script and its output once, and says what becomes of it. It becomes a tool, stays as it is, or goes. So the folder does not grow without their word. #2617 is what lets the retro ask.
- How it is today: an agent often writes a script, runs it once and uses the output. SE tells it to use "the session's scratch folder", but names no folder. The script is lost with the session, and nobody can check the result later.
- What each folder is for: `.se/scratch/` is for a script that nobody needs again. `docs/scripts/<branch>/` is for a script that made a result. The agent puts it there with its output, and commits both with the work.
- An example: an agent counts the open findings with `count.py`. The branch then has `docs/scripts/<branch>/count.py`, and `count.txt` beside it. A year later one can see where the number came from.
- What does not stay: a recording of a test. The person said that such recordings are no source and are not kept (q47).
- What SE cannot see: that an agent left a script that made a result in the scratch folder. Then it is lost, and nothing says so. The larger form would have found it, with some 470 lines of code. The trial branch took that out for the simple rule.
- Private words: SE takes none out of a script any more, as the larger form did. The check at a push to a public place does that, once #2902 is in `main`. So this issue goes in after it.
- Out of the front matter, for the tool reads neither: group LN1.
- Version v1 (2026-12-20) in full: Moved into the work item template (RUN3).
- Version v2 (2026-12-21) in full: The Design defines the scratch folder, the script record and how the field report names it.
- Version v3 (2026-12-22) in full: A command and `se push` commit the scripts, and the monitor warns when a script runs from the temp folder.
- Version v4 (2026-12-27) in full: Written anew and much smaller, as the trial branch has it: the agent commits such a script like any other file. The command `se scripts`, the work of `se push`, the list and the warning go. The one question stands at the top, for #2617 too. The answers stand as the record of 24 December (`prelim/decisions-2026-12-24.md` on the branch `claude/elegant-cerf-hx6mrg`) sums them up.
- #2617 went to the backlog with the words that its question is asked here. It is not asked any more: F54.e and F22.i settle it. So somebody has to bring #2617 back. Its newer draft reads the lists that CH4 leaves out, and asks only about scripts to promote or delete.

### Choices

None.

### Open points

None.

Bottom line: two named folders and one line for the agent; the retro does the rest.

## Implementation

**What it is.** Agents often write a small script to get a result, such as a count. It was lost with the chat. Now both stay in the project, for a later check.

**What changes for you.**

- Each project gets a folder of such files. Nothing clears it yet: sorting them at a retro, SE's look back, is a parked issue.
- An agent can forget a script: it is lost, and nothing tells you.
- Not yet: the check for private words before a public push. Until then scripts go out like other files.

**What you decide.** It is built and waits for that check. Then your yes puts it in and closes this issue. Nothing else to decide.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | No real agent has read the new line, so nobody has seen one keep a script. The parts that need no agent ran as the real program, in projects made for it: a push took a kept script and its output, Git left `.se/scratch/` out, and `se test` ran beside a kept Go script that does not list. |

**What was checked.**

- By impact, 1499 of 2511 tests in four runs: 1436 passed, 62 not run, 1 failed. The one, `TestNoStartHidesARule`, waited too long for the sentinel while two runs shared the machine. Alone it passed twice.
- Red first: the push, the rules for code and prose, the remedies, the table of the owned paths, the line for the agent, and what `se test` does with a kept script.
- The test of the push fails when a rule reads the folder: tried by taking the folder out of `Planted`.
- Not run: the JavaScript tests, Windows, a release.

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | `se/internal/testsel/` changed, which the Design does not name. `se test` treats `docs/scripts/` as no part of the project: pytest does not collect it, a Go or Jest script there counts for nothing, and keeping one makes no requirement ask for a new run. | The Design looks only at the rules for code and prose. But `se push` also runs tests: a kept `test_a.py`, or a Go script that imports a package which is gone, stopped the push. |
| DV2 | The line for the agent also says "Commit both with the work." | It is what CH1 decides, and the quoted line does not say it. |
| DV3 | The help on `scratch` leaves out what the next retro proposes. The trial branch says it there. | That is #2617, and it is not built. |
| DV4 | Four tests more than the Design names. | They hold DV1, the line for the agent and the owned path. |

**Sentences of the Design that the build shows as not quite true.**

- "The push. `se push` names each file that is not committed": it names three and counts the rest. A forgotten script can be among those that it only counts.
- "so Git ignores it", of `.se/scratch/`: in an old project this holds after the first time that SE writes something in that clone. Before that, `git add -A` would take a file there.
- "No rule for the project's own code, prose or items reads `docs/scripts/`": true. But two rules of the push still look there, and both are wanted: a file named like a handover is refused, and so is one that carries the mark of a page that SE made.
- "with the words of the trial branch, but for one line that is marked as new": "its small output" is new too.
- D3, trap 2: the check of #2902 is not there yet. Until it is, nothing looks for a private word in a script.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### For the builder

- CH7: What Jest ran in the folder is left out of the count, and Jest still runs it. Instead of: The option of Jest that leaves out paths. Why: That option takes the place of the paths that the project itself leaves out.
- CH8: SE asks Go a second time only when Go cannot list the module and the folder holds a Go file. Instead of: Always asking in the form that goes on after a fault. Why: Every other project keeps the call that it has.
- The project's own test command (`tests.command`, or the test command of a step) does what the project says. A plain `pytest` there collects a kept `test_a.py`. SE cannot change that.
- The test of a merge (`tools/merge-test.sh`, on a branch of its own) still takes a kept script for code. Where the two meet, it has to leave the folder out too.
- Before this goes in: #2902 has to be in `main`. Nothing here sends a file to a public place by itself: `se push` pushes only what is committed, and to the remote that the project has.

Bottom line: a script that made a result has its place, no rule and no test judges it there, and it waits for the check for private words.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: the tests, the small build, and what `se test` does with a kept script. Overhead: about 1500 tests by impact. Lost: the commit that the Design names was on no branch any more. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 high. DV3 high. DV4 high. CH7 medium. CH8 medium. |
| F3 | Was the autonomy right for this package? |  | Yes: every test runs on fakes, and nothing goes out. |
| F4 | What went badly, each with its moment in the log? |  | The first test of the push passed with a rule that read the folder, for its setting was read by no code. A second reader found it. |
| F5 | What took the longest, and why? |  | The tests by impact: `se.md` and the manifests are in every module. |
| F6 | Which tool did you wish for, and where does it belong? |  | None. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The Design asked which checks read the folder, and not what else a push starts. A list of what `se push` runs would have shown it. |
| F8 | Start, stop, keep, more, less. |  | Keep: a second reader who breaks the code and looks whether a test fails. |
| F9 | Anything else? |  | `d28055300` is on no branch of the repository. GitHub still gives it by its number. |

Bottom line: the simple form holds, with a part in `se test` that the Design had not seen.
