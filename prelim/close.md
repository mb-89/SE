# Open issues that can close, as of 28 December

283 issues are open. **109 are candidates to close: 29 done, 80 overtaken.** 174 stay, 75 of them stand below as "nearly".

| Group | How sure | Count |
| --- | --- | --- |
| A | sure | 15 |
| B | fairly sure; 33 are the forms for the steps | 43 |
| C | issues of the old SE, fairly sure | 43 |
| D | doubtful, look first | 8 |

61 candidates are issues of today's SE (label se:package), the other 48 are from before December and have no such label, so closing those empties the list on GitHub but probably not the cockpit.

## Agreed with the dispatcher, 28 December, 17:20

A, then B, then C; D stays open. #2644 closes only when the requirements and the register are on provisional/all. #2903 and #2516 stay open. The 33 forms close by groups, each when the chapters that take their place are on provisional/all; until then their sentence would be untrue. Then one new issue, "provisional/all goes into main", with the count of what it brings. The rule that refused it is gone on provisional/all (ba6f4577f), so the closing needs only the new SE; nobody goes round the old one.

## Before you close

- **"Done" means done on provisional/all.** Of the done issues of today's SE only #2553 and #2654 are wholly in main. After the closing no open issue says that the rest still has to go into main.
- **Workers start from main.** An issue that becomes ready does not find there what it waited for. This matters most for #2636 (it has its yes to the design, so a worker could build it at once, while provisional/home-items builds the same) through #2644; then #3039 through #3030, and #3040 (writes the history anew; its text asks for a word before the last push) through #2903. #2527, #2601 and #2717 become free too, but wait for a new text or an answer; #2617 is in the backlog.
- **No issue carries the new chapters.** Closing the 33 forms leaves the move of chapters 1 to 7 with no issue of its own. #2985 or a new one should name it. Chapters 4 and 5 have no branch of their own yet.
- **Requirement F8.f** (each output has a template) still stands. The fields that a step asks for take its place; the requirement does not say so.
- #2517, #2518, #2519 and #2816 rest on #2516 staying open.
- GitHub answered for each issue who waits for whom. It gives at most 30 links; for #2718 the rest was taken from the other side.
- No milestone of GitHub is in use. The two issues that act as one, #2672 and #2718, stay open.

## A. Sure

| Number | Title | Kind | Why (text for the comment) | Blocks |
| --- | --- | --- | --- | --- |
| #2503 | PS1.4 Chapters 5 to 8 in CUE | overtaken | The steps of chapters 5 to 7 stand in SE's process in CUE (se/process/chapters/5-8, test TestChapters5to8Resolve in main), and chapter 8, the one point still open here, is left out for now by a decision of 28 December. | #2515 (closes too); #2601: ready once all candidates close |
| #2712 | TPL1.34 Gate preparation template | overtaken | By a decision of 28 December the end of a chapter follows the text of the process itself, so this form with its four questions is no longer needed; the headings Pruning and Handover that it rests on went out with 8c6fa69d2 (provisional/canvas-gates). | #2718: still waits for #2643, #2714, #2717; #2985: still waits for #2516 |
| #2918 | CI1.6 A platform leg runs only when its module or contract changed | overtaken | GitHub no longer tests each change: on provisional/all the check runs no test and the full battery runs for a release only (.github/workflows/check.yml and battery.yml, 33c1ed365), so there is no Windows run left that this could skip. | #2601: ready once all candidates close |
| #2987 | The first chapters are done with the person | overtaken | A step in which the person decides is an ordinary issue, so this needs no way of its own; what is left of it, a stop after each step in the first four chapters, is in #2985. | nothing |
| #2988 | SE has no web server | overtaken | The web server for forms comes back (branch provisional/web-server, 3fbf4af30, and #2560), so SE will not lose its server for pages. | nothing |
| #3042 | CK3.7 SE starts a test only when it is wanted | done | Built and standing on the branch provisional/all, not yet in main: se test chooses by what a change uses, a test run by hand in a script is refused, and paid tests need SE_PAID=1; tests TestAChangeTouchesItsUsers, TestATestRunInAScriptIsRefused, TestRealAloneIsNotPaid (11973cd09, with 33c1ed365). | nothing |
| #3041 | ER1.8 Two promises of the error messages get a test | done | Built and standing on the branch provisional/all, not yet in main: the two tests TestNoNumberIsGivenTwice and TestARemedyThatNeedsAnInstallNamesTheSetupCommand (3de78d327). | nothing |
| #2730 | PS3.8 Port the old guard to the sentinel and remove pre.sh | done | Built and standing on the branch provisional/all, not yet in main: one guard judges every tool call, the old guard and pre.sh are gone, and its old cases were compared one by one; tests TestNoPreSh and TestRealOneGuardForEachToolCall, report prelim/round/2730-result.md (ab257fbdd). | nothing |
| #2862 | MSG2 One source for the contracts | done | Built and standing on the branch provisional/all, not yet in main: the contracts have one source and ch6/i2/contracts.md is written from it; report prelim/round/2862-join.md (42a50ec9b). | #2739: still waits for #2864 |
| #2916 | CK3.6 No symbolic links in tests | done | Built and standing on the branch provisional/all, not yet in main: a test that makes a link is the error chk-101, and SE's own tests make none; tests TestNoLinksInTests and TestSealedMakesNoLink (8f85193f3). | nothing |
| #2524 | CK2.2 Test branch | done | Built and standing on the branch provisional/all, not yet in main: the older trace is deleted, a test with no requirement is the warning chk-100, and se status S lists each missing link; test TestASampleProjectShowsBothBranches (18caceed4). | #2526: still waits for #2527, #2512; #2527: ready by this one alone |
| #2907 | PS4.3 A foreign project gets only output it can use | done | The three rules for work in a project without SE are in main, and the last open line of the test case S4.r1e stands on provisional/all (c98d69b40). | nothing |
| #2917 | CP1.14 A red run on main reaches the person | done | Built and standing on the branch provisional/all, not yet in main: a measurement that did not run is a warning, and a release waits for it; report prelim/round/2917-build.md (ecf19f815). The other half, a red run on main in the cockpit, is live in the flow tool. | #2567: still waits for #2445 |
| #2644 | PS2.8 RAID template | done | Built and standing on the branch provisional/all, not yet in main: a wrong entry in the list of risks is an error, also when typed by hand; tests TestRaidTemplateExamples and TestRaidRowsEditedByHand (53f2896b4). | #2636: ready by this one alone; #2717: ready by this one alone; #2718: still waits for #2643, #2714, #2717 |
| #3030 | VC2.9 Safer push and release | done | Built and standing on the branch provisional/all, not yet in main: Git's own hooks judge an agent's commit, merge and push, and a line that is too long to check is refused; all twelve tests that the issue names are there (11a666ec3). Putting a changed settings file back is #3039. | #3039: ready by this one alone |

## B. Fairly sure

| Number | Title | Kind | Why (text for the comment) | Blocks |
| --- | --- | --- | --- | --- |
| #2610 | LN1.5 Scripts committed | done | Built and standing on the branch provisional/all, not yet in main: scripts that made a result stay in docs/scripts/ with their output, and a push takes them; test TestPushTakesTheScripts (68eec4410). Clearing that folder is #2617. | #2617: ready by this one alone |
| #2990 | The tests of se build count for the trace | done | Built and standing on the branch provisional/all, not yet in main: a pass of the project's test command counts for each requirement with a test, until the code changes; se/internal/testsel/traced.go (b9bb97e33). Its tests have other names than here. | nothing |
| #2654 | LOG1.4 Log and notes on JetStream | done | The log and the local notes are kept on JetStream in main (df198a3a0, se/internal/log); a command se log is not planned any more, as story 7 says, and what is left of the notes is in #2662. | nothing |
| #2553 | AB4.1 Pre-tool hook asks | done | The hook door asks for a verdict before each tool call, in main since a30e76fed; the one open point is solved too, for the hub now gives an ID to each request that nobody answers (hub/route.go). | nothing |
| #2515 | PS5.1 Gate steps | done | Built and standing on the branch provisional/all, not yet in main: each gate has its preparation, a fresh reviewer and its rounds, and names each thing that the chapter must show; se/process/passes_test.go (8b5feda8d). What changes about gates now is in #2516 and #2985. | #2516: still waits for #2512; #2517 (closes too); #2518 (closes too); #2519 (closes too) |
| #2517 | PS5.3 Notes before a gate | done | Built and standing on the branch provisional/all, not yet in main: before a gate each open note has one answer, and each point that is put off comes back at a later gate (ef6e73d61, 3be78ce14). What changes about gates now is in #2516. | #2518 (closes too) |
| #2518 | PS5.4 Delta reviews | done | Built and standing on the branch provisional/all, not yet in main: a late change gets a small review of the change alone; test TestLateChangeIsReviewedAtEachGate (ef6e73d61, f0837e453). What changes about gates now is in #2516. | nothing |
| #2519 | PS5.5 Pruning and process followed | overtaken | Its question on pruning went out on 28 December, for the end of a chapter follows the text of the process (8c6fa69d2, provisional/canvas-gates); a gate asks for every output of the chapter without it. | nothing |
| #2816 | PS2.12 Every open point has a criticality and a disposition | done | Built and standing on the branch provisional/all, not yet in main: the notes report and the review of a gate use one table for open points, with how much each matters and where it goes (ef6e73d61, 0b042471f and 3be78ce14). | #2517 (closes too) |
| #2564 | PG5 Cockpit frame | overtaken | The menu over SE's pages is dropped; the one thing left, the test that both filters find the same, is part of #2560, whose text names it (TestOneFilterLanguage). | #2568: still waits for #2516; #2637: still waits for #2635, #2636 |
| #2679 | TPL1.1 Kickoff template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so no separate form is written for the kickoffs; SE makes a kickoff from that text (6ad947e93 on provisional/canvas-1-3, c2ef65e08 on provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2680 | TPL1.2 Vision template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.1 is not written; the end of step 1.1 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2681 | TPL1.3 As-is template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.2 is not written; the end of step 1.2 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2682 | TPL1.4 Delta template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.3 is not written; the end of step 1.3 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2683 | TPL1.5 Prior art template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.4 is not written; the end of step 1.4 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2684 | TPL1.6 Value propositions template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.5 is not written; the end of step 1.5 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2685 | TPL1.7 Top risks template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.6 is not written; the end of step 1.6 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). The risks themselves stand in the register, whose form is #2644. | #2718: still waits for #2643, #2714, #2717 |
| #2686 | TPL1.8 Scope and non-goals template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.7 is not written; the end of step 1.7 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2687 | TPL1.9 PR-FAQ pressure test template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.8 is not written; the end of step 1.8 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2688 | TPL1.10 Pitch template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 1.9 is not written; the end of step 1.9 asks for what must stand in its output (se/process/chapters/holds/ch1.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2689 | TPL1.11 User stories template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 2.1 is not written; the end of step 2.1 asks for what must stand in its output (se/process/chapters/holds/ch2.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2690 | TPL1.12 Context template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 2.2 is not written; the end of step 2.2 asks for what must stand in its output (se/process/chapters/holds/ch2.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2691 | TPL1.13 Use cases template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 2.3 is not written; the end of step 2.3 asks for what must stand in its output (se/process/chapters/holds/ch2.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2692 | TPL1.14 Applicability matrix template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 3.1 is not written; the end of step 3.1 asks for what must stand in its output (se/process/chapters/holds/ch3.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2693 | TPL1.15 Quality requirement template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 3.3 is not written; the end of step 3.3 asks for what must stand in its output (se/process/chapters/holds/ch3.cue, 6ad947e93, provisional/canvas-1-3). | #2718: still waits for #2643, #2714, #2717 |
| #2694 | TPL1.16 Function structure template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 4.1 is not written; the end of step 4.1 asks for what must stand in its output (se/process/chapters/holds/ch4.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2695 | TPL1.17 Decision criteria template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 4.2 is not written; the end of step 4.2 asks for what must stand in its output (se/process/chapters/holds/ch4.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2696 | TPL1.18 Option search template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 4.3 is not written; the end of step 4.3 asks for what must stand in its output (se/process/chapters/holds/ch4.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2697 | TPL1.19 Morphological box template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 4.4 is not written; the end of step 4.4 asks for what must stand in its output (se/process/chapters/holds/ch4.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2698 | TPL1.20 Pugh matrix template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.1 is not written; the end of step 5.1 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2699 | TPL1.21 Spike note template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.2 is not written; the end of step 5.2 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2700 | TPL1.22 Synergies template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.3 is not written; the end of step 5.3 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2701 | TPL1.23 Decision record template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.4 is not written; the end of step 5.4 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2702 | TPL1.24 Element structure template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.5 is not written; the end of step 5.5 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2703 | TPL1.25 Allocation and fit template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 5.6 is not written; the end of step 5.6 asks for what must stand in its output (se/process/chapters/holds/ch5.cue, 5aab43a6c, provisional/canvas-base). | #2718: still waits for #2643, #2714, #2717 |
| #2704 | TPL1.26 Usage in the stories template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.1 is not written; the end of step 6.1 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2705 | TPL1.27 Consistency check template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.2 is not written; the end of step 6.2 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2706 | TPL1.28 Contracts between elements template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.3 is not written; the end of step 6.3 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2707 | TPL1.29 Package verification template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.5 is not written; the end of step 6.5 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2708 | TPL1.30 Integration tests template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.6 is not written; the end of step 6.6 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2709 | TPL1.31 Work plan template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.7 is not written; the end of step 6.7 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2710 | TPL1.32 Red for the right reason template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 6.8 is not written; the end of step 6.8 asks for what must stand in its output (se/process/chapters/holds/ch6.cue, 65cfec46f, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |
| #2711 | TPL1.33 When stuck template | overtaken | Decided on 28 December: chapters 1 to 7 follow the text of the process word for word, so this separate form for step 7.4 is not written; the end of step 7.4 asks for what must stand in its output (se/process/chapters/holds/ch7.cue, 3973bbad2, provisional/canvas-6-7). | #2718: still waits for #2643, #2714, #2717 |

## C. The old SE, fairly sure

Proof for all: `git ls-tree origin/main` shows no `scripts/`, `components/` or `docs/`, and no file of SE names kern as a source. The new main has no common ancestor with v24.0.0. #2425 and #2428 were closed on 21 December in the same way.

| Number | Title | Kind | Why (text for the comment) | Blocks |
| --- | --- | --- | --- | --- |
| #2355 | one-kern-for-components | done | Done by the new SE: one hub serves all sessions of a machine, and no part starts a server of its own (seHub in se/cmd/se/main.go, decided in ch5/i2/hub-pugh.md, which names this issue). | nothing |
| #1818 | focused-tests-follow-changes | done | Done: se test chooses the tests that a change touches; in main since iteration 2, and by what the code really uses on provisional/all (11973cd09, test TestAChangeTouchesItsUsers). | nothing |
| #2172 | failed-verdict-shows-its-cause | done | Done: a failed test shows why, and the whole output is kept in a file (se/internal/testsel/report.go, test TestFailureShowsItsReason in main); the stop comment belonged to the old integrate, which is gone. | nothing |
| #1670 | yaml-is-our-config-language | done | Done: YAML is the one data language, with a check that finds each other file (requirement C10, #2507, se/internal/checks/datalang in main); the last old JSON files are #2975. | nothing |
| #1824 | refusals-name-command-line | done | Done: each refusal has a cause and a remedy, and a test runs every command that a remedy names (#2719, test TestEachCommandOfARemedyRuns in main). | nothing |
| #2372 | progress-after-one-second | done | Done as requirement Q15: a command that takes longer than a second reports its progress, in the shell and to the agent (tests TestShellReportsProgress and TestAgentGetsProgressNotifications in main). | nothing |
| #2193 | ci-takes-local-verdict | overtaken | GitHub runs no tests for a change any more: SE runs them before the push and relies on no CI (requirement C13, check.yml on provisional/all, 33c1ed365), so there is no second run to spare. | nothing |
| #2350 | integrate-on-local-verdict | overtaken | SE relies on no CI (requirement C13): the tests run before the push, and on provisional/all GitHub's check runs none (33c1ed365); the old integrate is gone. | nothing |
| #2277 | ports-leave-no-forwards | overtaken | No old Python script and no forward to one is left: main holds no scripts folder. | nothing |
| #2353 | port-work-tickets-to-go | overtaken | work_tickets.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. Keeping the small scripts of an agent is #2610 and #2617. | nothing |
| #2206 | feedback-goes-last | overtaken | scripts/feedback.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. | nothing |
| #2166 | scaffold-to-go | overtaken | scripts/se_new.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. The command se new makes a project. | nothing |
| #2165 | guidance-to-go | overtaken | scripts/se_guidance.py is gone with the old SE and needs no port; main is Go and holds no scripts folder. Guidance is part of se/process. | nothing |
| #2174 | overhaul-to-go | overtaken | overhaul.py is gone with the old SE; the overhaul is Go now and runs with se retro (se/internal/learn). | #2265 (closes too); #2277 (closes too) |
| #2019 | review-stages-in-go | overtaken | The old retro and overhaul scripts are gone; both are one Go package now, and an overhaul is every third retro (se/internal/learn). | #2206 (closes too); #2216: ready by this one alone |
| #2187 | release-plan-to-go | overtaken | The Python release plan is gone with the old SE; se release is Go (se/internal/land/release.go). | #2188 (closes too) |
| #2188 | landing-plan-to-go | overtaken | The Python landing plan is gone with the old SE; se push and the merge of the flow tool land the work. | #2189 (closes too) |
| #2189 | integrate-to-go | overtaken | The Python integrate is gone with the old SE; the merge of the flow tool does its work. | #2201 (closes too); #2206 (closes too) |
| #2201 | sync-push-to-go | overtaken | The Python sync and push are gone with the old SE; se push is Go (se/internal/land/dev.go). | nothing |
| #2152 | fleet-commands-to-go | overtaken | The old fleet commands are gone with the old SE; the flow tool starts and watches the workers now. | nothing |
| #2348 | land-in-place-go-verb | overtaken | The old landing with its copy of the work tree is gone; se push merges and checks in place, and the merge of the flow tool lands issues (se/internal/land/dev.go). | nothing |
| #2349 | commit-push-land-door-ops | overtaken | The old git door is gone; se push is the one command for a push, and an agent commits with Git under the guard. | nothing |
| #2360 | cap-battery-processes | overtaken | The old test battery with its 67 processes is gone with the old SE; se test runs only what a change touches. | nothing |
| #1802 | integrate-waits-every-check | overtaken | The old integrate is gone; the merge of the flow tool waits for the checks that flow.yaml names (runner_check_jobs). | nothing |
| #2275 | kern-pin-takes-runme-template | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so SE pins no kern and takes no template from it; RUNME.cmd is one file for every tool. | nothing |
| #2253 | work-root-reads-mcp-roots | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and the old work queue with its work root is gone: the work stands in issues. | nothing |
| #2319 | core-starts-on-tree-binary | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so no core has to start on the binary of the tree. | nothing |
| #1924 | kern-lists-on-proxy | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; so there are no lists of kern to answer from. | nothing |
| #1552 | overlay-switches-instances-off | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and with it wiring.toml and the tool that this would switch off. | nothing |
| #1681 | fill-files-through-the-door | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; and issues are written through the flow tool, which checks each against its template. | nothing |
| #1784 | hooks-bridgehead | overtaken | The SE of before December, with its Python scripts and kern, was replaced by a new program and none of it is in main; SE's hooks are a thin bridge to the hub today (se/internal/agent/bridgehead), and every guard can be switched off with se cfg set, in place of the old switch (DEC-U6). | nothing |
| #1815 | cloud-session-ready-at-start | overtaken | The old cloud start with kern and the relay is gone; a cloud environment sets SE up with one script (tools/cloud-setup.sh, #2735). | nothing |
| #2323 | box-start-prints-cloud-prompt | overtaken | The command se box start is gone with the old SE; the flow tool writes the prompt of each worker. | nothing |
| #2265 | guide-points-to-component-guides | overtaken | The upgrade guide docs/upgrading.md is gone with the old SE, and no page of SE holds the history of other tools. | nothing |
| #2228 | deliver-reads-component-kinds | overtaken | The command deliver and the line on component kinds are gone with the old SE; a release reads its kind from the commits. | nothing |
| #2224 | retro-pushes-nothing-late | overtaken | The retro agent with its own branch is gone; se retro changes nothing in the project and pushes nothing, and its report stays out of Git (se/internal/learn). | nothing |
| #2367 | retro-markers-from-template | overtaken | scripts/retro.py is gone with the old SE; SE itself writes the retro report and its record (se/internal/learn/retro). | nothing |
| #2366 | hooks-committed-executable | overtaken | The folder .githooks is gone; SE writes its Git hooks itself and makes them executable (se/internal/io/vcs/hooks.go). | nothing |
| #2170 | obs-example-allowance-goes | overtaken | The test and its allowance (tests/test_templates.py) are gone with the old SE. | nothing |
| #1777 | Hooks must follow se's HEAD: never pin core.hooksPath to a linked worktree | overtaken | scripts/setup.sh and se_start.py are gone; SE no longer points a project's hooks at a checkout of SE. | nothing |
| #2029 | producers-need-consumers | overtaken | All six named outputs are gone with the old SE; that nothing is built which no program reaches is held by a test (TestEveryPartIsReached) and by #3025 and #3026. | nothing |
| #1700 | overhaul-<yyyymmdd> | overtaken | An unfilled draft of an overhaul of the old SE; an overhaul runs with se retro today and needs no such issue. | nothing |
| #1701 | overhaul-<yyyymmdd> | overtaken | An unfilled draft of an overhaul of the old SE, the same text as #1700; an overhaul runs with se retro today and needs no such issue. | nothing |

## D. Doubtful, look first

- #2903 still offers a choice (a private page for each report), and it frees #3040.
- #3029 and #2593: the tool that runs today is the old one in main. Nothing but #3029 holds the step to the new one.
- #1801 and #1803: the proof is only in their own comments; the commits are of the old history.
- #1851, #2363, #1898: the old code is gone, but the wish behind it could be meant for the flow tool or for more documents.

| Number | Title | Kind | Why (text for the comment) | Blocks |
| --- | --- | --- | --- | --- |
| #2903 | LN2.12 Retros stay out of version control | done | Built and standing on the branch provisional/all, not yet in main: a push stops at a new report of a retro, and a release at an old one; test TestARetroReportInTheRepository (9c74ed44f). There is no private page for a report. | #3040: ready by this one alone |
| #3029 | FLOW4 SE uses the newest flow tool: a yes that was given stands | done | Built and standing on the branch provisional/all, not yet in main: the newer flow tool, with a yes that stands and a button to take it back (efad1cb3f). | nothing |
| #2593 | WQ5.2 Input bless | done | Built and standing on the branch provisional/all, not yet in main: the lock on a design that has its yes is part of the newer flow tool of #3029 (efad1cb3f). | nothing |
| #1801 | decide-versions-that-fit | done | SE's part landed in November (bf0dd16e), and the rest was filed in the other repositories (kern#63, obs-html#84); the old module versions that it speaks of are gone. | nothing |
| #1803 | release-bumps-every-version-file | done | Landed in the old SE on 30 November (03d2c037); for today's SE the version number is #2994. | nothing |
| #1851 | github-reads-server-side | overtaken | The old commands that read whole lists from GitHub are gone; SE reads no work items from GitHub, the flow tool does (8529a2021). | nothing |
| #2363 | github-reads-cached-door | overtaken | The old scripts that went around the GitHub door are gone; SE reads no work items from GitHub, the flow tool does (8529a2021). | nothing |
| #1898 | template-engine-growth | overtaken | The Python template engine is gone; SE's documents are filled through templates in CUE today (se/internal/sedoc, se/std), and #2768 goes on with it. | nothing |

## Nearly, but keep

| Issue | What is missing |
| --- | --- |
| #2516 | The gate stands on provisional/all (ef6e73d61, f0837e453), but with its own mechanism. Decided since: a gate is one ordinary issue. That is not built there. |
| #2985 | Its core holds: every step goes through an issue. It needs a new text; not built. |
| #2512 | Settings are no longer closed to agents (0764149d2), and agents may close issues (ba6f4577f), both on provisional/all. Left: GitHub's GraphQL through the door. |
| #2618 | Built (cd753a27f), but it still asks whether the install brings Claude Code. TestCleanUbuntuSession is missing. |
| #2627, #2626 | Built (b77a1d03f), but #2627 still asks "new code or your own file". The other answer takes the frame (#2626) out too. |
| #2620 | Built in part (3df2ad670). The start of a session says nothing, and the report of a release names no version of the system. |
| #2619 | The question before an update came with cd753a27f. No test shows that a second run is silent. |
| #2662 | Local notes survive a stop, in main. Notes on the private page are not counted, and that has no issue yet. |
| #2505 | In main (c0f52992d), but the warning about an old version reaches nobody: startItems has no reporter for it. |
| #2744 | Templates from a local folder work, in main. Fetching them from a remote does not, and that was the goal. |
| #2510 | Git's hooks judge a push (11a666ec3), but not yet a push to main by its open errors. |
| #3012 | "se cfg undo" and a reason came with 0764149d2. The bar still counts with the levels of the project, and story 3.1 has the old words. |
| #2635, #2636, #2637, #2643 | Built on provisional/home-items only. |
| #2734 | Q and N count; S counts only on provisional/2734-now. |
| #2673, #2672 | Wait for #2734 and #2678. |
| #2718 | Its forms for the steps fall away; #2643, #2714 and #2717 are left. Its text needs new words then. |
| #2714 | The form is still wanted and moves into #2528, whose new text is not on GitHub yet. |
| #2521, #2579 | Move into #2914, which is on provisional/2914-repair only. |
| #2995, #2864 | Built on provisional/2864-now only. |
| #2913, #2632 | Move into #2572 and #2573; neither is built on provisional/all. |
| #2760, #3028, #2543, #2904, #2914 | Finished on branches of their own, not on provisional/all. |
| #2541, #2475, #2490 | #2541 still asks who makes the download page; its answer decides the other two. |
| #2996, #2993, #2994, #2992, #2991, #2989, #2979, #2975, #3002, #3000, #2997 | Built on branches of 23 December, none on provisional/all. Looked up by the name of a test, by the commit or by the changed line. |
| #1668, #1823, #1833, #1990, #2024, #2031, #2356, #2359, #2368 | Each has a branch provisional/<number>, not joined. |
| #2369, #2373, #2382, #2383, #2384 | One branch, provisional/2382, holds all five rules, not joined. For gates #2384 holds already (0b042471f). |
| #2329 | se retro names leftover branches; it removes nothing and closes no session. |
| #2216 | The new retro does not say whether the changes of the last one had an effect. Closing #2019 frees it. |
| #2351 | The guard has tests on the real hook (TestRealOneGuardForEachToolCall); a session with a model never tried it. |
| #2352 | The log has a time for each step; durations by step are #3014. |
| #1820 | The old integrate is gone. Two builds that want the same file are #2815 and #3006, not built. |
| #2226 | The old commands are gone. Workers still write the field report by hand; #2905 takes a part. |
| #1808, #2096 | The steps of the process cover much of both; nobody decided that this is enough. |
| #1511, #1837, #2015, #2362 | Written for the old SE, but the wish may still hold (Copilot, any folder, crowded folders, virus scanners). |
| #2142, #2143 | Shared libraries and a repository for templates: still a wish. #2744 has a part. |

## What I did not read or check

- **Not run:** no test and no build. I took the results from the reports on the branch, and looked for each named test by its name in the code.
- **Bodies in part.** Of issues from #2400 on I read the opening, the line that says what proves them, and the last comment; of the results also their open points. Of the old ones I read situation, problem, goal and requirements, each cut after some hundred characters, and the last two comments.
- **Only the title:** #2801 to #2809 (rewrites to 41 % of the size). They stay.
- **#2679 to #2711:** the opening and the last comment of each, not the drafts of the forms. I did not compare any draft with the new chapters, so a good rule in one of them could be lost.
- **The 27 that wait for the person:** I took their judgement from cards27.md, and checked again only those that are candidates here.
- **Other repositories** (se-flow, obs, kern): not looked at.
- **State:** provisional/all at 7814ca9cc, main at 35419b6d7. The issues were read once, on 28 December.
