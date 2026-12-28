# Everything that is built and waits for you, in one place

**Bottom line: this branch, `provisional/all`, holds SE with the pieces below. Each choice in it is provisional: you can say no to each one.** `main` stays as it is.

## Where it stands

**What is in:** 33 pieces. With them a project goes from its vision to the question for your yes to the release, by the commands of SE.

**What stays outside**, each on a branch of its own under `provisional/`:

| What | Branch |
| --- | --- |
| the process in the words of your canvas, chapter by chapter, and the small process gone (in work) | `canvas-base` and a branch for each group of chapters |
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
- A real agent: nobody saw how one goes through all chapters with this state. Two reviewers of se-flow read work with it.
- A yes that you typed: nobody plays it for you.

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
../se-all/.build/se need
```

On Windows the program is `..\se-all\.build\se.exe`. The last line tells you the first step. Delete both folders when you are done.

In a session of Claude the same lines work in its shell. The checks around the agent are still those of your installed SE.

Tried on Linux, from a fresh clone with an empty home. Not tried on Windows.

What a whole project meets on its way through the chapters stands in [walk.md](walk.md).

## The pieces

### #3042: the first edit of a Go file may start three programs, where one was allowed

You see: SE runs the tests that a change touches, tests that cost money never start by themselves, and GitHub runs no tests of its own.

- **Chosen: the first edit of a program file may start three programs.** The other way: one, as the test asked until now. Why: the new choice of tests asks for the parts, their tests and their types.
- **Chosen: when the choice of tests breaks, SE says so.** The other way: going on in silence. Why: else you would think that all was tested.
- **Chosen: an edit waits 3 seconds at most for that choice.** The other way: waiting until it is done. Why: a slow computer would hold up each edit.
- **Chosen: when SE cannot read which files a project has, it stops, in a project of any language.** The other way: testing what it finds. Why: it would leave out tests and not know it.

To take it out: `git revert 11973cd09`. Git takes it out with no clash. No test ran after that.

### #3029: the newest tool that gives agents work, checks and merges it

You see: a new button, "Take back the yes", and a yes that stands when a check fails once by chance.

- **Chosen: only the copy of the tool on this branch is new.** The other way: a new tool for the work of today. Why: nobody has tried it with a real agent or on the real GitHub. With your no, this commit is taken back, and the tool of today stays.
- **Chosen: a second agent reads each new design.** The other way: no second reader. Why: the new tool does it by itself, and it costs about 100,000 tokens for each design. With your no, it can be switched off.

To take it out: `git revert -m 1 efad1cb3f`. Git takes it out with no clash. No test ran after that.

### #2862: the contracts between the parts of SE stand in one place

You see: nothing in the use of SE; the page of the contracts is written from the code, so the two cannot differ.

- **Chosen: the errors that stood there before are kept in a list that only gets shorter.** The other way: repairing all of them now. Why: the one source shows errors that the copy hid. With your no, they are repaired first, and this waits for that.
- **Chosen: a name that the old plan does not know is a warning.** The other way: an error. Why: the plan is older than the names. With your no, the plan is brought up to date first.

To take it out: `git revert -m 1 42a50ec9b`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2907: an agent gives a project without SE only files that its people can use

You see: in a project without SE, an agent hands over a page or a Markdown text, and no source that needs SE.

- **Chosen: Markdown counts as usable too.** The other way: one HTML page only. Why: everybody can read it without SE. With your no, only an HTML page counts, and the test asks for it again.

To take it out: `git revert -m 1 c98d69b40`. Git takes it out with no clash. No test ran after that.

### #2627: a Windows tool that lets your dictation app hear everybody in a call

You see: the command "se tool call-listener start"; it does nothing until you start it.

- **Chosen: OP1: the new code.** The other way: your own file call-listener.zip. Why: the new code is built and needs nothing from you. With your no, you attach your file, and it takes the place of the new code.
- **Chosen: the frame of the tool (#2626) comes along.** The other way: waiting for its own yes. Why: the tool does not work without it. With your no, both go.
- **Chosen: the tool ends by itself at a loud echo of 5 seconds.** The other way: going on. Why: such an echo does not end by itself. With your no, you end it by hand.

To take it out: `git revert -m 1 b77a1d03f`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2618: the install brings the programs that SE needs, PowerShell 7 on Windows too

You see: on Windows the install also brings PowerShell 7, and it asks before it updates an old one.

- **Chosen: OP1: the install does not bring Claude Code.** The other way: installing it too. Why: you have to sign in yourself anyway. With your no, the install brings it, and you only sign in.
- **Chosen: without PowerShell 7 the install goes on and warns.** The other way: stopping. Why: on a Windows with no package manager SE could not be installed any more. With your no, the install stops there.

To take it out: `git revert -m 1 cd753a27f`. Git takes it out with no clash. No test ran after that.

### #2524: SE lists each missing link between wishes, design, code and tests

You see: "/se:status S" lists what is missing, and a test that names no requirement gets a warning.

- **Chosen: the rule keeps the number chk-100.** The other way: a later number. Why: the design that you saw shows it. With your no, the three rules after it each move up by one number.

To take it out: `git revert -m 1 18caceed4`. Git finds 12 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2916: a test that makes a link to a file is an error

You see: a new error, chk-101, for tests that make such links, because Windows does not allow them to a normal user.

- **Chosen: a link that was there before is only a warning.** The other way: an error that stops the push. Why: a project with old links can go on, and their number can only fall. With your no, each old link stops the push.
- **Chosen: the rule has the number chk-101.** The other way: chk-100. Why: two other issues took the same number, and #2524 came first. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 8f85193f3`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2903: a look back at the work stays out of version control

You see: a push stops at a new report of a look back; such a report holds measured times.

- **Chosen: a report that the project already holds stops no push, only a release.** The other way: stopping each push. Why: old projects can go on working. With your no, the push stops too.
- **Chosen: a draft that is not in Git stops only the commit that takes it.** The other way: each commit. Why: your own draft in the folder would stop every commit of an agent. With your no, each commit stops.
- **Chosen: the rule has the number chk-102.** The other way: chk-100. Why: two other issues come before it. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 9c74ed44f`. Git finds 14 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2620: a warning on a system that nobody tested SE on

You see: one more in the count of the status bar; the list of the findings names the system.

- **Chosen: the start of a session says no word.** The other way: a line at the start. Why: the design makes it a finding, and the start shows none. With your no, a line at the start is a small addition.
- **Chosen: only Ubuntu 24.04 and 26.04 count as tested.** The other way: Windows too. Why: not all tests pass on Windows yet. With your no, Windows goes on the list, and its warning goes.
- **Chosen: the rule has the number chk-103.** The other way: chk-100. Why: three other issues come before it. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 3df2ad670`. Git finds 4 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2610: an agent keeps its small scripts and what they gave, in the project

You see: a folder docs/scripts/ with a folder for each branch, so you find later where a result came from.

- **Chosen: SE runs no test in that folder.** The other way: treating the scripts as code of the project. Why: an old script could stop every push. With your no, the scripts have to stay in order like all other code.

To take it out: `git revert -m 1 68eec4410`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2917: a measurement that did not run is a warning, and a release waits for it

You see: a warning in the status bar while a measurement is missing, with the tool that it needs.

- **Chosen: "se test --all" does not run a missing measurement again, a release does.** The other way: both. Why: "--all" means the same as no name today. With your no, "--all" runs it too, and takes a minute more.
- **Chosen: a warning closes when its test is gone.** The other way: when one run did not name the test. Why: a run for another test closed it by mistake. With your no, it closes more easily, and one can be missed.

To take it out: `git revert -m 1 ecf19f815`. Git takes it out with no clash. No test ran after that.

### PUSH1: a push goes to your own branch

You see: a push sends only the branch you are on, also in a project where issues steer the work. Work goes into the main branch only when you or your agent name it: "se push --into main".

- **Chosen: OP1: an open error also stops the push of your own branch.** The other way: a warning there. Why: you learn of it early, and a project of the flow does the same.
- **Chosen: a push into main is asked for with the words "se push --into main".** The other way: a question each time. Why: a question stops an agent that works alone.
- **Chosen: where issues steer the work, a branch that no issue names goes too, with a warning.** The other way: a refusal. Why: provisional work has branches of its own.
- **Chosen: where issues steer the work, the main branch and the release branch stay closed for a push, also with "--into".** The other way: opening them with the rest. Why: only the merge after your yes writes the main branch there.
- **Chosen: the checks look at the work as it would be after a merge.** The other way: at the branch alone. Why: a fault that only the merge makes shows early.
- **Chosen: a project can name another branch that its work goes into, for a time.** The other way: main always. Why: a long piece of work can then stay out of main.
- **Chosen: with several servers the one that your branch follows counts, else the one called "origin".** The other way: a question each time. Why: Git goes the same way.
- **Chosen: the very first push of a new project still sends main.** The other way: a refusal. Why: the server is empty then, and a new project begins on main.

To take it out: `git revert -m 1 14245fe69`. Git finds 11 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2730: no hidden command gets past the guard

You see: a command that hides a forbidden one behind odd brackets or in a loop is refused again.

- **Chosen: a line that SE cannot read to its end is refused.** The other way: being let through. Why: a forbidden command could hide in it.
- **Chosen: the name in a loop stands for each value that it can have.** The other way: only the last one. Why: one of them may be the forbidden place. A few harmless lines are refused with it.
- **Chosen: the reading of PowerShell lines stays out.** The other way: coming along. Why: this piece only brings back what the old guard could do.

To take it out: `git revert -m 1 ab257fbdd`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK1: an agent knows what comes next, and how it is done

You see: an agent knows at the start of a session, and after each step, what comes next: what to write, where, how it is done, and the command that ends it. "se next" tells you the same in short.

- **Chosen: an agent gets the "how" of the next step with the answer that ends the one before.** The other way: only at the start of a session and at your next message. Why: an agent that does several steps in one go had to guess the method.
- **Chosen: you do not get that long text at the terminal unasked, but with "se 4.1 -h".** The other way: showing it to everybody. Why: it is a page for each step.
- **Chosen: a step that wants something written says so with its name.** The other way: its number alone. Why: "4.1" says nothing to a reader.

To take it out: `git revert fba055aad`. Git finds 9 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK2: your test command as you wrote it, and red that means red

You see: a step that runs tests takes your test command as you wrote it, and "the tests are red" means that a test failed, not that the command was wrong.

- **Chosen: a command that is called wrongly ends no step.** The other way: counting as red. Why: in the walk a usage text passed for four failed tests.
- **Chosen: where SE cannot see whether a test ran, as with a tool that it does not know, the step ends with a warning that shows the last lines.** The other way: a refusal. Why: SE cannot know every test tool, and the work should go on.
- **Chosen: a step that you mark as done runs its tests again.** The other way: taking your word. Why: "it holds" was accepted for tests that had never run.
- **Chosen: a new test command opens the steps that run it once more.** The other way: leaving them green. Why: the red of the old command says nothing of the new one. A project in chapter 6 or 7 sees these two steps open once after the update.
- **Chosen: files that a test run leaves behind, such as the caches of Python, belong to no step.** The other way: opening the step again. Why: a project that was there before SE has them in no ignore list.

To take it out: `git revert 428bc8c74`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK3: the release finds your requirements and your main branch

You see: "se release" goes through for a project that has its requirements in the chapters, also from a clone that has no main branch of its own. Then it asks for your yes.

- **Chosen: a requirement in a chapter counts everywhere as one.** The other way: only a page of its own in the folder for requirements. Why: the check of links knew them already, and the release said that there was none.
- **Chosen: code that names no requirement still stops the release, and each file is named.** The other way: letting it pass. Why: this is what the check is for. The way out is one line in the file.
- **Chosen: an empty code file needs no such line.** The other way: being named with the others. Why: it does nothing that somebody could have asked for.
- **Chosen: the release takes the main branch as the remote has it, when that is newer.** The other way: the one on this computer. Why: else it would lack the newest work, or find no main branch at all.

To take it out: `git revert 36498c104`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK4: names that nothing has, and texts that still hold

You see: SE tells you when a text names an item that does not exist, and after a change it asks whether the next text still holds, instead of asking for it anew.

- **Chosen: a name that nothing has gives a warning at the end of the step.** The other way: stopping the step. Why: such a name can also be a word of the project itself.
- **Chosen: the names are looked for in the documents alone.** The other way: in the code too. Why: in code the same letters can be the name of anything.
- **Chosen: the name of another item is no example in a check.** The other way: counting for its number. Why: "as UC9 says" gives nobody a value to try. In quotes it still counts.
- **Chosen: a step whose text stands, and where only something before it changed, offers both ways: it still holds, or change it.** The other way: "write it". Why: the text is there already.
- **Chosen: the list of the work packages is where a package stands.** The other way: the first page that names one. Why: the check of links said that a package serves nothing, though its list names what it serves.

To take it out: `git revert eb6ec872c`. Git finds 4 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #3030: Git itself judges what an agent commits, merges and pushes

You see: Git itself judges a commit, a merge and a push of an agent, where they happen, so a forbidden one does not slip through in another form, and a harmless line is no longer refused for its words.

- **Chosen: the hooks of Git judge the act.** The other way: SE reading each line for it. Why: a line can be written in endless ways, and the act is always the same.
- **Chosen: the branch that work lands in is kept by these hooks too.** The other way: the main branch alone. Why: the piece on pushes gave that branch the same protection.
- **Chosen: a repository with hooks of its own keeps them, and there SE judges the words of the line as before.** The other way: taking the place of those hooks. Why: they are yours.
- **Chosen: the hook lets Git LFS do its part after the check.** The other way: leaving that out. Why: the large files of a push would stay on your computer.
- **Chosen: a call waits for its check, and a line that is too long to read is refused.** The other way: being let through. Why: a forbidden command could hide in it.
- **Chosen: a line in a commit message that looks like a record of SE is refused.** The other way: being taken as one. Why: it would say something that nobody did.
- **Chosen: the look at what rests on a changed text runs beside your work, and says so while it is not done.** The other way: holding up each question. Why: on a long history it can take minutes.
- **Chosen: the y at a prompt of SE is yours: a release and a setting for the whole project do not take it from an agent.** The other way: any y. Why: it was built before you said that agents may change every setting, and the piece on settings changes that part next.
- **Chosen: no test starts a paid session of an agent unless SE_PAID=1 asks for it.** The other way: each real test. Why: paid agents run in a release and in an overhaul alone.

To take it out: `git revert -m 1 11a666ec3`. Git finds 39 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### #2516: you say yes at the end of a chapter

You see: at the end of each chapter you get a short text and say yes in the chat. The text shows each thing that the chapter must prove. After a small change that a second agent found right, your yes stands.

- **Chosen: the work goes on while a chapter waits for your yes.** The other way: a stop at each chapter. Why: nobody waits for you.
- **Chosen: you say yes in the chat with the number that stands under the text.** The other way: a yes in any words. Why: the number shows which text you mean, and no agent can say it for you.
- **Chosen: a yes stands when you write something else after it, unless your words could take it back.** The other way: only your very last message. Why: two chapters can wait at the same time.
- **Chosen: your yes stands after a small change that a second agent found right.** The other way: asking you again. Why: you want few questions.
- **Chosen: you are asked again when a decision of the chapter changed, when the review of the change failed, or when something changed that nobody read.** The other way: the old yes that stands. Why: a yes must not cover what you never saw.
- **Chosen: a report that only gets a word more keeps your yes.** The other way: asking you again. Why: nothing that you said yes to changed.
- **Chosen: the text lists every thing that the chapter must prove, also those that are fine.** The other way: only what is missing. Why: you see what your yes rests on.
- **Chosen: a thing that the review does not mention is named, and you can still say yes.** The other way: a stop. Why: SE warns and does not block.
- **Chosen: an answer that SE cannot match to its question counts as missing.** The other way: a guess by its place in the list. Why: a guess showed you wrong answers.
- **Chosen: a chapter that changed after its review still comes to you, with that sentence at the top.** The other way: a refusal. Why: SE warns and does not block.
- **Chosen: a chapter whose review failed comes to you only when you ask for it.** The other way: never. Why: you can decide to live with a fault.
- **Chosen: when the review that counts is gone from the history, you are asked.** The other way: an older yes of yours that still counts. Why: it was for another text.
- **Chosen: after a merge by hand on GitHub SE asks you once more, in an issue with the next number.** The other way: the same name again. Why: a name goes to one issue only.
- **Chosen: when GitHub cannot be reached, SE prepares the issue and says that its name is a guess.** The other way: a stop. Why: the work goes on.
- **Chosen: an agent closes the notes that it knows, and writes down why.** The other way: you reading each one. Why: most notes come from agents.
- **Chosen: a note that nobody can judge stays open for the next look back at the work.** The other way: a stop of the chapter. Why: a note must not hold up a chapter.
- **Chosen: in a project where issues steer the work, the issue stays first, and the next step stands in one line after it.** The other way: the step alone. Why: the issues say who does what.
- **Chosen: the new sentences about the gate stand beside the old requirements until you say yes.** The other way: a change of the requirements now. Why: they are yours.

To take it out: `git revert -m 1 ef6e73d61`. Git finds 33 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK5: a passed test run counts for your requirements

You see: when a step has run your tests and they passed, SE counts each requirement with a test as shown, until the code changes.

- **Chosen: one pass of your test command counts for every test.** The other way: asking you to run each test file once more. Why: the chapter says that this command runs them all.
- **Chosen: a run in which SE saw no test counts for none.** The other way: taking the good end of the command. Why: a command can end well and test nothing.

To take it out: `git revert b9bb97e33`. Git takes it out with no clash. No test ran after that.

### #2644: the form of a risk

You see: a wrong line in the list of risks is named with its place and what to do, also when somebody typed it by hand.

- **Chosen: an entry has a type, a text, how likely, how bad, the sign that it comes true, a plan, a source, a test and a state.** The other way: the longer draft with title, owner and dates. Why: nothing reads more than these.
- **Chosen: a risk that is bad (4 or 5) needs the sign that it comes true, also when you accepted it.** The other way: a warning. Why: the release names such risks.
- **Chosen: a wrong entry from before is only a warning at a push, and it stops a release.** The other way: stopping both. Why: a new check must not stop work that nobody touched.
- **Chosen: a list whose first lines are damaged is an error as well.** The other way: silence. Why: the list was then not read at all.

To take it out: `git revert -m 1 53f2896b4`. Git takes it out with no clash. No test ran after that.

### #2515: the lists of what a chapter must show

You see: at the end of a chapter SE names each thing that the chapter must show, so nobody makes the list up.

- **Chosen: OP1: six lines of chapters 6 and 7 say your thought in words for any project.** The other way: the words of the board. Why: another project cannot answer them, for they name inner parts of SE.
- **Chosen: the gate asks for a verdict on each line too.** The other way: asking only once, at the preparation. Why: the one who reviews must judge the same things.

To take it out: `git revert -m 1 8b5feda8d`. Git finds 4 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### GUIDE1: how to do each step of chapters 1 to 3

You see: the agent knows how to work out your vision, your stories and your requirements with you, step by step, as it does for the later chapters.

- **Chosen: OP1: 32 lines of the guidance are not on your board and are marked so.** The other way: only your own lines. Why: without them the agent learns what SE asks for only when SE refuses its work.
- **Chosen: the guidance names method cards that SE does not bring along.** The other way: leaving the names out. Why: the later chapters do the same, and an agent mostly knows the methods.

To take it out: `git revert -m 1 8bfc06788`. Git takes it out with no clash. No test ran after that.

### GUARD1: the agent sets what the work needs, and you can take it back

You see: an agent changes a setting without asking. It says what it was before, and "se cfg undo" with the number brings it back.

- **Chosen: an agent changes every setting except a short list that opens a way to the outside or could forge your yes.** The other way: asking you each time. Why: you want no settings stopped for agents.
- **Chosen: an agent must give a reason for a project setting and for a guard.** The other way: no reason. Why: you can judge it later.
- **Chosen: a setting of the short list becomes weaker only by your yes with a number, and an agent may make it stricter.** The other way: a free hand there too. Why: these settings guard pushes, releases and your yes.
- **Chosen: a setting of the short list that somebody weakened by hand in a file waits for your yes.** The other way: holding at once. Why: SE cannot see who wrote the file.
- **Chosen: in a shell, the old command for settings refuses the short list for everybody and names the new one.** The other way: asking there. Why: SE cannot tell you from an agent there.
- **Chosen: the test command and the rules about the shell are free for agents.** The other way: being on the short list. Why: they open no way to the outside.
- **Chosen: a project setting that you type in a terminal is set with no extra question.** The other way: asking y or n. Why: you can undo it.
- **Chosen: a message that an agent sends into the chat to change a setting is refused.** The other way: a warning. Why: it would count as your own word.
- **Chosen: the short list has 14 entries: seven that open a way to the outside, five that guard your own yes, and two about pushes to main that leave it with the next piece.** The other way: the two leaving it now. Why: the hooks of Git do not yet judge a push to main by its open errors.
- **Chosen: what you decided about settings and guards stands beside the new words.** The other way: the new words taking their place. Why: only you change a requirement.

To take it out: `git revert -m 1 0764149d2`. Git finds 8 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### WALK6: a setting in the wrong place is named

You see: a setting that stands in the wrong place of the file no longer fails in silence: when somebody asks for that setting, SE says that the value has no effect, and where it belongs.

- **Chosen: the answer says so only for a setting with the same name.** The other way: listing every wrong line each time. Why: the list of findings has them all already.
- **Chosen: texts of SE name the newer command for settings.** The other way: the older one, which still works. Why: only the newer one says how a change is taken back.

To take it out: `git revert 3d258674a`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### QRESULT1: each number that you asked for is measured

You see: each number that you asked for is measured. Before a project is done, a wish such as "it starts in one second" needs its measured value beside it.

- **Chosen: a finished project with a number that nobody measured is not done any more.** The other way: leaving it as it is. Why: nobody knows whether it holds.
- **Chosen: a number that you put off (in the backlog) needs no result.** The other way: a result for each. Why: you said later.

To take it out: `git revert -m 1 09d692bfb`. Git takes it out with no clash. No test ran after that.

### WALK7: a new project has the name of its repository

You see: a new project has the name of its repository. When you set up SE in a copy that stands in a folder with another name, the project is still called as on the server.

- **Chosen: the name comes from the server, where there is one.** The other way: from the folder. Why: a copy can stand in a folder of any name.
- **Chosen: with several servers the one called "origin" counts.** The other way: asking you. Why: Git gives that name to the one that you copied from.

To take it out: `git revert 7de783237`. Git takes it out with no clash. No test ran after that.

### WALK8: the status names the step that comes next

You see: the status names the step that comes next. It is the same one as in "se next", also in a project that had code before SE came.

- **Chosen: the earliest open step counts.** The other way: the first one with changed files. Why: code from before made a late step look like the one in work.

To take it out: `git revert 731461a42`. Git takes it out with no clash. No test ran after that.

### WALK9: a use case that you change counts as changed

You see: a use case that you change counts as changed. Before, SE asked for ever whether it still fits, when its title repeats its own number.

- **Chosen: the title of a page and its item are one thing.** The other way: two with the same number. Why: the empty one hid the text of the other.

To take it out: `git revert 0a876549c`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### CALLER1: a command from inside a session of an agent counts as the agent's

You see: a command from inside a session of an agent counts as the agent's. A setting that it changed there no longer stands as yours, and such a shell can answer no question that is for you.

- **Chosen: a shell with only the mark that Claude Code sets counts as the agent's, but for the terminal of an editor.** The other way: the person's everywhere. Why: a session sets the mark in all that it starts, and editors set it in your own terminal.
- **Chosen: a note from such a shell is taken under the name of its session.** The other way: a refusal. Why: a note does no harm and would be lost.
- **Chosen: the text of your open notes is not shown to such a shell.** The other way: shown as before. Why: the notes are private.

To take it out: `git revert -m 1 31e1004d9`. Git takes it out with no clash. No test ran after that.

### DRAFT1: a page of drafts asks nothing of you

You see: a page of drafts asks nothing of you. Write "state: draft" at its top, and SE takes nothing on it for a real requirement. Where SE asks about such a page, it names this way.

- **Chosen: the page says itself that it is a draft.** The other way: a folder for drafts. Why: you keep your drafts where you like.
- **Chosen: the words are "state: draft", as in the documents that SE makes.** The other way: a new word. Why: one word for one thing.

To take it out: `git revert b9b33442f`. Git takes it out with no clash. No test ran after that.

### PLACE1: your stories stand where you like

You see: your stories and your requirements stand where you like. One line in the settings of the project names the folder, the file, or a heading in a file, and each step asks and reads there.

- **Chosen: one line in the settings of the project names the places.** The other way: a mark at the top of each document. Why: SE finds them with no search, and you see all in one place.
- **Chosen: a wrong place gives a warning, and the usual place holds.** The other way: a stop. Why: SE warns and does not block.
- **Chosen: two steps can share one file, each below its own heading.** The other way: a file for each step. Why: some projects keep one document.
- **Chosen: a step whose place you change is open until its text stands there.** The other way: SE moving your files. Why: SE does not touch your documents unasked.

To take it out: `git revert -m 1 c392ce4f7`. Git takes it out with no clash. No test ran after that.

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
- **The release (WALK3)** was tried in the project of the walk: it goes up to the question for your yes. Nobody answered it.

What does not run needs mostly the real programs, a paid agent, or a tool that is not here.
