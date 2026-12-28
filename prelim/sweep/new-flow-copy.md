---
template: work-item
template_version: 2
kind: defect
element: Cockpit
serves: [F56.c, F56.f]
blocked_by: ["#3029"]
where: [".flow/flow.html"]
refs: ["mb-89/se-flow: commits f0cd592 and 40989ad", "#3029: brings 7791d3b, the version before; its branch provisional/flow-7791d3b is the pattern of the build", "#2516: its OP5, the line on steps", "#3035: SE without a copy of the tool"]
corrects:
inherited:
guidance: [work agent]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: work goes in only by the yes that the person gave to that very commit; else the issue asks them again
design_model:
implementation_model:
estimate_min: 15
---
# FLOW6 Your yes counts only for the work you were asked about

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Card |  | First version |

## Overview

**What it is.** A repair of the tool that merges what you said yes to. Today an agent could slip other work in under your yes, or write a yes in the tool's name.

**What changes for you.**

- Your yes to a result holds for the exact version that was handed in to you. Work that came later asks you again.
- A yes that only claims to be the tool's lets nothing in: the issue waits for you.
- On a usual day you notice nothing. An agent with your GitHub sign-in can still look like you.

**What you decide.** Your yes lets an agent bring the repair in; a second yes, to the result, merges it. Nothing else to decide.

Outcome: work goes into SE only by a yes that the person, or the tool's own rule, gave to that very commit.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Bring SE's copy of the flow tool to the version that ties a yes to its commit." |
| O2 | Which checks show it is done? | yes |  | `.flow/flow.html` is byte for byte the build of the named commit. The tests of se-flow hold the rules: no other comment, no later change and no repeated text brings unseen work in under a yes (F56.c, F56.f; `test/rehearsal.test.js`, `test/merge.test.js`, `test/answers.test.js`). In SE: `TestStory33LetTheFlowGoOn` passes with the recorded agent, and `TestTheStandInHoldsTheFlowTool` passes. |
| O3 | Do the run flags follow the criteria? | yes |  | API: nothing is needed from the person while it runs. Not trivial: the flow of the whole project runs on this file. |

### For the builder

- **Why now:** it is the first piece after #3029, and goes in before a yes to another result is merged. #3029 brings `7791d3b`, which has both gaps. Its text stays as it is, for the person's yes there is for that version.
- **The version:** `40989ad` of `mb-89/se-flow`, of 2026-12-28 01:38 UTC, the top of its `main` that night, or a later one. Name the one you take in the Design. `node build.js` at `40989ad` gives a file with the SHA-256 `43d4826d88bcc03565e12a2cc6e5185b718ffc6759d73456514ff32d00819b1e`. The file at <https://mb-89.github.io/se-flow/dev/> was the same that night. With a later version, read what came since and say it in the Overview.
- **What is new since `7791d3b`,** and nothing else:
  - The commit of a yes to a result is the one of the hand-in before it, or the one that GitHub's bot named since. A mark in any other comment, or in a comment that was changed later, counts for nothing (`f0cd592`). In a hand-in it still counts: an agent writes that one, so its text has to be true.
  - A yes to a result that says it is the tool's counts only from GitHub's bot, or where it names an earlier yes that counts by itself (`f0cd592`).
  - No words that the tool repeats in a comment, such as a row of an issue, bring a mark in (`40989ad`).
  - One test asks for the right move (`72f2512`).
- **What the person could see:** an issue that says "a comment says that the tool said yes to it, and the tool did not write it", or asks to look at the branch and bless once more. A yes to a design is not changed by this. The cockpit neither: it comes from se-flow's own address.
- **The way of the build** is that of #3029, and shorter. From `main` with #3029 in it, only `.flow/flow.html` changes: the settings, the agent files, the workflows and the stand-in of the story stay. `setup --write` does not run on the project. Compare the SHA-256.
- **Tried on 28 December,** in a scratch copy of `provisional/flow-7791d3b` with the file of `40989ad`: the two tests of SE in O2 pass. That was no paid run. In se-flow at `40989ad` the tests of answers, merge, claims and acts pass. Not tried: a real agent, and real GitHub.
- **#2516's line on steps** (`provisional/whose-yes`, `6c3b6e9`) comes along only if it is on se-flow's `main` by then, after its own yes. Then say so in the Overview: a chapter takes only the person's own press. If it is not there, it needs a copy of its own, before the build of #2516.
- **Why two yeses:** a change of `.flow/` always waits for the person as a result (`GUARDED` in `src/merge.js`), so one is the least. The first one, to the design, falls away only where the text says "noticed: nothing" and a second agent agrees. The person can notice this one, so it says so.
- **What stays open:** an agent that writes with the person's own sign-in looks like them, and a deleted comment is not seen (#2516).
- **#3035** removes the copy of the tool from SE. Is it in first, this issue is not needed: close it then.

Bottom line: one file changes, and a yes is worth what the person gave it for.

---
_Generated by [Claude Code](https://claude.ai/code)_
