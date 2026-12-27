---
template: work-item
template_version: 2
kind: defect
element: Cockpit
serves: [F56.c, F56.f, F56.b]
blocked_by: []
where: [".flow/flow.html", ".claude/settings.json", ".claude/agents/dispatcher.md", "se/tests/cases/i2/story-03.3-let-the-flow-go-on.json", "se/tests/stories/"]
refs: ["mb-89/se-flow: commit 7791d3b", "branch provisional/flow-7791d3b, commit b08014e15: this issue, built", "#2593: the lock of a blessed design, F56.b", "commit e69f3aea1, the last update", "run 51555476706", "#2757, closed", "#2558, in main", "#3035: SE without a copy of the tool"]
corrects:
inherited:
guidance: [work agent]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: a yes with words that ask for no change stands; a design with a yes stays as it is until the person takes the yes back; a shaky test takes no yes away; a changed requirement brings no blessed issue back; a second agent reads each new design first; a comment on an issue that waits gets an answer; a gate can be an issue
design_model:
implementation_model:
estimate_min: 30
---
# FLOW4 SE uses the newest flow tool: a yes that was given stands

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-24 | Card |  | Written from two outputs that came back today although they had a yes. |
| v2 | 2026-12-24 | Design | session:session_01HPuFoGACUydbG39SZaoaDU | The Design chapter; the exact version is named: d1ec827. |
| v3 | 2026-12-27 | Design | agent | The commit is today's 8fb539b in place of d1ec827, for the old one knows no `new step`, and no gate can pass without it. New: what you notice with it, how this stands to #3035, and one finding: SE's test of story 3.3 needs a repair for this commit. q1, q20 and q46 are named. The answers stand as the record of 24 December (`prelim/decisions-2026-12-24.md`) sums them up. |
| v4 | 2026-12-27 | Design | agent | Newer commit 62e9cff, already built |
| v5 | 2026-12-27 | Design | agent | Short opening; choices for the builder |
| v6 | 2026-12-27 | Design | agent | Newest commit; the yes locks |
| v7 | 2026-12-27 | Build |  | Built as designed |

## Overview

**What it is.** A newer version of the tool that gives agents work, checks and merges it.

**What changes for you.**

- Your yes survives a check failing once by chance, and a remark that an agent judges harmless. The tool undoes design edits, yours too, until you take the yes back.
- Price: a second agent reads each new design, about 100,000 tokens each, at first about ten waiting ones. This can be switched off.
- Not tried with a real agent or real GitHub. Agents may use seven more tools unasked.

**What you decide.** All is built. Your yes lets an agent hand it in; a second yes, to the result, puts it in. Nothing else to decide.

Outcome: SE uses the newest tool of the flow, and a yes that you gave stands.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Bring SE's copy of the flow tool to the newest state." |
| O2 | Which checks show it is done? | yes |  | `.flow/flow.html` is byte for byte the build of the named commit. The tests of se-flow hold the rules: a yes with words that ask for no change stands (F56.c), a check that is red once takes no yes away (F56.f), and a blessed design stays as it was blessed until the person takes the yes back (F56.b, `test/frozen.test.js`). In SE: `TestStory33LetTheFlowGoOn` passes with the recorded agent, and `TestTheStandInHoldsTheFlowTool` passes. |
| O3 | Do the run flags follow the criteria? | yes |  | API: no person is needed while it runs. Not trivial: a person notices the change. |

### For the builder

**What you will notice:**

- **A yes stands.** A remark that asks for no change does not send a result back. No program can tell which remark that is: the integrator reads it and says what became of it. A check of a merge that was red by chance runs once more first. A yes that ended for a check comes back by itself when the check is green.
- **A changed requirement is told to each issue that rests on it.** A blessed one stays blessed (q18). The agent who builds it decides, and says in the result what it did.
- **A result comes to you where only a session said yes to its design.** The exception: that yes quotes words of yours that name the issue. What nobody would notice goes in without you, as today.
- **Your comment on an issue that waits gets an answer there.** It changes nothing by itself: for that you press Send back.
- **A refused act is a question to you.** When a rule or a check stops an agent, it says so and asks you. It takes no way around.
- **A second agent reads each new design** (q46). At the start it also reads the waiting designs that changed in the last two days. You may answer before it. It costs about 100,000 tokens for a design.
- **A new issue is ready at once.** It goes to the backlog only where its text says so. The design of an issue that an agent found still waits until you know of it.
- **A design with a yes stays as it is** (F56.b). From the yes on, yours or one by the rule, the tool undoes an edit of the front matter, the Overview and the Design on GitHub, yours too, and says so in a comment. Two edits right after each other can slip through: then the text no longer fits your yes, and the build is refused until you bless it again. The comment does not repeat your words; the edit history of GitHub has them. A hand-in that changes these parts is refused.
- **"Take back the yes" opens it again.** It is a button in the opened row of the issue in the cockpit, and one tap is enough. It is there while the design waits for its build, while it is built, and after you sent its result back. Does a result wait for you, then send that back first. The design then waits for you again: change it, bless it or send it back. What is built stays on its branch, and the hand-in of an agent that works on it is refused. No agent has a command for it. As with each yes, an agent that writes with your sign-in could write the same words (see #2516).

**There is no question for you.** Your yes takes the newer tool as a whole. It is built already, on a branch. After your yes a worker hands it in, and the result waits for a second yes: the tool never merges a change of `.flow/` without the person (`GUARDED` in its `src/merge.js`).

**Two things you may switch on later.** Both are off, and your yes does not switch them on:

- **`provisional`:** agents build a design before you have read it, and decide its open points themselves. You then review design, decisions and result in one look. Nothing of it goes into `main` before your yes. Today only a design that you would not notice is built without your yes.
- **`merge_test`:** nothing goes into `main` until SE's own test has passed on the combined result, on an agent's machine. Today the merge asks for GitHub's check.

**Why this issue exists.** On 24 December two results came back to you although they had your yes:

- MOD1.9 (#2757) had a yes with a remark that asked for no change. The tool sent it back to "make them".
- PG2.1 (#2558) had a yes, and a shaky test made its check red once. The tool ended the yes, and the second try was green.

Both were settled by hand on 27 December: #2558 is in `main`, and #2757 is closed. The new tool keeps it from happening again.

**How it stands to #3035.** That issue removes the copy of the tool from SE, so that each new version comes in by itself. It is in the backlog and has no design yet. This issue is the step before it.

Bottom line: SE takes over the newest flow tool, and a yes ends only for a real reason.

## Design

The version is commit `7791d3b` of `mb-89/se-flow`, of 2026-12-27 18:08 UTC. It is the top of its branch `main`. `node build.js` there gives a file with the SHA-256 `8efd69051e1f7cc68cc45e62a8bf6ec6779aeeaf63dd36434ebe3d45e6a467cb`, build `1b20e9cc35`. I built it on 2026-12-27. The file at <https://mb-89.github.io/se-flow/dev/> was the same that day, byte for byte. It holds all of `56fe1c9` and `62e9cff`, the commits that this text named before. New since `56fe1c9`: "Take back the yes", the view of the cockpit that opens with the few lines written for you, and small repairs.

**What is built.** `b08014e15` on the branch `provisional/flow-7791d3b`, from `main` 35419b6d7, with the repair of the story before it:

1. `.flow/flow.html` is the build of `7791d3b`.
2. `.claude/settings.json` has the rules that `setup` of the new tool names. More: `send_later` of the session tools, and `mcp__flow__streams`, `__words`, `__reply`, `__changed`, `__joined` and `__provisional`. Fewer: `list_triggers` and `create_trigger`.
3. `.claude/agents/dispatcher.md` has the sentence of the new tool: the dispatcher also does the steps of the process that are done with you.
4. The test of story 3.3 is repaired, see below, with a new test for its stand-in, `se/tests/stories/standin_test.go`.
5. `.mcp.json` and the four workflows stay as they are (CH2).

**The test of story 3.3.** SE plays GitHub there with a stand-in, `se/tests/stories/testdata/flow/github.js`. It needed three changes:

- The new tool asks GitHub for the folder `.flow` of the project. The stand-in did not know it, so the tool took itself for old and stopped. It answers with the file of the repository now.
- All issues had one text there, so the agent warned the person. The first ones that the tool names say what they do now.
- One expected sentence follows the tool: a round now says "It merges what the person blessed, once its check is green".

**What was tried.**

- Story 3.3 passes with the recorded agent, and so do 44 more tests of SE that read the flow tool. That cost nothing.
- Not tried: the story with a real agent and this tool. With `8fb539b`, and before the repair, 7 of its steps failed on 27 December. No such run is planned. It belongs to the tests that somebody switches on (q40).
- The tests of se-flow at this commit, all but those of the page in a browser: 1163 passed, 2 were skipped, 1 failed. The failed one expects the older wording of a message, which now names `take back` too; the message is right. The file `test/rehearsal.test.js`, which plays the page in a browser, did not run to its end.

**What you may notice beside the list above:**

- Your yes in the chat counts for a result too, when the agent writes your words on the issue (q1).
- A result that changes no file closes by itself, where its worker names the commit of `main` that has the work and Git confirms it.
- Agents are told to keep all that you read of an issue to one screen of a phone.
- A red run on main reaches you, and a red check names the tests that failed.
- A field report shows where its time went, in shares. A row of Versions has at most six words, in new issues.
- The integrator can run a round that only does the free steps and starts no work (`round --free`).
- The steps of the process up to chapter 4 can be done with you by the dispatcher.
- The cockpit is no part of this: it comes from se-flow's own address and is new already. It says "Entered by a session for you" where a session gave an answer.
- These stay off too, for no setting of SE switches them on: the tests that must fail before a build (`red_tests`), and the shared branch of `provisional`.

**What follows for other work:**

- An edit of an issue whose design has a yes has to be on GitHub before this goes in. Afterwards the tool undoes it, until you take the yes back.
- The issue "Input bless" (#2593) asked for the lock (F56.b). It comes in with this one.
- The tool warns an agent where the text for the person is hard to read: more than one screen of a phone, or a commit, a path or a long sentence in it (the setting `voice`). The second look then reads each new design first as the person.
- The gates (#2516) can go in after this one: the new tool knows a step of the process as an issue.
- The rule against your answer q18, which #2528 was to take out of se-flow, is gone there since `950f210`.
- A text for the backlog names the word `backlog` in `blocked_by` from then on.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The MCP server `flow` in `.mcp.json` runs `.flow/flow.html`, and so do the four workflows `.github/workflows/flow-*.yml`. Both stay as they are. New are the commands `words`, `reply`, `changed`, `joined`, `streams`, `provisional`, `red` and `tested`, and the option `--free` of `round`. `close` takes `--changes`: what became of the words of a yes. |
| D2 | Does it change a contract? | no |  | SE's contracts stay. The commands of the tool are defined in se-flow, in `flow.json`. |
| D3 | Which traps could sink the implementation? | yes |  | (1) `setup --write` of the new tool also rewrites `.mcp.json` and the workflows, so that they pull the tool from the network, and puts a draft into `.flow/work-model-draft.md`: the build does not run it on the project (CH2). (2) Another commit gives another file: the build compares the SHA-256. (3) The merge of this issue still runs the old tool: a shaky red check there ends its yes as before. (4) A running integrator keeps the old tool: its round tells it that main has a newer one, and the dispatcher starts a new one. (5) `main` moves before the yes: the branch takes it in, and the tests that it touches run again. (6) The label `se:provisional` is not in the repository. Nothing needs it while the setting is off; whoever switches it on makes the label first. |
| D4 | Will the implementation be trivial? | no |  | The flow of the whole project runs on this file, a test needs a repair, and you notice the change. |
| D5 | Can the implementation run in an API session? | yes |  | It needs nothing from a person. se-flow is public, so a clone needs no sign-in. |
| D7 | Does the module state only things about itself? | yes |  | No module of SE changes. The tool states its commands in its own manifest. |

### For the builder

- CH1: The build takes exactly `7791d3b`. Instead of: The newest commit on the day of the merge. Why: Your yes is for what this design describes. A later version comes with the next update, or by itself with #3035.
- CH2: SE keeps its copy of the tool for now. Its removal is an issue of its own, FLOW5 (#3035), in the backlog. Instead of: Doing only #3035, as se-flow wants it: "No project holds the tool". Why: #3035 has no design yet, and SE's own code finds a project of the flow by this file.
- CH3: The rules of `.claude/settings.json` and the file of the dispatcher change too. Instead of: Only the file of the tool. Why: Without the rules, a local agent may be stopped at a tool that its steps name.
- CH4: The proof of story 3.3 is the walk with the recorded agent. Instead of: A run with a real agent, as this text asked for before. Why: Such a run costs about 4 dollars. The recorded walk calls the real tool with the same steps, and checks each answer of it.
- "About ten": on 27 December 17 designs waited, and all had changed within two days. The rule of the tool (`judge` in its `src/design-rule.js`) picks 10 of them, this one among them; it leaves out those with `se:with-person` or `se:parked`. Each text that comes to wait adds one.
- The second reader of designs is the setting `design_look`. It is on; `off` ends it, but for a design that says that nobody notices it.
- Not tried either: this tool on the real GitHub. The stand-in plays GitHub in the tests of SE.

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: SE takes the flow tool of commit 7791d3b, which is built and tested on a branch. A yes then ends only for work that you ask for, a check that is red twice, or your own word.

## Implementation

**What it is.** The newer tool that gives agents work, checks and merges it, as you said yes to.

**What changes for you.**

- Your yes survives a check failing once by chance, and a remark that an agent judges harmless. The tool undoes design edits, yours too, until you take the yes back.
- A second agent reads each new design, about 100,000 tokens each; at first about ten. This can be switched off.
- Not tried yet: a round with a real agent on the real GitHub. Agents may use seven more tools unasked, two fewer.

**What you decide.** Your yes puts it in. If its check fails by chance, the old tool asks you again. Nothing else to decide.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | partly |  | Met: the tool starts and answers. Missing: a round with a real agent on the real GitHub. In the way: sessions get this tool only once it is in. |

### For the builder

**What was built.** The five points of the Design, in the four commits of `provisional/flow-7791d3b` up to `b08014e15`, from `main` 35419b6d7. Eight files changed. `.mcp.json` and the workflows did not.

**What was checked:**

- `.flow/flow.html` has the SHA-256 `8efd69051e1f7cc68cc45e62a8bf6ec6779aeeaf63dd36434ebe3d45e6a467cb`, as the Design names it.
- M1: `node .flow/flow.html mcp` is the command of `.mcp.json`. Started so in the built branch, it names itself `se-flow 0.1.0+1b20e9cc35`. It lists 15 tools for a worker, `reply`, `changed` and `joined` among them, and answers a call of `check`.
- `se test` on the ten test files of SE that read the flow tool: 45 passed, none failed. `TestStory33LetTheFlowGoOn` with the recorded agent and `TestTheStandInHoldsTheFlowTool` are among them. The second one fails without the repair of the stand-in.
- `se check` on the changed files: 0 findings.
- The tests of se-flow at `7791d3b`, all but those of the page in a browser: 1163 passed, 2 were skipped, 1 failed. The failed one expects the older wording of a message, which now names `take back` too; the message is right. The file `test/rehearsal.test.js`, which plays the page in a browser, did not run to its end.

**What to know after the merge:**

- The merge itself still runs the old tool: a check that is red by chance ends the yes there, as before.
- A running integrator keeps the old tool until its round tells it that `main` has a newer one. The dispatcher then starts a new one.
- The first round after it is the first one on the real GitHub. Does it fail, then a revert of the merge brings the old tool back.
- `design_look: off` ends the second reading, but for a design that says that nobody notices it.

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: The newer flow tool is built as designed, and SE's tests of it pass; its first round with a real agent comes after your yes.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Most went into the stand-in for GitHub in story 3.3, and into the text of the issue. Lost: a build of an older commit, which a newer one replaced before the yes. |
| F2 | What did you decide without a person, and how sure are you? |  | No row of Choices or Deviations. The build follows the Design: high. |
| F3 | Was the autonomy right for this package? |  | Yes. The build needed nothing from a person, and a change of `.flow/` waits for the person in any case. |
| F4 | What went badly, each with its moment in the log? |  | On the first look at story 3.3, `SE_REAL=1` started a real agent three times, for about 11 dollars. Later, the first proof of the new test of the stand-in was void: an old draft on the disk made it pass. It was written again, and fails without the repair. |
| F5 | What took the longest, and why? |  | The repair of story 3.3: the tool stopped with "There is a newer tool", and the cause was a folder that the stand-in did not know. |
| F6 | Which tool did you wish for, and where does it belong? |  | A command of SE that walks a recorded story and cannot start a paid agent. It belongs to `se test`. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | `SE_REAL=1` starts a paid agent wherever `claude` is on the path. A real agent should need a switch of its own, beside it. |
| F8 | Start, stop, keep, more, less. |  | Keep: the build before the yes, so that the text says what was tried. Stop: a design that names a commit days before it is built. |
| F9 | Anything else? |  | None. |

Bottom line: The build went by the Design; the loss was a paid run that a switch of its own would have stopped.


---
_Generated by [Claude Code](https://claude.ai/code)_
