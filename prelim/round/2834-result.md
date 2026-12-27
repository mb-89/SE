---
id: BAT4
template: work-item
template_version: 2
kind: feature
element: Learn
serves: [F22.b, F22.g, Q8, Q1]
blocked_by: []
where: ["mb-89/se-flow: src/commands/retro.js", "mb-89/se-flow: src/node/retro.js", "mb-89/se-flow: src/node/runner/retro.js (new)", "mb-89/se-flow: test/retro.test.js (new)", "mb-89/se-flow: test/repo-setup.test.js", "mb-89/se-flow: src/commands/index.js", "mb-89/se-flow: src/commands/run.js", "mb-89/se-flow: src/parts.js", "mb-89/se-flow: src/node/runner/workflows.js", "mb-89/se-flow: src/page/repo-setup.js", "mb-89/se-flow: src/node/runner/settings.js", "mb-89/se-flow: src/settings.js", "mb-89/se-flow: flow.json", "mb-89/se-flow: contract/flow.cue", "mb-89/se-flow: workflows/retro.yml (new)"]
refs: ["se-flow: src/node/runner/batch.js, the batch engine", "se-flow: src/node/runner/sweep.js, a batch job that can be resumed", "se-flow: src/answers.js, the reader of the person's answers", "se: se/internal/learn/retro/findings.go, the classes of the local report", "#2835: se retro starts this workflow", "#2614: makes an issue of a class of either report", "#2830, #2832, #2833: closed; the retro takes over their three questions", "se-flow: SPEC R5.ab, the command retro that counts already"]
inherited:
guidance: [work agent, the rules of se-flow in its CLAUDE.md, obs and obs-html for documents]
design_api: true
design_trivial: false
implementation_api: false
implementation_trivial: false
design_model:
implementation_model:
estimate_min: 300
---
# BAT4 The retro and overhaul as a batch workflow on GitHub

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-20 | Initial version |  | Written from the batching review |
| v2 | 2026-12-21 | Fix |  | Checks tied to their requirements |
| v3 | 2026-12-21 | Fix |  | Serves other requirements |
| v4 | 2026-12-21 | Design |  | First design |
| v5 | 2026-12-22 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Uses se-flow's engine; more counts |
| v6 | 2026-12-27 | Design | agent | Paid reading only at an overhaul |
| v7 | 2026-12-27 | Fix | | The opening is written anew. |
| v8 | 2026-12-27 | Build | agent | The free count is specified for se-flow; no code. |

## Overview

**What it is.** A free command counts how agents' work went. The part in which a model reads issues is not built.

**What changes for you.**

- Nothing yet: the count belongs into the flow tool, a program with its own repository. What it has to do is written down there word by word.
- A trial on your issues since 14 December: you answered 47 decisions of agents one by one. You sent 7 back, and commented on 7 more.

**What you decide.** Your yes sends the count to the flow tool, and an agent builds it there. No model reads anything: that waits for your answer to the one question in the Design.

Outcome: the flow tool counts from GitHub how the work went, and each overhaul lets a model read the issues in a batch.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Learn from what GitHub holds: more counts, and a reading at an overhaul." |
| O2 | Which checks show it is done? | yes |  | All tests are in `test/retro.test.js` (new) and run in memory. F22.b: three issues give three small questions, then one large one; the report has one bottom line per chapter and names every issue it left out. F22.b: five decisions, of which the person changed two, give "2 of 5" and name both. F22.g: an overhaul lists exactly the rules that no answer named. q41: a plain `retro` sends no request to a model and starts no workflow. F22.b: a design that was sent back once stands in the row of its model and kind, with the words of the person. Q1: two issues each from a batch, a run and a session give one row for each way with the mean cost, and the row of the session says that GitHub knows no cost. Q1: three merged builds, one repaired by a later issue, give "1 of 3" and name both. Q8: every input comes through the GitHub reader; a run whose disk holds a chat with a marker sends no request with that marker. F22.b, one real run: the window of the last overhaul is read again, and each finding is marked found, missed or new. |
| O3 | Do the run flags follow the criteria? | yes |  | OP1 is answered with the yes. The build needs a session, for the code is in another repository than the issue. Not trivial: a new command, a new workflow and a report the person reads. |

Bottom line: the flow tool counts for free, an overhaul reads the issues for about 3 dollars, and no chat leaves the machine.

## Design

The parts, all in se-flow:

- **The command `retro`** (`src/commands/retro.js`) is there, with the setting `by_rule`, `--days` and `--json` (rule R5.ab). Its answer gets the counts of `decisions` and `outcomes` below, as fields of their own. What it says today stays. It never asks a model.
- **The start of the reading** is `retro --overhaul`. It starts the workflow and prints the link of the run.
  It takes `--since` and `--number`, and gives up after 30 seconds. Before it
  starts, it asks `known` in `src/node/runner/sign-in.js` whether the project has a Claude sign-in. Without one it starts
  nothing and names `node .flow/flow.html setup`. With `--json` beside `--overhaul`, its last line is one JSON object: `run`, `url` and `fetch`
  (the command that downloads the report), or `cause` and `remedy`. `--get <run> --out <folder>` downloads a report,
  with `gh run download` as `fetchState` in `src/node/runner/sweep.js` does. `--compare <folder>`
  prints two lists of findings side by side, for the one real check.
- **The job `retro`** (`src/commands/run.js`, one more entry in `JOBS`). It does the work inside the workflow.
- **The work** (`src/node/runner/retro.js`, new). It has the functions `units`, `extracts`, `synthesis` and `vault`. The two counts, `decisions` and `outcomes`, stand in `src/node/retro.js` beside `count`, for both ways use them. Only `units` and `count` read GitHub.
- **The workflow** `flow-retro.yml`, made by `src/node/runner/workflows.js` like the four others.

**Inputs of the workflow.** `since`, `number`, `extract` (the model tier of step 1), `resume` and `dry_run`.
Without `since`, the window starts at the last `flow-retro` run that ended well. Without one, it is the last 30 days.

**What is read, per issue.** An issue counts when it has the package label, and it was closed or handed in inside the
window. `read` in `src/node/github.js` lists open issues only. So `units` asks for the list itself, open and closed,
changed since the start of the window, through `api` and `comments` of the door in `src/node/runner/rest.js`. Its unit
holds:

- the Deviations of the Implementation, and the Field report rows F1 to F9;
- the Choices of the Design and of the Implementation;
- the person's answers, from `records` in `src/answers.js`;
- the cost of each phase, from the `Cost:` line of each hand-in.

An issue with none of these is skipped. The report names it.

**The count of decisions.** No model takes part. A decision is a row of Choices or Deviations. The person changed it when
the newest answer to that row sends it back or carries a note. An answer the tool wrote itself does not count. Decisions
the person has not answered yet, or that went on without him, are counted apart. The report gives the count per issue
kind and lists each changed row with the person's words.

**How the work went.** No model takes part, but for one link. `outcomes` reads each hand-in of the window:

- the model: the tier that `tierOf` in `src/model.js` gives for the phase; the kind: from the front matter;
- the way: batch when its cost line says `door batch`; run when the claim is of a run (`runOf` in `src/owner.js`); else
  session;
- the cost: the sum of the cost lines of the phase; a session writes none, so its cell says "not known on GitHub";
- the end: blessed at once, sent back with the words of the answer, passed by the tool with no answer of the person,
  raised to a stronger model, merged. Merged means: the closing comment starts with "Merged into", or the issue was
  closed as completed after its build was blessed.

It gives one table by model and kind, and one by way and kind. A row with fewer than five issues says that it is too few to
compare. A build needed a fix when it was merged and opened again, or when a later issue repairs it. The later issue says so
in step 1, in `repairs`. The code counts only numbers of merged builds. The free count has no step 1. It takes the link from the field `corrects` of the later issue, as `count` does today, and from an issue that was opened again. The test for it uses both.

**Step 1, one question per issue.** The answer is JSON: the problems, each with its moment, cause, a quote from the
issue, and a proposed rule or tool; the numbers of the rules the issue followed, broke or fought; and `repairs`, the
numbers of earlier issues whose build it repairs. Such a number must stand in the text of the issue, or the answer is
wrong. The tool numbers the rules of `RULES.md` itself. The default tier is the middle one. `extract` can name the
weakest tier, to compare.

**Step 2, one question over all.** It gets all answers of step 1, the counts, `RULES.md`, and the last report from the
artifact of the last good run. It also gets the rules that no answer named. It answers with classes. Each
class has one bottom line and its findings: what, evidence, action, issues.

**The report.** The tool writes the files, not the model. `manifest.md` is the cover for obs. The chapters are:
decisions, how the work went, what went badly, what we change first, cost per phase, rules nobody touched, sources. It gives costs and never minutes, because measured times stay on the machine (F57.h). `classes.json`
holds the classes in the shape of `Class` and `Finding` in SE's `se/internal/learn/retro/findings.go`, so #2614 reads
both reports in the same way.

**When something fails.**

- The engine asks again when an answer has the wrong shape, up to `batch_rounds`.
- An issue whose answer stays wrong is left out, and the sources chapter names it.
- When more than a quarter are left out, the run fails and writes no report.
- A class with no bottom line, or an issue number that was not read, makes the answer of step 2 wrong.
- An empty window gives a report that says so. Nothing is sent.
- An issue over 60,000 tokens is cut to its field report, its deviations and the person's answers. The sources chapter
  says so.

**The run.** One retro runs at a time. The workflow may read issues, runs and files, and may write none of them. Its summary
gives the cost, the number of rounds and the command that fetches the report. With `dry_run` it writes the questions and
their size, and sends nothing.

**More tests in `test/retro.test.js`** (all F22.b): the old answer of `retro` keeps its fields; a start with no sign-in starts nothing and gives cause and remedy; a
dry run sends no request; a run that goes on with an open batch sends nothing twice and ends with a report; one bad
answer of four is named in the sources; two bad answers of four fail the run; an empty window sends nothing. In
`test/repo-setup.test.js`: a project without `flow-retro.yml` still has every file it needs.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | `run` and `batchDoor` of `src/node/runner/batch.js`; `pool` of `src/node/github.js`; `api`, `comments` and `dispatch` of the door in `src/node/runner/rest.js`; `tierOf` of `src/model.js`; `ownerOf` and `runOf` of `src/owner.js`; `records` and `ofTool` of `src/answers.js`; `known` of `src/node/runner/sign-in.js`; `workItem` of `src/template/checks.js`; the inputs of `flow-retro.yml`; `classes.json`. |
| D2 | Does it change a contract? | yes |  | It adds to se-flow's contract and changes nothing in it: the options and fields of the command `retro` in `flow.json`, and `flow-retro.yml` in `setupFiles` of `contract/flow.cue`. |
| D3 | Which traps could sink the implementation? | yes |  | 1) A fifth workflow file would turn the light of every project yellow, because `src/page/repo-setup.js` asks for each file of `WORKFLOWS`: the entry is marked optional, and the page leaves it out. 2) `PRICE` in `src/node/runner/settings.js` holds the prices of one model only: a price per tier goes in, or the cost is wrong. 3) A batch can outlive the job (330 of 360 minutes): the state is in the run's artifact, and `resume` goes on with it, as in `sweep.js`. 4) A model invents an issue number: the check refuses numbers that were not read. 5) Issue text is data: the system text says so, and no model gets a tool. 6) `tierOf` names the model that the flow asked for. A session may have used another: the table says "asked for". |
| D4 | Will the implementation be trivial? | no |  | More counts, a new workflow, two prompts and a report the person reads. |
| D5 | Can the implementation run in an API session? | no |  | The issue is in mb-89/SE and the code in mb-89/se-flow. A run may write only in its own repository; a session with both can. It needs nothing from the person, and every test runs in memory. The one real run needs a sign-in for the model, and it is the first reading that you allow with your yes. |
| D7 | Does the module state only things about itself? | yes |  | The command in `flow.json`, collected by the help of se-flow; the file name in `src/parts.js`, collected by `setup`; the setting `retro_rules`, collected by `settings`. |

### For the builder

- CH1: The code is in se-flow. Instead of: A tool of its own in SE, `tools/retro_batch.py`. Why: The batch engine, the sign-in and the reader of issues are there. SE holds only Go and asks GitHub nothing.
- CH2: The report is only the artifact of the run. Instead of: The old choice C1: a branch `retro/<n>` as well. Why: The person's rule: retros never go into version control.
- CH3: A field report is a chapter of its issue. Instead of: The old choice C2: issues with a label for field reports. Why: No such issue exists any more. The chapter F1 to F9 holds the same rows.
- CH4: The window starts at the last good run, and `since` replaces it. Instead of: The old choice C3: the last commit in `docs/retros/`. Why: No retro is in the repository any more.
- CH5: A rule counts as untouched when no answer of step 1 names it. Instead of: The old choice C4: also refusals from the chats. Why: Chats stay on the machine. The local overhaul already counts those refusals.
- CH6: A person or a session starts the run, also when it goes on with an open batch. Instead of: The old choice C5, and a run that starts itself again. Why: Nothing starts by itself (R7.g of se-flow). The summary of the run gives the command.
- CH7: The run starts only when the money of the day has room, and its cost stands in the summary of the run. Instead of: A ceiling of its own. Why: The person wants no other money ceilings. The sum of the day reads comments of issues, and a retro writes none.
- CH8: Decisions, reviews, merges and costs are counted by code. Instead of: A question to the model. Why: The rows, the answers and the cost lines are exact data. A count must be right.
- CH9: The rules come from the file that the setting `retro_rules` names, `RULES.md` by default. Instead of: A fixed path. Why: Another project has another file. Without one, the report says that no rules were read.
- CH10: The link to #2831 as a blocker goes. Instead of: Waiting for it. Why: Its engine is in se-flow and tested in `test/runner.test.js` (R7.d).
- CH12: The reading runs at an overhaul only. Instead of: At each retro, for about $0.70, as this text said before. Why: A plain retro starts no paid agent (q41).
- CH13: The counts stand in the command `retro`, for any day. Instead of: Only the paid report has them. Why: They need no model, so they cost nothing.
- CH11: The report shows no cost for a session. Instead of: An estimate from the logs of the machine. Why: Those logs stay on the machine (Q8). A guess beside real costs would mislead. The single run does the same work as a session and has a real cost.
- OP1, the detail: the yes counts for each overhaul, with no question each time, and for #2835 too: there `se retro` starts the reading. You said that a plain retro starts no paid agents, and that paid agents test SE at an overhaul without a question (q41). The reading is another use of them, so it is asked once. With a no, only the free counts are built, and #2835 shrinks to the line that names them.
- What it costs is an estimate, and nobody measured it: $0.70 for each 40 issues, and $0.70 once for the chapter on the rules. An overhaul covers three retros. With 120 issues that is 3 × 0.70 + 0.70, so about 3 dollars. One long agent run would cost $7 to $20.
- The one real run of O2 is part of the build, so a yes to OP1 pays for one reading before the result comes to you.
- Today `se retro` runs on your machine and uses no model. The flow tool counts how many designs and builds went in without your yes, and which of them you changed afterwards. Nobody reads the reports that agents write in their issues together with your answers.
- The free counts are seen with `node .flow/flow.html retro`.
- The count of changed decisions serves your rule of 22 December: when you change too many, agents decide less.
- The three ways in which agents work side by side: many issues at once at half the price (a batch), a single run on GitHub, and a session. The table shows what one issue costs in each, and how often you blessed it at once. GitHub knows no cost of a session, and the table says so.
- The count of merged builds that needed a fix names each with its fix. The old opening gave the reason: no agent reads a build before the merge now, and this number tells you whether that is right.
- The large question of step 2 also proposes for each rule that no issue touched: keep, merge or drop it.
- The workflow `flow-retro` is in the Actions tab and has no schedule. The report is a download of its run and never goes into the repository. Whoever can see the runs of the repository can download it. It holds only what the issues already say.
- What exists already: se-flow has the batch engine, the sign-in, the reader of issues and answers, and the command `retro` with its first count. The local report stays as it is. This issue adds more counts, the questions and the report.
- Who does what: this issue makes the workflow. #2835 lets `se retro` start it at an overhaul, and only then. Its text still says "at each retro" and `--start`: an agent brings it in line. It also lets `se retro` name the command for the free counts. #2614 turns a proposal into an issue. The code of this issue is one pull request in mb-89/se-flow.
- Version v1 (2026-12-20) in full: Issue written from the batching review (BAT0).
- Version v2 (2026-12-21) in full: O2 ties each check to its 6.5 verification sentence, or writes a new one.
- Version v3 (2026-12-21) in full: Serves F22.b, F22.g and Q8 in place of F22 and F25; O2 ties each test to them.
- Version v4 (2026-12-21) in full: First Design chapter: a tool of its own with its own batch client.
- Version v5 (2026-12-22) in full: The retro uses se-flow's batch engine. It counts the decisions of agents that the person changed, and shows how reviews, merges and batches went.
- Version v6 (2026-12-27) in full: The one question stands at the top. A plain retro starts no paid agent (q41), so the paid reading belongs to the overhaul alone. The counts cost nothing, and every retro shows them. The command `retro` is there since then, so it is extended and not made. The answers stand as the record of 24 December (`prelim/decisions-2026-12-24.md` on the branch `claude/elegant-cerf-hx6mrg`) sums them up.
- With a no to OP1 the real run of O2 falls away, and with it what the Outcome and D5 say of the reading: only the counts are built.
- The guess of 3 dollars assumes 120 issues. One reading has no limit of its own (CH7). An overhaul also comes when somebody asks for one or after a failed full test of a release, and each costs the same.

### Choices

None.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | Shall a model read the issues at each overhaul, without asking again? | Nobody does today. | decision | `yes` or `no`: yes costs about 3 dollars each time (a guess), and once in the build; no leaves the counts | Yes: you learn what to change first. | |

Bottom line: the command `retro` counts more, and one new workflow reads the issues in two batch steps at an overhaul; its report never enters the repository.

## Implementation

**What it is.** A free command counts how agents' work went. The part in which a model reads issues is not built.

**What changes for you.**

- Nothing yet: the count belongs into the flow tool, a program with its own repository. What it has to do is written down.
- A trial on your issues since 14 December: you answered 47 decisions of agents one by one. You sent 7 back, and commented on 7 more.

**What you decide.** Your yes sends the count to the flow tool, and an agent builds it there. No model reads anything: that waits for your answer to the one question in the Design.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | There is no code yet. |

**What was checked.**

- All files that the Design names are in mb-89/se-flow. In SE there is nothing to build; #2835 lets `se retro` name the command.
- A trial script, which is in no repository, counted on 488 real issues with 2128 comments. It only read.
- The request for se-flow stands in `prelim/round/2834-for-se-flow.md` on this branch: the rules, the form of `--json` and ten tests.
- No model ran, and no key was used.

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | No code: a request to se-flow in its place. | The code is not in this repository, and this build may write only here. |
| DV2 | "Sent back" and "commented" count apart, and one answer that sent back is enough. | A note is often a yes with a word more. And the newest answer hides 7 of the 14 rows, for a later round blessed them. |
| DV3 | A choice under "For the builder" counts too. | 137 choices in 22 issues stand there now. A count of rows alone goes to zero. |
| DV4 | What a session entered for the person stands apart. | 40 of the 61 whole issues that were sent back came that way. |

**Sentences of the text that the trial shows as not quite true.**

- "A decision is a row of Choices or Deviations": see DV3.
- "when the newest answer to that row sends it back or carries a note": see DV2.
- "It takes the link from the field `corrects` of the later issue, as `count` does today": it finds nothing. Two issues fill the field, with ids such as `CK6.1` and not with a number. So "0 builds needed a fix" would be no good news. The request reads the ids too, and says how many issues use the field.
- "passed by the tool with no answer of the person": the integrator passed 148 designs, a third way.
- The Overview says that the command counts your changes. What is in SE today counts only what the tool passed by itself: 0 in the last 14 days.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP2 | The count needs an issue in se-flow | An issue here cannot build it. | mechanism | This build files no issue and writes in no other repository. | Its text is the request on this branch. SE takes a newer copy of the tool afterwards. | |

### For the builder

- The free count needs no answer to OP1. It can go first.
- Agents should fill `corrects` when they repair a build. Until then the count of repaired builds stays at zero.

Bottom line: the count is worked out and tried on real issues; its code belongs into se-flow.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: a trial on real issues, and the request. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 high. DV3 high. DV4 medium. |
| F3 | Was the autonomy right for this package? |  | Yes: nothing changes yet. |
| F4 | What went badly, each with its moment in the log? |  | None. |
| F5 | What took the longest, and why? |  | The odd forms of old comments. |
| F6 | Which tool did you wish for, and where does it belong? |  | None. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The Design describes data that nobody had looked at. A trial on the real issues stops that. |
| F8 | Start, stop, keep, more, less. |  | Start: a look at the real data before a count is designed. |
| F9 | Anything else? |  | An issue whose code is in another repository belongs there. |

Bottom line: four rules of the count were wrong for the real issues, and are repaired before any code.
