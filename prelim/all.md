# Everything that is built and waits for you, in one place

**Bottom line: this branch, `provisional/all`, holds SE with the pieces below. Each choice in it is provisional: you can say no to each one.** `main` stays as it is.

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

To take it out: `git revert -m 1 42a50ec9b`. Take #2516 and #2903 out first: they changed the same contracts.

### #2907: an agent gives a project without SE only files that its people can use

You see: in a project without SE, an agent hands over a page or a Markdown text, and no source that needs SE.

- **Chosen: Markdown counts as usable too.** The other way: one HTML page only. Why: everybody can read it without SE. With your no, only an HTML page counts, and the test asks for it again.

To take it out: `git revert -m 1 c98d69b40`. Git takes it out with no clash. No test ran after that.

### #2627: a Windows tool that lets your dictation app hear everybody in a call

You see: the command "se tool call-listener start"; it does nothing until you start it.

- **Chosen: OP1: the new code.** The other way: your own file call-listener.zip. Why: the new code is built and needs nothing from you. With your no, you attach your file, and it takes the place of the new code.
- **Chosen: the frame of the tool (#2626) comes along.** The other way: waiting for its own yes. Why: the tool does not work without it. With your no, both go.
- **Chosen: the tool ends by itself at a loud echo of 5 seconds.** The other way: going on. Why: such an echo does not end by itself. With your no, you end it by hand.

To take it out: `git revert -m 1 b77a1d03f`. Git takes it out with no clash. No test ran after that.

### #2618: the install brings the programs that SE needs, PowerShell 7 on Windows too

You see: on Windows the install also brings PowerShell 7, and it asks before it updates an old one.

- **Chosen: OP1: the install does not bring Claude Code.** The other way: installing it too. Why: you have to sign in yourself anyway. With your no, the install brings it, and you only sign in.
- **Chosen: without PowerShell 7 the install goes on and warns.** The other way: stopping. Why: on a Windows with no package manager SE could not be installed any more. With your no, the install stops there.

To take it out: `git revert -m 1 cd753a27f`. Git takes it out with no clash. No test ran after that.

### #2524: SE lists each missing link between wishes, design, code and tests

You see: "/se:status S" lists what is missing, and a test that names no requirement gets a warning.

- **Chosen: the rule keeps the number chk-100.** The other way: a later number. Why: the design that you saw shows it. With your no, the three rules after it each move up by one number.

To take it out: `git revert -m 1 18caceed4`. The numbers of the three rules after it (chk-101 to chk-103) move up by one, and five generated files are made again. WALK3 and WALK4 rest on it: take them out first.

### #2916: a test that makes a link to a file is an error

You see: a new error, chk-101, for tests that make such links, because Windows does not allow them to a normal user.

- **Chosen: a link that was there before is only a warning.** The other way: an error that stops the push. Why: a project with old links can go on, and their number can only fall. With your no, each old link stops the push.
- **Chosen: the rule has the number chk-101.** The other way: chk-100. Why: two other issues took the same number, and #2524 came first. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 8f85193f3`. The numbers chk-102 and chk-103 move up by one, and four generated files are made again.

### #2903: a look back at the work stays out of version control

You see: a push stops at a new report of a look back; such a report holds measured times.

- **Chosen: a report that the project already holds stops no push, only a release.** The other way: stopping each push. Why: old projects can go on working. With your no, the push stops too.
- **Chosen: a draft that is not in Git stops only the commit that takes it.** The other way: each commit. Why: your own draft in the folder would stop every commit of an agent. With your no, each commit stops.
- **Chosen: the rule has the number chk-102.** The other way: chk-100. Why: two other issues come before it. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 9c74ed44f`. The number chk-103 moves up by one, and the generated files are made again. One line in the list of folders is shared with #2610. PUSH1 changed the same guard in two files. #2516 changed two of its lists.

### #2620: a warning on a system that nobody tested SE on

You see: one more in the count of the status bar; the list of the findings names the system.

- **Chosen: the start of a session says no word.** The other way: a line at the start. Why: the design makes it a finding, and the start shows none. With your no, a line at the start is a small addition.
- **Chosen: only Ubuntu 24.04 and 26.04 count as tested.** The other way: Windows too. Why: not all tests pass on Windows yet. With your no, Windows goes on the list, and its warning goes.
- **Chosen: the rule has the number chk-103.** The other way: chk-100. Why: three other issues come before it. With your no, the numbers are given out anew.

To take it out: `git revert -m 1 3df2ad670`. Git takes it out with no clash. No test ran after that.

### #2610: an agent keeps its small scripts and what they gave, in the project

You see: a folder docs/scripts/ with a folder for each branch, so you find later where a result came from.

- **Chosen: SE runs no test in that folder.** The other way: treating the scripts as code of the project. Why: an old script could stop every push. With your no, the scripts have to stay in order like all other code.

To take it out: `git revert -m 1 68eec4410`. Two files clash, a test that PUSH1 changed and a list of folders that #2516 changed.

### #2917: a measurement that did not run is a warning, and a release waits for it

You see: a warning in the status bar while a measurement is missing, with the tool that it needs.

- **Chosen: "se test --all" does not run a missing measurement again, a release does.** The other way: both. Why: "--all" means the same as no name today. With your no, "--all" runs it too, and takes a minute more.
- **Chosen: a warning closes when its test is gone.** The other way: when one run did not name the test. Why: a run for another test closed it by mistake. With your no, it closes more easily, and one can be missed.

To take it out: `git revert -m 1 ecf19f815`. Git takes it out with no clash. No test ran after that.

### PUSH1: a push goes to your own branch

You see: a push sends only the branch you are on. Work goes into the main branch only when you or your agent name it: "se push --into main".

- **Chosen: OP1: an open error also stops the push of your own branch.** The other way: a warning there. Why: you learn of it early, and a project of the flow does the same.
- **Chosen: a push into main is asked for with the words "se push --into main".** The other way: a question each time. Why: a question stops an agent that works alone.
- **Chosen: the checks look at the work as it would be after a merge.** The other way: at the branch alone. Why: a fault that only the merge makes shows early.
- **Chosen: a project can name another branch that its work goes into, for a time.** The other way: main always. Why: a long piece of work can then stay out of main.
- **Chosen: the very first push of a new project still sends main.** The other way: a refusal. Why: the server is empty then, and a new project begins on main.

To take it out: `git revert -m 1 14245fe69`. Git takes it out with no clash. No test ran after that.

### #2730: no hidden command gets past the guard

You see: a command that hides a forbidden one behind odd brackets or in a loop is refused again.

- **Chosen: a line that SE cannot read to its end is refused.** The other way: being let through. Why: a forbidden command could hide in it.
- **Chosen: the name in a loop stands for each value that it can have.** The other way: only the last one. Why: one of them may be the forbidden place. A few harmless lines are refused with it.
- **Chosen: the reading of PowerShell lines stays out.** The other way: coming along. Why: this piece only brings back what the old guard could do.

To take it out: `git revert -m 1 ab257fbdd`. Git takes it out with no clash. No test ran after that.

### WALK1: an agent knows what comes next, and how it is done

You see: an agent knows at the start of a session, and after each step, what comes next: what to write, where, how it is done, and the command that ends it. "se next" tells you the same in short.

- **Chosen: an agent gets the "how" of the next step with the answer that ends the one before.** The other way: only at the start of a session and at your next message. Why: an agent that does several steps in one go had to guess the method.
- **Chosen: you do not get that long text at the terminal unasked, but with "se 4.1 -h".** The other way: showing it to everybody. Why: it is a page for each step.
- **Chosen: a step that wants something written says so with its name.** The other way: its number alone. Why: "4.1" says nothing to a reader.

To take it out: `git revert fba055aad`. Take #2516, WALK4 and WALK2 out first: they build on it.

### WALK2: your test command as you wrote it, and red that means red

You see: a step that runs tests takes your test command as you wrote it, and "the tests are red" means that a test failed, not that the command was wrong.

- **Chosen: a command that is called wrongly ends no step.** The other way: counting as red. Why: in the walk a usage text passed for four failed tests.
- **Chosen: where SE cannot see whether a test ran, as with a tool that it does not know, the step ends with a warning that shows the last lines.** The other way: a refusal. Why: SE cannot know every test tool, and the work should go on.
- **Chosen: a step that you mark as done runs its tests again.** The other way: taking your word. Why: "it holds" was accepted for tests that had never run.
- **Chosen: a new test command opens the steps that run it once more.** The other way: leaving them green. Why: the red of the old command says nothing of the new one. A project in chapter 6 or 7 sees these two steps open once after the update.
- **Chosen: files that a test run leaves behind, such as the caches of Python, belong to no step.** The other way: opening the step again. Why: a project that was there before SE has them in no ignore list.

To take it out: `git revert 428bc8c74`. Take WALK4 and #2516 out first: they changed the end of a step too.

### WALK3: the release finds your requirements and your main branch

You see: "se release" goes through for a project that has its requirements in the chapters, also from a clone that has no main branch of its own. Then it asks for your yes.

- **Chosen: a requirement in a chapter counts everywhere as one.** The other way: only a page of its own in the folder for requirements. Why: the check of links knew them already, and the release said that there was none.
- **Chosen: code that names no requirement still stops the release, and each file is named.** The other way: letting it pass. Why: this is what the check is for. The way out is one line in the file.
- **Chosen: an empty code file needs no such line.** The other way: being named with the others. Why: it does nothing that somebody could have asked for.
- **Chosen: the release takes the main branch as the remote has it, when that is newer.** The other way: the one on this computer. Why: else it would lack the newest work, or find no main branch at all.

To take it out: `git revert 36498c104`. Git takes it out with no clash. No test ran after that.

### WALK4: names that nothing has, and texts that still hold

You see: SE tells you when a text names an item that does not exist, and after a change it asks whether the next text still holds, instead of asking for it anew.

- **Chosen: a name that nothing has gives a warning at the end of the step.** The other way: stopping the step. Why: such a name can also be a word of the project itself.
- **Chosen: the names are looked for in the documents alone.** The other way: in the code too. Why: in code the same letters can be the name of anything.
- **Chosen: the name of another item is no example in a check.** The other way: counting for its number. Why: "as UC9 says" gives nobody a value to try. In quotes it still counts.
- **Chosen: a step whose text stands, and where only something before it changed, offers both ways: it still holds, or change it.** The other way: "write it". Why: the text is there already.
- **Chosen: the list of the work packages is where a package stands.** The other way: the first page that names one. Why: the check of links said that a package serves nothing, though its list names what it serves.

To take it out: `git revert eb6ec872c`. Take #2516 out first: both changed the text of the next step.

### #2516: you say yes at the end of a chapter

You see: at the end of each chapter you get a short text and say yes in the chat. Until then the work goes on and is marked as provisional.

- **Chosen: the work goes on while a chapter waits for your yes.** The other way: a stop at each chapter. Why: nobody waits for you.
- **Chosen: you say yes in the chat with the number that stands under the text.** The other way: a yes in any words. Why: the number shows which text you mean, and no agent can say it for you.
- **Chosen: a yes stands when you write something else after it, unless your words could take it back.** The other way: only your very last message. Why: two chapters can wait at the same time.
- **Chosen: an agent closes the notes that it knows, and writes down why.** The other way: you reading each one. Why: most notes come from agents.
- **Chosen: a note that nobody can judge stays open for the next look back at the work.** The other way: a stop of the chapter. Why: a note must not hold up a chapter.
- **Chosen: a chapter whose review failed comes to you only when you ask for it.** The other way: never. Why: you can decide to live with a fault.
- **Chosen: after a changed requirement you are asked again, also when a second agent found nothing wrong.** The other way: your old yes that stands. Why: the shorter way is not built yet.

To take it out: `git revert -m 1 7f17872d2`. Git takes it out with no clash. No test ran after that.

## What waits for #3030

#3030, the hooks of Git, is joined but not on this branch: it waits for your word. Until then two things are open:

- **A plain `git push` to the branch that `landing.branch` names.** Only SE's own guard on the line of a command stops it. A line in an odd form can get past that guard.
- **A command line with tens of thousands of words.** The guard can need too long for it, and then the line passes with no check. #3030 refuses such a line.

## Tests

All on Linux, with the real agent out of reach. None on Windows.

- **The first three pieces after #3029, and #2618:** 1418 tests chosen by what changed, 1322 passed, 95 did not run, 1 failed. That one is a time limit on a busy machine; it passed alone.
- **#2524 to #2917:** 1954 chosen, 1783 passed, none failed, 171 did not run.
- **#3029 and the limit of #3042:** 20 chosen, 5 passed, none failed, 15 did not run. With the real programs, 3 of these ran and passed.
- **PUSH1 to WALK4, on the joined state:** 1837 chosen, 1754 passed, none failed, 83 did not run. 29 more had passed before on the same files. A first run had shown 62 failed tests from six causes; all six are repaired.
- **The gate (#2516), on the joined state:** 2061 chosen, 1909 passed, 3 failed, 149 did not run. Two of the three asked for an old text; they are corrected and pass. The third is the giant command line of the section above; it passes when the computer has nothing else to do.
- **The release (WALK3)** was tried in the project of the walk: it goes up to the question for your yes. Nobody answered it.

What does not run needs mostly the real programs, a paid agent, or a tool that is not here.
