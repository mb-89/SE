# What stands on branches, and how it goes in

Kept by the integrator. Nothing here is in `main`. Dropping a piece means leaving its branch where it is. Main is `35419b6d7`.

## In work since 28 December, 11:30 UTC

The person's direction of that morning: do everything provisionally, mark each decision as provisional; SE warns an agent and refuses only what goes out into the world. Four places:

| Place | Now | Then |
| --- | --- | --- |
| Guard | #2730, the old guard's cases | `provisional/warn-not-wall`: SE warns, it does not wall; #2734, #2915 |
| Templates | #2644 | #2768, the forms #2559 and #2560, TPL1.1 to TPL1.33 by chapter, #2643, #2635 to #2637 |
| Texts, then gates | the list of all refusals and the change request for F51, F11, F64 | #2985 and #2516 with its five, #2526 to #2528, #2601, #2575 |
| Join | `provisional/all`, one branch to walk through, with its page `prelim/all.md` | takes in each piece when it is green; the backlog of iteration 2; #2986 in SE |

#2819 comes after the guard work, the clean-ups #2864 and #2739 last. `provisional/dev-next`, `202bb67cc`, has trial builds of most of this; each is brought over by hand.

Question for the person: may an agent also switch off a guard that protects the outside (force push, the private words, the amount for paid runs)? Built provisionally: no, in one list that is easy to empty.

**The line of this week is `provisional/all`** (28 December, 11:42 UTC): nothing waits for a yes, and the person says afterwards what they do not like. Each issue is one commit there, in the form that the flow tool reads. `main` stays. By their words, as the dispatcher passed them on, a small commit marked provisional may go into `main` where something works only from there; it is named to the dispatcher first, tested as joined, and never past a guard.

Where the branch is not enough, and `main` would be needed (each is a fault to repair): none found yet.

## Ready, and waits for one act of the person

| Branch, commit | What it is | Tested | Choices taken | How it goes in |
| --- | --- | --- | --- | --- |
| `provisional/all-decided`, `33c1ed365` | The package: paid tests only with SE_PAID=1, tests by hand refused, the new choice of tests, two tests (#3041), the empty check on GitHub (#3042) | Whole `se test` on this commit: 2444 chosen, 2208 passed, 0 failed, 236 not run. With the real-machine tests: 2402 passed, **1 failed**, 41 not run. Tried on a clone of SE itself. No Windows, no race detector | A break of the choice of tests is told, never silent. An edit waits 3 s at most for the types. A project with no Go is stopped too when git cannot list its files | **One question first: may the first edit of a Go file start three programs, where the test allows one?** With a yes: the number changes, that test runs, and the new commit goes in by the pull request. Open: a `go list -export` that hangs is told to nobody (too many tests then, not too few); an upgrade of Go under a running daemon is not noticed; a change only to a file outside `se/` runs no Go test |
| `provisional/flow-7791d3b`, `b08014e15` | The newest flow tool (#3029), with "Take back the yes" | 45 named tests passed; no real agent, no real GitHub, the button not seen in a browser | none open | Two yeses on #3029: the design, then the result. Its text: `prelim/round/3029-result.md` on `provisional/sweep` |
| `provisional/MOD1.12-windows`, `f417358c5` | The hook door as a module with the Windows repair (#2760) | 325 passed, 0 failed, 28 not run; Linux, with a stand-in for Windows | Each program unties the connection; a new one is the safety net | Send back on #2760, then GitHub's Windows job, then a yes. The job is gone once the package is in |
| `provisional/2914-repair`, `222c08d` | The rules for the agent (#2914) with the sentence that was lost: ask the person only for what no tool and no record gives | 157 passed, 0 failed, 16 not run; no real agent | The wider wording "what you can do with a tool" stays, named as a deviation | Send back on #2914 with "repair"; then a hand-in. Its text: `prelim/round/2914-repaired.md` there |
| `provisional/2904-repair`, `5b1722e` | The speed test (#2904) judges what SE loads by itself too | 162 passed, 0 failed, 16 not run; no real agent | Nothing writes that list today, so this part guards nothing yet | Send back on #2904 with "repair"; then a hand-in. Its text: `prelim/round/2904-repaired.md` there |

## The pieces on the tested package

All of these hold the package's commit `33c1ed365`. The first number is the run by impact before that commit went in, the second the rerun of what it touches: chosen, passed, failed, not run. No failure is left: each red one was a clock line of the package, repaired since, or one time limit under load, green alone. Real modules, the real daemon and counts of instructions are not checked on them. The rows further down tell what each piece is; where a commit differs, this table counts.

| Branch | Commit | By impact | Rerun |
| --- | --- | --- | --- |
| `provisional/3030-on-package-2` (#3030 with Git LFS) | `5b5113b4a` | 2019, 1794, 1, 224 | 331, 320, 0, 11; real: 266 of 266 |
| `provisional/2610-on-package` | `a5e013136` | 1527, 1463, 0, 64 | 323, 312, 0, 11; real: 266 of 266 |
| `provisional/2903-on-package` | `c2129f90f` | 1573, 1512, 0, 61 | 319, 308, 0, 11 |
| `provisional/2627-on-package` | `204c5e10c` | 1456, 1318, 2, 136 | 318, 307, 0, 11 |
| `provisional/2618-on-package` | `fa522b2d5` | 84, 82, 0, 2 | 318, 307, 0, 11 |
| `provisional/settings-on-package` | `ba1ec4fae` | 1746, 1672, 0, 74 | 318, 307, 0, 11 |
| `provisional/merge-test-on-package` | `bba662e87` | 383, 351, 1, 31 | 15, 15, 0, 0; real: 270 of 270 |
| `provisional/2862-on-package` | `3c63ceeee` | 1159, 1088, 1, 70 | 318, 307, 0, 11 |
| `provisional/2916-on-package` | `164b54861` | 1011, 863, 1, 147 | 318, 307, 0, 11 |
| `provisional/2524-on-package` | `398dc4244` | 1773, 1660, 1, 112 | 318, 307, 0, 11 |
| `provisional/2907-line` | `a498faf9a` | touches no test | 318, 307, 0, 11 |

Numbers used twice, not changed yet: chk-100 (#2524 keeps it, #2916 101, #2903 102, #2620 103); cfg-053 (#3030 and the settings).

## Built, not ready for a yes

| Branch, commit | What it is | Tested | What is missing |
| --- | --- | --- | --- |
| `work/HUB1.6`, `cd15fa43a` | Modules as micro services (#2651). Its text: `prelim/round/2651.md` on `provisional/2651-text` | 829 chosen, 817 passed, 0 failed, 12 not run at `392734540`; after the last change 415 chosen, 414 passed, 0 failed, 1 not run | The hand-in, when the person looks at the cockpit again. A join with #2760 in one file. Question for the person: does `se services` stay? Proposal: yes |
| `provisional/settings-by-word`, `21f8fb567` | A setting by the person's word in the chat: one fixed question, answered by "yes 47" | 740 chosen, 728 passed, 0 failed, 12 not run; no Windows, no real agent, no real phone. A second agent attacked it five times; the last 7 repairs nobody attacked again | Filing its issue (`prelim/settings-by-word.md` there). One question for the person: the new words of F11, F51, F64, Q20, DEC22. A join with the package. It stops mistakes and no fraud |
| only in session `session_01HPuFoGEGZ9maN3BsKPrPAE` | Paid agents only in a release or an overhaul: a setting in dollars, 0 at first, switches them on; the guard refuses the switches to an agent | named tests green after repairs; no release with an amount has run | The permission check refused the commit (it changes RULES.md). It waits for the person's own yes in that session. Choice taken: an overhaul runs the two live tests of #2906 |
| `provisional/merge-test-on-package`, `df6475ff1` | SE's test of exactly the joined commit, for the flow's merge: `sh tools/merge-test.sh`; `se test --since <commit>`. Above the package's state 290b488b5 | 378 chosen, 347 passed, 0 failed, 31 not run; not on Windows. The repairs after the second reader were read by nobody | The package first, then this, then #3029, then the setting `merge_test` with the person's yes. A choice that breaks is red now, and a changed table of cases runs its tests or says why there is no result. Left: a changed script that no test covers stays hidden beside a passing test |
| `provisional/3030-on-package`, `7f34bfc6` | Safer push and release (#3030) on top of the package, with "no timeout, but quick" | about 1,800 chosen in several runs, one red (that of the package above); no Windows, no real agent | One line refused by the permission check (workflows_test.go). Two sentences of its text to correct. Conflicts with settings-by-word in six files. Goes in after #3029 and the package: hand-in of the design, yes, hand-in of the result |
| four branches on `290b488b5` of the package | Results that were built and never joined: `provisional/2862-on-package` `dab3ece71`, `provisional/2916-on-package` `bef9746b5`, `provisional/2524-on-package` `5fb78e2b0`, `provisional/2907-line` `90fa9defb` | #2862: 1083 passed, 70 not run, 1 failed at its own time limit and passes alone. #2916: 864 passed, 147 not run; on the real system 71 passed, 3 not run. #2524: 1656 passed, 112 not run. #2907: 18 by name passed | The package first, then one more run each. Order: #2862 and #2907 any time; then #2524 (keeps chk-100), #2916 (chk-101), #2903 (chk-102). The conflicts are named in `prelim/round/<n>-join.md` on each branch |

## Designs without a yes, built ahead. All stand above the package

| Branch, commit | What it is | Tested | Choices taken, and what the build found | How it goes in |
| --- | --- | --- | --- | --- |
| `provisional/2610-now`, `f9f7c9ed5` | An agent keeps its small scripts and their results in the project (#2610) | 1499 chosen by impact, 1436 passed, 62 not run, 1 failed under load and passed alone twice; no real agent | A kept script could stop every push: SE leaves the folder out of the tests now. `se push` names only three files that are not committed. Nothing looks for private words until #2902 | A yes to #2610, then a claim and a hand-in; `prelim/round/2610-result.md` there. In a join with merge-test: `docs/scripts/` out of isProgram |
| `provisional/2903-now`, `986e7fe70` | Retros stay out of version control (#2903) | 1546 chosen by impact, 1486 passed, 0 failed, 60 not run; no live session | A commit in one line with the making of the file, and a merge, pass the guard; `se push` stops them. An old retro stops a release. The rule keeps the number chk-100: #2524 and #2916 name it too, the later one renumbers | A yes to #2903, then a claim and a hand-in; `prelim/round/2903-result.md` there |
| `provisional/2627-now`, `c4dc36415` | The call microphone, the new code (#2627) | the tool 22 of 22; 1406 chosen in SE, 1271 passed, 134 not run, 1 failed under load and passed alone; never on a Windows with sound | It brings #2626 (the frame of the tool) along. It stops by itself at a loud echo after 5 s, a guess. Its check on Windows runs only at a release | A yes to #2627 with OP1 "new code"; #2626 then closes too |
| `provisional/2618-now`, `16882f0f2` | The install brings PowerShell 7 and asks before an update; not Claude Code (#2618) | 84 chosen, 82 passed, 2 not run; no real Windows, winget or apt | Against the design: only a missing Git stops the install, without PowerShell 7 it warns. PowerShell 7.6 and later stand in another place | A yes to #2618 with OP1 "no" |
| `provisional/2834-now`, `1ff1d9933` | No build: the free count of #2834 belongs into se-flow. `prelim/round/2834-for-se-flow.md` is the request | tried by a script that only reads, on 488 issues | Four rules of the design count wrong on the real issues | An issue in se-flow. Until then no build of #2834 |
| `provisional/2917-now`, `301c06e79` | A measurement that did not run is a warning; a release of SE waits for it (#2917) | 2492 chosen, 2252 passed, 2 failed and green since, 238 not run | `se test --all` does not run an unmeasured test again, a release does. Report: `prelim/round/2917-build.md` | A yes to #2917. Clashes in one file each with #3030 and the merge test |
| `provisional/2864-now`, `e9e68c053` | Commands that the help hides (#2864, closes #2995) | 2464 chosen, 2230 passed, 0 failed, 234 not run | Report: `prelim/round/2864-build.md`. One case has a new text that no test proves | A yes to #2864. Clashes with six branches; what to take stands in the report |
| `provisional/2620-now`, `6b5ecd880` | One warning on a system that nobody tested (#2620) | 2468 chosen, 2234 passed, 0 failed, 234 not run; the systems are faked | The warning is one more in the count of the status bar; the start of a session prints nothing. Report: `prelim/round/2620-build.md` | A yes to #2620. A fourth claim on chk-100 |
| `provisional/2985-now`, `9c3195587` | RESTS. Which steps end only with the person's own words (#2985, first piece): the slider, and a door that finds their words in the record of the session | 1761 chosen by impact, 1683 passed, 75 not run, 3 failed (two repaired since, one under load) | Ten finds are open: `prelim/round/2985-open-finds.md`. The slider alone must not go in | A round more after #2516 to #2519; it needs settings-by-word first |

## Texts

| Branch, commit | What it is |
| --- | --- |
| `provisional/sweep`, `7b6f3e95f` | **All sent-back texts are written anew; the order for the day of the yes to #3029 stands at the end of `seventh.md`.** `prelim/round/`: the texts of the results as on the issues, #3030, #3029, #2834 (on the issue). Pages with the openings: `second.md`, `third.md` to `seventh.md`. **#2516 now carries #2515, #2517, #2518, #2519 and #2816**; it goes on its issue after #3029, together with #2985 (`2985-changes.md`): first remove the links of #2516 to the five, then #2516, then the five without a hand-in. #2505 is a result and may go before #3029, but only after #2768's text. #2521 goes into #2914, #2553 into #3030 |
| the same branch | `prelim/round/second.md` and ten files: 2526, 2527, 2528, 2568, 2572, 2573, 2574, 2593, 2617, 2714. None is on an issue. Most rest on the yes to #2985. #2714 and #2593 only close, and only after the new texts of #2528 and #2526 stand on GitHub. All but 2617 and 2714 need the newer flow tool (#3029) |
| `provisional/round-rest`, `4e8fbd880` | 16 texts, all on the issues; `rest-report.md` says what ten other issues need |

## Known faults that nothing shows after the package

- The test of the language server is red on Windows on main. The repair is part of #3030 (`af19675ac`).

## Left open, so that nobody forgets it

- Issues that do not exist yet: one common way to start an agent; the stop for a release whose tests did not run; a hostile program inside the hub can copy requests (JetStream); three remedies of the hub (hub-040, hub-041, hub-045) name no setup command; a damage found at the start of a session (`setup.broken`) stops `se push`, also on a phone.
- #2614: a guard keeps its clean second branch out, although the person decided it (q48). It needs their own push.
- #3029: `serves` should name F56.b, or nothing holds the lock once #2593 closes. It waits for se-flow's "Take back a yes".
- Out of the backlog, by the person's move only: #2574 and #2573 after the yes to #2985 and the two missing issues; #2617 after #2610 and #2572; #2568 after one chapter went through its issues.
- #2730 (the old guard goes) has a yes and no open blocker, and nothing is left to build: read on main `35419b6d7`, `pre.sh`, the old guard and its lists are gone, and its duties are rules of the new guard. Its tests stand under other names; nobody compared them case by case, and no test holds that `pre.sh` stays away. It needs a result text and a hand-in, then a yes. An older branch (tag `archive/provisional/PS3.8`) also reads PowerShell lines; that is no part of the design.
- #2734 has its yes and is free: its last link, #2662, is a result that is in `main` already.
- The other six designs with a yes wait: #2636 for #2644;  #2653 for #2651; #2794 and #2678 for #2759 and #2760; #2637 for #2635, #2636 and #2564; #2614 for the person's own push.
- `--since` stands on `work/CI1.6` too (#2918): if that issue closes, nothing is left of the clash.
- If a design that rests on #2985 gets its yes first, no tool holds its build back.
- `se.md` still says of the default branch "only `se push` writes that one"; in a project of the flow it never does. `se/tests/README.md` does not say that SE's own loads count.
- Refused by the permission check, for the person's own yes: the commit on paid agents (it changes RULES.md); one line of `se/tests/workflows_test.go` for #3030 (`check.yml` becomes `battery.yml`).
- Git LFS has its turn in #3030's hook on `provisional/3030-lfs`, `09d39ea3c` (144 chosen, 136 passed, 0 failed, 8 not run; the fault shown with a real git-lfs). It joins #3030's branch. Open: large files whose attribute stands only in a subfolder or on another branch.
- For the person: does a release need a pressed yes? Today a yes in the chat counts when an agent writes it on the issue (q1). Proposal: yes.
- se-flow tells SE whether the person or a session gave a yes on its branch `provisional/whose-yes`, `4d1133c` or later; #2516 needs it in SE's copy of the tool.
- **First piece after #3029: a newer copy of the flow tool** (se-flow's main `40989ad` or later; its issue is written, `prelim/sweep/new-flow-copy.md` on `provisional/sweep`, not filed). In today's copy a session can change which commit a yes stands for. Until then the integrator compares by hand, before each merge, the commit with the one that the person's yes names.
