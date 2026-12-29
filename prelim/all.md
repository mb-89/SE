# Everything that is built and waits for you, in one place

**Bottom line: this branch, `provisional/all`, holds SE with the pieces below. Each choice in it is provisional: you can say no to each one.** `main` stays as it is.

## Where it stands

**What is in:** 46 pieces. New since the last look: a gate is one issue (GATES1), and all seven chapters stand in the words of your canvas (CH1 to CH7). The small process of five steps is gone. Agents may close issues. The newest four: READS1, ENDS1, WALKREST1 and SEAMS1.

**What is missing:** chapter 8 of your canvas. The check of each requirement on the finished program stands there, so nothing asks for it today.

**What stays outside**, each on a branch of its own under `provisional/`:

| What | Branch |
| --- | --- |
| the forms for chapters 1 to 3 (you want the canvas word for word instead) | `form-steps`, `forms-1-3` |
| guards warn, and stop only what goes outside | `warn-not-wall` |
| the door of SE comes back on Windows (#2760) | `MOD1.12-windows` |
| the help lists the commands that it hid (#2864) | `2864-now` |
| a speed test: how fast an agent changes one number (#2904) | `2904-repair` |
| new rules for your agent, such as the answer first (#2914) | `2914-repair` |
| a list of what runs behind SE in a project (#2651) | `HUB1.6-next`, `2651-text` |
| a line that only mentions a requirement is none | `items` |
| what a fresh agent stumbled over in chapter 1 | `method-cards` |
| the counts of a merge take no test result from before | `merge-test-on-package` |
| a test run that was cut off leaves nothing running (unfinished) | `test-leftovers` |

Not joined either: #2543, #2614, #2902 and #3028. Not begun: some answers of SE name the project by its folder and not by its name.

**What was not tested:**

- The wide run with the real programs: not since #3030. One began, and was stopped before its end. Only named tests ran with them.
- Windows and macOS: nothing.
- Story 8, the documents read without SE: the tool that reads them (obs) is not here. With a stand-in for it the walk passes, and each link leads somewhere. Nobody saw the page that obs itself makes of them.
- Since the small process is gone, no test goes from a wish to a program that runs in one session.
- With the release rule switched off, a push should pass: no test shows it.
- Four texts wait for a look, for something that they rest on has changed: use cases 11 and 16, and two parts of the old plan. `se check --trace` names each.
- A real agent: nobody saw how one goes through all chapters with this state. Two reviewers of se-flow read work with it.
- A yes that you typed: nobody plays it for you. A few rare cases are known where SE does not see an old yes of yours in a project without the flow; they stand in `prelim/list.md` on the branch `provisional/overview`.

## How to try it

On your own computer. Your installed SE stays as it is:

```
git clone -b provisional/all https://github.com/mb-89/SE.git se-all
cd se-all
./RUNME.cmd setup list
```

On Windows the last line is `.\RUNME.cmd setup list`. It builds SE into the folder `.build` of the clone, and installs nothing. Then make a small project beside it:

```
cd ..
mkdir fees
cd fees
git init
../se-all/.build/se new
../se-all/.build/se 1.0
```

On Windows the program is `..\se-all\.build\se.exe`. The last line tells you the first step. Delete both folders when you are done.

In a session of Claude the same lines work in its shell. The checks around the agent are still those of your installed SE.

Tried on Linux, from a fresh clone with an empty home. Not tried on Windows.

What a whole project met on its way through the chapters before they were written anew stands in [walk.md](walk.md). Its words on the gates no longer hold.

## The pieces

### WALK6: SE tells you when a setting has no effect

You see: When a setting stands in the wrong place of the settings file, SE now tells you. You see it when you ask for that setting: it has no effect, and SE says where it belongs.

- **Chosen: SE says this only for the setting that you ask for.** The other way: listing all misplaced settings each time. Why: the list of findings shows them all already. With your no, each answer about a setting lists all misplaced ones.

To take it out: `git revert 3d258674a`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2730: Hidden forbidden commands are found again

You see: SE again finds a forbidden command that hides behind odd brackets or in a loop. The price: SE also refuses a few harmless commands, for example some that it cannot read to the end.


To take it out: `git revert -m 1 ab257fbdd`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### CALLER1: Commands from an agent no longer count as yours

You see: What an agent does in a terminal no longer counts as done by you. A setting that it changes there stands as the change of an agent. It cannot answer a question that is meant for you.

- **Chosen: a terminal inside your editor still counts as yours when only a weak sign points to an agent.** The other way: counting it as the agent. Why: the editor sets the same sign when you type yourself. With your no, your own commands in the editor can count as those of an agent.
- **Chosen: an agent does not see the text of your open notes in the terminal.** The other way: showing it as before. Why: your notes are private. With your no, agents can read your open notes there.

To take it out: `git revert -m 1 31e1004d9`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #3030: SE checks what agents really do in Git

You see: SE now checks a commit, a merge or a push of an agent at the moment it happens. A forbidden one no longer slips through in other words, and fewer harmless commands are refused.

- **Chosen: when a repository has its own hooks in Git, SE leaves them and judges only the words of a command.** The other way: replacing your hooks. Why: they are yours. With your no, SE replaces them, and its full check works there too.
- **Chosen: when a text changes, SE looks in the background at what depends on it, and says so meanwhile.** The other way: making you wait for the result. Why: in a long history this can take minutes. With your no, each question waits until this look is done.
- **Chosen: SE refuses a commit message with a line that only SE itself may write.** The other way: accepting the line as real. Why: it would say something that nobody did. With your no, such a line counts as real.

To take it out: `git revert -m 1 11a666ec3`. Git finds 52 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### GUARD1: Agents change settings without asking you

You see: An agent changes a setting without asking you, and tells you what it was before. "se cfg undo" with the number of the change takes it back. A short list of settings still needs you.

- **Chosen: only you can loosen a short list of settings, such as the one against overwriting work on the server.** The other way: letting agents loosen these too. Why: with them work could go outside, or an agent could give your yes. With your no, agents change these too, and you can take it back.
- **Chosen: when somebody loosens one of these by hand in a file, SE waits for your yes.** The other way: the change holding at once. Why: SE cannot see who wrote the file. With your no, such a change holds at once, whoever made it.
- **Chosen: an agent must give a reason when it changes a setting of the project.** The other way: no reason. Why: you can judge the change later. With your no, such changes stand there without a reason.

To take it out: `git revert -m 1 0764149d2`. Git finds 17 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2907: Projects without SE get files everybody can read

You see: Nothing changes in how agents work for you. In a project without SE they already hand over only files that its people can read. New is only that a plain Markdown text counts as such a file.

- **Chosen: a Markdown text counts as readable without SE.** The other way: only a web page. Why: everybody can open and read it. With your no, only a web page counts.

To take it out: `git revert -m 1 c98d69b40`. Git takes it out with no clash. No test ran after that.

### #2610: Small scripts and their results stay in the project

You see: When an agent writes a small script to get a result, both now stay in the project. So you can check later where a number came from. Nothing clears these files yet, and an agent can forget one.

- **Chosen: SE does not test or check these scripts.** The other way: treating them like the code of the project. Why: an old script could stop every push. With your no, they have to stay in order like all other code.

To take it out: `git revert -m 1 68eec4410`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2903: Reports of a look back stay private

You see: SE stops a push that brings a new report of a look back at the work. Such a report holds measured times and stays on your computer. SE also refuses it in the commit of an agent.

- **Chosen: a report that a project already holds stops only a release.** The other way: stopping each push too. Why: older projects can go on working. With your no, each push stops until the old report is taken out.

To take it out: `git revert -m 1 9c74ed44f`. Git finds 14 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK7: A new project gets its name from the server

You see: A new project is called as its repository on the server. The name of the folder on your computer does not matter any more. Without a server, the folder still gives the name.


To take it out: `git revert 7de783237`. Git takes it out with no clash. No test ran after that.

### WALK8: The status shows the right next step

You see: The status bar now names the step that really comes next. It is the same step that "se next" names. Before, a project with older code could show a much later step.

- **Chosen: the earliest open step counts as the next one.** The other way: the first step with changed files. Why: code from before SE made a late step look like the current one. With your no, the status can again name a step far ahead.

To take it out: `git revert 731461a42`. Git takes it out with no clash. No test ran after that.

### WALK5: Passed tests count for their requirements at once

You see: When a step has run your tests and they passed, each requirement with a test counts as shown. This holds until the code changes. Before, SE still said that these tests had not run.

- **Chosen: one good run of your test command counts for all your tests.** The other way: running each test file once more. Why: that command is meant to run them all. With your no, each test file runs once more before it counts.
- **Chosen: a run in which SE saw no test counts for nothing.** The other way: trusting that the command ended well. Why: a command can end well and test nothing. With your no, a run without any test can count as passed.

To take it out: `git revert b9bb97e33`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK4: SE warns about names that do not exist

You see: SE warns you when a text names a requirement or story that does not exist. When something changes before a finished text, SE asks whether the text still fits. Before, it asked for the text anew.

- **Chosen: SE looks for such names only in your documents.** The other way: looking in the code too. Why: in code the same letters can mean anything. With your no, the code is searched too, with more false warnings.

To take it out: `git revert eb6ec872c`. Git finds 6 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK2: "The tests failed" now means a test failed

You see: A failed step now tells you whether a test failed or the test command was wrong. SE also runs your test command exactly as you wrote it.

- **Chosen: a step stays open when its test command was wrong and no test ran.** The other way: counting that as failed tests. Why: a wrong command passed for four failed tests in a trial. With your no, a wrong command can again pass for failed tests.
- **Chosen: when a step is marked as done, SE runs its tests again.** The other way: taking the word for it. Why: steps were accepted whose tests had never run. With your no, a step can count as done with no test behind it.
- **Chosen: after a new test command, the steps that use it open again, also in projects in chapter 6 or 7.** The other way: leaving them done. Why: the old result says nothing about the new command. With your no, they stay done with a result of the old command.

To take it out: `git revert 428bc8c74`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### PLACE1: Your stories can stand where you like

You see: You choose where your stories and your requirements stand. One line in the settings of the project names the folder, the file, or a heading in a file. Each step then reads and asks there.

- **Chosen: after you change a place, the step stays open until its text stands there.** The other way: SE moving your files for you. Why: SE does not touch your documents unasked. With your no, SE moves the files itself.
- **Chosen: the settings of the project say where each text stands.** The other way: a mark at the top of each document. Why: you see all places at once. With your no, you mark each document, and SE has to search for the marks.
- **Chosen: two steps can stand in one file, each below its own heading.** The other way: one file for each step. Why: some projects keep everything in one document. With your no, each step needs a file of its own.

To take it out: `git revert -m 1 c392ce4f7`. Git finds 15 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK1: The agent always knows the next step

You see: The agent now learns by itself what comes next, at the start and after each step. It gets what to write, where, how, and how to finish. "se next" tells you the same in short.

- **Chosen: the agent gets the full method for the next step as soon as one step ends.** The other way: only at the start and at your next message. Why: an agent that does several steps in one go had to guess. With your no, the agent has the method only for the first of several steps.
- **Chosen: in the terminal you see the long method only when you ask for it.** The other way: showing it at each step. Why: it is a page of text for each step. With your no, the long text appears at each step.

To take it out: `git revert fba055aad`. Git finds 11 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2916: Tests that create file links count as errors

You see: A test that creates a link to a file is now an error. Windows does not allow such links to a normal user, so the test would fail there.

- **Chosen: tests that did this before only give a warning.** The other way: an error that stops the push. Why: a project with old tests of this kind can go on. With your no, each of these old tests stops the push until somebody repairs it.

To take it out: `git revert -m 1 8f85193f3`. Git finds 6 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2917: SE warns when a speed measurement is missing

You see: A warning stays in the status bar while a measurement of the speed of SE could not run. It says which tool is missing. A release tries the measurement again and waits for it.

- **Chosen: a run of all tests does not repeat a missing measurement, only a release does.** The other way: repeating it at both. Why: such a run also repeats no other test that is still valid. With your no, a run of all tests takes about a minute longer.

To take it out: `git revert -m 1 ecf19f815`. Git takes it out with no clash. No test ran after that.

### DRAFT1: Your drafts no longer count as requirements

You see: SE takes nothing on a draft page for a real requirement. You mark the page with "state: draft" at its top. When SE asks about a page that could be a draft, it tells you about this mark.

- **Chosen: you mark each draft on the page itself.** The other way: one folder for all drafts. Why: you can keep your drafts where you like. With your no, drafts count as drafts only in one fixed folder.

To take it out: `git revert b9b33442f`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK9: SE notices when you change a use case

You see: When you change the text of a use case, SE now takes it as changed. Before, SE could miss the new text and ask again and again whether the use case still fits.


To take it out: `git revert 0a876549c`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2524: SE lists what is not linked yet

You see: You can see each missing link between your wishes, the design, the code and the tests. Type "/se:status S" for the list. A test that names no requirement gets a warning.


To take it out: `git revert -m 1 18caceed4`. Git finds 13 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #3042: SE runs only the tests a change needs

You see: SE runs only the tests that your change touches. Tests that cost money never start by themselves. GitHub runs no tests at a normal push, only the full set for a release.

- **Chosen: when SE cannot read which files belong to the project, it runs no tests and tells you.** The other way: testing only what it finds. Why: tests would be left out, and nobody would know. With your no, SE tests what it finds, and some tests can be missing.
- **Chosen: after an edit, SE takes at most three seconds to choose tests precisely, then it chooses more roughly.** The other way: waiting until the precise choice is ready. Why: a slow computer would hold up each edit. With your no, each edit waits as long as the choice takes.

To take it out: `git revert 11973cd09`. Git takes it out with no clash. No test ran after that.

### WALK3: A release accepts requirements written in the chapters

You see: A release now finds the requirements that stand in your chapters. Before, it said that the project had none, and stopped. At the end it still asks for your yes.

- **Chosen: a release stops when a code file says nowhere which requirement it serves, and names each such file.** The other way: letting it pass. Why: you could not see what this code is for. With your no, a release goes through with such code in it.
- **Chosen: a release takes the main branch from the server when that one is newer.** The other way: the main branch on your computer. Why: the newest work would be missing in the release. With your no, work that is only on the server can be left out.

To take it out: `git revert 36498c104`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### PUSH1: A push sends only your own branch

You see: A push sends only the branch that you are on. In a project without issues that steer the work, it reaches the main branch only when you or an agent asks for that: "se push --into main". A new project's first push sends main.

- **Chosen: an agent can bring work into the main branch by naming it, without a question to you.** The other way: a question to you each time. Why: an agent that works alone would stop and wait for you. With your no, you are asked each time, and the agent waits.
- **Chosen: where issues steer the work, SE pushes nothing directly into the main branch or the release branch.** The other way: opening both for a push there too. Why: work gets there through the merge of its issue. With your no, a push can bring work there past the issues.

To take it out: `git revert -m 1 14245fe69`. Git finds 13 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2627: Your dictation app hears everybody in a call

You see: A new Windows tool lets your dictation app hear everybody in a call, not only you. You start it with "se tool call-listener start". It has never run on a Windows computer with sound, so only you can try that.

- **Chosen: the tool is new code that agents wrote.** The other way: the file call-listener.zip that you have yourself. Why: the new code is ready and needs nothing from you. With your no, you attach your file, and it takes the place of the new code.
- **Chosen: the part that finds your sound devices (#2626) comes along, though it has no yes yet.** The other way: waiting for a yes to that part first. Why: the tool does not work without it. With your no, both parts go out again.
- **Chosen: the tool stops by itself after five seconds of loud echo.** The other way: running on until you stop it. Why: such an echo does not end by itself. With your no, you stop it by hand.

To take it out: `git revert -m 1 b77a1d03f`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2620: SE warns on a system nobody tested

You see: SE warns you when it runs on a system that nobody tested it on. The warning counts in the status bar, and the list of findings names the system. Your work and your releases go on.

- **Chosen: only Ubuntu 24.04 and 26.04 count as tested, so on Windows you see this warning.** The other way: counting Windows as tested too. Why: not all tests of SE pass on Windows yet. With your no, Windows counts as tested, and the warning there goes away.

To take it out: `git revert -m 1 3df2ad670`. Git finds 4 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2618: The install brings PowerShell 7 on Windows

You see: On Windows, the install of SE now also brings PowerShell 7. When yours is too old, it asks before it updates it. Nobody has tried this on a real Windows yet.

- **Chosen: you install Claude Code yourself, and SE tells you how.** The other way: SE installing it for you. Why: you have to sign in there yourself in any case. With your no, SE installs it, and you only sign in.
- **Chosen: when PowerShell 7 cannot be installed, the install of SE goes on and warns you.** The other way: stopping the install. Why: some Windows computers have no way to fetch it by themselves. With your no, the install stops until you have PowerShell 7.

To take it out: `git revert -m 1 cd753a27f`. Git takes it out with no clash. No test ran after that.

### #2862: The parts of SE share one written agreement

You see: Nothing changes for you. How the parts of SE talk to each other now stands in one place, so the text and the code cannot differ. Some older errors came to light there. They stand on a list for later repair.


To take it out: `git revert -m 1 42a50ec9b`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #3029: You can take back a yes in the cockpit

You see: A new button in the cockpit, "Take back the yes", opens a design again. And your yes stands when a check fails once by chance. No real agent has worked with this version yet.

- **Chosen: the new version stands only on the trial branch, and daily work keeps the old one.** The other way: using the new version for daily work now. Why: nobody has tried it with a real agent or on the real GitHub. With your no, the new version goes out of the trial branch again.

To take it out: `git revert -m 1 efad1cb3f`. Git takes it out with no clash. No test ran after that.

### #2644: a wrong line in the list of risks is named

You see: a wrong line in the list of risks is named with its place and what to do, also when somebody typed it by hand. The list takes decisions and debts too, and an entry can be accepted, merged or replaced. A bad risk no longer needs a warning sign.

- **Chosen: a wrong entry from before is only a warning at a push, and it stops a release.** The other way: stopping both. Why: a new check must not stop work that nobody touched.
- **Chosen: a list whose first lines are damaged is an error as well.** The other way: silence. Why: the list was then not read at all.

To take it out: `git revert -m 1 53f2896b4`. Git finds 14 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### LAND2: SE tests again when somebody else was faster

You see: when somebody else brings work into main while SE still tests yours, SE takes in their work and tests again by itself. Before, it stopped and you had to start it once more. Its answer says how often it tested.

- **Chosen: SE tries five times, then it stops, brings nothing in, and says that you should wait until the others are done.** The other way: going on without an end. Why: each try runs the tests again, and the flow stops after five too. With your no, name another number.
- **Chosen: When a file in your folder changes while SE tests, SE stops and tells you first.** The other way: testing again at once. Why: else you would not notice what became of that change. With your no, SE goes on, and tells you only at the end.

To take it out: `git revert e7fe7094f`. Only LAND2, FORM1, UPD1, GATEPUSH1 and the newest part of CH7 together: they came in one join.

### READS1: A changed file runs each test that reads it

You see: when a test reads files in other folders, SE now runs it as soon as one of these files changes. Before, SE missed such a test, and it could be red for hours before anybody saw it. Each run of the tests takes some ten seconds more. It holds for tests in Go, and SE still misses a test that hides where it reads.

- **Chosen: A test that names a folder outside its own runs when any file below that folder changes, and nobody has to say so.** The other way: a line in each such test file that says what it reads. Why: a missed test costs more than a slow one, and a forgotten line would go unnoticed. With your no, about 40 test files get the line, and SE refuses a new one without it.

To take it out: `git revert 19de92a8a`. Only READS1, ENDS1, WALKREST1 and SEAMS1 together, with the newest part of UPD1: they came in one join.

### UPD1: The agent takes a newer SE by itself

You see: when a newer SE is there, the agent takes it by itself between two pieces of work, and tells you in one sentence which version it took. Out went the line "Update only when the person asks for it" in the text of the agent. Your requirement F1.e says so now, with your old words beside it.

- **Chosen: The agent takes a newer SE only between two pieces of work, and tells you in one sentence.** The other way: at once, in the middle of a piece. Why: a new version can bring new checks, and work that is half done would meet them. With your no, the agent takes it as soon as it sees it.
- **Chosen: The agent asks at most five questions before a new task.** The other way: eight. Why: both numbers stood there, and fewer cost you less. With your no, it asks up to eight.

To take it out: `git revert 42f2de504`. Only LAND2, FORM1, UPD1, GATEPUSH1 and the newest part of CH7 together: they came in one join.

### SE1: three places where SE does something else than your text

You see: in three places SE does something else than your own text says: what a release does to your working folder, where SE writes, and how joined work is tested. Nothing was changed for this; you only choose.

- **Chosen: A release takes over your working folder until it ends.** The other way: your text, where a release runs in the background while work goes on. Why: nobody asked for this, and a version for the background is built but nothing starts it. With your no, you can go on working during a release.
- **Chosen: SE and its agents also write outside the project, into a folder of your user and into temporary folders.** The other way: your text, where they write only into the project and SE's own installation. Why: SE keeps its log and index there and agents need a place for drafts, but only agents allowed it. With your no, SE moves its files, and an agent gets a warning outside the project.
- **Chosen: Nothing tests work after it is joined into main, and we plan that a session joins, tests and pushes one card after the other.** The other way: tests on GitHub again. Why: you want this test and no tests on GitHub, and only this way gives both. With your no, GitHub runs these tests at each merge.

To take it out: `git revert 6e03ea993`. It holds no code, only the questions.

### SEAMS1: Chapter 7 ends only when the tests of chapter 6 are green

You see: chapter 7 ends only when the tests that chapter 6 wrote are green, and SE runs them itself. A trial with no code of its own can end with its result alone. Where you put a package off, the text of gate 7 names the tests that were left out for it. When the server does not answer, SE stops after a while, and says that your work may still arrive. Out went names, files and tools of SE's own work, and a second way to end a step in which you decide.

- **Chosen: SE checks at the end of chapter 7 that the tests of chapter 6 are green.** The other way: after each package. Why: a test over several packages turns green only with the last one it needs, and SE cannot read from your plan which one that is. With your no, each package names the tests that must be green after it, and SE runs those too.
- **Chosen: The tests of a package that you put off may stay red, when a line names the package.** The other way: a chapter that cannot end. Why: its code is not there because you said so. With your no, SE asks you to take these tests out of the plan first.
- **Chosen: Code that a trial leaves behind does not go in while no other package has code, and beside one with code SE only warns.** The other way: taking it in without a word. Why: no test looks at it, and beside other code SE cannot tell whose it is. With your no, SE takes it in and says so.
- **Chosen: A find that fits no later package becomes an issue, and a line in the risk register of the project where there are no issues.** The other way: a find that stays where it is. Why: nobody would take it up there. With your no, you name another place.
- **Chosen: The work ends with gate 7, and what is still open there is an issue, or a line in the risk register.** The other way: a chapter 8 that takes it. Why: your canvas names a chapter 8, and its steps are not in SE yet. With your no, chapter 8 is built first.
- **Chosen: SE waits one minute for a server on the web that sends nothing, ten minutes for any other, and thirty for a push.** The other way: waiting without end. Why: a push can run tests of the project on its way, and those take time. With your no, you name other times.

To take it out: `git revert a266be102`. Only READS1, ENDS1, WALKREST1 and SEAMS1 together, with the newest part of UPD1: they came in one join.

### CH7: one package after the other, as your canvas has it

You see: a package goes through design input, build and merge before SE asks for the next one. A package that is stuck waits, the others go on, and the chapter does not end without it. With the flow a package is an issue, and you bless its input and its output there. An agent blesses the input of an enabler, a spike or a tool, and a trivial package goes with your yes to the plan. In three places SE differs from your canvas: before your yes a package's tests are only named; the worker writes them first in the build, and then the code; and the worker changes no test that stands in the plan or in what you said yes to, while your canvas lets them change none at all. Out went one design, one build and one check for the whole project at once, and the check of each requirement at the end, which your canvas has in chapter 8.

- **Chosen: The design input of 7.1 only names its tests, and the worker writes them first, after your yes.** The other way: red tests that exist before you say yes. Why: your canvas has the red tests in the input, but in the flow the work on files begins only after your yes. With your no, the flow changes, and each package writes its tests before it comes to you.
- **Chosen: A project without issues on GitHub works on with no limit on time, cost or tries.** The other way: a limit that such a project sets. Why: your canvas stops the work at a limit and gives no number, and only the flow has settings for it. With your no, SE asks such a project for a limit and stops there.
- **Chosen: An extra step before the last gate reviews the texts of 7.2 and 7.3 together.** The other way: one review over the texts of the whole chapter. Why: your canvas wants it at the end of the implementation step, which can mean 7.2 or the whole chapter. With your no, the review also reads the design inputs and what got stuck.
- **Chosen: in a project without the flow SE does not see whether you said yes to a package: the agent tells you what you decide, goes on with the next package that does not need your answer, and stops when none is left.** The other way: a stop until you answered. Why: your canvas says that the work never stops to wait for an answer, and only an issue keeps your yes. With your no, SE stops at each package until you answer in your terminal.
- **Chosen: A package's tests stand beside its code.** The other way: all tests in one folder. Why: that folder holds the tests of the plan, and a change there means that the plan was changed. With your no, SE has to learn which files in that one folder belong to the plan and which to a package.

To take it out: `git revert d159dbbf0`. Only CH6 and CH7 together: each one alone does not build.

### CH6: interfaces, integration tests and the plan, as your canvas has them

You see: each step of chapter 6 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for. You decide on the usage and on the plan: the step says so, and its issue waits for you. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, the notes about interfaces that no step reads, and "Skipped" with a reason of one's own.

- **Chosen: The step 6.3 asks every project about a hub between its elements.** The other way: a hub only where the design has one. Why: your canvas has it in the step, but it may be only how SE is built, and a small program has none. With your no, 6.3 asks for a hub only where the design has one.

To take it out: `git revert afe08a46d`. Only CH6 and CH7 together: each one alone does not build.

### CH5: from the matrix to the elements, as your canvas has it

You see: each step of chapter 5 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for: the matrix, the spikes, the combinations, a record for each decision, the elements, and the fit with every requirement. You decide on the result of the matrix, the budget and the value calls of the spikes, the rating of each decision, and the choice among the groupings. SE refuses a direct link from a requirement to an element. A risky decision needs a tripwire and a fallback. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, and the skip of a step for a reason of one's own.

- **Chosen: 5.5 and 5.6 are always done in full.** The other way: a shorter way for a small change. Why: your canvas has the shorter way and does not say who calls a change small. With your no, you say who calls it small, and the shorter way opens.
- **Chosen: You are asked for the winner in 5.3 only when it is another line than the one that you blessed in 5.1.** The other way: your word on it each time. Why: your canvas has the winner declared there and does not say by whom. With your no, 5.3 asks you each time.
- **Chosen: In 5.6 a situation from your quality list that nothing in the design takes care of is a failure, and you decide what becomes of it.** The other way: an agent that sends the work back. Why: your canvas says that a failure sends the work back, and not what one is or who does it. With your no, you say what a failure is, and the agent acts on it.

To take it out: `git revert 319a1c77b`. Only CH4 and CH5 together: each one alone does not build.

### CH4: functions, criteria, options and candidates, as your canvas has them

You see: each step of chapter 4 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for: the functions with their typed flows and clusters, the criteria with their weights, the options with source and evidence, the box with its candidates. You confirm the clusters, every judgment between two criteria, and the fits and the lines through the box. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, and "Skipped" with a reason of one's own. The names of old systems and settings of SE itself no longer show in other projects.

- **Chosen: Step 4.1 asks for the design rules, as DR1, DR2 and so on.** The other way: another step, or none. Why: 5.6 sends requirements to a design rule of chapter 4, and your canvas does not say which step writes one. With your no, you name the step that writes them.

To take it out: `git revert 51244d532`. Only CH4 and CH5 together: each one alone does not build.

### FORM1: A requirement that lacks something is an error at once

You see: a requirement of chapter 3 that lacks something, such as why it is there or how it is checked, is an error as soon as the file is saved. SE names the requirement, the line and what is missing. Before, you heard of it only when the step ended. Nobody tried how it looks in the editor.

- **Chosen: Unfinished work cannot be pushed: a requirement that is only a number, one marked as a draft and one put off for later are errors too.** The other way: a warning until the step ends. Why: you answered on 24 December that a requirement off its form is an error, and that an error stops a push. You did not name drafts. With your no, it is a warning until the step ends, and unfinished work can be pushed.
- **Chosen: What already stood there at the last push is only a warning.** The other way: an error for everything at once. Why: else the first push after the update stops for what nobody touched. With your no, old requirements stop the push as well.
- **Chosen: Only the requirements of chapter 3 are checked so.** The other way: every list in every chapter. Why: your answer names requirements and risks, and a wrong risk in the register is an error already. With your no, name the other lists.

To take it out: `git revert a9565e89c`. Only LAND2, FORM1, UPD1, GATEPUSH1 and the newest part of CH7 together: they came in one join.

### CH3: a requirement has all its fields again

You see: a requirement has all its fields again: kind, phase, verification, why, from and what it adds. The matrix has all nine qualities and all phases. Constraints and interfaces have their own letters. Out went what agents had added: their way to do each step, the lines that let you skip 3.1, 3.3 and 3.4, the example that each check had to have, the number that each quality had to have, and the second list of assumptions.

- **Chosen: No step asks a project to write its glossary.** The other way: a step that asks for it. Why: your canvas says that terms live only in the glossary, but none of its steps writes one. With your no, you name the step that writes the glossary.
- **Chosen: The scenario of a quality and its measure stand in the sentence of the requirement.** The other way: a field of their own in the record. Why: 5.6 takes the scenario from chapter 3, but your record card has no field for it. With your no, each quality gets one more field, also those of SE.

To take it out: `git revert f80d241cf`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

### CH2: your stories, the context and the use cases, as your canvas has them

You see: a story has its number, its want, its steps and what it assumes. The context is a diagram with what crosses each way. A use case has its variations, and says what it relies on and touches. Out went what agents had added: their way to do each step, the failures inside a story, and the two short tables in place of the diagram.


To take it out: `git revert 05d9e540e`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

### CH1: every project walks the chapters, from 1.0 on

You see: every project walks all chapters from step 1.0 on. The small process of five steps is gone; an old project keeps its history and goes on at 1.0. Steps 1.0 to 1.9 ask for what your canvas says, 1.2 also for the problem with its evidence, and show the rest as "open, the person decides". A trial with a program of 28 lines gave 55 files beside it, so SE is much for a very small thing. Out went what agents had added: their way to do each step, the lines that let you skip 1.4 and 1.8, the second list of risks, and their own words in the method cards.

- **Chosen: At its kickoff each project takes over the goals that your canvas gives for the chapter.** The other way: goals that each project writes for itself. Why: your canvas has goals on each sheet, and also says that the kickoff writes them down, so both can be meant. With your no, the kickoff asks each project for its own goals.

To take it out: `git revert 16a575d1b`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

### WALKREST1: You hear when nobody with a fresh eye looked at a step

You see: where your canvas wants a fresh agent, such as for the marks of the matrix, the step ends only when one did it. The page says so on a line of its own, with what that agent got to read. When nobody did, the step stays open and says whom to start with which files. An agent that can start nobody writes why. Then the step ends, and the gate names it to you under "Not met". SE believes the line; it cannot see the other agent.

- **Chosen: A cluster whose search the rule of 4.3 lets go passes gate 4.** The other way: failing there. Why: the rule of the step is the more exact one. With your no, each cluster is searched.
- **Chosen: You say yes to the matrix of 5.1 before the spikes, and again when the text of 5.1 changes after them.** The other way: one yes after them. Why: the spikes read the matrix. With your no, 5.1 and 5.2 become one step.
- **Chosen: A requirement that binds every function is a design rule in 4.1 without owner and version.** The other way: a list of its own. Why: your step 5.6 sends it there. With your no, it stands in 5.6.
- **Chosen: Where a project has no tool for a step, the agent works by hand.** The other way: waiting. Why: your canvas names tools that no project has yet. With your no, the step waits.
- **Chosen: A close call that rests only on weights is named in 5.1, and your yes there decides it.** The other way: a question of its own. Why: no spike tests a weight, so 5.2 may be left out. With your no, 5.2 cannot be left out for it.
- **Chosen: A "no" with its reason ends the step, and the gate tells you.** The other way: a step that stays open. Why: an agent that can start no other one was stuck, or wrote something untrue. With your no, the step waits until somebody fresh looked.
- **Chosen: The page says yes or no on a line of its own.** The other way: SE reading the sentence. Why: a program cannot tell an honest sentence from a no. With your no, SE looks for words.
- **Chosen: Each open part of chapter 1 says what holds until you answer.** The other way: only "open". Why: agents could only guess. With your no, your sentence takes its place.
- **Chosen: A gap that the search fills is taken out of 1.3 first.** The other way: going on. Why: the claim would be false. With your no, both stand side by side.

To take it out: `git revert 82988252e`. Only READS1, ENDS1, WALKREST1 and SEAMS1 together, with the newest part of UPD1: they came in one join.

### ENDS1: A step that is left out asks nothing of you

You see: when a step is left out because its rule allows it, SE no longer waits there for your yes. The gate of the chapter tells you which step was left out, what you would have decided in it, and the reason of the agent. It also names a line that says "none" where you would have decided something else. The agent can also write an output in the order in which SE asks for it.

- **Chosen: SE does not check whether the reason for leaving a step out is true, and shows it to you at the gate.** The other way: asking you at the step. Why: a step that is left out has nothing to decide, and SE cannot judge the reason. With your no, SE waits for your yes at each such step again.

To take it out: `git revert c2dd91591`. Only READS1, ENDS1, WALKREST1 and SEAMS1 together, with the newest part of UPD1: they came in one join.

### GATEPUSH1: A gate that you pass sends the work to the server

You see: when you pass a gate in your own terminal, SE sends the work to the server at once, and the answer says what the server has now. A step still only saves its work and sends nothing. In a project with the flow nothing changes for you: there your yes to the issue brings the work in.

- **Chosen: A gate that you passed stays passed when the work cannot be sent, and SE says why and how to send it later.** The other way: a gate that is open again. Why: your yes is on the work, and a server that does not answer changes nothing in it. With your no, the gate waits until the work is on the server.
- **Chosen: SE sends at a gate only what it would send at any other time, after the same checks.** The other way: a way of its own for gates. Why: nothing should get out through a gate that is stopped elsewhere. With your no, a gate sends the work whatever the checks say.

To take it out: `git revert a0209c8fc`. Only LAND2, FORM1, UPD1, GATEPUSH1 and the newest part of CH7 together: they came in one join.

### GATES1: a gate is one issue, and nothing after it starts before you passed it

You see: a gate is one more issue, and nothing after it starts until it has passed. Fresh reviewers go through the eight rounds of your method. What is not met stands first in your text, in their words, and SE does not stop your yes. Then you read what the chapter is, what they found, what stays open, and every item of the backlog with its reason. Bless passes the gate. Send it back, and the same issue is worked again. Listed fixes become one issue with no second review, and the next chapter waits for it. A gate that has passed stays passed. Your yes in the chat counts, and the agent writes it on the issue. In the first four chapters the agent stops after each step. Out went what agents had added: work behind an open gate, a "failed" of an agent that brought a new round without you, and the yes with a number in the chat.

- **Chosen: Only a clear yes of the reviewers counts as met.** The other way: taking "yes, but" as met. Why: you should hear of each "but" before you decide. With your no, a "yes, but" counts as met.

To take it out: `git revert e0af4aa77`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

## Tests

All on Linux, with the real agent out of reach. None on Windows.

- **The first three pieces after #3029, and #2618:** 1418 tests chosen by what changed, 1322 passed, 95 did not run, 1 failed. That one is a time limit on a busy machine; it passed alone.
- **#2524 to #2917:** 1954 chosen, 1783 passed, none failed, 171 did not run.
- **#3029 and the limit of #3042:** 20 chosen, 5 passed, none failed, 15 did not run. With the real programs, 3 of these ran and passed.
- **PUSH1 to WALK4, on the joined state:** 1837 chosen, 1754 passed, none failed, 83 did not run. 29 more had passed before on the same files. A first run had shown 62 failed tests from six causes; all six are repaired.
- **The gate (#2516), on the joined state:** 2061 chosen, 1909 passed, 3 failed, 149 did not run. Two of the three asked for an old text; they are corrected and pass. The third is a giant command line that the guard was too slow for; #3030 mends it.
- **#3030, by the session that joined it:** 2091 chosen, 1868 passed, 1 failed, 222 did not run. The one is repaired.
- **The gate to WALK6 on top of #3030:** 2168 chosen, 2034 passed, 3 failed, 131 did not run. The three asked for the state before the settings; they are corrected and pass. The last commit of the gate has a run of its own: 84 chosen, 83 passed, 1 did not run.
- **QRESULT1, WALK7, WALK8 and WALK9, on the joined state:** 852 chosen, 842 passed, none failed, 10 did not run. The new words beside the old requirements have a run of their own: 3 chosen, 3 passed.
- **CALLER1, on the joined state:** the 149 tests that its change names: 138 passed, none failed, 11 did not run. With the real programs 50 of the named tests ran: 49 passed, 1 failed. That one failed before too: it expects the settings of before, and the next piece about the guards mends it.
- **The second part of the gate, the push beside the flow, DRAFT1 and PLACE1, on the joined state:** 1871 chosen, 1795 passed, none failed, 76 did not run.
- **The simple gate and chapters 1 to 3, on the joined state:** 2430 chosen, 2246 passed, none failed, 184 did not run. The last repairs of the gate have runs of their own. Over the first two: 1751 chosen, 1687 passed, 1 failed, 63 did not run. That one counts how often SE writes while files change; alone it passed 32 times of 32. Why it failed once is not proved. Over the last: 112 chosen, 110 passed, none failed, 2 did not run. With the real programs, the walks of stories 2 and 3 pass, and that of story 8 with a stand-in for obs.
- **Chapters 4 and 5, on the joined state:** 1720 chosen, 1675 passed, none failed, 45 did not run. The 67 test files that read the source of other parts ran by name: 424 tests, 372 passed, none failed, 52 did not run. With the real programs, the walks of stories 2, 3 and 8 pass, story 8 with a stand-in for obs.
- **Chapters 6 and 7:** the session that ported them ran 2461 tests on the state with all seven chapters: 2298 passed, none failed, 163 did not run. The join changed no code after that, only one test. Run once more on the joined state: 293 tests by name in the parts that the first run had not chosen, 246 passed, none failed, 47 did not run; the 67 files that read the source of other parts, 372 passed, none failed, 52 did not run; the walks of stories 2, 3 and 8, all 16 pass, story 8 with a stand-in for obs.
- **The last batch (LAND2, FORM1, UPD1, GATEPUSH1, and what a newcomer found), on the joined state:** 2027 chosen, 1961 passed, none failed, 66 did not run. The 67 files that read the source of other parts: 376 passed, none failed, 52 did not run. The walks of stories 2, 3 and 8: all 16 pass, story 8 with a stand-in for obs.
- **The night's last join (READS1, ENDS1, WALKREST1, SEAMS1), on the joined state:** in two runs, for the join came in two parts. The first: 2133 chosen, 1992 passed, none failed, 141 did not run. The second: 1848 chosen, 1748 passed, none failed, 100 did not run. The 67 files that read the source of other parts: 379 passed, none failed, 52 did not run. The walks of stories 2, 3 and 8: all 16 pass, story 8 with a stand-in for obs. The tests with the real programs: 335 passed, 1 failed, 32 did not run. The one asks for a line in a GitHub workflow that is left out on purpose.
- **The release (WALK3)** was tried in the project of the walk: it goes up to the question for your yes. Nobody answered it.

What does not run needs mostly the real programs, a paid agent, or a tool that is not here.
