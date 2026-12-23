# Every process step as an issue

Draft for the owner. It covers all but the gates; another session changes those. Question 1 and the pages are answered.

**Bottom line.** Up to the chapter of one setting, each step is done together with you, in a session. The default is chapter 4.
After it an agent hands in, and only 11 steps wait for your bless. The rest goes in when its checks are green.
SE starts no web server and opens no browser. It makes a page as a file, and the agent shows it in the session.

Settings, the retro, notes and quick questions stay as they are. No second way is built: no button for a gate, a release, a
benchmark or the backlog.

SE still asks GitHub nothing: the flow tool merges the blessed branch, and SE reads the result from Git. The merge message gets
two lines that SE can read: `SE-Issue: <owner/name>#<number>` and `SE-Blessed: <login> <time>`.

## 1. The slider

One setting: `process.with-person`, beside `process.size`. It is the number of the last chapter whose every step is done with
you. Only you change it.

| Value | Done with you | Waits for your bless | Goes in when green |
|---|---|---|---|
| 0, never | 0 | 21 | 35 |
| **4, the default** | **32** | **11** | **13** |
| 5 | 41 | 6 | 9 |
| 6 | 52 | 2 | 2 |
| 7, always | 56 | 0 | 0 |

The full process has 60 steps, counted from the process that SE loads. Four are the packages of chapter 7 (7.1 to 7.4). They are
issues already and keep their own rules, so 56 are left.

### Which step is on which side

| | Chapters 1 to 4: with you | Chapters 5 to 7: your bless | Chapters 5 to 7: goes in when green |
|---|---|---|---|
| Kickoff | 1.0, 2.0, 3.0, 4.0 | 5.0, 6.0, 7.0 | |
| Step | 1.1 to 1.9, 2.1 to 2.3, 3.1 to 3.4, 4.1 to 4.4 | 5.1, 5.2, 5.5, 6.1, 6.7 | 5.3, 5.4, 5.6, 6.2 to 6.6, 6.8, the prose review |
| Gate preparation | 1.10, 2.4, 3.5, 4.5 | | 5.7, 6.9, 7.5 |
| Gate | 1, 2, 3, 4 | 5, 6, 7 | |
| **Together** | **32** | **11** | **13** |

- The five steps in the middle are those whose text gives you a choice.
- 5.4 asks you only to rate decisions that are made. You see the ratings at gate 5.
- The small process has no chapters. The setting does nothing there: one round of questions, then the work, as today.

### How a step runs

| | With you | After the slider |
|---|---|---|
| Where | In a session that you are in | A worker or a run, alone |
| Who starts it | You: `/se:next` names it, you say yes | The integrator |
| How | The agent asks, proposes and shows. You decide each choice. Your words go into the output at once. | The agent works it to the end |
| Your yes | For this step only. The next step begins with its own questions. | On until the next step that waits for you |
| In the cockpit | It stands there from its start, with the mark `se:with-person` | It stands there from its start |
| End | `se <step>` checks it. You bless its issue. | You bless its issue, or it goes in when green |
| A gate | A fresh agent reviews. You go through its findings in the session, then bless. | The issue comes when the reviewer says "passed" |

An agent cannot bless for you, also not when you say yes in the chat. So each step ends with one bless in the cockpit.

## 2. Pages

| | |
|---|---|
| SE makes | the page, as one file |
| The agent shows it | with what the session has: beside the chat, or as a file |
| Your answer | in the chat; for an issue, the bless there |
| SE does not | start a web server, open a browser window, or wait for a "Send" from a page |

| Design | Verdict | Why |
|---|---|---|
| #2558 Fields of a form | Keep as it is | Built. It draws fields and needs no server. |
| #2559 Returned form is read | Keep, smaller text | Built. `se form <file>` stays. The way from "Send" goes. |
| #2560 Form page | Keep, smaller text | Built. The file with **Save** and the microphone stay. "Send", `se open` and the server go. |
| #2563 Confirm on a page | Close | Built, about 1,500 lines with tests. A file cannot prove who pressed. You type a setting in the chat, and answer a retro there. |
| #2564 Cockpit frame | Keep, smaller text | Not built. The menu goes: a file has no address to link to. The test that all filters read the same stays. |
| #2570 Settings view | Close | Not built. `/se:cfg get *` shows each setting with its source, and you type the change. |
| #2572 Retro page | Keep, smaller text | The report is built, with its decisions. The keys and "Send" go: you answer in the chat. |

Three more follow:

| Design | What to do |
|---|---|
| **#2661 Pages on the real hub** | **Close it first.** It is the web server: blessed, not built. It starts by itself once you bless the result of #2662. Its rest is `new-returned-copy.txt`. |
| #2614 Decisions of the retro | Change: the agent writes your answer from the chat. Each blessed decision still becomes an issue with its own bless. |
| #2568 Process view | Change: a file that the agent shows, not a live page. It still comes last, if you want it. |

## 3. Steps and acts

| Step or act | Today, or as planned | As an issue | What falls away |
|---|---|---|---|
| Steps of chapters 1 to 4 (28, without the gates) | Files, ended with `se <step>`. | **Done with you** (section 1). **Bless:** what you decided together. | The agent's run through several steps in one go. |
| Steps of chapters 5 and 6 (18, without the gates), the kickoff of 7, its gate preparation, the prose review | The same. | **In:** the step's output. **Bless:** 5.0, 5.1, 5.2, 5.5, 6.0, 6.1, 6.7 and 7.0; the other 13 go in when green. **Back:** redo it with your words. | Little: `se <step>` still checks and commits the output. |
| Plan (6.7) | `plan/bless` in the contracts; no program answers it. | **In:** the packages and their order. **Bless:** the order; then the agent files them under a milestone. **Back:** cut or order again. | `plan/bless` |
| Packages (chapter 7) | Issues already. | No change. | `work/bless` and `work/send-back`: no program answers them. |
| Late idea | A file `docs/changes/CR-n.md`; you say "now" or "at the next gate" in the chat (#2528). | **In:** the changed chapter and what it makes suspect. **Bless:** the change. **Back:** change it, or drop it. "At the next gate" means that the gate's issue waits for it. | The line `when:` and `se change enter` (#2528); the field `decision` in #2714. |
| Remove what nothing needs | A list, and your yes in the chat (#2527). | Part of the issue that made it unneeded. **Bless:** the removal with it. **Back:** name what stays. | The question in the chat. The list stays. |
| Put a project item, such as F12, into the backlog, or take it out | You write the mark into its file; a button is planned (#2526, #2568). | **In:** the mark, your reason and all that leaves with it. **Bless:** exactly that. **Back:** it stays in the work. | `work/backlog`, `work/unbacklog` (built on the branch of #2526) and the button. |
| Release | `se release` asks y/N in a terminal; a page is planned (#2574). | **In:** the version, the notes, the check report. **Bless:** release this commit. **Back:** what to fix first. | The page (#2574). |
| Benchmark | A page asks you (#2573). SE cannot start a run yet. | **In:** the advice and the expected cost. **Bless:** the run. **Back:** not now, or other tasks. | The ask page (#2573). |
| A blessed decision of the retro | One issue for each (#2614). | As designed. | Nothing. |

## 4. What should not be an issue

- **A small question in the chat.** If it outlives the session, it becomes an open point of its issue.
- **Settings, guards and `se trust`.** They must act at once. You type them.
- **The retro.** It stays a private document. Only a blessed decision leaves it.
- **Notes.** They stay notes.
- **Acts that cannot wait.** Stop a session, take back a step, mark an issue urgent.
- **Checks and forms.** A tool judges a check. A form (#2560) only brings in answers.
- **A new project, or one without GitHub or a network.** The steps stay files there. Up to the slider they are done with you too.

## 5. The order

1. **Stop the second way.** Close #2661 first. Then change the designs in sections 2 and 6.
2. **One small issue form,** called `step`: one hand-in, one bless. It is built on `work/step-issue` of se-flow.
3. **The slider** (section 7). It needs the form.
4. **Late ideas, removals and the backlog of items.** They only change files, so the merge does the whole act.
5. **One chapter as a trial, with you.** If it is good, the other chapters follow. Open point 1 of #2516 comes first: whether SE's
   process takes over chapters 5 to 7 at all.
6. **Release, then benchmark.** The flow tool needs a new ending: check again, push the release branch, tag.

## 6. Other open designs that wait or change

**Built** means: the code is on the issue's branch and not in `main`.

| Issue | What to do |
|---|---|
| #2573 Benchmark page, #2574 release page | Wait: close both if you agree. Points 2 and 3 of #2573 go into the new issues. |
| #2526 Backlog clip | Built, with both backlog requests. Change: keep the clip, drop the requests. An agent may write the mark on an issue's branch; it counts after your bless. |
| #2527 Suspects and pruning | Built. Change only the rule for the agent: the yes to a removal is the bless of the issue. |
| #2528 Late ideas | Change: the idea is an issue. The rule for the earliest chapter stays. |
| #2714 Change request template | Wait for #2528. It would keep your decision in a second place. |
| #2617 Scripts at the retro | Change: use the decisions of the retro, not a list of its own. |
| #2512 Reserved acts | Built. Merge it, and change later: the places that it names for a bless, the backlog and a release. |
| #2593 Input bless | Change: it plans to forward `work/bless` to the flow tool later. Drop that request. The freeze stays. |
| #2962 Requirements of the flow | Change: it gets the slider and the pages too. |
| #2516 Gate verdict | Change two sentences: gates 1 to 4 are done in a session, and "from your phone" goes. |

The gate designs #2515 to #2519 belong to the other session.

## 7. What must change in the code

Nothing of it is built. se-flow is read at `main` 62bdbcf and `work/step-issue` d8195b4, SE at `work/v7.3.0`. Sizes are
estimates, without tests.

**Today no rule keeps the integrator away.** The mark `se:with-person` stops only the runner. The integrator starts a worker
session for a marked issue, and you are not in it.

| Where | Change | Size |
|---|---|---|
| SE, `se/internal/process/module.yaml` | The setting `process.with-person`: a whole number from 0 to 7, default 4 | 3 lines, and the golden lists |
| SE, `se/internal/process/steps.go` | Is a step with the person? Its `Chapter` is there already (`model.go`). | 10 lines |
| SE, `se/process/`: `model/step.cue`, `chapters/kickoff.cue`, `gates/gates.cue`, `ch4.cue` to `ch6.cue` | A field that says "the person chooses here". True for a kickoff, a gate, and 4.2, 4.4, 5.1, 5.2, 5.5, 6.1, 6.7. | 12 lines, 10 in `model.go` |
| SE, `se/process/chapters/5-8/ch6.cue`, step 6.1 | "Walk (agent with the person)" becomes "the agent drafts, the person decides at the bless" | 1 line |
| SE, `se/internal/agent/agents/se.md` | Two rules say the opposite today: "work to the end without another question", and "write the outputs of several steps in one go". Up to the slider: one step, its questions, your decisions, then the next. | 5 lines, and a trial in a real session |
| SE, `se/internal/work/state/flow.go` and `next.go` | In a project with the flow, `/se:next` names no step of SE. It must name the step that is due with the person. | 20 lines |
| SE, `se/internal/app/handin.go` on `work/gate-issue` | It writes the issue of a gate. It must write the issue of each step, at its start, with the mark, and say whether it needs a bless. | 60 lines |
| se-flow, `src/pull.js` | One more filter for each role: a `step` with the mark is given to nobody. `propose` and `round` use the same order, so the integrator starts nothing. `claim` by number still works. | 8 lines |
| se-flow, `flow.json` | The mark says "no runner takes it": add the integrator. Two moves for a `step`: made without its result, and from ready to build. The filter gets its name. The dispatcher "works no issue itself": but a step with the person, it does. | 30 lines |
| se-flow, `src/acts.js`, `src/engine.js`, `src/template/step.js` on `work/step-issue` | `new step` takes only a finished result today. It must also make the issue at the start, and set the mark. | 30 lines |
| se-flow, `src/merge.js` on `work/step-issue` | "No rule lets a step in without the person" (R2.e). The 13 steps must go in when S1 and S2 are green and no point asks you. | 12 lines |
| se-flow, `src/roles.js`, `SPEC.md` (R2.e, R3.b) | How a session starts such a step: the dispatcher names it, claims it on your yes, and works it with you. | 10 lines |
| se-flow, the page | Nothing. An issue with the mark shows "for a session or you" today. | 0 |

An issue that is no step, such as a page design, can have the mark too. The integrator still starts a session for it. To hold
these back as well, the tool must know who set the mark, for a stopped run sets it too: `markedBy` in `src/merge.js` can
tell. That is 15 more lines, and part of the same issue.

## 8. Questions for you

1. **Does every step wait for your bless?** *Answered by the owner:* "I guess that can be a slider, but especially in the design
   input, my experience is that I need to be there with every step. [...] So for the design input, so at least for the first 4
   chapters, the human needs to be at every step. Otherwise, the result is slop." See section 1.
2. **What does a project without GitHub do at a gate and at a release?** *Recommended:* you answer y in your own
   terminal, as `se release` asks today.
3. **Is your bless of a release issue the release itself?** *Recommended:* yes, for exactly the commit that you read.
   If a check fails, nothing goes out and the issue comes back.
