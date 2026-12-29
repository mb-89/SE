# The 92 open looks: what is left for the person

**Bottom line: 92 = 35 fit + 34 settled by the person's own words + 3 settled by our reading + 1 where the text holds and SE is behind + 19 open for the person.** The 19 are 7 questions, and the page already asks 2 of them in full (LOOK3 and LOOK5). What the person decided is now written into 15 texts; the piece TEXTS1 below lists them.

An open look is a place whose requirement got another text since the place was last read. The numbers are those of `prelim/looks/list.md` on `provisional/overview`. The IDs such as q25 are those of the 65 answers of 24 December (`ch5/i2/decisions-2026-12-24.md`). Each open look was held against all 65; those that are left are covered by none. Files and lines are those of this branch; the code was compared with `provisional/all` at `1c9f71fe5`.

| What became of it | Looks | Closed with `se fits` | Still in SE's list |
|---|---|---|---|
| Fits | 35 | 7 | 28 |
| Settled by a word of the person | 34 | 8 | 26 |
| Settled by our reading | 3 | 0 | 3 |
| The text holds, SE is behind | 1 | 0 | 1 |
| Open for the person, in 7 questions | 19 | 0 | 19 |
| **Together** | **92** | **15** | **77** |

The changed texts opened 7 looks more, named below. So SE lists 84. **After the join into main, SE lists none of them.** Then this file is the only place that names them. The issue at the end asks for the repair.

## The 7 questions

### LOOK1: May a session join, test and push the finished cards, one after the other?

What the person sees: Work that is finished goes into main by a job on GitHub, and nothing tests the joined result before a release. An agent, the integrator, starts that job. Your text wants the worker's own SE to join, test and push, with no job on GitHub and no integrator.

- **We hold for now:** yes. Your text holds for the test: joined work is tested before it is in main, and not on GitHub. The session that does it is the integrator's.
- **The other reading:** your text holds in full: each worker joins and tests its own work, and there is no integrator.
- **Why:** you want this test and no tests on GitHub, and the flow that you chose already has an integrator. It is planned and not built.
- **If no:** each worker's SE joins and tests by itself, and the integrator only starts workers.
- **On the page now:** the third decision of SE1. SE1 does not name the integrator; that half is new. s3 kept the check on GitHub on 24 December; the word of 27 December against tests on GitHub is newer

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 83 | WQ4.2 | ch6/i2/packages.md:748 | C1.b |
| 84 | WQ4.2 | ch6/i2/packages.md:748 | C13 |
| 85 | WQ4.2 | ch6/i2/packages.md:748 | DEC26 |
| 86 | WQ4.3 | ch6/i2/packages.md:749 | C1.b |
| 148 | DEC11 | raid/DEC11.md:11 | C1 |
| 152 | DEC15 | raid/DEC15.md:11 | C13 |

### LOOK3: May a release take over your working folder until it ends?

What the person sees: A release takes over your working folder until it ends, and it refuses to start while you have uncommitted changes. Your text wants it in the background while you go on working.

- **We hold for now:** yes, for now, for that is what is built and tested.
- **The other reading:** your text holds, and the release runs in a folder of its own.
- **Why:** nobody decided this. A version for the background exists, but nothing starts it and it has not run in a real release.
- **If no:** we finish the version for the background, and you can go on working during a release.
- **On the page now:** the first decision of SE1

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 111 | CK5.1 | ch7/i2/packages/CK5.1.md:15 | F15.a |

### LOOK4: May SE keep one small file with the counts for the status bar?

What the person sees: SE writes a small file into the project, outside of what Git tracks. The status bar reads the counts and the current step from it. SE never reads its own state back from this file. Your text says that SE never stores the state on disk.

- **We hold for now:** yes. Nothing in that file says which steps are done, as you asked on 24 December (q13).
- **The other reading:** your text holds word by word, and no such file exists.
- **Why:** the program that draws the status bar only reads a file, so the bar costs no time of the agent. When you delete the file, nothing is lost.
- **If no:** the file goes, and the status bar needs another way to get its counts, or shows none.
- **On the page now:** in no piece yet

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 73 | WQ1.1 | ch6/i2/packages.md:713 | F4.f |
| 122 | IT1 | prelim/design-input/IT1.md:10 | F4.f |

### LOOK5: May SE and its agents write outside the project?

What the person sees: SE keeps its log, notes and index in a folder of your user. An agent may also write into temporary folders and into other projects that are open in its session. Your text allows only the project and SE's own installation.

- **We hold for now:** yes: SE into its own folder of your user, agents into temporary folders and into folders opened for their session. That agents work in other projects at all is settled (q9).
- **The other reading:** your text holds: only the project and SE's installation.
- **Why:** the log and the index do not belong into your project, and agents need a place for drafts. Only agents allowed these two.
- **If no:** SE moves its files, and an agent gets a warning for each file outside the project.
- **On the page now:** the second decision of SE1

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 7 | SH1.1 | ch6/i2/packages.md:77 | Q3.a |
| 17 | RG1.7 | ch6/i2/packages.md:219 | Q3.a |
| 40 | PS3.1 | ch6/i2/packages.md:396 | Q3.a |
| 130 | PS3 | prelim/design-input/PS3.md:10 | Q3 |

### LOOK6: Is a warning in the status bar enough on a system where SE was not tested?

What the person sees: On a system on which no release of SE was tested, the start does not say so in words. The warning is one more in the count of the status bar and stands in the list of findings. Your text wants a warning at the start that names the system.

- **We hold for now:** yes: one warning in the count, which names the system in the list, once and not at every start.
- **The other reading:** your text holds, and the start says it in a sentence.
- **Why:** the status bar is where you see SE at the start, by your word of 22 December, and work goes on in any case.
- **If no:** the first message of a session names the system and that SE was not tested on it.
- **On the page now:** IN1.4 says it in its text and not as a decision

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 119 | IN1 | prelim/design-input/IN1.md:10 | F1 |

### LOOK7: May the tool for calls end by itself after five seconds of a loud echo?

What the person sees: The tool that lets your dictation app hear a whole call ends by itself after five seconds of a loud echo. Your text knows only your own start and stop. You use the tool, so it stays; only this end is the question.

- **We hold for now:** yes, and the tool says why it ended.
- **The other reading:** your text holds: it goes on until you stop it.
- **Why:** such an echo gets louder each time, until your microphone is at its limit and stays there. An agent chose the five seconds, and no computer with sound has tried it.
- **If no:** it warns you and goes on.
- **On the page now:** TL2.2 says it in its text and not as a decision

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 143 | TL2.2 | prelim/round/2627-result.md:19 | F60.a, F60.c |
| 170 | TestStereoMixAndALostDevice | tools/call-listener/listener_test.go:265 | F60 |
| 188 | TestAnEchoWithoutEndStops | tools/call-listener/tee_test.go:426 | F60 |
| 189 | TestTheLimitOfAnEcho | tools/call-listener/tee_test.go:472 | F60 |

### LOOK8: May a problem wait until the agent's next step, also when that takes more than a minute?

What the person sees: SE hands a new problem to the agent at its next step or with your next message. While the agent runs one long command, that can take longer than the one minute of your text. Nobody has measured how long.

- **We hold for now:** yes.
- **The other reading:** your text holds, and SE breaks into the running step.
- **Why:** your one minute is marked as a guess, and breaking into each step would cost the agent time and turns.
- **If no:** SE needs a way to break into a running step.
- **On the page now:** in no piece yet

Places:

| No. | Place | File | Requirement |
|---|---|---|---|
| 117 | AB4 | prelim/design-input/AB4.md:10 | F10.a |

## The piece TEXTS1, for the page

Provisional TEXTS1: Your texts now say what you decided

What the person sees: Fifteen of your texts still said the old thing after you had decided something new. We wrote in what you decided, and nothing more. Below each text stand the date and the old words. Say no to any one, and its old words come back. The first is the weightiest: a yes in the chat is enough to release a version.

Provisional decisions:
- A yes in the chat is enough to release a version (F15.e, DEC22); instead of only the terminal or the button on the page; why: your answer of 24 December; if no: only those two count. SE cannot do it yet: today only your terminal releases
- A yes in the chat counts for a design and a result, and the agent writes it on the issue (F56.e, DEC22); instead of a chat that never counts; why: your answer of 24 December; if no: only the page and the shell count
- Your yes to a result stands after an agent solved a merge conflict in it, and a change that your yes did not cover goes in without a second one (F56.f, DEC21); instead of a yes that lapses when the result changes; why: your answers of 24 December; if no: such a result comes back to you
- A changed requirement brings no blessed issue back: the design follows it, the agent leaves a note, and you see what you may not want (F57.i); instead of a note that asks you; why: your answers of 24 December; if no: you are asked each time a decision, a goal or a test of the design changes
- Agents change every setting, and each change is logged (F11, F64.a, DEC22); instead of project settings that only you change; why: your word of 28 December; if no: only you change them. Today a short list still needs you; that is a question of its own (GUARD1)
- An error stops each push, yours too (F26.a); instead of only a push into the shared branch; why: your answers of 24 December; if no: your own branch goes out with errors
- An agent that pushes by hand, or does another step by hand that SE has a command for, gets a warning and goes on (F26.e, F8.b); instead of a refusal; why: your answer of 24 December; if no: SE stops it
- The flow tool hands out the work, and the queue and the cockpit are its own (C1.a, F56.a, IF4.c, IF6.b, DEC18); instead of parts of SE; why: your word of 21 December and your answer of 24 December; if no: SE needs these parts again
- The status bar shows that SE is there, and links the help (F1.b); instead of a sentence at the start; why: your word of 22 December; if no: SE names itself and its documentation in words
- The handover note stays on the computer where it was written (F4.c); instead of a note that is there on any computer; why: your word of 20 December; if no: the note goes into the repository again

Theme Look at these first: TEXTS1

F1.e, C1.b, IF6.b and DEC26 got their new words earlier, and are not in this piece.

## Settled by a word of the person: 34

### The flow tool does it, and no longer SE: 21

SE changed over to the flow tool on 21 December and dropped what that tool replaces. The answer q39 of 24 December has the requirements say that the flow tool hands out the work. The plan, the queue, the cockpit of the cards, who takes a card, and the buffer are there now. Not checked: whether the flow tool does each part word by word as the requirement says. It names no green, unknown and out-of-date steps (68); `se status` still does.

| No. | Place | File | Requirement |
|---|---|---|---|
| 8 | IS1.1 | ch6/i2/packages.md:114 | IF6.b |
| 9 | IS1.2 | ch6/i2/packages.md:115 | C1.a |
| 10 | IS1.2 | ch6/i2/packages.md:115 | F57.d |
| 30 | VC3.1 | ch6/i2/packages.md:329 | IF6.b |
| 31 | VC3.1 | ch6/i2/packages.md:329 | DEC18 |
| 66 | PG5 | ch6/i2/packages.md:617 | IF4.c, IF4.e |
| 67 | WQ6 | ch6/i2/packages.md:625 | F56.a |
| 68 | PG8 | ch6/i2/packages.md:649 | F7.b |
| 70 | PG11 | ch6/i2/packages.md:673 | F57.i |
| 75 | WQ1.3 | ch6/i2/packages.md:715 | F7.c, F7.d |
| 76 | WQ2.1 | ch6/i2/packages.md:725 | IF6.b |
| 77 | WQ2.2 | ch6/i2/packages.md:726 | IF6.b |
| 78 | WQ2.3 | ch6/i2/packages.md:727 | IF6.b |
| 79 | WQ3.1 | ch6/i2/packages.md:735 | C1.a |
| 80 | WQ3.2 | ch6/i2/packages.md:736 | C1.d |
| 81 | WQ3.4 | ch6/i2/packages.md:738 | C1.d |
| 82 | WQ3.5 | ch6/i2/packages.md:739 | F57.d |
| 87 | WQ5.1 | ch6/i2/packages.md:757 | F56.a |
| 88 | WQ5.1 | ch6/i2/packages.md:757 | DEC21 |
| 89 | WQ5.7 | ch6/i2/packages.md:763 | F57.i |
| 112 | CP1 | ch7/i2/packages/CP1.md:10 | IF6.b |

### Agents change settings: 6

Word of 28 December: no setting is stopped for agents. That a short list still needs the person is a choice of agents, and it is already a question on the page (GUARD1). q45 fits it: SE puts back a settings file that was changed past it, and does not only tell of it.

| No. | Place | File | Requirement |
|---|---|---|---|
| 36 | ST1.1 | ch6/i2/packages.md:358 | F11.e |
| 37 | ST1.2 | ch6/i2/packages.md:359 | F11.a, F11.f, F11.g |
| 43 | PS3.5 | ch6/i2/packages.md:400 | F64.a, F64.b, F64.c, F64.d |
| 69 | PG10 | ch6/i2/packages.md:665 | F11.a, F11.f |
| 113 | ST1.8 | ch7/i2/packages/ST1.8.md:11 | F11.e |
| 129 | PS3 | prelim/design-input/PS3.md:10 | F64 |

36, 37, 43, 69 and 113 fit the new text and are closed. 129 is an old design that still refuses an agent; it stays in the list.

### One by one: 7

| No. | Place | File | Requirement | Reason |
|---|---|---|---|---|
| 28 | VC2.2 | ch6/i2/packages.md:319 | F4.c | The handover note stays on the one machine: decision of 20 December (HND1, commit 2c7f18285, #2825), newer than the sentence in F4.c, which is of 12 December. The state itself comes from Git on any machine |
| 32 | VC3.2 | ch6/i2/packages.md:330 | F15.f | SE's code that writes to GitHub stays out (q38). Its part that opens a pull request, with the closing line, has no caller and can go |
| 41 | PS3.3 | ch6/i2/packages.md:398 | F26.a, F26.d | An error stops a push (q10), also a person's own (q5) |
| 42 | PS3.4 | ch6/i2/packages.md:399 | F8.b | An agent that does by hand what SE has a command for is warned, not stopped (q25). SE checks each push (q4), and Git itself checks what an agent commits (s5) |
| 55 | AB1.3 | ch6/i2/packages.md:525 | F1.b | The status bar is the sign that SE is there: decision of 22 December |
| 62 | AB6 | ch6/i2/packages.md:573 | DEC22 | A clear yes in the chat counts for designs and results (q1) and for a release (q21). DEC22 is older |
| 147 | D1 | raid/D1.md:11 | F1 | Windows is dropped (29 December), so the entry speaks of a test that nobody needs. This is the look that is only about Windows |

28, 41 and 62 fit the new text and are closed.

## Settled by our reading: 3

The queue and the folders of the workers belong to the flow since 21 December. No word of the person names these three.

| No. | Place | File | Requirement | Reason |
|---|---|---|---|---|
| 6 | WE1.1 | ch6/i2/packages.md:68 | C1.a | A worktree for each worker is made where the flow starts the worker; SE's own code for it had no caller and is out |
| 114 | WE1.2 | ch7/i2/packages/WE1.2.md:10 | F57.d | The check of that worktree went out with it |
| 115 | WQ5.2 | ch7/i2/packages/WQ5.2.md:11 | F10.a | Two findings about SE's own queue. The queue is the flow's now, so they have nothing to report on |

## The text holds, and SE is behind: 1

Nobody asked for less, and no answer changes it. The writer has it as ordinary work (it was LOOK2).

| No. | Place | File | Requirement | Reason |
|---|---|---|---|---|
| 49 | CK1.4 | ch6/i2/packages.md:448 | F10.b, F10.c | The check comes at the start and before each push, merge and release (F10.b). SE does the first half only |

## Fits: 35

### Closed with `se fits`: 7

Each has a commit of its own on this branch. The entries 146, 150, 151 and 154 were read and closed once more after the texts changed.

| No. | Place | File | Requirement | Reason |
|---|---|---|---|---|
| 1 | UC11 | use-cases/UC11-feed-forward-a-late-idea.md:8 | Story 3.2 | The use case gives each gate that a late idea crosses a delta review. F37.e asks for it, and the story now says the same (q36) |
| 2 | UC16 | use-cases/UC16-run-streams-and-backlog-work.md:8 | Story 12 | The gate shows each backlogged item with its reason and asks about it, as use case and story say (q28, q36) |
| 29 | VC2.3 | ch6/i2/packages.md:320 | F4.b | The plan line pushes at every gate, and F4.b still asks for it. The code does it now: a gate passed in the shell pushes (provisional/all, `se/internal/app/handin.go`); with the flow, the merge has it on the server |
| 146 | A14 | raid/A14.md:11 | F11 | The entry says that a chat keeps its session id. Who changes a setting does not touch it |
| 150 | DEC14 | raid/DEC14.md:11 | F4 | The entry says where projects, plan and designs live. The status bar's file is no part of it; that question stays open at 73 and 122 |
| 151 | DEC14 | raid/DEC14.md:11 | IF6 | The same entry: plan in issues, designs in the repository. IF6 still says so |
| 154 | DEP3 | raid/DEP3.md:11 | F1 | The entry says that GitHub hosts SE. How SE shows itself at the start does not touch it |

When UC16 was closed, SE asked for F53, F58 and Q18, which rest on it. They were read, they fit, and they are closed too. They are not among the 92.

### Fits, not closed: 28

Only punctuation, order or small words differ. `se fits` closes all looks of a place at once, so a word here would also hide a real difference at the same place. For a test it closes all tests of the requirement, and would hide 170, 188 and 189.

| No. | Place | File | Requirement | Reason |
|---|---|---|---|---|
| 74 | WQ1.1 | ch6/i2/packages.md:713 | F7.b | WQ1.1 also has 73, which is open |
| 118 | AB4 | prelim/design-input/AB4.md:10 | F4.c | AB4 also has 117, which is open |
| 120 | IN1 | prelim/design-input/IN1.md:10 | IF10 | IN1 also has 119, which is open |
| 121 | IT1 | prelim/design-input/IT1.md:10 | C11 | IT1 also has 122, which is open |
| 123 | IT1 | prelim/design-input/IT1.md:10 | Q21 | IT1 also has 122, which is open |
| 124 | IT1 | prelim/design-input/IT1.md:10 | DEC29 | IT1 also has 122, which is open |
| 131 | PS3 | prelim/design-input/PS3.md:10 | Q9 | PS3 also has 130, which is open |

The 21 tests of the call tool (F60). The changed sentence says the same in other words:

| No. | Place | File | Requirement |
|---|---|---|---|
| 166 | TestOtherSystemSaysWindowsOnly | tools/call-listener/listener_test.go:128 | F60 |
| 167 | TestCheckNamesRoutes | tools/call-listener/listener_test.go:157 | F60 |
| 168 | TestErrors | tools/call-listener/listener_test.go:196 | F60 |
| 169 | TestACall | tools/call-listener/listener_test.go:222 | F60 |
| 171 | TestWritesAndSendsNothing | tools/call-listener/listener_test.go:315 | F60 |
| 172 | TestSetsNothing | tools/call-listener/listener_test.go:344 | F60 |
| 173 | TestToolIDsWrittenOnce | tools/call-listener/listener_test.go:472 | F60 |
| 174 | TestRealBothSides | tools/call-listener/real_windows_test.go:94 | F60 |
| 175 | TestRealAfterStopAndKill | tools/call-listener/real_windows_test.go:148 | F60 |
| 176 | TestMixHoldsBoth | tools/call-listener/tee_test.go:106 | F60 |
| 177 | TestTheMixKeepsSpeech | tools/call-listener/tee_test.go:121 | F60 |
| 178 | TestLateSideIsSilence | tools/call-listener/tee_test.go:141 | F60 |
| 179 | TestClocksDriftApart | tools/call-listener/tee_test.go:163 | F60 |
| 180 | TestLateSoundGoes | tools/call-listener/tee_test.go:193 | F60 |
| 181 | TestLoudVoicesStayOnTheScale | tools/call-listener/tee_test.go:206 | F60 |
| 182 | TestPairByCard | tools/call-listener/tee_test.go:230 | F60 |
| 183 | TestTwoCables | tools/call-listener/tee_test.go:268 | F60 |
| 184 | TestAHalfCableIsNoWay | tools/call-listener/tee_test.go:303 | F60 |
| 185 | TestYourVoiceStaysInTheHeadphones | tools/call-listener/tee_test.go:327 | F60 |
| 186 | TestPlan | tools/call-listener/tee_test.go:340 | F60 |
| 187 | TestRefusalsOfADevice | tools/call-listener/tee_test.go:374 | F60 |

## New looks from the changed texts

The 15 texts, and F1.e, opened 23 looks at other places. 16 fit and are closed with a reason: A13, DEP4 (twice), SB1, SP4, CK1.2 (twice), CK5.4, PG1.1, PG1.4, PG2.3, PG4, PG14, PG15, AB4.3 and RG1. Seven do not fit, and stay open. They are plans and old designs that an answer overtook. By q11 the design follows the requirement, so agents can change these lines:

| Place | File | Requirement | What does not fit |
|---|---|---|---|
| ST1.4 | ch6/i2/packages.md:361 | F11.c, F11.d, F11.i | It reserves changes of the project's settings |
| PS3.4 | ch6/i2/packages.md:399 | F26.e | It refuses a raw push of an agent |
| AB3.1 | ch6/i2/packages.md:545 | C1.a | It starts a session for SE's own dispatcher |
| WQ5.5 | ch6/i2/packages.md:761 | F56.f | It lets a yes lapse when the result changed in the merge |
| IN1.5 | ch6/i2/packages.md:816 | F1.e | It updates only when the person asks |
| SP7 | ch7/i2/packages/SP7.md:10 | F11.d | A trial for a proof that a setting no longer needs |
| PS3.8 | prelim/round/2730-result.md:17 | F11.d | Its test T5 refuses a change of settings by an agent |

## To build or to take out

- F15.e: `se release` takes a yes only in the person's own terminal. By q21 a yes in the chat is enough.
- F26.e: a raw push of an agent's own branch passes with no warning, and one into the dev branch is refused. By q25 both get a warning that names `se push`.
- F10.b: SE's check of its own parts before each push, merge and release, within one second.
- 32: the code that opens a pull request, makes a release and sets up pages on GitHub has no caller. By q38 it can go. Then nothing in SE publishes a release's files and pages, which F15.f asks for.
- F51.c still says that only a person overrides a guard. The word of 28 December names settings, and a guard is a setting (F11.i). The text of F51 was not changed; a note below "Proposed, not decided" names it, and it hangs on the answer to GUARD1.

## What stands below "Proposed, not decided" now

What SE does and nobody decided stands there in C1, C13, DEC11, DEC15 and DEC26 (LOOK1), F15 (LOOK3), Q3 (LOOK5), F1 (LOOK6), F60 (LOOK7) and F10 (LOOK8). F4.f had it before (LOOK4). F7, F8, F26, F56, F57, IF4, IF6, DEC18 and DEC22 have what is only our reading.

## What the next join brings

`provisional/whole` also changed stories 1 and 3 and the use case UC1. When it is joined with this branch, SE will ask for new looks at what rests on them. They are not counted here.

## Draft of an issue: An open look is gone once its branch is in main

**What happens.** A requirement changes on a branch, and SE lists each place that rests on it as an open look. After the branch is joined into main, SE lists none of them, read or not.

**Seen.** In a throwaway copy with this branch as its main, `se check --trace` showed no open look and no word of an agent. Before the join there were 92.

**Why.** SE compares with the last push, and after the join that is main itself. So the change is no longer a change.

**What it should do.**

1. `se fits <place> --open "<the reading we hold for now>"` records an open look in a commit line, with the place, the text it was read against, and the reading.
2. Such a look stays open. `se check --trace`, the status and the cockpit name it with its reading. It never counts as done or as fitting.
3. It lasts after the join, for SE reads it from the whole history.
4. It ends when the place changes or when `se fits` says that it fits. When the text changes again, the reading no longer counts and the look is an error again.
5. A push does not stop for such a look, but names it each time. A look that nobody read stays an error. A release stops for both.

**Also.** `se fits` closes all looks of a place at once, and for a test all tests of its requirement. It should take one requirement or one test, so that a real difference at the same place stays open.
