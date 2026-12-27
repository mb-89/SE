---
id: LN2.12
template: work-item
kind: feature
element: Learn
serves: [F22.b, F57.h]
where: [se/internal/learn/, se/internal/checks/, se/internal/guard/, se/internal/app/sentinel.go, se/internal/process/module.yaml, se/internal/errid/ids_gen.go, se/internal/settings/testdata/, se/internal/resolve/testdata/, se/internal/items/item_test.go, se/internal/msg/contracts.cue, se/tests/cases/S7.json, ch5/i2/records.md, ch6/i2/contracts.md, ch6/i2/contracts/contracts.cue, ch7/i2/night1/]
refs: ["#2392, the old issue it ports", "#2420 finding 32, the same rule from retro #2413", "#2612 LN2.2: the retro writes into .se/retros/, done", "#2834 BAT4: keeps its report as the artifact of the run", "#2491 VC3.3: a number stands beside a full statement, done", "#2572 PG12: the answers to a retro", "commit 23b72235: this issue, built on the trial branch"]
guidance: [work agent, Go code, RULES.md]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 45
template_version: 2
---
# LN2.12 Retros stay out of version control

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-21 | Port |  | Ported from the old issue |
| v2 | 2026-12-21 | Design |  | Retros move to a local store |
| v3 | 2026-12-22 | Fix | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Requirement F22.b named first |
| v4 | 2026-12-27 | Design | agent | Only what is left; questions closed |
| v5 | 2026-12-27 | Fix | | The opening is written anew. |
| v6 | 2026-12-27 | Build | agent | Built ahead of the yes, on a branch of its own. |

## Overview

**What it is.** A retro is SE's look back at the work. You want no report of it in version control.

**What changes for you.**

- A push through SE stops at a new retro, and mostly an agent's commit does too. The name decides: your own new `retro.md` counts.
- One that a project already holds stops no push, but a release.
- A report stays only where the retro ran, with no private page. The old one leaves the files; the history not yet, that needs an issue.

**What you decide.** It is built, but untested on the live version. Your yes puts it in and closes this issue. Want a private page? Say so. Nothing else to decide.

Outcome: no retro report and no timeline is in version control, and the next retro finds the last one where retros
are kept, with no file of the repository.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Keep every retro out of version control." |
| O2 | Which checks show it is done? | yes |  | F57.h: `TestARetroReportInTheRepository`, `TestGuardRefusesACommitThatAddsAPrivateFile`, `TestIsFile`, and `git ls-files` names no retro. F22.b: `TestRetroReadsFromTheLastOne`, which is in main already. |
| O3 | Do the run flags follow the criteria? | yes |  | API: two old questions are closed by the agent, and the yes covers them (CH1, CH2). Not trivial: two new rules can stop a commit and a push. |

Bottom line: retros are out of the repository already; this closes the last three ways back in.

## Design

**In `main` already.** The retro writes to `.se/retros/`, each one in its own folder with a record `retro.yaml`. The next retro reads that record (`se/internal/learn/retro.go`). So the parts of the first design on the store, on the time of a retro and on the last retro need no build.

**What is left, built on the trial branch.** The three commits `055b5499`, `55202c14` and `42985fb1`, picked one by one. Not `900c4cc6` between them: it only joins the trial branch and brings an old flow tool. All were joined there as `23b72235`:

- `retro.IsFile` is the one rule that says which file is a retro. It is a file in `docs/retros/` or `docs/retro/`, or one named `retro.md` or `retro-<n>.md` in any folder. Nothing under `.se/` is one.
- The guard refuses a commit that adds one (`git.retro`), as it does for a handover. The remedy: `git rm --cached <file>`.
- The rule `retro.tracked`, level error, finds one that is in the repository. `se push` stops at a new one. One that stood there before is a warning.
- The report on the notes goes to `.se/retros/notes-<at>.md`.
- `ch7/i2/night1/retro.md` and the link to it in `ch7/i2/night1/manifest.md` go.

**How it goes onto main.** Picked one by one onto `main` 4205a597, they stop only at `manifests-built-into-se.yaml`. Main has deleted that file, so it stays deleted. The error number `chk-100` of the rule is taken by #2524 and #2916 too. So the build takes the next free number and generates the lists again. Take also the repair of `95d2ca5c` on old retros: one that a project holds stays a warning when it changes. That commit holds other work too, so only this part.

**Not built:** SE does not move reports that an old SE wrote into `docs/retros/`. No known project has one.

I ran no test of these parts on main.

**Tests.** `TestARetroReportInTheRepository` in `se/internal/checks`: a new retro stops a push, an old one does not. `TestGuardRefusesACommitThatAddsAPrivateFile` in `se/internal/guard`: a handover and a retro are refused, a changed old one is not. `TestIsFile` in `se/internal/learn/retro`: a table of paths. The tests of the notes report name the new path.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | `retro.IsFile`, `checks.Retros` and `checks.RetroRefusal` (as for a handover), the guard rule `git.retro`, the check rule `retro.tracked`. |
| D2 | Does it change a contract? | yes |  | The path of the notes report in `items/put` changes from `docs/retro/` to `.se/retros/` in `se/internal/msg/contracts.cue`. A new rule joins the rule list. |
| D3 | Which traps could sink the implementation? | yes |  | (1) The number of the rule is taken twice elsewhere: the next free one. (2) Generated lists (`ids_gen.go`, the settings and the golden tables) are made again and never edited by hand. (3) An old retro in a project must not stop its push: only a new one does. (4) `ch5/i2/records.md` names the old retro as text: the line is corrected in the same commits. |
| D4 | Will the implementation be trivial? | no |  | Two new rules can stop a commit and a push. |
| D5 | Can the implementation run in an API session? | yes |  | Nothing needs the person. |
| D7 | Does the module state only things about itself? | yes |  | Learn states its store and its guard rule in its manifest, and says which file is a retro. Checks states its own rule. |

### For the builder

- CH1: OP1 is closed: a retro stays on the machine, in `.se/retros/`. A run on GitHub keeps its own artifact (#2834). Instead of: A private page of your account for each retro, as this text proposed. Why: You said on 23 December of what is marked for a person: "that probably is something that we do in a session like this and not on the phone." The answer was not about the retro by name. #2572 follows it too. If you want the page, say so with your yes.
- CH2: OP2 is closed: a commit message may name an issue number, and no check reads it. Instead of: A check of commit messages. Why: You blessed #2491, and it is in main: a number may stand beside a full statement. You did not answer this for commit messages. If you want the stricter rule there, say so.
- CH3: OP3 is closed by your answer q12: the old retro goes out of the history, at a quiet time. Instead of: Leaving the history as it is, as this text proposed. Why: You decided it on 24 December.
- CH4: OP4 is closed: the notes report moves here. Instead of: An issue of its own. Why: It is one line, and it is built with the rest.
- The rule of the person: "Retros and timeline information never go into version control."
- The three gaps today: 1) The report on the notes of a retro still goes into `docs/retro/`, so into Git. 2) Nothing stops a commit that adds a retro. 3) The old retro of the first night, `ch7/i2/night1/retro.md`, is still in `main`. The reports of `se retro` itself are in `.se/retros/` already, which Git ignores.
- After the build all three are closed. A commit that adds a retro is refused, with the way out. A push stops at a new one. The person notices it only when somebody tries to commit a retro.
- The third old question is answered (q12, 24 December): the old test program of 6 MB and the old retro go out of the history, at a quiet time. This issue takes the old retro out of `main`. The history is cleaned once for both, and not here (OP5).
- Out of the front matter, for the tool reads neither: group LN2, in LN2.2, BAT4.
- Version v1 (2026-12-21) in full: Ported from the old issue #2392 and #2420 finding 32 into the work item template.
- Version v2 (2026-12-21) in full: The Design chapter: retros move to the local store .se/retros/ with their time, two checks refuse a tracked retro, and four open points go to the person.
- Version v3 (2026-12-22) in full: Serves names F22.b first, for that is what this issue is for.
- Version v4 (2026-12-27) in full: Your answer q12 is in, against the advice of this text: the old retro goes out of the history too. Most of the first design is in main through #2612. The rest is built on the trial branch. The text says only what is left. OP1 to OP4 are closed, each with its reason. The answer stands as the record of 24 December (`prelim/decisions-2026-12-24.md` on the branch `claude/elegant-cerf-hx6mrg`) sums it up.
- The private page (CH1): #2572 asks the same on GitHub today (OP4) and recommends the page. One of the two issues asks it, and the other names where.
- Git ignores `.se/retros/`. When the machine of a cloud session goes, its report goes too, and the next retro there does not find the last one. Nobody has tried it.
- No check here looks for a timeline by itself, although the Outcome names it.

### Choices

None.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP5 | The history still holds the old retro | You decided that it goes, together with the old test program of 6 MB (q12). No issue does it yet. A new history moves each branch and each clone, so it is done once for both. | design | O1 keeps this issue to files that come in. Which files go and when all is quiet belongs into one issue for both | An issue of its own for the clean-up of the history. It names the files, the quiet time and the way back. It starts after this one, so that no new retro comes in behind it. |  |

Bottom line: the built part comes into `main` with a new number, and the old retro leaves the tree. The history is cleaned once, in its own issue.

## Implementation

**What it is.** A retro is SE's look back at the work. You want no report of it in version control.

**What changes for you.**

- A push through SE stops at a new retro, and mostly an agent's commit does too. The name decides: your own new `retro.md` counts.
- One that a project already holds stops no push, but a release.
- A report stays only where the retro ran, with no private page. The old one leaves the files; the history not yet, that needs an issue.

**What you decide.** It is built, but untested on the live version. Your yes puts it in and closes this issue. Want a private page? Say so. Nothing else to decide.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | No live session has met the new guard. A second agent ran the real functions of the guard and the push on real repositories: `git add -A`, a commit from another folder and a push with a new retro are refused. |

**What was checked.**

- By impact, 1546 of 2506 tests in four runs: 1486 passed, none failed, 60 not run.
- `git ls-files` names no retro.
- Red first: a new retro that comes while an old one goes, a changed old retro at a push, and a draft that no commit takes. The other tests came with the picked commits.
- Not run: the live version, Windows, the JavaScript tests.

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | The rule keeps the number `chk-100`. | SE's own test of the numbers refuses a gap: 101 is possible only when `main` has a 100. #2524 and #2916 name 100 too and are not in `main`. Whoever comes second takes the next one. |
| DV2 | The repair on old retros comes from `da7c3b50`. | `95d2ca5c`, which the Design names, changes only a test of something else. |
| DV3 | A draft that Git does not track stops only the commit that takes it. For a handover it stays as it was: there a draft stops each commit. | Else a `retro.md` of the person, lying in the folder, stops each commit of an agent. The Overview promises only the commit that adds one. |
| DV4 | The finding names its file. | Without it, a push that took an old retro away let a new one in. This very change takes one away. |

**Sentences of the text that the build shows as not quite true.**

- "SE refuses an agent's commit ... that adds a retro" (the opening before v6), and "The guard refuses a commit that adds one": not each. The guard reads the folder before the line runs. So it does not see a retro that the same line makes, moves or takes from a stash. Nor does it see one that `.gitignore` names and `git add -f` takes, or that `git merge` and `git cherry-pick` bring. `se push` finds these; a plain `git push` does not.
- "as it does for a handover": the two differ now, see DV3.
- "The person notices it only when somebody tries to commit a retro": also at a release, for each open warning stops one, and when an agent edits a file of that name.
- "The report on the notes of a retro still goes into `docs/retro/`, so into Git": the code had the wrong path, but no program calls that part yet. So nothing went there.
- "the build takes the next free number", and `95d2ca5c`: see DV1 and DV2.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### For the builder

- CH5: An old retro that moves to another folder counts as a new one at a push. Instead of: A warning, as before. Why: The rule cannot tell a move from one that goes and one that comes. A commit in a call of its own is refused then too.
- What the guard refuses without need, as it does for a handover: `git rm --cached retro.md && git commit` in one line (in two calls it works); a commit that names another file while a retro is staged; and the commit that ends a merge which brings an old retro from the other side.
- The part that writes items may write `docs/retro/` for the process element now, which the contract refused before. The rule finds such a file at the push.
- The history is not touched (OP5).

Bottom line: a push through SE lets no new retro in, the guard stops the usual commits, and the old retro is out of the files.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: three picked commits, one conflict, three repairs. Overhead: about 1500 tests by impact. Lost: a try with another number for the rule. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 high. DV3 medium. DV4 high. CH5 medium. |
| F3 | Was the autonomy right for this package? |  | Yes: all is easy to take back, and no history changed. |
| F4 | What went badly, each with its moment in the log? |  | The repair from `da7c3b50` opened a hole that a second reader found: one retro out, another in. |
| F5 | What took the longest, and why? |  | The tests by impact: the manifests are in every module. |
| F6 | Which tool did you wish for, and where does it belong? |  | A Git for tests that has an index: "staged in one call, committed in the next" has no test. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The Design named a commit by its message and not by what it changes. A look at `git show --stat` stops that. |
| F8 | Start, stop, keep, more, less. |  | Keep: a second reader who tries to get past the guard. |
| F9 | Anything else? |  | None. |

Bottom line: the picks held; the three repairs are what the real use needs.
