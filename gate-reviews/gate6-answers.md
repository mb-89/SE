**Gate 6 (Design): answers to the first-pass review** (8 Dec 2026)

Review: `gate6-first-pass.md` (goldfish reviewer, rounds 1 to 6; about 180k tokens, 42 tool calls, 7 min). Proposed verdict: pass once point 1 is closed, no second review.

Round 7: every finding has an answer: fixed, open (with where it goes), or a decision for the person.

## Fixed in this pass

**Point 1 (blocking), E6 guard fails open. Fixed.**
- New principle: the guard reads a command only when it knows the program. Any other program, an unknown variable or a shell it does not parse (PowerShell) is unguarded: allowed and logged in an SE project, refused in a foreign project.
- It tracks `cd`, resolves symbolic links and knows more write forms: every redirect (`>|`, `&>`), `-t`, `-C`, `-d`, `-o`, `of=`, `find -delete`, `truncate`, `rsync`, `tar`, `unzip`. A link that points out of the repository is refused. The repository root and `/dev/null`, stdout and stderr count as inside.
- `git push --no-verify`, `git commit --no-verify` and `git -c core.hooksPath` are refused (A8).
- Evidence: `ch6/evidence/e6_guard.py`, iteration 3. 17/17 on the designer's set and 17/17 on the reviewer's 17 probes. The sketch prints its own timing: 0.04 s per call with Python process start (budget 0.2 s).
- Limit, stated in the design: I saw the reviewer's probes before iteration 3, so they are a regression set, not a blind test. A blind command set, written by someone who did not write the guard, goes to chapter 7.
- Still true: on Claude Code on native Windows, interpreter and PowerShell writes are unguarded (logged). R8 stays.

**Point 2, `--no-verify`.** Moved from C18 to C29 (E6), with a usage example. C18 now says why: git skips the pre-push hook.

**Point 5, Q6 cover.** The cover contradicted Q6. It is now a named gap: no data migration is designed, and the formats that need one have no version yet. `check62.py` shows two named gaps (F20, Q6). The design itself stays open with point 4.

**Point 6, "both sides agree".**
- Fixed the users of C01 (E9 in, E8 out), C02 (E5 in, plus E6 now uses C02) and C15 (E2 in).
- `iface.py check` now also compares each contract's users with the designs. Run against the old contracts, it finds the 4 mismatches; on the new ones, 0 errors.
- The tool no longer claims that it checks versions.
- C02 now states its two writers of commits as a rule: E2 on the work branch, E8 on the default branch and tags.

**Point 7, evidence.**
- E9: the input is kept as `e9_calls.json` (142 calls; tool names and the first words of shell commands, paths masked, no content). Iteration 3 drops shell assignments, as the design said. Result, now in the output: `db_list -> db_list -> Bash:cp` 5 times.
- E2: the empty-repository case was switched off. Switched on, it crashed (a real fault). Fixed as iteration 3.
- E6: timing printed (point 1).
- E8: the fakes and the missing concurrent landing stay open (below).

**Point 8, E9 sent proposals to SE's own repository.** Changed: an accepted proposal is built as a component in the project and used from then on (F24). SE sends nothing to its own repository (Q8). E4 reads project components next to the installed ones.

**Point 9, severity names.** All contracts now use the four names of F10: info, warning, error, critical. Landing is refused on an open error or critical finding (F26). A release gets no tag with an open warning or worse (F16).

**Point 11, Q1 ratio and benchmarks have no owner.** E9 owns both:
- `se bench`: overhead per use, no agent, on each change.
- `se bench --agent`: the reference task with and without SE, at gates and releases.
- They are in C31, with placeholders in the usage instead of numbers. C12's note now points to E9.

**Point 21, push cadence.** C26 now pushes at every gate (F5).

**Point 22, form.**
- The design pages now show the full text of the contracts each element uses, and the Gate 6 points that name it.
- The four covers that were not design statements are rewritten.

**Also changed.** C06 contradicted E9 and C01 on where the operation log is. It is now `.se/op.log` in the project; the installation stays read-only.

## Open points, with where they go

| # | Point | Impact | Goes to |
|---|---|---|---|
| 3 | Sandbox settings (allowed paths, tool caches, Windows fallback) not designed | M | Next pass of 6.1, with 4 and 5. Not tried yet (Gate 5 point 4) |
| 4 | Contracts have no version, compatibility rule, limits or schema for the persistent formats | M | Next pass of 6.1: formats and versions first |
| 5 | Data migration (Q6), Copier (DEC3) in no design | M | With 4 |
| 7 | E8 sketch: fakes encode the result; no concurrent landing, rejected push or moved remote | M | Chapter 7 (real git in the tests) |
| 10 | Registry declares only steps and tools; step graph held twice (E2 `process/`, E4 registry) | M | Next pass of 6.2 (E4) |
| 12 | F31 rests on contextgit; DEC6 tripwire already true; its frontmatter is in project files | M | DEC6: switch to the fallback, or decide; the person |
| 13 | Covers are present but partial: F11, F22, F29, F8 | M | Chapter 7: the tests show what a cover misses |
| 14 | Depth rule asks only cost of change, not doubt (E3 on Copilot, E7 contract rule) | L | Backlog, with the method talk |
| 15 | E2 state: rework, squash, rebase, renamed step | M | Next pass of 6.2 (E2) |
| 16 | `.se/` files: committed or ignored; background writers against the checkpoint | M | With 4 |
| 17 | Owned paths can be files the person already has (`AGENTS.md`, `justfile`, `lefthook.yml`) | L | With 4 |
| 18 | Method: no crosscutting step; no version in the 6.1 output; spike against design evidence not defined | M | Backlog: method decision for the person (below) |
| 19 | Data drift: the eight 6.1 corrections are not in `ch4/functions.json` or `ch5/measure.json` | L | Next data pass |
| 20 | Gate 5 points 4, 6, 10, 11, 17 still open; `trace.py` does not read chapter 6 | L | Carried |

## For the person (round 8)

Method questions from the review (no change made):
- The steelman: for a software target, put the persistent formats and their versions first in 6.1. Allow the target language as the cheap medium when the sketch becomes the first test.
- The prior-art scan: a crosscutting step (error format, log line, severity names, security of the guard). Points 9 and 18 show the cost of not having one.
- Your doubt about 6.3 gate preparation: the backlog already asks whether the step earns its place. In this run it was the author's self-check against Passes when, and the reviewer repeated it.

Proposed verdict: pass, with point 1 closed as above and the open points carried.

## Verdict, by the person (8 Dec)
Pass. Point 1 is closed. The open points stay as notes for later chapters and the next passes of 6.1 and 6.2.

Decided with the verdict:
- A change to how SE behaves is story 3.1 (session or project scope). A change for everyone is a change to SE itself, through its own release.
- Feeding a late idea forward is story 3.2. A change enters at the earliest chapter it touches and flows down along its traces. Gates become delta gates. A change that touches no requirement, interface, budget or decision skips the outside review.
- Both are fed forward now, as the first run of 3.2; then chapter 7.
