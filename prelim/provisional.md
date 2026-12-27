# What stands on branches, and how it goes in

Kept by the integrator. Nothing here is in `main`. Dropping a piece means leaving its branch where it is. Main is `35419b6d7`.

## Ready, and waits for one act of the person

| Branch, commit | What it is | Tested | Choices taken | How it goes in |
| --- | --- | --- | --- | --- |
| `provisional/all-decided`, `bcfff442f` | The package: paid tests only with SE_PAID=1, tests by hand refused, the new choice of tests, two tests (#3041), the empty check on GitHub (#3042) | `se test` on this tree: 2412 chosen, 2178 passed, 0 failed, 234 not run; Linux only. **WAIT: `TestRealProgramStarts` is red on it with SE_REAL=1 and green before it; in a Go project with an import only for its start, as SE is, an edit inside a file was not checked (a panic in the new choice of tests). Repaired in `43b58242` on `provisional/package-real`; the rest of the real-machine tests is under way. DO NOT MERGE before the new commit** | "Block tests" is the person's word | Their "Squash and merge" at a computer. If main moves first: join and test anew |
| `provisional/flow-7791d3b`, `b08014e15` | The newest flow tool (#3029), with "Take back the yes" | 45 named tests passed; no real agent, no real GitHub, the button not seen in a browser | none open | Two yeses on #3029: the design, then the result. Its text: `prelim/round/3029-result.md` on `provisional/sweep` |
| `provisional/MOD1.12-windows`, `f417358c5` | The hook door as a module with the Windows repair (#2760) | 325 passed, 0 failed, 28 not run; Linux, with a stand-in for Windows | Each program unties the connection; a new one is the safety net | Send back on #2760, then GitHub's Windows job, then a yes. The job is gone once the package is in |
| `provisional/2914-repair`, `222c08d` | The rules for the agent (#2914) with the sentence that was lost: ask the person only for what no tool and no record gives | 157 passed, 0 failed, 16 not run; no real agent | The wider wording "what you can do with a tool" stays, named as a deviation | Send back on #2914 with "repair"; then a hand-in. Its text: `prelim/round/2914-repaired.md` there |
| `provisional/2904-repair`, `5b1722e` | The speed test (#2904) judges what SE loads by itself too | 162 passed, 0 failed, 16 not run; no real agent | Nothing writes that list today, so this part guards nothing yet | Send back on #2904 with "repair"; then a hand-in. Its text: `prelim/round/2904-repaired.md` there |

## Built, not ready for a yes

| Branch, commit | What it is | Tested | What is missing |
| --- | --- | --- | --- |
| `work/HUB1.6`, `cd15fa43a` | Modules as micro services (#2651). Its text: `prelim/round/2651.md` on `provisional/2651-text` | 829 chosen, 817 passed, 0 failed, 12 not run at `392734540`; after the last change 415 chosen, 414 passed, 0 failed, 1 not run | The hand-in, when the person looks at the cockpit again. A join with #2760 in one file. Question for the person: does `se services` stay? Proposal: yes |
| `provisional/settings-by-word`, `21f8fb567` | A setting by the person's word in the chat: one fixed question, answered by "yes 47" | 740 chosen, 728 passed, 0 failed, 12 not run; no Windows, no real agent, no real phone. A second agent attacked it five times; the last 7 repairs nobody attacked again | Filing its issue (`prelim/settings-by-word.md` there). One question for the person: the new words of F11, F51, F64, Q20, DEC22. A join with the package. It stops mistakes and no fraud |
| only in session `session_01HPuFoGEGZ9maN3BsKPrPAE` | Paid agents only in a release or an overhaul: a setting in dollars, 0 at first, switches them on; the guard refuses the switches to an agent | named tests green after repairs; no release with an amount has run | The permission check refused the commit (it changes RULES.md). It waits for the person's own yes in that session. Choice taken: an overhaul runs the two live tests of #2906 |
| `provisional/merge-test`, `a36dee8f9` | SE's test of exactly the joined commit, for the flow's merge: `sh tools/merge-test.sh`; `se test --since <commit>` | trial: 296 passed, 0 failed, 12 not run, 313 s; not on Windows. Its last round had no second reader | The package first, then this, then #3029, then the setting `merge_test` with the person's yes. Choices: the se of the joined commit runs it; "nobody knows" is no green; code without a chosen test runs the tests of its folder |
| `provisional/3030-on-package`, `7f34bfc6` | Safer push and release (#3030) on top of the package, with "no timeout, but quick" | about 1,800 chosen in several runs, one red (that of the package above); no Windows, no real agent | One line refused by the permission check (workflows_test.go). Two sentences of its text to correct. Conflicts with settings-by-word in six files. Goes in after #3029 and the package: hand-in of the design, yes, hand-in of the result |

## Designs without a yes, built ahead. All stand above the package

| Branch, commit | What it is | Tested | Choices taken, and what the build found | How it goes in |
| --- | --- | --- | --- | --- |
| `provisional/2610-now`, `f9f7c9ed5` | An agent keeps its small scripts and their results in the project (#2610) | 1499 chosen by impact, 1436 passed, 62 not run, 1 failed under load and passed alone twice; no real agent | A kept script could stop every push: SE leaves the folder out of the tests now. `se push` names only three files that are not committed. Nothing looks for private words until #2902 | A yes to #2610, then a claim and a hand-in; `prelim/round/2610-result.md` there. In a join with merge-test: `docs/scripts/` out of isProgram |
| `provisional/2903-now`, `986e7fe70` | Retros stay out of version control (#2903) | 1546 chosen by impact, 1486 passed, 0 failed, 60 not run; no live session | A commit in one line with the making of the file, and a merge, pass the guard; `se push` stops them. An old retro stops a release. The rule keeps the number chk-100: #2524 and #2916 name it too, the later one renumbers | A yes to #2903, then a claim and a hand-in; `prelim/round/2903-result.md` there |
| `provisional/2627-now`, `c4dc36415` | The call microphone, the new code (#2627) | the tool 22 of 22; 1406 chosen in SE, 1271 passed, 134 not run, 1 failed under load and passed alone; never on a Windows with sound | It brings #2626 (the frame of the tool) along. It stops by itself at a loud echo after 5 s, a guess. Its check on Windows runs only at a release | A yes to #2627 with OP1 "new code"; #2626 then closes too |
| `provisional/2618-now`, `16882f0f2` | The install brings PowerShell 7 and asks before an update; not Claude Code (#2618) | 84 chosen, 82 passed, 2 not run; no real Windows, winget or apt | Against the design: only a missing Git stops the install, without PowerShell 7 it warns. PowerShell 7.6 and later stand in another place | A yes to #2618 with OP1 "no" |
| `provisional/2834-now`, `1ff1d9933` | No build: the free count of #2834 belongs into se-flow. `prelim/round/2834-for-se-flow.md` is the request | tried by a script that only reads, on 488 issues | Four rules of the design count wrong on the real issues | An issue in se-flow. Until then no build of #2834 |
| `provisional/2985-now`, `9c3195587` | RESTS. Which steps end only with the person's own words (#2985, first piece): the slider, and a door that finds their words in the record of the session | 1761 chosen by impact, 1683 passed, 75 not run, 3 failed (two repaired since, one under load) | Ten finds are open: `prelim/round/2985-open-finds.md`. The slider alone must not go in | A round more after #2516 to #2519; it needs settings-by-word first |

## Texts

| Branch, commit | What it is |
| --- | --- |
| `provisional/sweep`, `6f6ed1171` | `prelim/round/`: the texts of the results as on the issues, #3030's new design (the old tool refuses it, so it goes in after #3029), #3029's result |
| the same branch | `prelim/round/second.md` and ten files: 2526, 2527, 2528, 2568, 2572, 2573, 2574, 2593, 2617, 2714. None is on an issue. Most rest on the yes to #2985. #2714 and #2593 only close, and only after the new texts of #2528 and #2526 stand on GitHub. All but 2617 and 2714 need the newer flow tool (#3029) |
| `provisional/round-rest`, `4e8fbd880` | 16 texts, all on the issues; `rest-report.md` says what ten other issues need |

## Known faults that nothing shows after the package

- The test of the language server is red on Windows on main. The repair is part of #3030 (`af19675ac`).

## Left open, so that nobody forgets it

- Issues that do not exist yet: one common way to start an agent; the stop for a release whose tests did not run; a hostile program inside the hub can copy requests (JetStream); three remedies of the hub (hub-040, hub-041, hub-045) name no setup command.
- #2614: a guard keeps its clean second branch out, although the person decided it (q48). It needs their own push.
- #3029: `serves` should name F56.b, or nothing holds the lock once #2593 closes. It waits for se-flow's "Take back a yes".
- Out of the backlog, by the person's move only: #2574 and #2573 after the yes to #2985 and the two missing issues; #2617 after #2610 and #2572; #2568 after one chapter went through its issues.
- `--since` stands on `work/CI1.6` too (#2918): if that issue closes, nothing is left of the clash.
- If a design that rests on #2985 gets its yes first, no tool holds its build back.
- `se.md` still says of the default branch "only `se push` writes that one"; in a project of the flow it never does. `se/tests/README.md` does not say that SE's own loads count.
- Refused by the permission check, for the person's own yes: the commit on paid agents (it changes RULES.md); one line of `se/tests/workflows_test.go` for #3030 (`check.yml` becomes `battery.yml`).
