---
template: work-item
template_version: 2
kind: change
element: Process
serves: [F57.a, F61.d, F8.c, F8.d, F7.b]
blocked_by: ["#2515", "#2516", "#2517", "#2518", "#2519", "#2712"]
where: [se/internal/process/steps.go, se/internal/process/module.yaml, "se/internal/process/ends_test.go (new)", se/internal/process/guards/line/, "se/internal/state/decided.go (new)", "se/internal/state/decided_test.go (new)", se/internal/state/checkpoint.go, se/internal/state/model.go, se/internal/state/status.go, se/internal/work/state/, "se/internal/app/handin.go (new)", "se/internal/app/handin_test.go (new)", se/internal/app/target.go, se/internal/guard/rung_test.go, se/internal/agent/agents/se.md, se/process/chapters/1-4/ch4.cue, se/process/chapters/5-8/, stories/story-03-continue-a-project.md, se/tests/cases/i2/story-03-continue-a-project.json]
refs: ["branch work/process-in-issues: the draft and the new texts of 23 December", "branch work/gate-issue: the older texts for the gates", "#2962: the requirements follow these answers", "#2987: the same slider, described a second time", "mb-89/se-flow#51: a step stands before its result", "#2516: a gate is an issue, and what it sends here", "#2518: its commit 4f2d32049 holds a part for here", "#3035: the flow tool in SE", "#2653: the kit of the tests that main does not have"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: in chapters 1 to 4 a step ends only with your yes in the chat, and you bless one issue for each chapter; in chapters 5 to 7 only a kickoff, a gate and five steps come to you
design_model:
implementation_model:
estimate_min: 240
---
# Every process step goes through an issue

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-23 | Card |  | Your word, with eight questions |
| v2 | 2026-12-23 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Handed in for your answers |
| v3 | 2026-12-24 | Design | agent | Your answers are in |
| v4 | 2026-12-27 | Design | agent | A chat yes counts at gates |
| v5 | 2026-12-27 | Fix | | The opening is written anew. |
| v6 | 2026-12-27 | Build | agent | A first part, on trial; it waits |

## Overview

**What it is.** SE leads a project through steps, in chapters. This part shall let certain steps end only with your answer. It is not ready.

**What changes for you.**

- Nothing yet: it waits on a branch of its own.
- Built there: each step of chapters 1 to 4 ends with your own words in the chat. So do each later start and end and five real choices. SE finds the words itself; the agent decides if they mean yes.
- Why it waits: after a restart of a cloud machine you would have to answer up to three times, or be sent to a terminal.

**What you decide.** Nothing yet. It comes back to you when these faults are repaired.

Outcome: each step belongs to an issue, and one rule says who ends it.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Say of each step who ends it, and in which issue." |
| O2 | Which checks show it is done? | yes |  | F8.c: each of the 60 steps has its end, and a step with you does not end without your yes. F8.d: your words, the time and the session stand in the commit of the step. F61.d: the gate lists each decision, and a yes to a step passes no gate. F7.b: SE names the next step that is done with you. F57.a: one chapter of a test project goes through issues. The tests stand in the Design. |
| O3 | Do the run flags follow the criteria? | yes |  | The design is with you: it changes how each step ends. The build needs a session, for a chapter is tried with you. Neither is trivial. |

Bottom line: you decide the first four chapters in the chat, then only real choices.

## Design

### Who ends a step

The full process has 60 steps. One setting, `process.with-person`, names the last chapter that is done with the person. It stands at 4. 0 is never, 7 is always. It is a setting of the project, in `se.yaml`.

With the setting at 4:

- 28 steps end with a yes in the chat. These are all steps of chapters 1 to 4 but the gates.
- 15 steps wait for a bless: the 7 gates, the kickoffs 5.0, 6.0 and 7.0, and the steps 5.1, 5.2, 5.5, 6.1 and 6.7.
- 13 steps end when their checks are green.
- The 4 packages 7.1 to 7.4 keep their own rules. They are issues already.

How SE decides it:

- `End` in `se/internal/process/steps.go` is the one place that decides this. The tags `asks` and `package` in the files of the chapters tell it which steps are special.
- The five steps have the tag `asks`, for the person has a real choice there: the comparison of the solutions (5.1), the trials (5.2), the parts of the program (5.5), the usage in the stories (6.1) and the work plan (6.7). 4.2 and 4.4 have it too. That counts only where a project sets the number lower than 4.
- In a project without the flow tool there are no issues. There a kickoff and those five end with a yes in the chat.
- The small process has no chapters. The setting does nothing there.

### A step with the person

This is built on the trial branch, in `3d8c72ba0` and `104e69e17`.

1. `se.md` tells the agent: one step at a time. Ask what you lack, with your proposed answers. Show the output, and name what the person decides with it. Go on only when they answer.
2. `se 1.1` alone ends nothing. The answer is "step 1.1 waits for the yes of the person", with the command that goes on.
3. The agent ends the step with the words of the person: `se 1.1 --decided "the vision" --yes "good, take it"`. It gives one pair for each decision. An empty one is refused.
4. SE writes a row into `docs/gates/decided-1.1.md`: what was decided, the words, who wrote them down, and when. The commit of the step holds that file.
5. Who wrote it down is `session:<id>`, or `terminal` when the person types `se 1.1` in a terminal of their own. That is their yes too. SE takes the time from its own clock.

What else holds:

- A yes is for this step only.
- A step whose output changed needs a new yes. The old rows stay.
- A step that ends in another way refuses such a pair: "does not end with a yes in the chat".
- When the commit fails, SE puts the file back.
- In a project of the flow, SE names no next step, for the issues lead. With the full process there is now one exception: "next, with you: 1.1 Vision, in the issue of gate-1".

A row is a yes to one step, and an agent wrote it. It passes no gate. The issue of the gate lists each row under Choices, with the words. The gate needs a yes of its own (#2516). You give it in the cockpit, or in the chat: then the agent writes it on the issue of the gate, with your words (q1, CH15).

### A step with a bless

A kickoff after chapter 4 and the five steps come to the person as an issue of their own.

- `issueOf` in `se/internal/app/handin.go` writes the text into `.se/issues/5.1.md`. The agent adds each choice that it made, with what stood against it and why.
- The hand-in is the one of a gate: `git push origin <branch>:work/5.1`, then `new step .se/issues/5.1.md` with the flow tool.
- **It does not hold the work yet.** On the trial branch the step is green as soon as `se 5.1` made its commit, and SE lets the next step begin before the bless. Only a gate waits for its bless there (`judge` in `se/internal/work/state/verdict.go`). See "Still to build", part 1.

### What stays as it is

Settings, notes and small questions in the chat are no issues. The retro is run in a session; the decisions it needs from you stand on one issue (#2572). No button is built for a gate, a release, a benchmark or the backlog.

### How it goes onto main

**Why it does not build there today.** The trial of 24 December took three commits onto main `4205a597e`: `3d8c72ba0`, `104e69e17` and `c2c753dc2`. `go vet` stopped with `internal/guard/rung_test.go:181:7: undefined: hubkit`, and no test ran. Only the third commit is at fault. Its new test uses the package `se/internal/testkit/hubkit`. That one came with real NATS in the tests (`f1da2b5f1`, #2653), which main does not have. On main the same kit is `se/internal/testkit/fakehub`, with the same `New(t, Instance)`.

**What to take:**

1. First the six issues of `blocked_by` go in, as the list of the way into main says. `handin.go` comes with #2516, and `3d8c72ba0` stands on the last commit of #2712, which stands on the other five.
2. `3d8c72ba0` and `104e69e17`: the slider.
3. **Not `c2c753dc2`.** Two sessions had built the same check, which reads the message of a commit from a file. The trial branch joined them in `3e893e9c5` and kept the one of #2516. So take these from `3e893e9c5`:
   - the additions to `se/internal/process/guards/line/record.go`: short options in one, such as `-qaF`; `git -C <folder>`; a file that the same line writes first; and `SE-Blessed` is named before the others;
   - `TestAgentWritesNoBlessInAFile` (it is in `3e893e9c5` and gone at the tip of the trial branch), with `fakehub` in place of `hubkit`, and the changed row in `record_test.go`.
4. From `4f2d32049` only `decidedThis` in `se/internal/state/decided.go`, its use in `StepCmd` in `checkpoint.go`, and `TestStepDoneNeedsTheYesToThisText`. With it, `se step done` takes no old yes for a new text. #2518 takes another part of that commit, and #2517 the third. The trial branch has a newer form of `decidedThis` (`c667b3656`). It needs `WithTrailer` in `se/internal/io`, which main does not have, so it comes later.
5. Generate the lists that follow the settings: `all-defaults-from-manifests.yaml` and `same-values.json`. Leave `manifests-built-into-se.yaml` out: `main` has it no more, for the kit makes it (`28a796bbb`).

**What I did not run.** No build and no test of these parts ran on main. A dry join without the six issues, one commit after the other, stopped in these files: `se/internal/app/target.go`, `checkpoint.go` and `model.go` in `se/internal/state/`, and the deleted `manifests-built-into-se.yaml`. The third commit adds `rung.go` and `rung_test.go`. And `handin.go`, `handin_test.go` and `review_test.go` are not on main yet.

### Still to build

1. **A step with a bless holds the next one.** SE reads the bless of 5.1 from the merge, as it does for a gate, and the next step waits for it. This holds only where the flow tool is, for else such a step ends in the chat. `BlessIn` reads the lines already. After a bless, a changed output asks again.
2. **Every step stands in an issue, from its start.** Today an issue comes only after the result, and only for a gate, a kickoff after chapter 4 and the five steps. SE writes the texts of a chapter ahead:
   - Chapters 1 to 4: one issue for the chapter, that of its gate, with `with_person: true`. Its steps are worked on the branch of that issue. No worker gets it.
   - Chapters 5 to 7: one issue for each step but the packages. `after` names the steps before it. The 13 steps that need no person have `bless: no` and go in when their checks are green.
   - The first kickoff writes those of chapter 1. The hand-in of a gate writes those of the next chapter, and they wait for its bless.
3. **The flow tool must know this form.** se-flow has it (R2.e, R3.b and R5.o of its spec, se-flow#51). SE's copy of the tool does not. The newest commit of se-flow's main has `new step`; #3029 or #3035 brings it into SE. That version must hold these three rules.
4. **One value, not two.** The flow tool has a setting of its own for the same thing, `person_chapters`, which also stands at 4. A project that sets SE's one to 0 still finds its first four chapters held back by the other (OP2).
5. **The question in the terminal goes** when the flow tool has its local mode (OP1).
6. **A trial.** One chapter 1 of a small test project, done with the person and ended by their real yes to its gate (OP3).

### The designs that this touches

The new texts of 23 December stay on the branch `work/process-in-issues`: [the draft with all steps](https://github.com/mb-89/SE/blob/work/process-in-issues/ch7/i2/research/process-in-issues.md), and a text for each design in the folder beside it. They are a source and no order: some are older than your answers of 24 December, and what is newer on an issue stays.

For each open design below, an agent puts one comment on its issue (`new --attach` of the flow tool): what holds from here, and the link to its text. The new text then comes to you through that issue itself. An agent may not replace a text that waits for you. So give none of them your yes before its new text is there.

- **#2527 Suspects and pruning:** A removal is part of the issue that made it unneeded. It goes before #2526.
- **#2526 Backlog clip:** The bless of an issue moves the mark. Your words on the backlog of 24 December go in: "in the gate review we confirm that the backlog is as we want it".
- **#2593 Input bless:** SE's own requests for a bless go.
- **#2528 Late ideas:** A late idea stays a file in `docs/changes/`, and the next gate waits for it. Its own text says so (OP6, OP7).
- **#2617 Scripts at the retro:** It uses the decisions of the retro and has no list of its own.
- **#2564 Cockpit frame:** Only the test that all filters read the same is left.
- **#2574 Release page:** It becomes the issue of a release (CH5).
- **#2573 Benchmark page:** It becomes the issue of a benchmark (OP4).
- **#2714 Change request template:** After #2528. The decision leaves the template.
- **#2568 Process view:** The last one, and only to read (OP5).

The others:

- #2563, the confirmation on a page, is closed. Nothing to do.
- The gates: #2515, #2516, #2517, #2518, #2519 and #2816 have new texts of 24 December. They take the place of the folder `gate-as-issue` on `work/gate-issue`. #2712 has one too.
- #2601 checks the code against the plan at a push. Nothing here changes it, so it need not wait for this issue.
- #2559, #2560 and #2572 have a text in that folder too. It says that SE has no web server. You brought it back for forms on 24 December: "Forms are no issues. Bring the server back in". So those three texts need a look first, and the one of #2564 too.
- One new issue is needed: SE starts an agent in one way only (`new-agent-start.txt`).
- #2987 describes the same slider as this issue. An agent closes it with a link to here. The build differs from its text in two places: the words stand in `docs/gates/` and not in the folder of the step, and `asks` is a tag and not a field.
- #2962 brings the requirements in line. It comes after this issue.

### Tests

These are written, on the trial branch:

- F8.c: `TestWhoEndsAStep`, all 60 steps for the values 0, 4 and 7, with and without the flow tool. `TestWithPerson`, the value of the project.
- F8.c: `TestAStepWithThePersonNeedsTheirYes`. No commit without the yes, and no yes where none is asked.
- F8.d: `TestTheYesStandsInTheCommitOfTheStep`, with words, time and session. A changed output needs a new yes.
- F61.d: `TestTheGateListsEachDecision`. The words stand in the text of the gate.
- F7.b: `TestAStepWithYouIsNamedInAProjectOfTheFlow`.
- F61.d, F64.c: `TestAgentWritesNoBlessInAFile`.
- `TestStepDoneNeedsTheYesToThisText`.
- Story 3: the row "Work on the first chapters with SE" and its cases S3.u10.e1 and S3.u10.e2.

To write here:

- 5.2 does not begin before the bless of 5.1.
- The texts of a chapter: one for chapter 1; for chapter 5 one for each step, with `bless: no` for 5.3, 5.4, 5.6 and 5.7 only.
- The setting at 0: step 1.1 needs only green checks, in SE and in the flow tool.
- By inspection: each open design of the list above has its comment, and #2987 is closed.

### Limits

- An agent can write a yes that the person did not say. SE cannot tell. The issue of the gate shows it with the words and the time.
- An agent that uses the GitHub sign-in of the person could press Bless. This holds for each issue of the flow today (#2516).
- The check of a commit message sees the command, the text it gets and the files it names. A message written in an editor, or a script that makes the commit, passes.
- The setting ends at 7. A later chapter 8 needs a higher number.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The setting `process.with-person`; `End` in `se/internal/process/steps.go`; the tags `asks` and `package`; the options `--decided` and `--yes` of `se <step>`; the files `docs/gates/decided-<step>.md` and `.se/issues/<id>.md`; the keys `with_person`, `after` and `bless` of the form `step`; `new step` and `new --attach` of the flow tool. |
| D2 | Does it change a contract? | no |  | No type in `contracts.cue` changes. `se <step>` gets two options, and the settings get one key. The contract of a design in the list changes with that design. |
| D3 | Which traps could sink the implementation? | yes |  | 1. Older tests of the full process end steps with no yes: they set `process.with-person: 0`, as `review_test.go` does. 2. A new tag on a step of the chapters does not put it out of date, for the hash holds the definition `#Step` alone (`DefHash`): keep it so. 3. A project in the middle of chapter 5 has no rows for chapters 1 to 4: a green step stays green, and only a new end asks. 4. Part 1 of "Still to build" could close a project that is past 5.1 with no bless: a step that ended before this version stays green. 5. On the trial branch the folder of the sentinel is `se/internal/sentinel`; on main it is `se/internal/guard`. 6. A worker builds an old text: the comment on the issue names the new one, and #2527 goes before #2526. 7. The code on `work/gate-issue` is not blessed: nothing is taken from there. |
| D4 | Will the implementation be trivial? | no |  | It changes the end of each step and the rules of the agent. |
| D5 | Can the implementation run in an API session? | no |  | The trial needs you, and it writes comments on other issues. |
| D7 | Does the module state only things about itself? | yes |  | Process says who ends a step. State writes the row. The app writes the text of the issue, and the flow tool brings it to the person. |

### For the builder

- CH1: OP1 of 23 December: a setting says who ends a step, and it stands at chapter 4. You bless 15 times in the full process, not 21. Instead of: A bless for each step, or 21 of them. Why: You, 23 December: "at least for the first 4 chapters, the human needs to be at every step. Otherwise, the result is slop." Your answer q17 of 24 December says it again: in the first four chapters the agent stops after each step.
- CH2: In chapters 1 to 4 the chapter is one issue, and its steps end in the chat. Instead of: One issue for each step there. Why: You said yes on 24 December to: "You see each step in the chat, and bless once at the end of the chapter."
- CH3: The 13 steps with no choice of yours get an issue each, and it goes in by green checks. Instead of: They come in with the next blessed issue, as the trial branch has it. Why: You, 22 December: "Every process step will go through the issues."
- CH4: OP2 of 23 December: a project without GitHub has the same issues, in the local mode of the flow tool. The y in the terminal stays only until then. Instead of: A yes in the terminal for good. Why: You, 24 December: "the mechanism and flow could be the same always and only adapters change".
- CH5: OP3 of 23 December: no second yes after the bless of a release. How a release goes out stands in #2574. Instead of: A question again after the bless. Why: You said yes on 24 December to: "one issue, one yes in the cockpit, and the tool does the rest."
- CH6: OP4 of 23 December: a gate comes to you only when its review let it pass. #2516 builds it. Instead of: Each review. Why: You said yes on 24 December to: "A gate that did not pass its review does not come to you."
- CH7: OP5 of 23 December: the live tests of the overhaul (#2906) start an agent the one common way. Instead of: A way of their own. Why: The way is my choice. You, 22 December: "Let's not use different mechanisms for different things". You, 24 December: "The overhaul starts a lot. Of agents. It's fine".
- CH8: This issue brings the code of the slider too. #2987 closes. Instead of: Two issues for one slider. Why: The code is built here, and the text there says the same.
- CH9: No folder of texts goes into `main`. The new text of a design comes through its own issue. This takes the place of the old steps 2 and 3, and of your bless with the words "take the new text". Instead of: Both folders in `main`, and a bless of an old text. Why: The texts are a day behind your answers. With one text for each issue you bless what you read.
- CH10: #2573 and #2574 keep their numbers and get a new text. Instead of: Both to the backlog, and two new issues. Why: Their open finds stay where they are.
- CH11: `c2c753dc2` stays behind. Instead of: A repair of its test. Why: #2516 brings the same check. Two would be one too many.
- CH12: The words stand in `docs/gates/`. Instead of: A file in the folder of the step. Why: SE writes no file into the output of a step.
- CH13: F15.e, F37.a, F53.a and F55.a leave `serves`. Instead of: All six as before. Why: Each belongs to its own design: #2574, #2528, #2526 and #2573.
- CH14: CH1 of 23 December is done: one issue asked the eight questions. OP6, OP7 and OP8 of that day are OP4, OP5 and OP6 now. Instead of: Asking them here again. Why: Each belongs to a design that comes to you anyway.
- CH15: Your yes in the chat counts for a gate too. The agent writes it on the issue of the gate, with your words. Instead of: Only a press on Bless in the cockpit. Why: Your answer q1: a yes in the chat counts for designs and results. It does not name gates. I read them in, for a gate is "one small issue" (q16). If a gate shall be the exception, say so with your yes.
- Version v1 (2026-12-23) in full: Your word of 22 December, with its eight questions in one place.
- Version v2 (2026-12-23) in full: Handed in for your answers, with the build behind each.
- Version v3 (2026-12-24) in full: Your answers are in, so no question is left for you here. The slider is built on the trial branch, and this issue now brings it to `main` and builds what is missing. New: what #2516 and #2518 send here, and what still stands beside the issues. Gone: the two folders of texts in `main`, and the step where you act on 11 designs by hand.
- Version v4 (2026-12-27) in full: I read your yes in the chat (q1) as counting at a gate too (CH15): the text said that only a press on Bless does. New: #3029 brings a flow tool that knows a step. The text now says early what becomes of #2987. The answers stand as the record of 24 December (`prelim/decisions-2026-12-24.md` on the branch `claude/elegant-cerf-hx6mrg`) sums them up.
- OP4: The tasks of the benchmark (OP6 of 23 December). Criticality: low. No benchmark can run before they are chosen. Each run costs money. The answers: `six small tasks` or `tasks that you name`. It is your money, and you are asked when a benchmark can run. Goes to #2573, with six small ones as the advice: two small changes, two new small projects and two changes in a foreign project. You see their names before anything runs.
- OP5: A page that shows the process (OP7 of 23 December). Criticality: low. The cockpit shows the issues. It does not know the changes in your folder that are not committed. The answers: `yes` or `no, to the backlog`. You can say it best after a chapter went through issues. Goes to #2568, as the last one and only to read.
- OP6: A sent-back result, and the issues that wait for it (OP8 of 23 December). Criticality: low. If they go back too, you lose your bless of their designs, though nothing is built on the result yet. The answers: `named and waiting` or `sent back too`. It changes a requirement. Goes to #2528, whose own OP1 asks it. The advice there: they are named and keep waiting.
- Why this issue: today an agent can write the first chapters alone, although you say there what you want.
- An example of a step with you: the agent shows you the vision. You say "good, take it". The step ends, and SE keeps your words. Later, one issue lists all your decisions, and you say yes to it once: in the cockpit or in the chat.
- What your yes to this text does: an agent brings the built part into `main` and builds the rest. You try it on one chapter of a test project. Then the result comes to you. #2987 is closed only after this yes (CH8).
- SE cannot tell whether you said a yes that the agent wrote down. So the issue of the gate shows the words, and they are to be read before the yes to the gate.

### Choices

None.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | The question in the terminal has to go (OP1 of #2516) | Criticality: low. In a project without the flow tool, SE asks in a terminal for the bless of a gate. That is a second way. | mechanism | The local mode of se-flow is on trial (`provisional/local-mode`), and its page is still missing | With the local mode, `blessHere` in `se/internal/app/handin.go` and `BlessStep` go, and the hand-in names no remote. From then on the full process needs the flow tool. If the page is not ready when this is built, the build writes one new issue for it, which waits for se-flow. |  |
| OP2 | Two settings say the same thing | Criticality: medium. `process.with-person` of SE and `person_chapters` of the flow tool can differ. | mechanism | `flow.json` and `src/steps.js` of se-flow must change: they are outside `where` | Goes to se-flow#51. SE writes `with_person: true` into each issue up to its setting, so the flow tool needs no number of its own: `person_chapters` goes. |  |
| OP3 | Nobody has seen a real bless of a gate come back (OP2 of #2516) | Criticality: medium. The tests make the merge as the flow tool does. | access | Only you can say yes to a gate | Stays in this issue: the trial of one chapter is part of the build. The worker hands in the result only after it. |  |
| OP7 | A late idea is a file in Git, and no issue | Criticality: medium. `provisional/features-back` brings `se change` back, which keeps the idea in a file. It stands beside the issues. | mechanism | `se/internal/state/change.go` is outside `where`: it is the work of #2528 | Goes to #2528. Its text keeps the file, for your answer s2 brings `se change` back. The change itself then reaches the open issues that it touches. |  |

Bottom line: the slider is built. This issue brings it over, lets each step stand in its issue, and tries it with you on one chapter.

## Implementation

**What it is.** SE leads a project through steps, in chapters. This part shall let certain steps end only with your answer. It is not ready.

**What changes for you.**

- Nothing yet: it waits on a branch of its own.
- Built there: each step of chapters 1 to 4 ends with your own words in the chat. So do each later start and end and five real choices. SE finds the words itself; the agent decides if they mean yes.
- Why it waits: after a restart of a cloud machine you would have to answer up to three times, or be sent to a terminal.

**What you decide.** Nothing yet. It comes back to you when these faults are repaired.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | A walk on the installed program with a stand-in for the agent ends a step by typed words. No real agent and no phone did. |

**What was checked.**

- 1761 tests of SE by impact, in runs of 350: 1683 passed, 75 not run (a missing program, Windows, or a run that costs money), 3 failed. Two of these were faults of this change: they are repaired, and pass. `TestNoStartHidesARule` failed at a time limit of its own and passes alone. The whole run was not repeated after the repair of four files; 49 tests around them pass.
- The walk `TestStory3EndAStepByWord` passes on the installed program, with a stand-in for the agent. The words of another session end nothing there.
- Seen red first: the way out for a text that is committed already. The other tests came together with the code.
- Three readers: one on the text, one attacker, one who played an honest person on a phone. The finds of the last one are open.
- Not run: a real agent, a phone, Windows.

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | This is a first part. Left out: an issue for each step, the list of your words in the issue of a gate, the bless of a step that holds the next one, the issues of a chapter written ahead, and the check of commit messages. | They stand on the gates (#2515 to #2519, #2712), whose texts wait for you, and on a newer flow tool (#3029, #3035). |
| DV2 | The start of chapters 5 to 7, the five steps with a real choice and all seven gates end with your words in the chat, also where the flow tool is. The Design wants a bless on an issue. | The code that writes such an issue comes with #2516. Until then a gate passed by the word of an agent alone. |
| DV3 | The word of the agent ends nothing: SE looks for your message in the record of the session. It comes with the branch of the settings by word. | The dispatcher passed it on: "No rule there may let an agent record the person's words for them." |
| DV4 | A yes holds for the text and the inputs that you saw. The Design looks only for a changed output. | A squash, a merge or a change of an earlier step brought a step in on an old yes. |
| DV5 | The words stand in `docs/gates/decided/`, a folder of their own, and a guard lets only SE write there. | A row written by hand counted. A guard protects a folder and not a part of a name. |
| DV6 | Nothing was tried with you, no other issue got a comment, and #2987 is open. | This build writes on no issue. |

**What the Design must say.** It has no yes yet, so its text is to be corrected:

- D2: "Does it change a contract? yes: the new request `step/word`. The process asks the settings module, which holds the reader of the session's record, for the words that end a step."
- "A step with the person", 2: "`se 1.1` alone ends nothing. It gives one question, and the agent ends its message with it."
- The same, 3: "The agent names the whole answer of the person: `se 1.1 --decided "the vision" --yes "good, take it"`. SE looks for it: it is the newest message that the person typed after the question for this text. The question names the text and its inputs by a short mark. It holds while the agent says something else, until the person answers, the text or an input changes, or the agent asks another question. Else the step stays open, and SE gives the reason and the one thing to do."
- The same, 4: "SE writes the person's message, not the agent's copy, and what text it was said of, into `docs/gates/decided/1.1.md`. Tokens and addresses in it are masked."
- "What else holds": "A step whose output or input changed needs a new yes. The yes alone ends a text that still holds." And "Without a record of the session, the person types `se 1.1` in a terminal of their own."
- "Who ends a step": "0 to 7. Also at 0 each kickoff, each gate and each step with a real choice ends with the person." It says "0 is never", which its own table does not hold.
- "Limits": "SE knows that the person typed it. It does not know whether it means yes. An agent that forges the record of the session and a call of a hook gets through, and so does a commit by hand with the trailer `SE-Step` until #2516 is in."

**Other sentences of the text that the build shows as not quite true.**

- "With it, `se step done` takes no old yes for a new text": the commit `4f2d32049` holds this only while no squash, merge or mixed commit comes. DV4 takes its place.
- "a green step stays green, and only a new end asks" (D3, trap 3): true, but on the trial branch the new end was a dead end. The text was committed already, so neither command took the yes. It is repaired here.
- "When the commit fails, SE puts the file back": on the disk. Git's index still has it. The yes in it is real, so it does no harm.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP8 | Ten faults of the door for steps | One leaves a person on a phone with a terminal only; six more ask them again for nothing or with a wrong reason; three let an answer to something else end a step. | mechanism | The limit for this round was three finds. | One more round on `prelim/round/2985-open-finds.md`, or a simpler door. | |

### For the builder

- A project in the middle of chapter 2: what is green stays green, and nobody is asked for it again. Only a step whose text or input changes, or whose mark a squash took, asks. SE itself has the small process, which asks for no yes.
- The branch goes in after `provisional/settings-by-word`. The parts can go alone: the slider and its repair, the join, the door for steps and its repair.
- Two rules cost the person least. The question holds after a notice, so a late answer counts. When the agent asked something else since, or answered other words of the person, SE wants the question once more: else a yes to "Shall I delete it?" would end the step.
- Two branches that both end one step conflict in `docs/gates/decided/<step>.md`. Take one side (`git checkout --ours` or `--theirs`); a joined text asks again.
- The words of the person go into the repository. A private list of the project (`private.list`) is used too.
- A project with its own process, whose steps have the tags `chapter-1` to `chapter-4`, asks for a yes from now on. The refusal names the setting.
- Story 3 has a new row. The use cases that serve it have to be looked at (`se check --trace`).

Bottom line: the rule holds against old answers; it still asks an honest person too often, so it waits.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: the cut from the trial branch, the door, two rounds of repairs. Overhead: the tests by impact, twice. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 medium: it is more than the cut that was agreed, and the person's words ask for it. DV4 high. |
| F3 | Was the autonomy right for this package? |  | Yes: nothing is in `main`, and each part can be thrown away alone. |
| F4 | What went badly, each with its moment in the log? |  | The first form took the word of the agent. A reader then found four ways around the yes, an attacker 17 more in the second form, and the last reader 10 in the third. |
| F5 | What took the longest, and why? |  | The tests: a new request touches two of three tests of SE. |
| F6 | Which tool did you wish for, and where does it belong? |  | A stand-in for the agent that types on a phone: SE has one, and it showed the whole way in 12 seconds. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | "These tests are written" in the Design: they held only the easy way. A second reader who breaks the code stops that. |
| F8 | Start, stop, keep, more, less. |  | Keep: one reader for the text, and one who attacks. |
| F9 | Anything else? |  | None. |

Bottom line: the rule is small; telling an answer from other talk is the hard part.
