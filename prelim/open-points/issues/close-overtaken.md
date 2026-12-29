---
template: work-item
template_version: 2
kind: task
element: Work
serves: [C1.b, F56.a]
blocked_by: 
where: ["flow.yaml"]
refs: ["#2512: agents may close issues"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: true
implementation_api: false
implementation_trivial: false
noticed: the list of issues is a third shorter, and each closed one says why
design_model:
implementation_model:
estimate_min: 120
---
# First after the big merge: the new SE, the builds that waited, and the overtaken issues close

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card | session:session_01HPuFoJP3SuZfEhzGmW1PRr | Made from the open points. |

## Overview

**What it is.** The first work after the big merge, in six steps: the new SE, the builds that waited, and 115 issues that close.

**What changes for you.** The list of issues is a third shorter, and each closed one says why.

**What you decide.** Nothing now.

### First, once, after the merge

**Do nothing here while the pull request that brings `provisional/all` into `main` is open.** It is the first row of "Done without you". When it is merged, this is the first work of the next agent, in this order:

1. **The next session gets the new SE.** Propose the setup script of the environment anew, with the tool `update_environment`: only its line with the date changes. The person allows it in the prompt. A session that runs keeps the old SE.
2. **Join `main` into `provisional/all` once, and leave that branch where it is.** The cockpit reads "Done without you" from it.
3. **What the person said on the rows** comes before other work. A no is changed as the row itself says after "if no".
4. **The finished builds that waited** are joined anew, each tested, and then each result goes to the person: #2760, #2914, #2904, #3028, #2543, then #2559, #2560 and #2717. What to take from each stands below.
5. **The overtaken issues close,** as the rest of this text says, from a session with the new SE.
6. **Then the other issues of 29 December,** in this order: the joined state is tested before each merge; SE says the right thing; the running program; the looks; the yes without the flow; the guards that warn; vision and terms; no code for one system. Chapter 8, the walk with the person and the open places of the canvas come after these.

**What to take from the builds that waited:**

- **#2760:** the version that waits. Its text still asks to send it back for a fault on Windows; that is overtaken. It clashes in 15 files.
- **#2914:** `provisional/2914-repair` (222c08d62), and not the version that was handed in. It clashes in 2 files. #2521 and #2579 go in with it.
- **#2904:** `provisional/2904-repair` (5b1722eda), 1 file. The test needs a new sample project, for the old one was made with the small process.
- **#3028:** `work/CK5.9` (c249b007c), 1 file. **#2543:** `work/CK6.2`, no clash; nobody tried it in a real editor.
- **#2559** and **#2560:** `work/PG2.2` and `work/PG2.3` clash in 9 and 26 files; the second needs the first, and another example, for the forms of the steps are gone. **#2717:** build it anew; the trial `provisional/dev-next` shows how.

### Why the list is so long

**What this is.** 283 issues are open, and 103 of them are done or overtaken; with the 12 doubles of this evening 115 close. As long as they stand there, you and each agent read past them. Each closes with one sentence that says why.

**What must be true first.**

1. The pull request is merged. Then each "not yet in main" below is "in main".
2. The SE that is installed is the new one. The old one refuses an agent that closes an issue; that rule is gone on the branch, and nobody goes round it before.
3. The first group closes before the second, and the second before the third.
4. #2644 closes only when the requirements and the register stand in single files on that line.
5. The 33 forms for the steps close in one go. They lose nothing that is in the process now; nobody compared each draft with the new chapters. That is a part of this work: read each of the 33 once, and carry a good rule that would be lost into an issue.

**What stays open on purpose:** #2516, and the doubtful ones: #2903, #3029, #2593, #1801, #1803, #1851, #2363, #1898.

**What closing sets free.** #2636, #3039, #3040, #2527, #2601, #2717 and #2617 waited for one of these. A worker that starts on them from `main` needs the branch in `main`. #2718 needs new words: only #2643, #2714 and #2717 are left of its forms.

**A word on the others.** About 60 issues stay, though much of them is built. What each lacks, and which branch has its work, stands on it as a find. For those that take no find the word stands at the end of this text.

### Before them: the 12 doubles

#3046, #3048, #3049, #3050, #3051, #3052, #3053, #3054, #3055, #3056, #3057, #3058: "Replaced by an issue of the same title, made anew so that an agent can take it." They were made on 29 December with an older tool, which put them into the backlog.

### First group: sure

- **#2503**, overtaken: The steps of chapters 5 to 7 stand in SE's process in CUE (se/process/chapters/5-8, test TestChapters5to8Resolve in main), and chapter 8, the one point still open here, is left out for now by a decision of 28 December.
- **#2712**, overtaken: By a decision of 28 December the end of a chapter follows the text of the process itself, so this form with its four questions is no longer needed; the headings Pruning and Handover that it rests on went out with 8c6fa69d2 (provisional/canvas-gates).
- **#2918**, overtaken: GitHub no longer tests each change: on provisional/all the check runs no test and the full battery runs for a release only (.github/workflows/check.yml and battery.yml, 33c1ed365), so there is no run left that this could skip.
- **#2987**, overtaken: A step in which the person decides is an ordinary issue, so this needs no way of its own; what is left of it, a stop after each step in the first four chapters, is in #2985.
- **#2988**, overtaken: The web server for forms comes back (branch provisional/web-server, 3fbf4af30, and #2560), so SE will not lose its server for pages.
- **#3042**, done: Built and standing on the branch provisional/all, not yet in main: se test chooses by what a change uses, a test run by hand in a script is refused, and paid tests need SE_PAID=1; tests TestAChangeTouchesItsUsers, TestATestRunInAScriptIsRefused, TestRealAloneIsNotPaid (11973cd09, with 33c1ed365).
- **#3041**, done: Built and standing on the branch provisional/all, not yet in main: the two tests TestNoNumberIsGivenTwice and TestARemedyThatNeedsAnInstallNamesTheSetupCommand (3de78d327).
- **#2730**, done: Built and standing on the branch provisional/all, not yet in main: one guard judges every tool call, the old guard and pre.sh are gone, and its old cases were compared one by one; tests TestNoPreSh and TestRealOneGuardForEachToolCall, report prelim/round/2730-result.md (ab257fbdd).
- **#2862**, done: Built and standing on the branch provisional/all, not yet in main: the contracts have one source and ch6/i2/contracts.md is written from it; report prelim/round/2862-join.md (42a50ec9b).
- **#2916**, done: Built and standing on the branch provisional/all, not yet in main: a test that makes a link is the error chk-101, and SE's own tests make none; tests TestNoLinksInTests and TestSealedMakesNoLink (8f85193f3).
- **#2524**, done: Built and standing on the branch provisional/all, not yet in main: the older trace is deleted, a test with no requirement is the warning chk-100, and se status S lists each missing link; test TestASampleProjectShowsBothBranches (18caceed4).
- **#2907**, done: The three rules for work in a project without SE are in main, and the last open line of the test case S4.r1e stands on provisional/all (c98d69b40).
- **#2917**, done: Built and standing on the branch provisional/all, not yet in main: a measurement that did not run is a warning, and a release waits for it; report prelim/round/2917-build.md (ecf19f815). The other half, a red run on main in the cockpit, is live in the flow tool.
- **#2644**, done: Built and standing on the branch provisional/all, not yet in main: a wrong entry in the list of risks is an error, also when typed by hand; tests TestRaidTemplateExamples and TestRaidRowsEditedByHand (53f2896b4).
- **#3030**, done: Built and standing on the branch provisional/all, not yet in main: Git's own hooks judge an agent's commit, merge and push, and a line that is too long to check is refused; all twelve tests that the issue names are there (11a666ec3). Putting a changed settings file back is #3039.

### Second group: fairly sure

- **#2610**, done: Built and standing on the branch provisional/all, not yet in main: scripts that made a result stay in docs/scripts/ with their output, and a push takes them; test TestPushTakesTheScripts (68eec4410). Clearing that folder is #2617.
- **#2990**, done: Built and standing on the branch provisional/all, not yet in main: a pass of the project's test command counts for each requirement with a test, until the code changes; se/internal/testsel/traced.go (b9bb97e33). Its tests have other names than here.
- **#2654**, done: The log and the local notes are kept on JetStream in main (df198a3a0, se/internal/log); a command se log is not planned any more, as story 7 says, and what is left of the notes is in #2662.
- **#2553**, done: The hook door asks for a verdict before each tool call, in main since a30e76fed; the one open point is solved too, for the hub now gives an ID to each request that nobody answers (hub/route.go).
- **#2515**, done: Built and standing on the branch provisional/all, not yet in main: each gate has its preparation, a fresh reviewer and its rounds, and names each thing that the chapter must show; se/process/passes_test.go (8b5feda8d). What changes about gates now is in #2516 and #2985.
- **#2517**, done: Built and standing on the branch provisional/all, not yet in main: before a gate each open note has one answer, and each point that is put off comes back at a later gate (ef6e73d61, 3be78ce14). What changes about gates now is in #2516.
- **#2518**, done: Built and standing on the branch provisional/all, not yet in main: a late change gets a small review of the change alone; test TestLateChangeIsReviewedAtEachGate (ef6e73d61, f0837e453). What changes about gates now is in #2516.
- **#2519**, overtaken: Its question on pruning went out on 28 December, for the end of a chapter follows the text of the process (8c6fa69d2, provisional/canvas-gates); a gate asks for every output of the chapter without it.
- **#2816**, done: Built and standing on the branch provisional/all, not yet in main: the notes report and the review of a gate use one table for open points, with how much each matters and where it goes (ef6e73d61, 0b042471f and 3be78ce14).
- **#2564**, overtaken: The menu over SE's pages is dropped; the one thing left, the test that both filters find the same, is part of #2560, whose text names it (TestOneFilterLanguage).

The 33 forms: #2679 (kickoffs), #2680 (1.1), #2681 (1.2), #2682 (1.3), #2683 (1.4), #2684 (1.5), #2685 (1.6), #2686 (1.7), #2687 (1.8), #2688 (1.9), #2689 (2.1), #2690 (2.2), #2691 (2.3), #2692 (3.1), #2693 (3.3), #2694 (4.1), #2695 (4.2), #2696 (4.3), #2697 (4.4), #2698 (5.1), #2699 (5.2), #2700 (5.3), #2701 (5.4), #2702 (5.5), #2703 (5.6), #2704 (6.1), #2705 (6.2), #2706 (6.3), #2707 (6.5), #2708 (6.6), #2709 (6.7), #2710 (6.8), #2711 (7.4). The sentence for each: "Decided on 28 December: chapters 1 to 7 follow the text of the canvas word for word, so this separate form is not written. The end of the step asks for what must stand in its output (`se/process/chapters/holds/`)." For #2685 also: "The risks themselves stand in the register, whose form is #2644."

### Third group: the SE from before December

Proof for all: `main` has no `scripts/` and no `components/`, and no common ancestor with version 24.

- **#2355**, done: Done by the new SE: one hub serves all sessions of a machine, and no part starts a server of its own (seHub in se/cmd/se/main.go, decided in ch5/i2/hub-pugh.md, which names this issue).
- **#1818**, done: Done: se test chooses the tests that a change touches; in main since iteration 2, and by what the code really uses on provisional/all (11973cd09, test TestAChangeTouchesItsUsers).
- **#2172**, done: Done: a failed test shows why, and the whole output is kept in a file (se/internal/testsel/report.go, test TestFailureShowsItsReason in main); the stop comment belonged to the old integrate, which is gone.
- **#1670**, done: Done: YAML is the one data language, with a check that finds each other file (requirement C10, #2507, se/internal/checks/datalang in main); the last old JSON files are #2975.
- **#1824**, done: Done: each refusal has a cause and a remedy, and a test runs every command that a remedy names (#2719, test TestEachCommandOfARemedyRuns in main).
- **#2372**, done: Done as requirement Q15: a command that takes longer than a second reports its progress, in the shell and to the agent (tests TestShellReportsProgress and TestAgentGetsProgressNotifications in main).
- **#2193**, overtaken: GitHub runs no tests for a change any more: SE runs them before the push and relies on no CI (requirement C13, check.yml on provisional/all, 33c1ed365), so there is no second run to spare.
- **#2350**, overtaken: SE relies on no CI (requirement C13): the tests run before the push, and on provisional/all GitHub's check runs none (33c1ed365); the old integrate is gone.
- **#2277**, overtaken: No old Python script and no forward to one is left: main holds no scripts folder.
- **#2353**, overtaken: work_tickets.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. Keeping the small scripts of an agent is #2610 and #2617.
- **#2206**, overtaken: scripts/feedback.py is gone with the old SE and needs no port; main is Go and holds no scripts folder.
- **#2166**, overtaken: scripts/se_new.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. The command se new makes a project.
- **#2165**, overtaken: scripts/se_guidance.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. Guidance is part of se/process.
- **#2174**, overtaken: overhaul.py is gone with the old SE; the overhaul is Go now and runs with se retro (se/internal/learn).
- **#2019**, overtaken: The old retro and overhaul scripts are gone; both are one Go package now, and an overhaul is every third retro (se/internal/learn).
- **#2187**, overtaken: The Python release plan is gone with the old SE; se release is Go (se/internal/land/release.go).
- **#2188**, overtaken: The Python landing plan is gone with the old SE; se push and the merge of the flow tool land the work.
- **#2189**, overtaken: The Python integrate is gone with the old SE; the merge of the flow tool does its work.
- **#2201**, overtaken: The Python sync and push are gone with the old SE; se push is Go (se/internal/land/dev.go).
- **#2152**, overtaken: The old fleet commands are gone with the old SE; the flow tool starts and watches the workers now.
- **#2348**, overtaken: The old landing with its copy of the work tree is gone; se push merges and checks in place, and the merge of the flow tool lands issues (se/internal/land/dev.go).
- **#2349**, overtaken: The old git door is gone; se push is the one command for a push, and an agent commits with Git under the guard.
- **#2360**, overtaken: The old test battery with its 67 processes is gone with the old SE; se test runs only what a change touches.
- **#1802**, overtaken: The old integrate is gone; the merge of the flow tool waits for the checks that flow.yaml names (runner_check_jobs).
- **#2275**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so SE pins no kern and takes no template from it; RUNME.cmd is one file for every tool.
- **#2253**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and the old work queue with its work root is gone: the work stands in issues.
- **#2319**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so no core has to start on the binary of the tree.
- **#1924**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so there are no lists of kern to answer from.
- **#1552**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and with it wiring.toml and the tool that this would switch off.
- **#1681**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and issues are written through the flow tool, which checks each against its template.
- **#1784**, overtaken: The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; SE's hooks are a thin bridge to the hub today (se/internal/agent/bridgehead), and every guard can be switched off with se cfg set, in place of the old switch (DEC-U6).
- **#1815**, overtaken: The old cloud start with kern and the relay is gone; a cloud environment sets SE up with one script (tools/cloud-setup.sh, #2735).
- **#2323**, overtaken: The command se box start is gone with the old SE; the flow tool writes the prompt of each worker.
- **#2265**, overtaken: The upgrade guide docs/upgrading.md is gone with the old SE, and no page of SE holds the history of other tools.
- **#2228**, overtaken: The command deliver and the line on component kinds are gone with the old SE; a release reads its kind from the commits.
- **#2224**, overtaken: The retro agent with its own branch is gone; se retro changes nothing in the project and pushes nothing, and its report stays out of Git (se/internal/learn).
- **#2367**, overtaken: scripts/retro.py is gone with the old SE; SE itself writes the retro report and its record (se/internal/learn/retro).
- **#2366**, overtaken: The folder .githooks is gone; SE writes its Git hooks itself and makes them executable (se/internal/io/vcs/hooks.go).
- **#2170**, overtaken: The test and its allowance (tests/test_templates.py) are gone with the old SE.
- **#1777**, overtaken: scripts/setup.sh and se_start.py are gone; SE no longer points a project's hooks at a checkout of SE.
- **#2029**, overtaken: All six named outputs are gone with the old SE; that nothing is built which no program reaches is held by a test (TestEveryPartIsReached) and by #3025 and #3026.
- **#1700**, overtaken: An unfilled draft of an overhaul of the old SE; an overhaul runs with se retro today and needs no such issue.
- **#1701**, overtaken: An unfilled draft of an overhaul of the old SE, the same text as #1700; an overhaul runs with se retro today and needs no such issue.
- **#2031**, overtaken: The two faults that are left are of a run on Windows, and nothing requires SE to run there since 29 December.
- **#2362**, overtaken: It is about the virus scanner of Windows, and nothing requires SE to run there since 29 December.

### A word on issues that stay and take no find

- **#2651:** The finished work stands on a branch and not on `provisional/all`: `provisional/HUB1.6-next`, its text on `provisional/2651-text`. Held until the person says otherwise: the command `se services` stays.
- **#2512:** Built on `provisional/all`, the branch that goes into `main` next: agents change settings with a reason, and a short list needs the person to become weaker; agents may close issues (ba6f4577f). So nothing is asked of the person here any more. What is left, as ordinary work: GitHub's second door, GraphQL, for the calls that need it. Two texts say the old thing: the plan of the cockpit (CP1) says that only SE closes an issue, and so do C1.b and IF6.b. The last version of this issue clashes with that branch in 8 files. Build what is left anew on the merged state, and do not join the old version.
- **#2384:** The text of five rules, this one among them, was written and never joined. It is kept under the tag `archive/provisional/2382`. They belong into the rules for the agent, together with #2914.
- **#2383:** The text of five rules, this one among them, was written and never joined. It is kept under the tag `archive/provisional/2382`. They belong into the rules for the agent, together with #2914.
- **#2382:** The text of five rules, this one among them, was written and never joined. It is kept under the tag `archive/provisional/2382`. They belong into the rules for the agent, together with #2914.
- **#2373:** The text of five rules, this one among them, was written and never joined. It is kept under the tag `archive/provisional/2382`. They belong into the rules for the agent, together with #2914.
- **#2369:** The text of five rules, this one among them, was written and never joined. It is kept under the tag `archive/provisional/2382`. They belong into the rules for the agent, together with #2914.
- **#2368:** A try exists and was never joined. It is kept under the tag `archive/provisional/2368`. The wish still stands; look first whether the try fits today's SE.
- **#2359:** A try exists and was never joined. It is kept under the tag `archive/provisional/2359`. The wish still stands; look first whether the try fits today's SE.
- **#2356:** A try exists and was never joined. It is kept under the tag `archive/provisional/2356`. The wish still stands; look first whether the try fits today's SE.
- **#2352:** The log has a time for each step. How long each step took is #3014; what is left here is to see whether anything more is wanted.
- **#2351:** The guard has tests on the real hook. A session with a model never tried it; that is what is left here.
- **#2329:** The retro names the branches that are left over. It removes none and closes no session. That part of this issue is still open.
- **#2226:** The old commands are gone. Workers still write the field report by hand; #2905 takes a part of it.
- **#2216:** The new retro does not say whether the changes of the last one had an effect. That is what is left here.
- **#2096:** The steps of the process cover much of this since 28 December. Whether that is enough is looked at when a person walks chapters 1 to 3.
- **#2024:** A try exists and was never joined. It is kept under the tag `archive/provisional/2024`. The wish still stands; look first whether the try fits today's SE.
- **#1990:** A try exists and was never joined. It is kept under the tag `archive/provisional/1990`. The wish still stands; look first whether the try fits today's SE.
- **#1833:** A try exists and was never joined. It is kept under the tag `archive/provisional/1833`. The wish still stands; look first whether the try fits today's SE.
- **#1823:** A try exists and was never joined. It is kept under the tag `archive/provisional/1823`. The wish still stands; look first whether the try fits today's SE.
- **#1820:** The old landing is gone. Two builds that want the same file are #2815 and #3006; neither is built. This can close when they are taken.
- **#1808:** The steps of the process cover much of this since 28 December. Whether that is enough is looked at when a person walks chapters 1 to 3.
- **#1668:** A try exists and was never joined. It is kept under the tag `archive/provisional/1668`. The wish still stands; look first whether the try fits today's SE.

Outcome: each of the 103 issues is closed with its sentence, and each issue that stays says what it lacks.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The overtaken issues close. |
| O2 | Which checks show it is done? | yes |  | F56.a: a list of the open issues after it shows none of the 103. C1.b: each closed one has its sentence as its last comment, and a check of ten by a second agent finds each sentence true on `main`. |
| O3 | Do the run flags follow the criteria? | yes |  | Neither phase runs without a session: closing needs the new SE and the right to write on issues. The design is trivial, for the list stands here; the implementation is not, for each sentence is looked up once more. |

Bottom line: the list of open issues holds only work that is still to do.


---
_Generated by [Claude Code](https://claude.ai/code)_
