# Everything that is built and waits for you, in one place

**Bottom line: SE holds the pieces below. Each choice in them is provisional: you can say no to each one.**

"Your canvas" is your method as you drew it, chapter by chapter. Its steps stand in `se/process/chapters/`.

## Where it stands

**What is in:** 57 pieces with 101 decisions, in the order of the cockpit's page. First come eleven rows that weigh most ("Look at these first"), then your process, chapter by chapter, then the rest. 31 of the decisions are small ones; they stand last, below "Smaller decisions of agents".

**New in this state:**

- SE's own requirements stand in `requirements/`, one file for each, 75 in all. The register of risks, decisions and debts stands in `raid/`, 86 files. Nothing else defines them. Each text holds your words of 21 December, and what you decided since. Below it stand the old words, and apart from them what agents proposed and nobody decided.
- What no longer needs Windows says so, and the newest tool of the flow is in.
- [What the canvas leaves open](canvas-open.md), chapter by chapter, with what holds until you answer. None of it holds up any work.
- [What belongs on 30 issues](words-for-30-issues.md) and does not stand there yet, for the next agent.
- [The open looks](whole-looks.md): places whose requirement got another text since somebody last read them.
- [Where each part of the old board stands now](board-homes.md), as it was on 28 December.

**What is missing:** chapter 8 of your canvas. The check of each requirement on the finished program stands there, so nothing asks for it today.

**What stays outside**, each on a branch of its own under `provisional/`:

| What | Branch |
| --- | --- |
| the forms for chapters 1 to 3 (you want the canvas word for word instead) | `form-steps`, `forms-1-3` |
| guards warn, and stop only what goes outside | `warn-not-wall` |
| the help lists the commands that it hid (#2864) | `2864-now` |
| a speed test: how fast an agent changes one number (#2904) | `2904-repair` |
| new rules for your agent, such as the answer first (#2914) | `2914-repair` |
| a list of what runs behind SE in a project (#2651) | `HUB1.6-next`, `2651-text` |
| a line that only mentions a requirement is none | `items` |
| what a fresh agent stumbled over in chapter 1 | `method-cards` |
| the counts of a merge take no test result from before | `merge-test-on-package` |
| a test run that was cut off leaves nothing running (unfinished) | `test-leftovers` |

These branches may be gone later. Then the issue counts, where the row names one.

Not joined either: #2543, #2614, #2902 and #3028. Not begun: some answers of SE name the project by its folder and not by its name.

**What was not tested:**

- The wide run with the real programs: not since #3030. One began, and was stopped before its end. Only named tests ran with them.
- macOS: nothing. Nothing requires Windows any more.
- Story 8, the documents read without SE: the tool that reads them (obs) is not here. With a stand-in for it the walk passes, and each link leads somewhere. Nobody saw the page that obs itself makes of them.
- Since the small process is gone, no test goes from a wish to a program that runs in one session.
- With the release rule switched off, a push should pass: no test shows it.
- The open looks: SE itself lists more of them than the newest reading holds, for a changed text opens each place that rests on it. `se check --trace` names each.
- A real agent: nobody saw how one goes through all chapters with this state. Two reviewers of se-flow read work with it.
- A yes that you typed: nobody plays it for you. A few rare cases are known where SE does not see an old yes of yours in a project without the flow, such as a shortened copy of the project.

## How to try it

On your own computer. Your installed SE stays as it is:

```
git clone https://github.com/mb-89/SE.git se-all
cd se-all
./RUNME.cmd setup list
```

Is this state not in `main` yet? Then the first line needs `-b provisional/all` after `clone`.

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

### Look at these first

#### TOP0: One tap brings all this into main

You see: This comes before anything else, also before a Bless on a finished build and before a new agent. Open the pull request https://github.com/mb-89/SE/pull/3047 and press GitHub's green button. Then everything in this list is in main. You can still say no to each row afterwards, here.

Four finished builds still ask you for a Bless: #2760, #2914, #2904 and #3028. Leave them for now. They come again after the button. The issues that are overtaken and still wait need nothing from you; the next agent closes them.

After the tap, a new agent goes on from one state, with "let's continue with SE and se-flow, begin with #3059 and take the new issues from tonight".

- **Chosen: Everything goes into main in one piece, by your tap.** The other way: issue by issue, as you wanted it on 24 December (answer t1), which was said of an earlier branch. Why: a fresh agent needs one state to go on from. With your no, do not press the button, press "I don't like this" here and say so, and it comes in parts.

This row holds only words; no code hangs on it.

#### TEXTS1: Your texts now say what you decided

You see: Several of your texts still said the old thing after you had decided something new. We wrote in what you decided, and nothing more. Below each text stand the date and the old words. Say no to any one, and its old words come back. The first is the weightiest: a yes in the chat is enough to release a version.

- **Chosen: A yes in the chat is enough to release a version (F15.e, DEC22).** The other way: only the terminal or the button on the page. Why: your answer of 24 December. With your no, only those two count. SE cannot do it yet: today only your terminal releases.
- **Chosen: A yes in the chat counts for a design and a result, and the agent writes it on the issue (F56.e, DEC22).** The other way: a chat that never counts. Why: your answer of 24 December. With your no, only the page and the shell count.
- **Chosen: Your yes to a result stands after an agent solved a merge conflict in it, and a change that your yes did not cover goes in without a second one (F56.f, DEC21).** The other way: a yes that lapses when the result changes. Why: your answers of 24 December. With your no, such a result comes back to you.
- **Chosen: A changed requirement brings no blessed issue back: the design follows it, the agent leaves a note, and you see what you may not want (F57.i).** The other way: a note that asks you. Why: your answers of 24 December. With your no, you are asked each time a decision, a goal or a test of the design changes.
- **Chosen: Agents change every setting, and each change is logged (F11, F64.a, DEC22).** The other way: project settings that only you change. Why: your word of 28 December. With your no, only you change them. Today a short list still needs you; that is a question of its own (GUARD1).
- **Chosen: An error stops each push, yours too (F26.a).** The other way: only a push into the shared branch. Why: your answers of 24 December. With your no, your own branch goes out with errors.
- **Chosen: An agent that pushes by hand, or does another step by hand that SE has a command for, gets a warning and goes on (F26.e, F8.b).** The other way: a refusal. Why: your answer of 24 December. With your no, SE stops it.
- **Chosen: The flow tool hands out the work, and the queue and the cockpit are its own (C1.a, F56.a, IF4.c, IF6.b, DEC18).** The other way: parts of SE. Why: your word of 21 December and your answer of 24 December. With your no, SE needs these parts again.
- **Chosen: The status bar shows that SE is there, and links the help (F1.b).** The other way: a sentence at the start. Why: your word of 22 December. With your no, SE names itself and its documentation in words.
- **Chosen: The handover note stays on the computer where it was written (F4.c).** The other way: a note that is there on any computer. Why: your word of 20 December. With your no, the note goes into the repository again.
- **Chosen: Nothing requires SE to run on Windows (F1.a, F17, IF2, C14, Q7, Q12, DEP2, DEC16, R12, and the debt D1 is closed).** The other way: Windows and Linux. Why: your word of 29 December. With your no, the old words come back. The new reason in Q12 is ours: SE promises to run only where it is tested.
- **Chosen: SE holds no code that is made for one system, except in side tools such as the one for calls (C15, new).** The other way: no word on it. Why: your word of 29 December, in our wording. With your no, C15 goes, and the code for Windows stays. SE does not meet it yet.

This row holds only words; it is about texts below `requirements/` and `raid/`.

#### TOP1: May the tests of a package be written after your yes?

You see: The design input of a package only names its tests. The worker writes them after your yes, before the code. Your canvas has them written and red before you say yes.

31 smaller decisions of agents stand at the end of this list, below "Smaller decisions of agents", each with what a no would change.

- **Chosen: The design input of 7.1 only names its tests, and the worker writes them first, after your yes.** The other way: red tests that exist before you say yes. Why: your canvas has the red tests in the input, but in the flow the work on files begins only after your yes. With your no, the flow changes, and each package writes its tests before it comes to you.

This row holds only words; the code of it is in CH7.

#### SE1: Three places where SE does something else than your text

You see: In three places SE does something else than your own text says: what a release does to your working folder, where SE writes, and how joined work is tested. Nothing was changed for this; you only choose.

- **Chosen: A release takes over your working folder until it ends.** The other way: your text, where a release runs in the background while work goes on. Why: nobody asked for this, and a version for the background is built but nothing starts it. With your no, you can go on working during a release.
- **Chosen: SE and its agents also write outside the project, into a folder of your user and into temporary folders.** The other way: your text, where they write only into the project and SE's own installation. Why: SE keeps its log and index there and agents need a place for drafts, but only agents allowed it. With your no, SE moves its files, and an agent gets a warning outside the project.
- **Chosen: Nothing tests work after it is joined into main, and we plan that one session, the integrator, joins, tests and pushes one card after the other.** The other way: your text, where each worker does this for its own work and there is no integrator, and instead of tests on GitHub again. Why: you want this test and no tests on GitHub, and only this way gives both. With your no, each worker joins and tests its own work, or GitHub runs these tests at each merge.

This row holds only words; no code hangs on it.

#### TOP2: May a step end though nobody with a fresh eye looked?

You see: Your canvas wants a fresh agent in some steps, such as for the marks of the matrix. Such a step ends when one did it, and the page says so with what that agent got to read. An agent that can start no other one writes why. Then the step ends too, and the gate names it to you at its top, under "Not met". SE believes the line; it cannot see the other agent. When nobody did it and no reason stands there, the step stays open.

- **Chosen: A "no" with its reason ends the step, and the gate tells you.** The other way: a step that stays open. Why: an agent that can start no other one was stuck, or wrote something untrue. With your no, the step waits until somebody fresh looked.

This row holds only words; the code of it is in `82988252e`.

#### TOP3: May unfinished requirements stop a push?

You see: A requirement of chapter 3 that lacks something, such as why it is there or how it is checked, is an error as soon as the file is saved. SE names the requirement, the line and what is missing. Before, you heard of it only when the step ended. An error stops a push, so unfinished work stays on your computer. Nobody tried how it looks in the editor.

- **Chosen: Unfinished work cannot be pushed: a requirement that is only a number, one marked as a draft and one put off for later are errors too, and only what already stood there at the last push is a warning.** The other way: a warning until the step ends, or an error also for all old ones. Why: a requirement that lacks something is an error, and nobody has said that drafts are not; old ones only warn, else the first push after the update stops for what nobody touched. With your no, it is a warning until the step ends, and unfinished work can be pushed; or, if you want it stricter, old requirements stop the push as well.

This row holds only words; the code of it is in `a9565e89c`.

#### TOP4: Are you asked for the winner each time?

You see: Your canvas declares the winner in step 5.3. SE asks you there only when the winner is another one than you said yes to in 5.1.

- **Chosen: You are asked for the winner in 5.3 only when it is another line than the one that you blessed in 5.1.** The other way: your word on it each time. Why: your canvas has the winner declared there and does not say by whom. With your no, 5.3 asks you each time.

This row holds only words; the code of it is in CH5.

#### TOP5: Who says that a change is small?

You see: Your canvas has a shorter way through steps 5.5 and 5.6 for a small change. SE never takes it: both steps are always done in full.

- **Chosen: 5.5 and 5.6 are always done in full.** The other way: a shorter way for a small change. Why: your canvas has the shorter way and does not say who calls a change small. With your no, you say who calls it small, and the shorter way opens.

This row holds only words; the code of it is in CH5.

#### TOP6: Is Quality your eighth value?

You see: Your list of values has eight entries. The eighth, Quality, came from an agent.

- **Chosen: Your list of values has an eighth one, Quality.** The other way: the seven values as they were on 21 December. Why: an agent put it into the list on 22 December as a proposal, and no yes to it is on record. With your no, the eighth value goes out again.

This row holds only words; no code hangs on it.

#### TOP7: Does every project need a hub between its elements?

You see: Step 6.3 asks every project about a hub, also a small program that has none.

- **Chosen: The step 6.3 asks every project about a hub between its elements.** The other way: a hub only where the design has one. Why: your canvas has it in the step, but it may be only how SE is built, and a small program has none. With your no, 6.3 asks for a hub only where the design has one.

This row holds only words; the code of it is in CH6.

#### TOP8: Does each project take over the goals of your canvas?

You see: Your canvas gives goals for each chapter. The kickoff of a chapter takes them over as they are, in every project.

- **Chosen: At its kickoff each project takes over the goals that your canvas gives for the chapter.** The other way: goals that each project writes for itself. Why: your canvas has goals on each sheet, and also says that the kickoff writes them down, so both can be meant. With your no, the kickoff asks each project for its own goals.

This row holds only words; the code of it is in CH1.

### Your process, chapter by chapter

#### GATES1: a gate is one issue, and nothing after it starts before you passed it

You see: you pass a chapter with one yes, and nothing after it starts before. What the chapter did not meet stands first in its text.

A gate is one more issue, and nothing after it starts until it has passed. Fresh reviewers go through the eight rounds of your method. What is not met stands first in your text, in their words, and SE does not stop your yes. Then you read what the chapter is, what they found, what stays open, and every item of the backlog with its reason. Bless passes the gate. Send it back, and the same issue is worked again. With the flow the listed fixes become one issue with no second review, and the next chapter waits for it. Without the flow nothing waits for them. A gate that has passed stays passed. Your yes in the chat counts, and the agent writes it on the issue. In the first four chapters the agent stops after each step. Out went what agents had added: work behind an open gate, a "failed" of an agent that brought a new round without you, and the yes with a number in the chat.

A step that its own rule lets go no longer waits for your yes in a project without the flow. The gate tells you which step was left out, what you would have decided in it, and the reason of the agent. It also names a line that says "none" where you would have decided something else. When an agent later leaves out a step that you said yes to, SE asks you again; a few rare cases are left where it cannot see your old yes, such as a shortened copy of the project. Your yes counts only for what you saw: when the text changes while you answer, SE takes nothing and tells you. With the flow the issue of the step waits for you as before.

When you pass a gate in your own terminal, SE sends the work to the server at once, after the same checks as any push, and says what the server has now. A step only saves its work. When the server does not answer, SE stops after a while and says that your work may still arrive.

When the plan puts a package off, each gate from the one of chapter 6 on names it and asks whether it stays in the backlog.

- **Chosen: Only a clear yes of the reviewers counts as met.** The other way: taking "yes, but" as met. Why: you should hear of each "but" before you decide. With your no, a "yes, but" counts as met.
- **Chosen: SE does not check whether the reason for leaving a step out is true, and shows it to you at the gate.** The other way: asking you at the step. Why: a step that is left out has nothing to decide, and SE cannot judge the reason. With your no, SE waits for your yes at each such step again.
- **Chosen: A gate that you passed stays passed when the work cannot be sent, and SE says why and how to send it later.** The other way: a gate that is open again. Why: your yes is on the work, and a server that does not answer changes nothing in it. With your no, the gate waits until the work is on the server.
- **Chosen: Without the flow, the next gate names the listed fixes of the gate before until a gate preparation says that they are made, and SE takes that word.** The other way: a next chapter that waits for them. Why: nothing can hold them there, and else you never hear of them again. With your no, SE says only that nothing waits for them.

To take it out: `git revert e0af4aa77`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build. The push at a gate and the step that is left out came later, in `a0209c8fc` and `c2dd91591`. The last repair of it is `2251a5b3e`.

#### CH1: every project walks the chapters, from 1.0 on

You see: every project walks all chapters from step 1.0 on. The small process of five steps is gone; an old project keeps its history and goes on at 1.0. Steps 1.0 to 1.9 ask for what your canvas says, 1.2 also for the problem with its evidence, and show the rest as "open, the person decides". A trial with a program of 28 lines gave 55 files beside it, so SE is much for a very small thing. Out went what agents had added: their way to do each step, the lines that let you skip 1.4 and 1.8, the second list of risks, and their own words in the method cards.

Each part whose content you have not settled says what to write until you do. When the search of 1.4 finds that something fills the gap of 1.3 already, the agent changes 1.3 first. The goals at the kickoff are a question of their own, at the top of the page.

To take it out: `git revert 16a575d1b`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

#### CH2: your stories, the context and the use cases, as your canvas has them

You see: a story has its number, its want, its steps and what it assumes. The context is a diagram with what crosses each way. A use case has its variations, and says what it relies on and touches. Out went what agents had added: their way to do each step, the failures inside a story, and the two short tables in place of the diagram.

To take it out: `git revert 05d9e540e`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

#### CH3: a requirement has all its fields again

You see: a requirement has all its fields again: kind, phase, verification, why, from and what it adds. The matrix has all nine qualities and all phases. Constraints and interfaces have their own letters. Out went what agents had added: their way to do each step, the lines that let you skip 3.1, 3.3 and 3.4, the example that each check had to have, the number that each quality had to have, and the second list of assumptions. Out went also the empty row for a quality that never applies.

What an unfinished requirement does to a push is a question of its own, at the top of the page.

- **Chosen: No step asks a project to write its glossary.** The other way: a step that asks for it. Why: your canvas says that terms live only in the glossary, but none of its steps writes one. With your no, you name the step that writes the glossary.
- **Chosen: The scenario of a quality and its measure stand in the sentence of the requirement.** The other way: a field of their own in the record. Why: 5.6 takes the scenario from chapter 3, but your record card has no field for it. With your no, each quality gets one more field, also those of SE.

To take it out: `git revert f80d241cf`. Only GATES1, CH1, CH2 and CH3 together: each one alone does not build.

#### CH4: functions, criteria, options and candidates, as your canvas has them

You see: each step of chapter 4 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for: the functions with their typed flows and clusters, the criteria with their weights, the options with source and evidence, the box with its candidates. You confirm the clusters, every judgment between two criteria, and the fits and the lines through the box. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, and "Skipped" with a reason of one's own. The names of old systems and settings of SE itself no longer show in other projects.

Each open point says what holds until you answer. "None" is no answer where the project has several things: SE counts the options of each cluster first, and says when "none" counts.

- **Chosen: Step 4.1 asks for the design rules, as DR1, DR2 and so on, and a requirement that binds every function is one of them, without owner and version.** The other way: another step, or none, and instead of a list of its own for such requirements. Why: 5.6 sends requirements to a design rule of chapter 4, and your canvas does not say which step writes one. With your no, you name the step that writes the rules, or such requirements stand in 5.6.
- **Chosen: A cluster whose search the rule of 4.3 lets go passes gate 4.** The other way: failing there. Why: the rule of the step is the more exact one. With your no, each cluster is searched.
- **Chosen: Where a project has no tool for a step, the agent works by hand.** The other way: waiting. Why: your canvas names tools that no project has yet. With your no, the step waits.

To take it out: `git revert 51244d532`. Only CH4 and CH5 together: each one alone does not build.

#### CH5: from the matrix to the elements, as your canvas has it

You see: chapter 5 asks for all that your canvas asks for, from the matrix to the elements. You say yes to the matrix and to the rating of each decision.

Each step of chapter 5 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for: the matrix, the spikes, the combinations, a record for each decision, the elements, and the fit with every requirement. You decide on the result of the matrix, the budget and the value calls of the spikes, the rating of each decision, and the choice among the groupings. The question of 5.4 shows each decision with its rating, and names the file where the ratings stand; a rating that changes after your yes opens no step. SE refuses a direct link from a requirement to an element. A risky decision needs a tripwire and a fallback. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, and the skip of a step for a reason of one's own.

The marks of the matrix have two headings, one for the agents that marked the options and one for the agent that marked the whole lines. Each says what it got. Where 4.1 was left out, a requirement may name its element directly. Each open point says what holds until you answer. Who declares the winner, and who calls a change small, are questions of their own, at the top of the page.

- **Chosen: You say yes to the matrix of 5.1 before the spikes, also to a close call that rests only on weights, and again when the text of 5.1 changes after them.** The other way: one yes after the spikes, and a question of its own for such a call. Why: the spikes start from a finished matrix, and no spike tests a weight, so 5.2 may be left out for it. With your no, 5.1 and 5.2 become one step with one yes at its end, or 5.2 cannot be left out for such a call.
- **Chosen: The agent writes the budget of a spike down before the run and keeps to it, and asks you first only for one that costs money or takes more than a day.** The other way: a budget that you give before each spike, as your canvas has it. Why: SE asks you only at the end of the step, when the results are there. With your no, SE asks you for the budget before the first spike.
- **Chosen: In 5.6 a situation from your quality list that nothing in the design takes care of is a failure, and you decide what becomes of it.** The other way: an agent that sends the work back. Why: your canvas says that a failure sends the work back, and not what one is or who does it. With your no, you say what a failure is, and the agent acts on it.

To take it out: `git revert 319a1c77b`. Only CH4 and CH5 together: each one alone does not build. The last repair of it is `12ebf50b0`.

#### CH6: interfaces, integration tests and the plan, as your canvas has them

You see: each step of chapter 6 says what your canvas says, row by row. It ends only when its output has all that the canvas asks for. You decide on the usage and on the plan: the step says so, and its issue waits for you. The question of 6.7 names each package that the plan puts off, with what it does and why it waits. "None" is an answer where a small project has nothing to say. Out went the short forms that agents wrote for these steps, the notes about interfaces that no step reads, and "Skipped" with a reason of one's own.

Your canvas says something else in these places. The fresh look at the design reads the design inputs and the plan only as far as they are there. In 6.8 an agent writes the tests into files, and each fails because its part is not built. The step that writes the checks between packages can be left out only when the fitness tests have their place too. Out went what the work plan asked twice, and names and tools of SE's own work. The hub of step 6.3 is a question of its own, at the top of the page.

To take it out: `git revert afe08a46d`. Only CH6 and CH7 together: each one alone does not build. The packages that are put off came later, in `2251a5b3e`.

#### CH7: one package after the other, as your canvas has it

You see: in chapter 7 one package after the other is designed, built and merged. In a few places SE does something else than your canvas; they are named here.

A package goes through design input, build and merge before SE asks for the next one. A package that is stuck waits, the others go on, and the chapter does not end without it. With the flow a package is an issue, and you bless its input and its output there. An agent blesses the input of an enabler, a spike or a tool, and a trivial package goes with your yes to the plan. In three places SE differs from your canvas: before your yes a package's tests are only named; the worker writes them first in the build, and then the code; and the worker changes no test that stands in the plan or in what you said yes to, while your canvas lets them change none at all. Out went one design, one build and one check for the whole project at once, and the check of each requirement at the end, which your canvas has in chapter 8.

The chapter ends only when the tests that chapter 6 wrote are green, and SE runs them itself. A package is built only when its own tests pass, and those of each package before it. It counts as merged only when main has it; when SE cannot look, it says so. Where you put a package off, the text of gate 7 names the tests that were left out for it. A trial with no code of its own can end with its result alone. Your canvas sends what is parked at gate 7 to chapter 8; here it does not go there. Your canvas throws the code of a trial away; SE cannot always tell which code that is. The tests that are written after your yes are a question of their own, at the top of the page.

- **Chosen: The work ends with gate 7, and what is still open there is an issue, or a line in the risk register.** The other way: a chapter 8 that takes it. Why: your canvas names a chapter 8, and its steps are not in SE yet. With your no, chapter 8 is built first.
- **Chosen: A find that fits no later package becomes an issue, and a line in the risk register of the project where there are no issues.** The other way: a find that stays where it is. Why: nobody would take it up there. With your no, you name another place.
- **Chosen: SE checks at the end of chapter 7 that the tests of chapter 6 are green, and those of a package that you put off may stay red when a line names the package.** The other way: a check after each package, and of a chapter that cannot end. Why: a test over several packages turns green only with the last one it needs, and SE cannot read from your plan which one that is; the code of a package that you put off is not there. With your no, each package names the tests that must be green after it, and SE runs those too; or you take the tests of a package out of the plan before you put it off.
- **Chosen: A project without issues on GitHub works on with no limit on time, cost or tries.** The other way: a limit that such a project sets. Why: your canvas stops the work at a limit and gives no number, and only the flow has settings for it. With your no, SE asks such a project for a limit and stops there.
- **Chosen: In a project without the flow SE does not see whether you said yes to a package: the agent tells you what you decide, goes on with the next package that does not need your answer, and stops when none is left.** The other way: a stop until you answered. Why: your canvas says that the work never stops to wait for an answer, and only an issue keeps your yes. With your no, SE stops at each package until you answer in your terminal.
- **Chosen: An extra step before the last gate reviews the texts of 7.2 and 7.3 together.** The other way: one review over the texts of the whole chapter. Why: your canvas wants it at the end of the implementation step, which can mean 7.2 or the whole chapter. With your no, the review also reads the design inputs and what got stuck.
- **Chosen: Code that a trial leaves behind does not go in while no other package has code, and beside one with code SE only warns.** The other way: taking it in without a word. Why: no test looks at it, and beside other code SE cannot tell whose it is. With your no, SE takes it in and says so.
- **Chosen: The code of a package that is stuck goes out of the project's code until it goes on, onto a branch of its own.** The other way: staying there. Why: the next package would take it along, untested. With your no, it stays, and its tests must pass with those of the others.

To take it out: `git revert d159dbbf0`. Only CH6 and CH7 together: each one alone does not build. The end of the chapter came later, in `a266be102`. The last repair of it is `4851c6ac0`.

### Installing SE and its side tools

#### #2618: SE installs what it needs, and you install Claude Code

You see: The install of SE brings each program that SE needs from its official source, and asks before it updates one of yours. Claude Code is yours to install; SE tells you how.

- **Chosen: you install Claude Code yourself, and SE tells you how.** The other way: SE installing it for you. Why: you have to sign in there yourself in any case. With your no, SE installs it, and you only sign in.

To take it out: `git revert -m 1 cd753a27f`. Git takes it out with no clash. No test ran after that.

#### #2620: SE warns on a system nobody tested

You see: SE warns you when it runs on a system that nobody tested it on. Only Ubuntu 24.04 and 26.04 count as tested, for nothing requires another system. The warning counts in the status bar, and the list of findings names the system. Your work and your releases go on.

To take it out: `git revert -m 1 3df2ad670`. Git finds 4 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #2627: Your dictation app hears everybody in a call

You see: A new Windows tool lets your dictation app hear everybody in a call, not only you. You start it with "se tool call-listener start". It has never run on a Windows computer with sound, so only you can try that.

- **Chosen: The tool is new code that agents wrote, and the part that finds your sound devices (#2626) comes along though it has no yes yet.** The other way: the file call-listener.zip that you have yourself, and of waiting for a yes to that part first. Why: the new code is ready and needs nothing from you, and it does not work without that part. With your no, you attach your file, and it takes the place of the new code; or both parts go out until that part has your yes.

To take it out: `git revert -m 1 b77a1d03f`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### UPD1: The agent takes a newer SE by itself

You see: when a newer SE is there, the agent takes it by itself between two pieces of work, and tells you in one sentence which version it took. Out went the line "Update only when the person asks for it" in the text of the agent. Your requirement F1.e says so now, with your old words beside it. In a running session of Claude Code's auto mode it does not happen, for the permission check refuses an install there. The next session brings the new SE.

- **Chosen: The agent takes a newer SE only between two pieces of work, and tells you in one sentence.** The other way: at once, in the middle of a piece. Why: a new version can bring new checks, and work that is half done would meet them. With your no, the agent takes it as soon as it sees it.
- **Chosen: The agent asks at most five questions before a new task.** The other way: eight. Why: both numbers stood there, and fewer cost you less. With your no, it asks up to eight.

To take it out: `git revert 42f2de504`. Only together with what came in the same join: UPD1 (`42f2de504`), LAND2 (`e7fe7094f`), the push at a gate (`a0209c8fc`), the check of the requirements (`a9565e89c`) and a part of CH7.

### Tests and checks

#### #3042: SE runs only the tests a change needs

You see: SE runs only the tests that your change touches. Tests that cost money never start by themselves. GitHub runs no tests at a normal push, only the full set for a release. When SE cannot read which files belong to the project, it runs no tests and tells you.

- **Chosen: After an edit, SE takes at most three seconds to choose tests precisely, then it chooses more roughly.** The other way: waiting until the precise choice is ready. Why: a slow computer would hold up each edit. With your no, each edit waits as long as the choice takes.

To take it out: `git revert 11973cd09`. Git takes it out with no clash. No test ran after that.

#### #2917: SE warns when a speed measurement is missing

You see: A warning stays in the status bar while a measurement of the speed of SE could not run. It says which tool is missing. A release tries the measurement again and waits for it.

To take it out: `git revert -m 1 ecf19f815`. Git takes it out with no clash. No test ran after that.

#### #2916: Tests that create file links count as errors

You see: A test that creates a link to a file is now an error: such a test can pass on one computer and fail on another. Tests that did this before only give a warning.

To take it out: `git revert -m 1 8f85193f3`. Git finds 6 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### READS1: A changed file runs each test that reads it

You see: when a test reads files in other folders, SE now runs it as soon as one of these files changes. Before, SE missed such a test, and it could be red for hours before anybody saw it. Each run of the tests takes some ten seconds more. It holds for tests in Go, and SE still misses a test that hides where it reads.

- **Chosen: A test that names a folder outside its own runs when any file below that folder changes, and nobody has to say so.** The other way: a line in each such test file that says what it reads. Why: a missed test costs more than a slow one, and a forgotten line would go unnoticed. With your no, about 40 test files get the line, and SE refuses a new one without it.

To take it out: `git revert 19de92a8a`. Only together with what came in the same join: READS1 (`19de92a8a`), the step that is left out (`c2dd91591`), the words for a fresh eye (`82988252e`), the end of chapter 7 (`a266be102`) and a part of UPD1.

#### #2524: SE lists what is not linked yet

You see: You can see each missing link between your wishes, the design, the code and the tests. Type "/se:status S" for the list. A test that names no requirement gets a warning.

To take it out: `git revert -m 1 18caceed4`. Git finds 13 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK9: SE notices when you change a use case

You see: When you change the text of a use case, SE now takes it as changed. Before, SE could miss the new text and ask again and again whether the use case still fits.

To take it out: `git revert 0a876549c`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### DRAFT1: Your drafts no longer count as requirements

You see: SE takes nothing on a draft page for a real requirement. You mark the page with "state: draft" at its top. When SE asks about a page that could be a draft, it tells you about this mark.

- **Chosen: you mark each draft on the page itself.** The other way: one folder for all drafts. Why: you can keep your drafts where you like. With your no, drafts count as drafts only in one fixed folder.

To take it out: `git revert b9b33442f`. Git finds 1 file that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### Pushes and releases

#### LAND2: SE tests again when somebody else was faster

You see: when somebody else brings work into main while SE still tests yours, SE takes in their work and tests again by itself. Before, it stopped and you had to start it once more. Its answer says how often it tested.

In a project with the flow, as SE itself is, the flow brings the work in: there this never runs, and nothing tests the joined work before it goes in. Who works on main itself gets no second try either. It tries five times; then it stops, brings nothing in, and says that you should wait. When a file in your folder changes while SE tests, it stops and tells you first.

To take it out: `git revert e7fe7094f`. Only together with what came in the same join: UPD1 (`42f2de504`), LAND2 (`e7fe7094f`), the push at a gate (`a0209c8fc`), the check of the requirements (`a9565e89c`) and a part of CH7.

#### WALK3: A release accepts requirements written in the chapters

You see: A release now finds the requirements that stand in your chapters. Before, it said that the project had none, and stopped. At the end it still asks for your yes. It takes the main branch from the server when that one is newer than yours.

- **Chosen: A release stops when a code file says nowhere which requirement it serves, and names each such file.** The other way: letting it pass. Why: you could not see what this code is for. With your no, a release goes through with such code in it.

To take it out: `git revert 36498c104`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### PUSH1: A push sends only your own branch

You see: A push sends only the branch that you are on. In a project without issues that steer the work, it reaches the main branch only when you or an agent asks for that: "se push --into main". A new project's first push sends main.

- **Chosen: an agent can bring work into the main branch by naming it, without a question to you.** The other way: a question to you each time. Why: an agent that works alone would stop and wait for you. With your no, you are asked each time, and the agent waits.
- **Chosen: where issues steer the work, SE pushes nothing directly into the main branch or the release branch.** The other way: opening both for a push there too. Why: work gets there through the merge of its issue. With your no, a push can bring work there past the issues.

To take it out: `git revert -m 1 14245fe69`. Git finds 13 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### What agents leave behind

#### #2644: a wrong line in the list of risks is named

You see: a wrong line in the list of risks is named with its place and what to do, also when somebody typed it by hand. The list takes decisions and debts too, and an entry can be accepted, merged or replaced. A bad risk no longer needs a warning sign.

- **Chosen: A wrong entry from before is only a warning at a push, and it stops a release.** The other way: stopping both. Why: a new check must not stop work that nobody touched. With your no, it stops a push as well.

To take it out: `git revert -m 1 53f2896b4`. Git finds 14 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #2903: Reports of a look back stay private

You see: SE stops a push that brings a new report of a look back at the work. Such a report holds measured times and stays on your computer. SE also refuses it in the commit of an agent.

- **Chosen: a report that a project already holds stops only a release.** The other way: stopping each push too. Why: older projects can go on working. With your no, each push stops until the old report is taken out.

To take it out: `git revert -m 1 9c74ed44f`. Git finds 14 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #2610: Small scripts and their results stay in the project

You see: When an agent writes a small script to get a result, both now stay in the project. So you can check later where a number came from. Nothing clears these files yet, and an agent can forget one.

- **Chosen: SE does not test or check these scripts.** The other way: treating them like the code of the project. Why: an old script could stop every push. With your no, they have to stay in order like all other code.

To take it out: `git revert -m 1 68eec4410`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #2907: Projects without SE get files everybody can read

You see: Nothing changes in how agents work for you. In a project without SE they already hand over only files that its people can read. New is only that a plain Markdown text counts as such a file.

- **Chosen: a Markdown text counts as readable without SE.** The other way: only a web page. Why: everybody can open and read it. With your no, only a web page counts.

To take it out: `git revert -m 1 c98d69b40`. Git takes it out with no clash. No test ran after that.

### The way through the chapters

#### WALK1: The agent always knows the next step

You see: The agent now learns by itself what comes next, at the start and after each step. It gets what to write, where, how, and how to finish. "se next" tells you the same in short. In the terminal you see the long method only when you ask for it.

To take it out: `git revert fba055aad`. Git finds 11 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### PLACE1: Your stories can stand where you like

You see: You choose where your stories and your requirements stand. One line in the settings of the project names the folder, the file, or a heading in a file. Each step then reads and asks there. SE does not move your files: after you change a place, the step stays open until its text stands there.

- **Chosen: The settings of the project say where each text stands, and two steps can stand in one file, each below its own heading.** The other way: a mark at the top of each document, and of one file for each step. Why: you see all places at once, and some projects keep everything in one document. With your no, you mark each document and SE has to search for the marks, or each step needs a file of its own.

To take it out: `git revert -m 1 c392ce4f7`. Git finds 15 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK2: "The tests failed" now means a test failed

You see: A failed step now tells you whether a test failed or the test command was wrong. SE also runs your test command exactly as you wrote it. When the command was wrong and no test ran, the step stays open. When a step is marked as done, SE runs its tests again.

- **Chosen: After a new test command, the steps that use it open again, also in projects in chapter 6 or 7.** The other way: leaving them done. Why: the old result says nothing about the new command. With your no, they stay done with a result of the old command.

To take it out: `git revert 428bc8c74`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK4: SE warns about names that do not exist

You see: SE warns you when a text names a requirement or story that does not exist. When something changes before a finished text, SE asks whether the text still fits. Before, it asked for the text anew. It looks only in your documents, not in the code.

To take it out: `git revert eb6ec872c`. Git finds 6 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK5: Passed tests count for their requirements at once

You see: When a step has run your tests and they passed, each requirement with a test counts as shown. This holds until the code changes. Before, SE still said that these tests had not run. A run in which SE saw no test counts for nothing.

To take it out: `git revert b9bb97e33`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK8: The status shows the right next step

You see: The status bar now names the step that really comes next. It is the same step that "se next" names. Before, a project with older code could show a much later step.

To take it out: `git revert 731461a42`. Git takes it out with no clash. No test ran after that.

#### WALK7: A new project gets its name from the server

You see: A new project is called as its repository on the server. The name of the folder on your computer does not matter any more. Without a server, the folder still gives the name.

To take it out: `git revert 7de783237`. Git takes it out with no clash. No test ran after that.

### What SE stops and what it warns of

#### GUARD1: Agents change settings without asking you

You see: An agent changes a setting without asking you, and tells you what it was before. "se cfg undo" with the number of the change takes it back. A short list of settings still needs you. For a setting of the project the agent has to give a reason.

- **Chosen: Only you can loosen a short list of settings, such as the one against overwriting work on the server.** The other way: letting agents loosen these too. Why: with them work could go outside, or an agent could give your yes. With your no, agents change these too, and you can take it back.
- **Chosen: When somebody loosens one of these by hand in a file, SE waits for your yes.** The other way: the change holding at once. Why: SE cannot see who wrote the file. With your no, such a change holds at once, whoever made it.

To take it out: `git revert -m 1 0764149d2`. Git finds 17 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #3030: SE checks what agents really do in Git

You see: SE now checks a commit, a merge or a push of an agent at the moment it happens. A forbidden one no longer slips through in other words, and fewer harmless commands are refused. SE also refuses a commit message with a line that only SE itself may write.

- **Chosen: When a repository has its own hooks in Git, SE leaves them and judges only the words of a command.** The other way: replacing your hooks. Why: they are yours. With your no, SE replaces them, and its full check works there too.

To take it out: `git revert -m 1 11a666ec3`. Git finds 52 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### WALK6: SE tells you when a setting has no effect

You see: When a setting stands in the wrong place of the settings file, SE now tells you. You see it when you ask for that setting: it has no effect, and SE says where it belongs.

To take it out: `git revert 3d258674a`. Git finds 2 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### CALLER1: Commands from an agent no longer count as yours

You see: What an agent does in a terminal no longer counts as done by you. A setting that it changes there stands as the change of an agent. It cannot answer a question that is meant for you.

- **Chosen: a terminal inside your editor still counts as yours when only a weak sign points to an agent.** The other way: counting it as the agent. Why: the editor sets the same sign when you type yourself. With your no, your own commands in the editor can count as those of an agent.
- **Chosen: an agent does not see the text of your open notes in the terminal.** The other way: showing it as before. Why: your notes are private. With your no, agents can read your open notes there.

To take it out: `git revert -m 1 31e1004d9`. Git finds 3 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### #2730: Hidden forbidden commands are found again

You see: SE again finds a forbidden command that hides behind odd brackets or in a loop. The price: SE also refuses a few harmless commands, for example some that it cannot read to the end.

To take it out: `git revert -m 1 ab257fbdd`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

### Inside SE

#### LOOKS1: Four smaller places where SE does something else than your text

You see: In four small places SE does something else than your text says. Each stands below with what a no changes.

- **Chosen: SE keeps one small file with the counts for the status bar.** The other way: your text, where SE never stores the state on disk. Why: the program that draws the bar only reads a file, and no file says which steps are done, as you wanted. With your no, the file goes, and the bar needs another way to its counts, or shows none.
- **Chosen: On a system that nobody tested, the status bar counts a warning and the list of findings names the system.** The other way: your text, where SE says it in words at the start. Why: the bar is where you see SE at the start, and work goes on in any case. With your no, the first message of a session says it.
- **Chosen: The tool that lets your dictation app hear a call ends by itself after five seconds of a loud echo, and says why.** The other way: your text, where only you start and stop it. Why: such an echo gets louder until your microphone stays at its limit, and no computer with sound has tried the five seconds. With your no, it warns you and goes on.
- **Chosen: A new problem waits until the next step of the agent.** The other way: your text, where it reaches the agent within a minute. Why: your minute is marked as a guess, and breaking into each step costs time and turns. With your no, SE gets a way to break into a running step.

This row holds only words; the code of it came with other pieces.

#### #3029: You can take back a yes in the cockpit

You see: A new button in the cockpit, "Take back the yes", opens a design again. And your yes stands when a check fails once by chance. With your tap on the big merge this new version of the cockpit is in main, and daily work takes it from the next new session on. No real agent has worked with this version yet.

- **Chosen: The new version comes into daily work with the big merge.** The other way: waiting until a real agent has tried it. Why: without it a yes that you gave can still get lost, and new work waits where no agent takes it. With your no, the old version comes back into main, and the button goes again.

To take it out: `git revert -m 1 efad1cb3f`. Git takes it out with no clash. No test ran after that.

#### #2862: The parts of SE share one written agreement

You see: Nothing changes for you. How the parts of SE talk to each other now stands in one place, so the text and the code cannot differ. Some older errors came to light there. They stand on a list for later repair.

To take it out: `git revert -m 1 42a50ec9b`. Git finds 5 files that later pieces changed too: an agent has to sort that out, or the later pieces go out first.

#### NEXT1: What the next agent does

You see: Nothing is asked here. This is the work that is left, in its order. An agent takes it after your tap on the big merge.

- #3059: first of all: it gets the new SE, tests the finished builds that waited, and closes 115 issues that are done or overtaken.

- #3060: two pieces of work that are done at the same time are tested together before they go into main.

- #3061: SE reads your texts rightly, and gives no false warning.

- #3062: SE leaves nothing running behind, and a damaged SE names a way out.

- #3063: a place that does not fit your text any more stays named until somebody has read it.

- #3064: the checks of the plan run again and say the truth.

- #3065: SE finds each yes that you gave again, also in a project without this cockpit.

- #3066: SE warns an agent, and stops it only where something cannot be undone or goes outside.

- #3067: your vision and your terms stand as pages of the project.

- #3068: SE holds no code that is there for one system alone.

- #3069: chapter 8, which checks each requirement on the finished program. It needs the text of your canvas.

- #3070: you walk one small project with SE, when you have the time for it.

- #3071: the open places of the canvas, each at the walk of its chapter.

The 12 older numbers in the backlog, #3046 and #3048 to #3058, are doubles, and the next agent closes them.


#### OPEN1: What is still open on 24 issues

You see: Nothing is asked here. On these issues something is built, or partly answered, and the issue itself does not say it yet. The next agent writes it there.

- #2543: the editor suggests allowed values: finished, joined after the button; nobody tried it in a real editor.

- #2512: agents may close issues: built; a small part for GitHub's second door is left.

- #2651: a list of what runs behind SE: built on a branch; the command "se services" stays until you say otherwise.

- #2369, #2373, #2382, #2383, #2384: five rules for the agent: written, and not yet among its rules.

- #1668, #1823, #1833, #1990, #2024, #2356, #2359, #2368: eight wishes from before December: a try of each is kept; an agent looks first whether it still fits.

- #2216: the look back at the work does not say whether the last changes helped.

- #2329: it names the branches that are left over, and removes none.

- #2351: the guard was never tried in a session with a real model.

- #2352: the log has the time of each step; whether you want more is open.

- #1820: two builds that want the same file are not found yet.

- #2226: agents still write the report on their work by hand.

- #1808, #2096: the steps of the process may cover both now; it shows when you walk chapters 1 to 3.


### Smaller decisions of agents

#### SMALL1: the steps and your documents

You see: small choices on how the steps ask and what they show. Nothing here needs an answer; each says what a no would change.

- **Chosen: Where a fresh agent has to look, the output says yes or no on a line of its own.** The other way: SE reading the sentence. Why: a program cannot tell an honest sentence from a no. With your no, SE looks for words.
- **Chosen: Each open part of chapter 1 says what holds until you answer.** The other way: only "open". Why: agents could only guess. With your no, your sentence takes its place.
- **Chosen: A gap that the search fills is taken out of 1.3 first.** The other way: going on. Why: the claim would be false. With your no, both stand side by side.
- **Chosen: Only the requirements of chapter 3 are checked for what they lack when a file is saved.** The other way: every list in every chapter. Why: only requirements and risks were asked for, and a wrong risk in the register is an error already. With your no, name the other lists.
- **Chosen: A package's tests stand beside its code.** The other way: all tests in one folder. Why: that folder holds the tests of the plan, and a change there means that the plan was changed. With your no, SE has to learn which files in that one folder belong to the plan and which to a package.
- **Chosen: After you change a place, the step stays open until its text stands there.** The other way: SE moving your files for you. Why: SE does not touch your documents unasked. With your no, SE moves the files itself.
- **Chosen: The agent gets the full method for the next step as soon as one step ends.** The other way: only at the start and at your next message. Why: an agent that does several steps in one go had to guess. With your no, the agent has the method only for the first of several steps.
- **Chosen: In the terminal you see the long method only when you ask for it.** The other way: showing it at each step. Why: it is a page of text for each step. With your no, the long text appears at each step.
- **Chosen: SE looks for names of requirements and stories that do not exist only in your documents.** The other way: looking in the code too. Why: in code the same letters can mean anything. With your no, the code is searched too, with more false warnings.
- **Chosen: The earliest open step counts as the next one.** The other way: the first step with changed files. Why: code from before SE made a late step look like the current one. With your no, the status can again name a step far ahead.
- **Chosen: 5.5 names the requirements of 3.2 and 3.3 in its text for a project without 4.1.** The other way: two more inputs for every project. Why: with 4.1 they come in through the functions, and 5.6 reads them all. With your no, each change of a requirement opens 5.5 again.
- **Chosen: The file of each package names the command that runs its tests, and SE runs them all again at the end of each package.** The other way: one command for the whole project. Why: with one command nobody sees that a package has no tests in it. With your no, one command stands for all, and the reviewer of a package has to see that its tests are in it.
- **Chosen: SE asks the server when main here does not have the commit of a package.** The other way: taking any commit that exists. Why: else a package counts as merged that stands only on its own branch. With your no, SE takes the word of the agent.
- **Chosen: An item that says "Backlogged:" only further down, below a list that names it, counts as active.** The other way: being taken for put off. Why: SE cannot tell a mention from a definition there, and one wrong mention could hide a requirement. With your no, any line with "Backlogged:" puts its item off.

This row holds only words; the code of it came with other pieces.

#### SMALL2: tests, pushes and releases

You see: small choices on when tests run and how a push or a release goes on. Nothing here needs an answer; each says what a no would change.

- **Chosen: SE sends at a gate only what it would send at any other time, after the same checks.** The other way: a way of its own for gates. Why: nothing should get out through a gate that is stopped elsewhere. With your no, a gate sends the work whatever the checks say.
- **Chosen: SE waits one minute for a server on the web that sends nothing, ten minutes for any other, and thirty for a push.** The other way: waiting without end. Why: a push can run tests of the project on its way, and those take time. With your no, you name other times.
- **Chosen: Tests that made a link to a file before this was an error only give a warning.** The other way: an error that stops the push. Why: a project with old tests of this kind can go on. With your no, each of these old tests stops the push until somebody repairs it.
- **Chosen: When SE cannot read which files belong to the project, it runs no tests and tells you.** The other way: testing only what it finds. Why: tests would be left out, and nobody would know. With your no, SE tests what it finds, and some tests can be missing.
- **Chosen: A run of all tests does not repeat a missing measurement, only a release does.** The other way: repeating it at both. Why: such a run also repeats no other test that is still valid. With your no, a run of all tests takes about a minute longer.
- **Chosen: SE tries five times, then it stops, brings nothing in, and says that you should wait until the others are done.** The other way: going on without an end. Why: each try runs the tests again, and the flow stops after five too. With your no, name another number.
- **Chosen: When a file in your folder changes while SE tests, SE stops and tells you first.** The other way: testing again at once. Why: else you would not notice what became of that change. With your no, SE goes on, and tells you only at the end.
- **Chosen: A step stays open when its test command was wrong and no test ran.** The other way: counting that as failed tests. Why: a wrong command passed for four failed tests in a trial. With your no, a wrong command can again pass for failed tests.
- **Chosen: When a step is marked as done, SE runs its tests again.** The other way: taking the word for it. Why: steps were accepted whose tests had never run. With your no, a step can count as done with no test behind it.
- **Chosen: A release takes the main branch from the server when that one is newer.** The other way: the main branch on your computer. Why: the newest work would be missing in the release. With your no, work that is only on the server can be left out.
- **Chosen: One good run of your test command counts for all your tests.** The other way: running each test file once more. Why: that command is meant to run them all. With your no, each test file runs once more before it counts.
- **Chosen: A run in which SE saw no test counts for nothing.** The other way: trusting that the command ended well. Why: a command can end well and test nothing. With your no, a run without any test can count as passed.

This row holds only words; the code of it came with other pieces.

#### SMALL3: settings and guards

You see: small choices on settings and on what SE refuses. Nothing here needs an answer; each says what a no would change.

- **Chosen: An agent must give a reason when it changes a setting of the project.** The other way: no reason. Why: you can judge the change later. With your no, such changes stand there without a reason.
- **Chosen: A list whose first lines are damaged is an error as well.** The other way: silence. Why: the list was then not read at all. With your no, SE says nothing about such a list.
- **Chosen: When a text changes, SE looks in the background at what depends on it, and says so meanwhile.** The other way: making you wait for the result. Why: in a long history this can take minutes. With your no, each question waits until this look is done.
- **Chosen: SE refuses a commit message with a line that only SE itself may write.** The other way: accepting the line as real. Why: it would say something that nobody did. With your no, such a line counts as real.
- **Chosen: SE says that a setting stands in the wrong place only for the setting that you ask for.** The other way: listing all misplaced settings each time. Why: the list of findings shows them all already. With your no, each answer about a setting lists all misplaced ones.

This row holds only words; the code of it came with other pieces.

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
- **The last repairs of chapters 5 to 7 and of the gates, on the joined state:** 754 chosen, 745 passed, none failed, 9 did not run. The 67 files that read the source of other parts: 380 passed, none failed, 52 did not run. The walks of stories 2, 3 and 8: all 16 pass, story 8 with a stand-in for obs. The tests with the real programs: 335 passed, 1 failed, 32 did not run; the one is the same as before.
- **The requirements and the register in files of their own, no Windows, and the newest tool of the flow, on the joined state:** 1978 chosen, 1896 passed, none failed, 82 did not run. Over what came after that run: 107 chosen, 85 passed, none failed, 22 did not run. The 14 files that read the tool of the flow, with the real programs: 103 passed, none failed, 0 did not run. The walks of stories 2, 3 and 8: all 16 pass, story 8 with a stand-in for obs. The tests with the real programs, before the last version of the flow tool: 335 passed, 1 failed, 32 did not run. The one is on how the status bar hears of the hub; it failed beside other tests, and passed three times alone and once more on the last state.
- **The release (WALK3)** was tried in the project of the walk: it goes up to the question for your yes. Nobody answered it.

What does not run needs mostly the real programs, a paid agent, or a tool that is not here.
