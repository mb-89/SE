**Gate 8 (Implementation): answers to the first-pass review** (9 Dec 2026)

Review: `gate8-first-pass.md` (an outside reviewer, rounds 1 to 6; about 240k tokens, 86 tool calls, 9 min). Proposed verdict: pass with conditions 1 to 4. Every finding has an answer below: fixed, open (with where it goes), or a decision for the person.

State after this pass: 193 ready cases pass in real mode (60 s) and 190 in memory with 3 real-only skips (0.13 s). `go vet`, all package tests, the I/O suites with `SE_REAL=1` and `ch8/blockscan.sh se` (0 findings) are clean.

## Conditions
| # | Condition | Answer |
|---|---|---|
| 1 | Finding 1: the landing can be bypassed | Fixed by [CR-10](../changes/CR-10.md) L1 and fix-P. A git command that writes the default branch (a push to it in every refspec form, a commit, merge, pull, rebase, cherry-pick, reset, revert or am on it, `git branch -f`, `git update-ref`, `checkout -B`, `switch -C`, a fetch into it) is the hand-started step `land`. As `step.land.manual` sets, the guard warns (the default) or refuses, naming `se land`. Case C29.u10 (refuse) passes in real mode; each other form is a package test. Not built: `push.default=matching` and `update-ref --stdin` (open point A). |
| 2 | Finding 2: the agent can pass its call off as the person's | Fixed by CR-10 L2 and fix-P: `se hook` in an agent's tool call is refused (case C29.u11). The interpreter route (a call without `SE_CHAT_ID`) needs intent; SE guards against mistakes, not malice, so it is a risk for the RAID register (CR-10 L3). |
| 3 | Finding 3: "SE is built" hides the stand-ins | Fixed: the bottom line of `ch8/chapter8.md` says what is built and names the stand-ins and the 27 requirements with no ready case, as named gaps for chapter 9. |
| 4 | Finding 9: CR-5 to CR-8 wait for the person | For the person (below). |

## Other findings
| # | Answer |
|---|---|
| 4 | Fixed: E6.b2 and E6.b3 have their old requirements (Q3) back; `ch7/scaffold.py` had widened them from the changed behaviour line. |
| 5 | Open (A): a landing does not fetch the remote first. Chapter 9, with gate 6 point 7. |
| 6 | Fixed: the CR-9 cases have their waves back; `build.py status` works. A rerun of `ch7/waves.py` and `ch7/matrix.py` would change committed outputs: open (B), for the next run of chapter 7. |
| 7 | Fixed: `ch8/chapter8.md` names the exceptions (test defects, manual cases made ready, the runner changed by workers, I/O operations before their change request). The method should allow them by name: open (C), a change to 8.1 and 8.2 for the next session. |
| 8 | Accepted: fix-O and w5-B had no review of their own; the reviewer checked fix-O by use. fix-P had none either; its cases pass in real mode. |
| 10 | Open (A): `se install --repair` is the remedy where the installer is meant to repair; it works once the installer is built. se-005 and the rejected-push remedy go with it. Chapter 9. fix-P adds one: the rejected-push remedy now names a command the guard warns about. |
| 11 | Fixed: the Q16 allocation (`ch5/allocation.json`, `ch5/chapter5.md`) says that in a foreign project only the sandbox refuses writes outside the folder. |
| 12 | Corrected here: `git commit --no-verify` is allowed. C29 names only `push`, and SE installs no pre-commit hook, so nothing is skipped. `gate6-answers.md` was wrong on this point. |
| 13 | Fixed: the line counts. |
| 14 | Fixed: `se/tests/README.md` says that red mode is for cases written before their code. |
| 15, 16 | Open (A): `se findings` without `--open`, the double `CLAUDE_ENV_FILE` warning, the missing final newline and the "not pushed" text after a push to main. Chapter 9. |

## Open points, with where they go
- A: chapter 9, with open points 1 to 6 of `ch8/chapter8.md`: landing without a fetch, remedies that wait for the installer, the session-start text, `se findings`, two push forms.
- B: rerun `ch7/waves.py` and `ch7/matrix.py` at the next run of chapter 7.
- C: the method of 8.1 and 8.2 names who may change the runner, and which test changes need no change request.
- Next session: group SE's code folders (rule of 5); which repository decides the mode of a call (`chapter8.md` open point 5).

## For the person
1. CR-5 to CR-8 and CR-10: accept them, or name the decisions to reverse. The reviewer names three as real choices: CR-5 D5 (a call without the chat variable is the person's), CR-6 E2 (a hand commit of `se.toml` gives only a warning), CR-7 G4 (an open se-007 stops the tag).
2. `step.land.manual` defaults to warn, as `step.test.manual` does. Keep warn, or make a hand-started landing refuse by default?

Proposed verdict: pass, with conditions 1 to 3 closed as above, condition 4 and the two points for the person answered, and the open points carried. No second review: conditions 1 and 2 come with cases that pass in real mode.

## The person's decisions (9 Dec, review session)
1. Copilot: paused until January. Each part that touches the harness stays as close to Copilot as we can make it, but no Copilot test runs before then. Wave 0's Copilot halves and IF1 on Copilot wait until then.
2. Lenient by default: SE fixes a problem once it happens. It does not guard in advance against each thing that could go wrong. Apply this rule in the review of CR-10 and of each guard.
3. Direction for a change request (to write): the life cycle of SE is outside SE. `RUNME setup` installs, removes, lists, repairs and upgrades components. It is a separate branch in the RUNME scripts and uses existing managers (APM, uv, winget, apt) where it can. Every other RUNME command only routes to `se`. At session start, the SE agent asks `RUNME setup` for pending upgrades and shows them. `se` installs nothing; its remedies name `RUNME setup`.
4. CR-5: accepted with changes (end of `changes/CR-5.md`). The changes and the decisions above are [CR-11](../changes/CR-11.md).
5. CR-6: accepted with changes (end of `changes/CR-6.md`).
6. CR-7: accepted with changes (end of `changes/CR-7.md`).
7. CR-8: accepted; H1 extended by CR-11 K9 (step states). Critical redefined: CR-11 K10.
8. CR-10: accepted (end of `changes/CR-10.md`). `step.land.manual` stays at warn; a direct write to the release branch is refused by default.

## Verdict (the person, 9 Dec)
**Gate 8 passed.** CR-5 to CR-8 and CR-10 accepted with the changes above. [CR-11](../changes/CR-11.md) is decided and goes to chapter 9: it is fed through the chapters and built like every change request. The open points A to C and the method finding go with it.

## Method finding (for the refinement pass)
The release branch of F15 got lost, and no gate found it. F15 names the branch once, in passing, and does not define it. C32 (6.1) does not name it. Chapter 7 writes cases from contract lines, not from the words of the requirement. The trace tool counts ids, so F15 counted as covered because C32 names it. The release cases say "the tag itself cannot be read by a want key": the runner cannot read tags or branches, so no case could check where a release happens. Fixes to discuss: a check that each requirement's nouns and conditions reach a contract line; a runner that reads refs; a case for each "cannot be read" note.
