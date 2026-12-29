# For the morning: what is found and not repaired

## The choice of tests misses tests that read files of other folders

**What happened.** On 28 December `TestNoReaderCutsAFrontMatterItself` was red on `provisional/all`, and the run by what changed did not name it. The test reads all Go files of SE. SE knows only the folder of the test as its input, so a change in another folder does not choose it.

**Why.** A test that reads files outside its own folder says so in a comment line that begins with `se: reads`. Nothing asks for this line. 67 test files have none; the ones for the real programs are not counted.

**How they were found.** All test files that name a path beginning with `..`, less those with a line `se: reads`:

    git grep -lE '"\.\.(/|")' -- 'se/*_test.go'

Not each of them is a fault: some only build a program or read a file of a neighbour that never changes. It misses a test that makes such a path in another way.

**What would close it.**

1. Each of the files gets its line, or loses the path.
2. A new test refuses a test file that names a path outside its folder and has no such line.

**Closed on `provisional/folder-reads`, not in yet.** SE now sees by itself a folder that a test names with `..`, so neither the lines nor the new test are needed. Once it is in, no join has to run the 67 files by name any more.

**Until then.** Each join runs these files by name on its end state. On the first join, with the repair: 424 tests, 372 passed, none failed, 52 did not run.

- `se/cmd/se/main_test.go`
- `se/cmd/se/offers_test.go`
- `se/cmd/se/reached_test.go`
- `se/internal/agent/bridgehead/missed_test.go`
- `se/internal/agent/bridgehead/typed_test.go`
- `se/internal/agent/doors/contract_test.go`
- `se/internal/agent/start/identify_test.go`
- `se/internal/app/doors_test.go`
- `se/internal/app/gate_test.go`
- `se/internal/app/gatepage_test.go`
- `se/internal/app/remedies_test.go`
- `se/internal/checks/boundary/git_test.go`
- `se/internal/checks/check_test.go`
- `se/internal/checks/datalang/datalang_test.go`
- `se/internal/checks/deps/deps_test.go`
- `se/internal/checks/errshape/tree_test.go`
- `se/internal/guard/calls_test.go`
- `se/internal/guard/hook_test.go`
- `se/internal/guard/outside_test.go`
- `se/internal/install/install_test.go`
- `se/internal/install/plugin_test.go`
- `se/internal/io/files/contract_test.go`
- `se/internal/io/files/folder_test.go`
- `se/internal/io/files/glance_test.go`
- `se/internal/io/harness/contract_test.go`
- `se/internal/io/harness/work_test.go`
- `se/internal/io/home_test.go`
- `se/internal/io/osdoor/contract_test.go`
- `se/internal/io/programs/scan_test.go`
- `se/internal/io/programs/tool_test.go`
- `se/internal/io/statedir/suite_test.go`
- `se/internal/io/vcs/contract_test.go`
- `se/internal/io/vcs/kept_test.go`
- `se/internal/io/vcs/shared_test.go`
- `se/internal/keep/keep_test.go`
- `se/internal/log/append_test.go`
- `se/internal/log/notes_test.go`
- `se/internal/log/read_test.go`
- `se/internal/msg/contract/openpoint_test.go`
- `se/internal/msg/gen_test.go`
- `se/internal/pages/frame/frame_test.go`
- `se/internal/pages/review/comments/comments_test.go`
- `se/internal/pages/view/view_test.go`
- `se/internal/process/files_test.go`
- `se/internal/process/guards/line/read_test.go`
- `se/internal/process/guidance_test.go`
- `se/internal/resolve/modules_test.go`
- `se/internal/resolve/names_test.go`
- `se/internal/settings/components_test.go`
- `se/internal/settings/contract_test.go`
- `se/internal/settings/notoml_test.go`
- `se/internal/settings/notomlread_test.go`
- `se/internal/settings/record_test.go`
- `se/internal/testsel/inputs_test.go`
- `se/internal/testsel/mutate_test.go`
- `se/internal/work/module_test.go`
- `se/internal/work/recover_test.go`
- `se/process/prose_review_test.go`
- `se/tests/paid_test.go`
- `se/tests/stories/flow_test.go`
- `se/tests/stories/machine_test.go`
- `se/tests/stories/replay_test.go`
- `se/tests/stories/standin_test.go`
- `se/tests/stories/walk_test.go`
- `se/tests/suite_test.go`
- `se/tests/walltime_test.go`
- `se/tools/benchmark/replay/replay_test.go`

## The walk of a newcomer, 28 December

A kitchen timer, walked with SE of `provisional/canvas-4-5` 36f3132c2 from 1.0 to the report of gate 1, with only what SE prints and with short outputs. The walk ended there: gate 1 waits for the person, and the stand-in for their yes was not allowed. So chapters 2 to 5 are not walked. The reviews of gate 1 were written by the walker, not by fresh agents.

By weight:

1. **Repaired on `provisional/newcomer`:** 1.4 refused "Worked: none" of a project with no old system, and said that the line is missing.
2. **Repaired on `provisional/newcomer`: the person did not see a criterion that is not met.** The report said "the problem is agreed: no". The text for the person names the listed fix and the open points, and not this "no". They would bless without knowing it.
3. **Repaired on `provisional/walk-rest`: 1.1, 1.3 and 1.7 did not say what to write** (now question E2 in `prelim/canvas-questions/1-3.md`). Each heading says "what it must say is open" (big idea, bet, goal system, gap claim, why now, scope, business case). An agent can only guess, and SE takes any guess. These are open questions of the person already; this is what they cost.
4. **Repaired there too: 1.5 asked for a line with the name of the project,** such as "timer: ...", and says that its meaning is open. A newcomer does not see that it is what the project does for the need.
5. **Repaired there too: a listed fix showed its place as "s"** for `ch1/scope-and-non-goals/s.md`: a short file name says nothing without its folder.
6. **Repaired there too: nothing asked to go back to 1.3 when 1.4 finds that the gap is not there.** 1.3 claims a gap, and the search of 1.4 found three tools that nearly fill it.
7. **Repaired there too: 1.10 called steps "out of date" that `se state` calls "unknown",** and told to end each one. After `se step done 1.5` alone the other four were green.

What went well: each end came after one try but for 1.4; one late change cost one `se step done`; the text for the person at gate 1 was short and clear.

### Chapters 2 to 7 of the same timer, by their ends alone

Each step got a short output, and the check at the end of the step said what it lacks. No gate was passed and no yes was given, so waiting, gates and the part of the person are not tried. The program has real code, and its two tests pass. Chapters 2 and 3 passed at once but for one table. 7.3 rightly refused: nothing was merged.

Repaired on `provisional/newcomer`: "none" and "There is none." were refused where a small project has nothing to say (fifteen headings of chapters 4 and 5, two of chapter 6); a box left out by its rule was still asked for its headings; one word was too little where one word is the answer; a short true sentence was refused below a second heading.

Left, by weight:

1. **Repaired by the worker of chapters 6 and 7: no step of theirs read 5.6.** 5.6 says that its fitness tests go to chapter 6 and its budgets to the design inputs of chapter 7. Nobody opens it, and a change of it makes nothing out of date.
2. **Repaired on `provisional/walk-rest`: SE took "no fresh agent was there" as an answer.** 4.3, 5.1, 5.5, 5.6, 6.2 ask who marked, checked or walked with a fresh context. The honest sentence "the writer alone" passes, and the reviewers of the gate have to see it.
3. **Repaired there too: the matrix of 3.1 asked twice.** A quality that "Settled" says never applies still needs its empty row.
4. **Repaired there too: 6.7 asked three times for one order:** "Streams", "Each package" and "Order", and twice for the green points. With one package each says the same.
5. **The timer has 28 lines of code, and 55 files with about 5030 words beside it.** Most of chapters 4 and 5 says that there is one part and nothing to choose. The rules of the canvas let only 4.1, the box, 5.2 and 5.4 go.
6. **Repaired on `provisional/seams-rest`: gate 6 asked in its list for "the person blessed the plan"** as evidence with a link. A project without the flow tool has no place that shows it.

### The fresh reader over chapters 4 to 7 (`prelim/readers/ch4-7-fresh.md`): what became of the points on 4 and 5

Checked against the canvas and the code. M2, M3, M8, M9, M10 and L6 are true and repaired in the text on `provisional/walk-rest`; the glossary has no more numbers of SE's own requirements.

- **L1 is true and left:** 4.2 and 4.3 name 5.3 as a customer, and 5.3 names neither as a supplier; 4.4 gives 5.5 the seams, and 5.5 does not read it. The canvas has it so in its own rows. It is question 11 in `prelim/canvas-questions/4-5.md`.

### The same reader: what became of the points on 6 and 7

H1, H2, M1, M6, M7, M10 to M12, L2 to L5, L7 and L8 were true and are repaired on `provisional/seams-rest`. Of L6, "work item page" and "publish" have their explanation. Left, with the reason:

- **Without the flow SE does not see a yes to the packages of 7.1 and 7.3,** and `se step done` asks nobody for them. The packages go on while one waits for its answer, as decided; so SE cannot stop there. 7.5 says that each yes and each missing one is to be named.
- **A package counts as one with no code when its card says none for its files and its tests.** SE does not see whether that is true. The person blesses the plan with these cards.
- **SE runs the tests of chapter 6 at the end of 7.5, and not after each package.** It cannot read from the plan which test turns green with which package.

## Four texts that still wait for a look

Something that they rest on changed on 28 December, and nobody could say that they fit:

- **IN1.6** replays changed templates "on yes". Whether an update that the agent takes still needs this yes is not said.
- **CP1** says that SE closes an issue. Agents may close one now, too.
- **UC11** gives a gate a full review when a change overturns its decision. A gate that has passed stays passed now, and a change gets a small review.
- **UC16** says that an agent at the highest level may sign off a gate. Story 12 and requirement F64 say that you do.

## The script that writes the package table does not run

`ch6/i2/cut64.py` reads each entry of `stories/` as a file, and stops at the folder `stories/stakeholders`. So two rows of `ch6/i2/packages.md` were changed by hand on 28 December, the same as in `packages.yaml`.

## Two walks through the ends of chapters 4 to 7, and one place left on purpose

What breaks stands in `prelim/readers/walk-ends.md`, by weight, each with its place and a repair.

**Left on purpose:** whether an item is in the backlog still goes by the first line with its ID. An item that a list above names, and that says "Backlogged:" only further down, counts as active, and SE asks for its parts. This place knows no labels, so it cannot tell a definition from a mention. If it took any line with "Backlogged:", one wrong mention could hide an active requirement without a word.

## The yes of the person without the flow: what is left

Found by a reader of the code on 28 December. None is tried; 1 to 3 were there before that day. The rest of that list is repaired on `provisional/ends-rest-3`, `ends-rest-4` and `ends-rest-5`.

1. **A rating of 5.4 can change after the yes, and nobody hears of it.** The ratings stand in `docs/raid.md`, which 5.4 does not own, so a later change opens no step. Left: the register belongs to all steps, so each entry would need its owner. That is a design question.
2. **A yes at a gate is lost when Git has no name for the person.** SE asks first and then says that the name is missing. Nothing passes; they set the name and answer again. Left: it costs one answer and takes nothing wrongly.
3. **A step that an older SE marked done without asking counts as if it had their yes.** The commit does not say whether anybody was asked. Left: to tell them apart, each end would have to record the yes, and old ends still would not.
4. **A yes that lies outside a shallow clone is not seen.** SE looks through the history that is there. Where it was cut off, a skip or a "none" after a yes asks nobody at the step. While the gate of the chapter waits, it still names both.
5. **At a gate that never ended, a report that plain Git committed is not taken at once.** SE tells the agent to write what is there already. Nothing passes by it. Any change of the report helps.
6. **`se step done` and `se <step>` can send an agent round between them,** in one rare case: plain Git committed another text of the output, and the file in the folder was then put back to the old one. Each names the other as the way. Any change of the file helps. Read in the code, not tried.
7. **A squash with no word of the ends, on a branch that had the yes and then the skip or the "none",** shows only the later text. SE cannot know of the yes. While the gate waits, it names the skip and the "none".

## Decisions that agents took, not on the page

They say how something was repaired, or what only an agent notices. Each holds until the person says no; the last words of each say what then. The page had them until 29 December.

- GATEPUSH1 (A gate that you pass sends the work to the server): SE sends at a gate only what it would send at any other time, after the same checks; instead of a way of its own for gates; why: nothing should get out through a gate that is stopped elsewhere; if no: a gate sends the work whatever the checks say
- WALKREST1 (You hear when nobody with a fresh eye looked at a step): The page says yes or no on a line of its own; instead of SE reading the sentence; why: a program cannot tell an honest sentence from a no; if no: SE looks for words
- WALKREST1 (You hear when nobody with a fresh eye looked at a step): Each open part of chapter 1 says what holds until you answer; instead of only "open"; why: agents could only guess; if no: your sentence takes its place
- WALKREST1 (You hear when nobody with a fresh eye looked at a step): A gap that the search fills is taken out of 1.3 first; instead of going on; why: the claim would be false; if no: both stand side by side
- FORM1 (A requirement that lacks something is an error at once): Only the requirements of chapter 3 are checked so; instead of every list in every chapter; why: only requirements and risks were asked for, and a wrong risk in the register is an error already; if no: name the other lists
- CH7 (one package after the other, as your canvas has it): A package's tests stand beside its code; instead of all tests in one folder; why: that folder holds the tests of the plan, and a change there means that the plan was changed; if no: SE has to learn which files in that one folder belong to the plan and which to a package
- SEAMS1 (Chapter 7 ends only when the tests of chapter 6 are green): SE waits one minute for a server on the web that sends nothing, ten minutes for any other, and thirty for a push; instead of waiting without end; why: a push can run tests of the project on its way, and those take time; if no: you name other times
- CK3.6 (Tests that create file links count as errors): Tests that did this before only give a warning; instead of an error that stops the push; why: a project with old tests of this kind can go on; if no: each of these old tests stops the push until somebody repairs it
- CK3.7 (SE runs only the tests a change needs): When SE cannot read which files belong to the project, it runs no tests and tells you; instead of testing only what it finds; why: tests would be left out, and nobody would know; if no: SE tests what it finds, and some tests can be missing
- CP1.14 (SE warns when a speed measurement is missing): A run of all tests does not repeat a missing measurement, only a release does; instead of repeating it at both; why: such a run also repeats no other test that is still valid; if no: a run of all tests takes about a minute longer
- GUARD1 (Agents change settings without asking you): An agent must give a reason when it changes a setting of the project; instead of no reason; why: you can judge the change later; if no: such changes stand there without a reason
- LAND2 (SE tests again when somebody else was faster): SE tries five times, then it stops, brings nothing in, and says that you should wait until the others are done; instead of going on without an end; why: each try runs the tests again, and the flow stops after five too; if no: name another number
- LAND2 (SE tests again when somebody else was faster): When a file in your folder changes while SE tests, SE stops and tells you first; instead of testing again at once; why: else you would not notice what became of that change; if no: SE goes on, and tells you only at the end
- PLACE1 (Your stories can stand where you like): After you change a place, the step stays open until its text stands there; instead of SE moving your files for you; why: SE does not touch your documents unasked; if no: SE moves the files itself
- PS2.8 (a wrong line in the list of risks is named): A list whose first lines are damaged is an error as well; instead of silence; why: the list was then not read at all; if no: SE says nothing about such a list
- TL2.2 (Your dictation app hears everybody in a call): The tool stops by itself after five seconds of loud echo; instead of running on until you stop it; why: such an echo does not end by itself; if no: you stop it by hand
- VC2.9 (SE checks what agents really do in Git): When a text changes, SE looks in the background at what depends on it, and says so meanwhile; instead of making you wait for the result; why: in a long history this can take minutes; if no: each question waits until this look is done
- VC2.9 (SE checks what agents really do in Git): SE refuses a commit message with a line that only SE itself may write; instead of accepting the line as real; why: it would say something that nobody did; if no: such a line counts as real
- WALK1 (The agent always knows the next step): The agent gets the full method for the next step as soon as one step ends; instead of only at the start and at your next message; why: an agent that does several steps in one go had to guess; if no: the agent has the method only for the first of several steps
- WALK1 (The agent always knows the next step): In the terminal you see the long method only when you ask for it; instead of showing it at each step; why: it is a page of text for each step; if no: the long text appears at each step
- WALK2 ("The tests failed" now means a test failed): A step stays open when its test command was wrong and no test ran; instead of counting that as failed tests; why: a wrong command passed for four failed tests in a trial; if no: a wrong command can again pass for failed tests
- WALK2 ("The tests failed" now means a test failed): When a step is marked as done, SE runs its tests again; instead of taking the word for it; why: steps were accepted whose tests had never run; if no: a step can count as done with no test behind it
- WALK3 (A release accepts requirements written in the chapters): A release takes the main branch from the server when that one is newer; instead of the main branch on your computer; why: the newest work would be missing in the release; if no: work that is only on the server can be left out
- WALK4 (SE warns about names that do not exist): SE looks for such names only in your documents; instead of looking in the code too; why: in code the same letters can mean anything; if no: the code is searched too, with more false warnings
- WALK5 (Passed tests count for their requirements at once): One good run of your test command counts for all your tests; instead of running each test file once more; why: that command is meant to run them all; if no: each test file runs once more before it counts
- WALK5 (Passed tests count for their requirements at once): A run in which SE saw no test counts for nothing; instead of trusting that the command ended well; why: a command can end well and test nothing; if no: a run without any test can count as passed
- WALK6 (SE tells you when a setting has no effect): SE says this only for the setting that you ask for; instead of listing all misplaced settings each time; why: the list of findings shows them all already; if no: each answer about a setting lists all misplaced ones
- WALK8 (The status shows the right next step): The earliest open step counts as the next one; instead of the first step with changed files; why: code from before SE made a late step look like the current one; if no: the status can again name a step far ahead
- CH5: 5.5 names the requirements of 3.2 and 3.3 in its text for a project without 4.1; instead of two more inputs for every project; why: with 4.1 they come in through the functions, and 5.6 reads them all; if no: each change of a requirement opens 5.5 again
- CH7: The file of each package names the command that runs its tests, and SE runs them all again at the end of each package; instead of one command for the whole project; why: with one command nobody sees that a package has no tests in it; if no: one command stands for all, and the reviewer of a package has to see that its tests are in it
- CH7: SE asks the server when main here does not have the commit of a package; instead of taking any commit that exists; why: else a package counts as merged that stands only on its own branch; if no: SE takes the word of the agent

What no test proves any more since each project walks the chapters (it stood in the row of chapter 1): the way from a wish to a program that runs, in one session; the steps red, build and acceptance in a walk; the warning of story 3 for a requirement with no example; a push that passes with the release rule at off.

## The cockpit's page can stop too early in the list "Done without you"

**What happened.** On 28 December the page showed only a part of the provisional work, at one time 6 pieces, and 14 of 46 after the last push of the night.

**Why.** The page reads 100 commits at a time. The line `Provisional list starts after ...` stood further down, so the first read did not have it. Without that line, the list ends at the first commit that is no word of the list, and the page asks for no more.

**Until it is mended in se-flow:** the newest commit of each push to `provisional/all` holds that line again, with the same start. `prelim/list-cuts/page-reads.js` reads the list as the page does, and says when the page shows less than the branch holds. Run it after each push, beside `rows.js`.

**For se-flow** (`pieces()` in `src/provisional.js`): as long as no start was read, a commit that is no word of the list is no end. The page reads on until it finds the start, or until the history or its ten reads end.

## Three small things in the texts of the page "Done without you"

Found on 29 December at 04:30 UTC, on the live page. All 49 pieces show, open and close. Nothing here is repaired: the last push to `provisional/all` had gone out.

- TOP1 to TOP8: the ones that are questions have no "?" at the end of the first line, so on a phone they read like broken statements.
- TOP1 says "This page" and names `prelim/list.md` on `provisional/overview`. In the cockpit that is another page, and the path cannot be tapped.
- CH7, GATES1 and CH5 are two to four screens long. One or two sentences at their start would help.
