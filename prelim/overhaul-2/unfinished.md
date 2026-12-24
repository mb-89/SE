# What is begun, not finished, and in no open issue

**Bottom line.** Of the 97 entries, 21 need a small wire, 27 stay, and 6 go with no question. The other 43 hang on three decisions of the owner.
Nothing is removed yet: the removals wait until the hooks for development and the sentinel are in `provisional/dev`.

| Answer | Entries |
|---|---|
| Goes out, nobody would notice | 6 |
| Gets its missing wire | 21 |
| Stays, with its reason | 27 |
| Decision 1: the door to GitHub | 10 |
| Decision 2: the words of what SE no longer has | 18 |
| Decision 3: the words of what the flow tool does now | 15 |

## The three decisions

| | Question | Proposal | What a no means |
|---|---|---|---|
| 1 | Does SE itself write issues on GitHub? | No. The flow tool does it, and no program of SE opens this door. The reader for the yes to a release stays. | SE keeps about 80 lines, their fake and their tests, and needs an issue that uses them. |
| 2 | Do the stories and requirements lose what went before the overhaul: the benchmark, named values, CR-4, and `se tool undo`, which was never built? | Yes. `gone.md` has the list of the first three. | The feature comes back by a revert. `se tool undo` needs an issue. |
| 3 | Do the requirements of the flow name what the flow tool does (#2962, open)? | Yes, and the old tests of a dispatcher in SE go with it. Four lines of story 11 get new words. | SE needs a dispatcher of its own again. |

Issue #2985, also open, belongs to decision 3: it says that a bless and the backlog come through an issue, with no button of SE.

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
| Story 10 | 3 | | 3 | | | | |
| Story 11 | 5 | | | 1 | | | 4 |
| Story 12 | 4 | | | 4 | | | |
| Story 15 | 11 | 1 | 4 | 5 | | 1 | |
| Story 16 | 1 | | 1 | | | | |
| Faults of the contracts | 2 | | 1 | | | 1 | |
| Requirements without a test | 7 | | | 1 | | 5 | 1 |
| **All** | **97** | **6** | **21** | **27** | **10** | **18** | **15** |

## What the sweep builds first

1. **One wire for 11 integration tests, about 40 lines.** For ten of them the tests exist in Go and pass; IT10 needs a new one. The generator of the cases takes the line as done when a
   Go test names it, such as `// serves: IT32`. Each test then runs once, where it stands. A case that starts the test again would run it twice.
   The check of the trace must know these IDs. That is not tried yet.
2. **The count.** `debt.py` finds the open issue of a story line by its ID. It never does so for an integration test: it does not compare the
   requirement that the test serves. For 30 of the 32, an open issue that is not in the backlog serves that requirement. The other two are IT7
   and IT35. So "in no open issue" is too strict for this group.

The lines below are estimates from reading. Only the tests named here are known to pass, from the full run at fe770f8cc.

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
| IT4 | Wire: `TestRaidChecks`, `TestRetroNamesTheSessionsOfOtherMachines`. The clause on a session without a field report has no test |
| IT5 | Wire: `TestTraceListsWhatEachPartServes` |
| IT7 | Wire: `TestABreakingChangeIsUndone`, `TestAConflictGoesBackToTheLastGoodState` |
| IT8 | Wire: `TestUndeclaredParameterRefused`, `TestDefinitionChangeTouchesEveryUse`, `TestDefinitionChangeMakesUsesOutOfDate` |
| IT9 | Wire: `TestPushDevRefusesADerivedPage`, `TestGuardRefusesACommitOfADerivedPage`, `TestCheckpointTakesNoDerivedPage`. The part on the issue is the flow tool's |
| IT10 | Wire: one new test, about 40 lines: the shell, the hook and the editor give the same three errors. After `items-check` is in dev |
| IT11 | Wire: `TestAnAgentCannotSetTheMark`, `TestAPatchMovesNoMarkOfTheBacklog`. The button has no test, see #2985 |
| IT20 | Wire: `TestOnlyThePersonAtTheTop` |
| IT32 | Wire: `TestMissingNamesBoth`, which names IT32 already |
| IT34 | Wire: `TestStoryCommandsAreInOneManifest`, `TestAgentRefusedEachAct` |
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
| F34.v | Wire, about 6 lines: `se -h` and `se state` in place of `se --list`. Tried: they name the commands and both steps |

### Stories

| Entry | Answer |
|---|---|
| S3.1.u5.e1, e2 | Stays: #2759, `setup install cad` needs a part from another repository |
| S3.1.u5.e3 | Stays: #2899, no part brings a skill yet. The switch itself works |
| S3.2.u5.e1, S3.2.u6.e1 | Decision 2: both speak of CR-4 |
| S7.u3 | Stays: #2905, the field report of a worker |
| S7.u4.e2 | Stays: #2834 reads the field reports; #3014, in the backlog, names the costliest step |
| S7.u5.e1 | Stays: #2614, an answer to the retro becomes an issue |
| S9.u2.e1, S9.u3.e1 to e4, S9.u4.e1 to e3 | Decision 2: the benchmark. Of S9.u2.e1 the release suite stays |
| S10.u4.e1, S10.u7.e1, S10.u7.e2 | Wire, about 60 lines: the walk of story 10 presses Bless and Send back on the page, against the stand-in for GitHub, as story 16 opens it. Today the walk sets the state, and says that no test presses the button. The flow tool's own tests press it |
| S11.u1.e1, S11.u1.e2, S11.u2.e1 | Decision 3: a bless of the architecture or of the whole plan |
| S11.u4.e1 | Decision 3: the marks of 5 and 10 |
| S11.u7.e1 | Stays: #2567, a green point on the progress map |
| S12.u2.e1 | Stays: #2445 and #2567, the projection against the deadline |
| S12.u3.e1 | Stays: #2526, the branch below F12. Issue #2985 decides on the button |
| S12.u5.e1, S12.u5.e2 | Stays: #2567, the progress map |
| S15.u2.e1, S15.u2.e2 | Wire, about 20 lines: two copies with comments through `se form`, one on a paragraph that is gone |
| S15.u3.e1, S15.u8.e1 | Wire, about 20 lines: two turns in the walk, with `se note list` and `se note done`. Only a real agent proves the words |
| S15.u4 | Out, 1 to 3 lines in the generator: SE does nothing in this row, so it needs no case |
| S15.u5.e1, S15.u5.e2, S15.u7.e1 | Stays: #2627, sound on Windows. The commands are built, and the owner's yes is open |
| S15.u6.e1, S15.u7.e2 | Stays: #2628, what was said becomes answers |
| S15.u9.e1 | Decision 2: `se tool undo` does not exist. SE's help names `git restore` and `git revert` |
| S16.u7.e1 | Wire, about 15 lines: in the walk the agent writes the lines into `se.yaml` that the test writes today |

### Faults of the contracts

| Entry | Answer |
|---|---|
| Story 9: "benchmark" reaches no name | Decision 2 |
| Story 16: the page action of the flow tool reaches no name | Wire, about 4 lines in `tests/contracts/check.go`: a page action of a tool needs no name of SE |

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

- With `debt.py` and the issues of 24 December, at fe770f8cc: the size and unused-code work, with the check of saved items on it. The count is 97 there, the same
  97 as in the brief.
- `provisional/dev` at 332fcf34e counts 107. It does not hold that work yet.
- Each entry was compared with the code, the tests, the open issues and the tests of the flow tool. No code was changed, and no new test was run for it.
