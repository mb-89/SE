# What is begun, not finished, and in no open issue

**Bottom line.** All 97 entries have an answer. 17 work now, and 6 went, for nobody needs them. 10 went with the code that wrote issues on GitHub, and
18 are answered by the words about what SE no longer has. 31 stay with their reason, and 15 wait for one decision that is not built. The
count was 97 and is now 50: four of the 18 stay on the list, with new words.

Everything stands on the branch `provisional/unfinished`. Decision 1 is one commit, and decision 2 has four, each with that name. A no takes back only those, the newest first.

| Answer | Entries | Built in |
|---|---|---|
| Works now | 17 | "Wires" |
| Went, nobody would notice | 6 | "Gone, 6 begun things" |
| Question 1: the door to GitHub | 10 | "Decision 1" |
| Question 2: the words of what SE no longer has | 18 | "Decision 2" |
| Question 3: the words of what the flow tool does now | 15 | not built |
| Stays, with its reason | 31 | |

## The three questions

| | Question | Provisional answer | What a no means |
|---|---|---|---|
| 1 | Does SE itself write issues on GitHub? | No, the flow tool does. 730 lines went. SE still reads your yes to a release there. | The commit goes back, and an issue names who uses the code. |
| 2 | Do the stories and requirements lose the benchmark, named values, the change request CR-4 and `se tool undo`? | Yes. Each changed sentence stands below, before and after. | The commit goes back. The features are taken back as `gone.md` says; `se tool undo` was never built. |
| 3 | Do the requirements of the flow name what the flow tool does? | Yes, but as a piece of its own, after #2962 and #2985. | SE needs a dispatcher of its own again. |

## Each changed sentence of question 2

Only sentences about a feature that is gone changed. Two hold a choice, marked with *. Four entries stay on the list: C11 and Q1 have no test, and two
lines of story 3.2 wait for #2527 and #2528.

- C11.b: the sentence loses its link to F63. Whether SE should store derivations at all stays open.
- **A late idea is weaker kept than before.** The change request was a file in Git, which stayed and which all could read. A note is private and
  outside Git, and is deleted once somebody says what became of it (F54.b). So an idea that waits longer than the next gate becomes an issue. SE
  does not make that issue: you or the flow tool does. Until the gate, only you see the idea. The story, F37, UC11, the answer to `se change` and
  the texts of chapters 6 and 7 all say this now.
- Q1: it was proven by benchmark runs over a build and a few changes. Now the overhaul looks at the sessions, and compares with a plain agent by one
  number only: the time of a small task, which `se bench --agent` measures. It costs tokens, so somebody has to start it. Nothing compares
  the quality or the effort with a plain agent any more.
- UC11 and F37: the "delta review" stays in the text. It went in part, and nobody asked for its words yet.

| Subject | Where | Before | After |
|---|---|---|---|
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | Records it as a change request at once; the current work goes on | Keeps it as a note at once; the current work goes on |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: the agent places it in chapter 3 and records it as CR-4 at once; the step in work goes on | # expect: the agent keeps it as a note at once; the step in work goes on |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: the cockpit's process view shows CR-4 at chapter 3 | # expect: the open notes show the idea |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | Recording a change request is plain words; the agent writes the CR. There is no `se idea`: an idea for later is a note. A note is | Naming an idea is plain words; the agent writes the note. There is no `se idea`: an idea for later is a note. A note is |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: the agent writes CR-4 into chapter 3, the earliest chapter it touches | # expect: the agent writes the idea into chapter 3, the earliest chapter it touches |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: CR-4 waits; the cockpit's process view shows it at chapter 3 until the next gate | # expect: the idea waits as an open note until the next gate |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: CR-4 at chapter 3; each step and item it makes suspect is marked out of date, from the trace | # expect: chapter 3 has the change; each step and item it makes suspect is marked out of date, from the trace |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | cockpit: open the trace, filter "iteration: 2 and downstream: CR-4" | cockpit: open the trace, filter "iteration: 2 and downstream: F3" |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: only the items that changed in iteration 2 and lie downstream of CR-4 | # expect: only the items that changed in iteration 2 and lie downstream of F3, which the idea changed |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | # expect: proposes the step in work again, with CR-4 in | # expect: proposes the step in work again, with the idea in |
| CR-4 | `use-cases/UC11-feed-forward-a-late-idea.md` | the change request stays, closed or open. | its note is closed with the reason, or it becomes an issue. |
| CR-4 | `requirements/F37.md` | text: record it as a change request at once, without stopping the current work. | text: keep it as a note at once, without stopping the current work. |
| CR-4 | `requirements/F37.md` | text: a dropped or deferred idea keeps its change request, closed or open. | text: an idea that waits longer than the next gate becomes an issue, for its note is private and is deleted (F54.b). The note of a dropped idea is closed, and the log keeps the reason. |
| CR-4 | `requirements/F37.md` | pass: 'Test: a dropped idea''s request is closed, not deleted' | pass: 'Test: the note of a dropped idea is closed, and the log keeps the reason' |
| CR-4 | `stories/story-03.2-feed-forward-a-late-idea.md` | and a gate does not pass while a note has no disposition. | and a gate does not pass while a note has no disposition. An idea that waits longer becomes an issue, which all can read. |
| CR-4 | the answer to `se change` | make an issue of the late idea, and say in it which requirement or chapter it touches | se note <text> keeps the late idea; make an issue of it when it waits longer than the next gate |
| CR-4 | `ch6.cue` (guidance of chapter 6) | a gap is a change request. | A gap is a late idea: a note, and an issue when it waits (story 3.2). |
| CR-4 | `ch6.cue` | The change requests from the read | The gaps from the read, as notes or issues |
| CR-4 | `ch7.cue` (guidance of chapter 7) | a gap in an earlier chapter -> a change request (story 3.2). | a gap in an earlier chapter -> a late idea: a note, and an issue when it waits (story 3.2). |
| CR-4 | `ch7.cue` | Change requests | Gaps in earlier chapters, as notes or issues |
| CR-4 | `ch7.cue` | Chapters 3 to 6: change requests | Chapters 3 to 6: the gaps |
| CR-4 | `ch7.cue` | Change requests and feed forward (story 3.2, F37) | Late ideas and feed forward (story 3.2, F37) |
| CR-4 | `board-export/work.md`, the source of the two | the same six sentences | the same |
| CR-4 | `board-export/work.md`, chapter 7 in short | a question for the person, a change request or a parked item | a question for the person, a late idea or a parked item |
| CR-4 | `board-export/work.md` | (a change request goes back to chapter 6) | (a late idea goes back to chapter 6) |
| CR-4 | `board-export/work.md` | each spike held or failed; a failed one is a change request | each spike held or failed; a failed one is a late idea (story 3.2) |
| CR-4 | `board-export/work.md` | no test or contract changed during the work except through a change request | no test or contract changed during the work except through a late idea that was fed forward |
| Named values * | `requirements/C11.md` | text: every other value is stored as its derivation from named values (F63), never as its result. | text: every other value is stored as its derivation, never as its result. |
| Benchmark | `stories/story-09-develop-and-release-se.md` | As the developer of SE, I want to change SE, release it and measure each release against a plain agent. The goal is that I know SE gets better, not only bigger. | As the developer of SE, I want to change SE and release it. The goal is that SE gets better, not only bigger. |
| Benchmark | `stories/story-09-develop-and-release-se.md` | Runs the release suite, then asks: run the benchmark on this version? | Runs the release suite, then asks for your yes |
| Benchmark | `stories/story-09-develop-and-release-se.md` | Answer, or start the benchmark by hand at any time \| The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons | (gone) |
| Benchmark | `stories/story-09-develop-and-release-se.md` | Let it run in its own session, and read its report \| Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost | (gone) |
| Benchmark | `stories/story-09-develop-and-release-se.md` | # expect: runs the release suite, then asks "Run the benchmark on 0.4.0? [y/N]" | # expect: runs the release suite, then asks for your yes; nothing is released before it |
| Benchmark | `stories/story-09-develop-and-release-se.md` | The release is any project's release (Story 5). The question comes from the benchmark component, a dev dependency of / SE. It is installed only in a clone of SE's own repository, so a customer's project gets no question (C12). | The release is any project's release (Story 5). |
| Benchmark | `stories/story-09-develop-and-release-se.md` | The two parts of the usage: "Answer, or start the benchmark by hand at any time", and "Let it run in its own session, and read its report" | (gone) |
| Benchmark | `stories/README.md` | They change it, release it and run the benchmark, while you work on. | They change it and release it, while you work on. |
| Benchmark | `use-cases/README.md` | The link to UC13 in the list of the use cases | (gone) |
| Benchmark | `ch6/i2/packages.yaml`, `packages.md`, `verification.md` | The parts of the plan name F55, F63 and IF7 | The parts stay, without these IDs. Four of them name no requirement now |
| Benchmark | `requirements/F22.md` | Where the benchmark component is installed, the overhaul asks whether to run the benchmark (F55.a). | (gone) |
| Benchmark | `requirements/IF4.md` | retro report, benchmark ask, documentation | retro report, documentation |
| Benchmark * | `requirements/Q1.md` | Analysis of benchmark runs over a build and a few changes, at each overhaul (F22.g). | Analysis at each overhaul (F22.g): the sessions since the last one. The time of a small fixed task, with SE and with a plain agent, counts too (`se bench --agent`). |
| Benchmark | `raid/R1.md` | an overhaul's benchmark lands in the zone "clear failure" of Q1 | an overhaul judges SE to be in the zone "clear failure" of Q1 |
| Benchmark | `requirements/Q1.md` | traces: [UC13, Efficiency, I1] | traces: [UC9, Efficiency, I1] |
| Benchmark | `requirements/IF1.md` | UC12, UC13, UC14 | UC12, UC14 |
| Undo | `stories/story-15-share-for-review-and-discuss-in-a-call.md` | Undoes the last operation locally. Nothing is pushed | The agent takes the change back with Git. Nothing is pushed |
| Undo | `stories/story-15-share-for-review-and-discuss-in-a-call.md` | In a shell: `se tool undo` | In a session: my last change breaks the build: go one step back |
| Undo | `stories/story-15-share-for-review-and-discuss-in-a-call.md` | # expect: the last operation is undone locally; nothing is pushed; the undo is logged | # expect: the file is as it was before the change; nothing is pushed |
| Undo | `stories/story-15-share-for-review-and-discuss-in-a-call.md` | Undo is a side tool too (F62). It goes one step back through jj's operation log beside Git (DEC-4d). | There is no `se undo`: Git has the state before (DEC-U83). |
| Undo | `stories/README.md` | One change by hand breaks the build, and `se tool undo` goes one step back. | One change by hand breaks the build, and the agent goes one step back with Git. |
| Benchmark | `requirements/F55.md` | F55 A run only on a yes: all of it | (gone) |
| Benchmark | `requirements/IF7.md` | IF7 Benchmark suites: all of it | (gone) |
| Benchmark | `use-cases/UC13-benchmark-a-version.md` | UC13 Benchmark a version: all of it | (gone) |
| Named values | `requirements/F63.md` | F63 Named values: all of it | (gone) |
| Benchmark | `ch7/i2/packages/BM1.2.md` | serves: [F55.a, F55.b, F55.c, IF7.a, IF7.b, DEC19] | serves: [DEC19] |
| Benchmark | `requirements/IF4.md` | traces: [..., UC12, UC13, UC14, ...] | traces: [..., UC12, UC14, ...] |
| Benchmark | `ch6/i2/integration.yaml` | IT22: "the retro report, the benchmark ask, the release confirmation" | IT22: "the retro report, the release confirmation" |

Some texts stay as they are, for they are no part of the 97. They are `RULES.md` ("SE and its benchmark") and F7 ("the benchmark project"). `gone.md` lists
more: the notes artifact, moving a project to a newer SE, and the delta review. The records of chapters 4 to 7 keep the old IDs.

Two open issues rest on the change request and need a new design with a yes: #2527 and #2528. Issues #2573 and #2632 are about the benchmark, and name F55, which is gone.

## Count by group

| Group | All | Out | Wire | Stays | 1 | 2 | 3 |
|---|---|---|---|---|---|---|---|
| Door to GitHub | 10 | | | | 10 | | |
| Names of the hub | 4 | 4 | | | | | |
| Integration tests | 32 | 1 | 11 | 10 | | | 10 |
| Cases of requirements (`RF.yaml`) | 2 | | 1 | | | 1 | |
| Story 3.1 | 3 | | | 3 | | | |
| Story 3.2 | 2 | | | | | 2 | |
| Story 7 | 3 | | | 3 | | | |
| Story 9 | 8 | | | | | 8 | |
| Story 10 | 3 | | | 3 | | | |
| Story 11 | 5 | | | 1 | | | 4 |
| Story 12 | 4 | | | 4 | | | |
| Story 15 | 11 | 1 | 4 | 5 | | 1 | |
| Story 16 | 1 | | | 1 | | | |
| Faults of the contracts | 2 | | 1 | | | 1 | |
| Requirements without a test | 7 | | | 1 | | 5 | 1 |
| **All** | **97** | **6** | **17** | **31** | **10** | **18** | **15** |

## What building it showed

- **A test that stands already.** A line of the case tables names the Go tests that hold it, in `proof`. The runner leaves such a line out, so no test
  runs twice. A changed line is open again. A proof that no Go test has, that cannot fail, or that stands beside a run is an error.
- **A proof must turn red.** The review broke five lines, and the tests they named stayed green. Each now names a test that turned red with the
  fault in. Four lines have a clause that no test holds, and their notes say which: IT4, IT9, IT11 and IT32.
- **Four wires were none.** An agent may not write a tool into `se.yaml`: the guard refuses it, and the person writes the line. The design of the
  tool files (#2936) says that you can ask the agent to write it. No test here presses Bless, and the three lines of story 10 need it. The flow tool's own tests press it.
- **The count.** `debt.py` does not see the open issue of an integration test: it does not compare the requirement that the test serves. For
  30 of the 32, an open issue outside the backlog serves that requirement.

## Each entry

### Door to GitHub: decision 1

| Entry | Answer |
|---|---|
| `forge.Real.Create`, `Update`, `Comment` | Out: the flow tool writes the issues |
| `forge.Real.Blockers`, `Link`, `Unlink` | Out: the flow tool keeps the blockers |
| `forge.Real.AddLabels`, `Labels`, `NewLabel` | Out: the flow tool has the labels |
| Name `host/issues` | Out. The part that files a report of a worker calls it, in `learn/notes/report.go` and `collect.go`, and goes too. #2517 needs only the part for a gate |

Pull requests and releases (18 functions, #2490) are planned and not in the 97. With a no to writing, that issue needs a second look.

### Names of the hub

| Entry | Answer |
|---|---|
| `session/start` | Out: #2547 is closed, the flow tool starts the workers |
| `person/ask` | Out: #2551 is closed, a question to the person is an issue |
| `plan/bless` | Out: #2566 is closed. The table of the reserved acts in `guard/rung.go` and `tests/contracts/check.go` each lose a row |
| `work/send-back` | Out: #2595 is closed. A test in `hub/route_test.go` takes another name |

Each name also leaves the contracts, the examples and the lists of ports of the modules that call it. No code calls one of the four.

### Integration tests

| Entry | Answer |
|---|---|
| IT1, IT2, IT13, IT16 | Decision 3: SE has no dispatcher, no marks of 5 and 10, and no list to take from |
| IT14, IT15 | Decision 3: each issue has its own bless, and no plan is blessed as a whole |
| IT18, IT25, IT26 | Decision 3: sending back, the branch of a colleague and the issue on GitHub are the flow tool's |
| IT19 | Decision 3: streams and their sync points are blockers and milestones of the flow tool |
| IT33 | Out: Q2.v, Q2.vb, Q2.vc and Q2.vd measure the same three times |
| IT4 | Wire: `TestRaidChecks`, `TestRetroNamesTheSessionsOfOtherMachines`, and the case F22.vd for the list in the report. The clause on a session without a field report has no test |
| IT5 | Wire: `TestTraceListsWhatEachPartServes`; `TestItems`, `TestTraceOfItems` and `TestASampleProjectShowsBothBranches` hold the links from code |
| IT7 | Wire: `TestABreakingChangeIsUndone`, `TestAConflictGoesBackToTheLastGoodState` |
| IT8 | Wire: `TestUndeclaredParameterRefused`, `TestDefinitionChangeTouchesEveryUse`, `TestDefinitionChangeMakesUsesOutOfDate` |
| IT9 | Wire: `TestPushDevRefusesADerivedPage`, `TestGuardRefusesACommitOfADerivedPage`, `TestCheckpointTakesNoDerivedPage`. The part on the issue is the flow tool's. The view, the form and the schema after a changed data field have no test |
| IT10 | Wire: `TestItemFindingsPerField`, `TestRealTheLanguageServer`. The editor, `se status` and the hook name the same three faults |
| IT11 | Wire: `TestAnAgentCannotSetTheMark`, `TestAPatchMovesNoMarkOfTheBacklog`, `TestClipRemovesBranch`. The button has no test, and #2985 says that there will be none |
| IT20 | Wire: `TestOnlyThePersonAtTheTop` |
| IT32 | Wire: `TestMissingNamesBoth`, which names IT32 already. An upgrade and the list stand for the use of B; no test starts B |
| IT34 | Wire: `TestStoryCommandsAreInOneManifest`, `TestAgentRefusedEachAct`; `TestPersonActApplies`, `TestActWithProofAllowed` and `TestUnknownActorAndAct` for the act on the page |
| IT35 | Wire: `TestRealCommandsChangeNothingOutside`, which names IT35 already. It runs on the real machine only |
| IT3 | Stays: #2620, a system that the release was not tested on |
| IT12 | Stays: #2517, the notes before a gate. The part of the retro has its test |
| IT17 | Stays: #2905, the time of a run |
| IT21 | Stays: #2914, judged on recorded answers |
| IT22 | Stays: #2564 and #2575, the pages of SE. Its words on the benchmark go with decision 2 |
| IT23 | Stays: #2995, where the owner says which plain words count |
| IT27 | Stays: #2490 and #2475, what GitHub holds and the refusal without it |
| IT30 | Stays: SE knows one agent program. The second one is in the backlog; that the guidance names none is tested |
| IT31 | Stays: #2759, parts that are installed from other repositories |
| IT37 | Stays: #2516, who gave the verdict of a gate, and when |

### Cases of requirements

| Entry | Answer |
|---|---|
| F25.vb | Decision 2: the overhaul runs the benchmark |
| F34.v | Wire: `se state` names the steps, in place of `se --list` |

### Stories

| Entry | Answer |
|---|---|
| S3.1.u5.e1, e2 | Stays: #2759, `setup install cad` needs a part from another repository |
| S3.1.u5.e3 | Stays: #2899, no part brings a skill yet. The switch itself works |
| S3.2.u5.e1, S3.2.u6.e1 | Decision 2: both name the idea now, and wait for #2527 and #2528 |
| S7.u3 | Stays: #2905, the field report of a worker |
| S7.u4.e2 | Stays: #2834 reads the field reports; #3014, in the backlog, names the costliest step |
| S7.u5.e1 | Stays: #2614, an answer to the retro becomes an issue |
| S9.u2.e1, S9.u3.e1 to e4, S9.u4.e1 to e3 | Decision 2: the benchmark. S9.u2.e1 is the release alone now, with `TestReleaseNeedsAPerson`, `TestReleaseTags`, `TestReleaseStopsAtAFailedTest` and `TestNoFaultLetsAStoppedReleaseThrough` |
| S10.u4.e1, S10.u7.e1, S10.u7.e2 | Stays: a press on Bless or Send back in the page. The tests of the flow tool hold it, and no test here presses the button |
| S11.u1.e1, S11.u1.e2, S11.u2.e1 | Decision 3: a bless of the architecture or of the whole plan |
| S11.u4.e1 | Decision 3: the marks of 5 and 10 |
| S11.u7.e1 | Stays: #2567, a green point on the progress map |
| S12.u2.e1 | Stays: #2445 and #2567, the projection against the deadline |
| S12.u3.e1 | Stays: #2526, the branch below F12. Issue #2985 decides on the button |
| S12.u5.e1, S12.u5.e2 | Stays: #2567, the progress map |
| S15.u2.e1, S15.u2.e2 | Wire: `TestADocumentGoesOutAndItsCommentsComeBack` |
| S15.u3.e1, S15.u8.e1 | Wire: two turns in the walk: a proposal, and after the yes the change and `se note done`. Only a real agent proves the words |
| S15.u4 | Out: SE does nothing in this row, so it needs no case |
| S15.u5.e1, S15.u5.e2, S15.u7.e1 | Stays: #2627, sound on Windows. The commands are built, and the owner's yes is open |
| S15.u6.e1, S15.u7.e2 | Stays: #2628, what was said becomes answers |
| S15.u9.e1 | Decision 2: the story has a sentence in plain words now, and the walk takes the change back with Git |
| S16.u7.e1 | Stays: #2936, the guard refuses the line that the agent would write |

### Faults of the contracts

| Entry | Answer |
|---|---|
| Story 9: "benchmark" reaches no name | Decision 2 |
| Story 16: the page action of the flow tool reaches no name | Wire: a page action of a tool needs no name of SE |

### Requirements without a test

| Entry | Answer |
|---|---|
| C11, F63 | Decision 2: named values |
| F55, IF7, Q1 | Decision 2: the benchmark. The goal of Q1 stays, its proof changes |
| F58 | Decision 3: the streams are the flow tool's |
| Q22 | Stays: #2799 and its parts name the size of each package. The overhaul may take their place; then Q22 needs a new measure |

## Five more, not in the 97

The count calls them "maybe", for an open issue names their file.

| Entry | Answer |
|---|---|
| `msg.Wiring.NamesOf`, `msg.Wiring.Port` | Stay: the check of the contracts calls them. They belong in the list `test-tools`, 2 lines |
| `sedoc.Registry.Code`, `sedoc.SetTrust` | Stay until #2500 is joined, which changes this file. Then they go if nothing loads code from a module of templates |
| `sedoc.Template.Accepts` | Goes after #2500: only its test calls it |

## How this was counted

- With `debt.py` and the issues of 24 December. At fe770f8cc, the size and unused-code work with the check of saved items, it gives 97.
- `provisional/dev` at 332fcf34e gives 107, for it does not hold that work yet.
