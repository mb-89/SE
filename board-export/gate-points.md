# The points of the gates that stood on the board alone

A record, saved before the board goes. It holds the words of the board, with long sentences split. Nothing in it is a task: what
still counts became a requirement, a risk or an issue since. H, M and L are high, medium and low. "The person" is the owner.

## Gate 5

| # | Open point | Impact | Difficulty | Blocking | Status |
|---|---|---|---|---|---|
| 1 | Q16 and part of Q3 rest on a hook path guard that must parse shell. The OS-level sandboxes of both harnesses (Copilot GA 7 Oct 2026; Claude Code Bash sandbox) were missed in 4.3/4.4 | H | L | yes | Closed: K5.21 harness sandbox added in 4.3; graft G5 into W (Guardrails +1, W 35). Q16 and Q3 on the sandbox first, the hook where none exists (Claude Code on native Windows) |
| 2 | Q1 has no budget for SE's own overhead (hooks on each call, checkpoint commits, Vale, contextgit, background runner) | H | L | yes | Closed: Q1 has a budget per element (hook 0.2 s per call, checkpoint commit 1 s, Vale 1 s, trace check 2 s). It is measured without an agent on each change; end-to-end benchmark at gates |
| 3 | Gate 4 point 11 (A8: a hook refuses `git push --no-verify`) was not spiked; VS Code hooks are Preview | M | L | no | Open |
| 4 | Six L1/G1 feasibility doubts not spiked, no skip reason per doubt | M | L | no | Open |
| 5 | contextgit is too weak for F31 (last release Dec 2025); DEC6 P too low | M | L | no | Open |
| 6 | F20 shows as reached by a text match in `trace.py` (K1.12 "f04 goes"); fix the tool, decide F20 | M | L | no | Open |
| 7 | Records: rejected options without reasons; sub-choices open; DEC2 RUNME contradiction; K2.7 against K2.13 | M | L | no | Open |
| 8 | Stores state, config, findings have no interface or owner; DEC3 and DEC5 split over two elements | M | M | no | Open |
| 9 | Walk rates allocation gaps (Q3, Q5, Q15) as at risk; allocate them now | M | L | no | Open |
| 10 | Q7: skill-creator and Vale packages come from outside the allowlist | M | L | no | Open |
| 11 | About 15 outside tools in 5 ecosystems put Q2, Q12, F17 at risk; no tool budget | M | M | no | Decided: Go for fixed tools, Python for ad hoc scripts; few outside tools, each behind one interface |
| 12 | Clustering output unused; moves between elements not recorded | L | L | no | Open |
| 13 | Nesting depth defaults change often; A12 P too low; spike record against worker.txt | L | L | no | Open |
| 14 | Harness portability +2 for W is generous (APM does not translate hooks) | L | L | no | Open |
| 15 | 5.1 note stale: fence without W, bless pending | L | L | no | Open |
| 16 | R5 to R17 repeat the walk hinges; all R at P3 | L | L | no | Open |
| 17 | The HTML-forms half of "Without an agent" has no requirement (ch3 gap) | L | L | no | Open |
| 18 | Graft check ran one way only | L | L | no | Open |

## Gate 6, round 7

| # | Point | Impact | Difficulty | Blocking | Answer (round 7) |
|---|---|---|---|---|---|
| 1 | E6 hook guard fails open: unknown programs allowed and not logged; `cd`, `-C`, `-t`, `of=`, `>\|`, symlinks, `--no-verify` pass; repo root refused in error | H | L | yes | Fixed: unknown program = unguarded (logged; refused in a foreign project); `cd` tracked, links resolved, more write forms, `--no-verify` refused. Sketch iteration 3: 17/17 on each set; 0.04 s per call |
| 2 | C18: the pre-push hook cannot refuse `--no-verify` (git skips it) | M | L | no | Fixed: moved to C29 (E6) |
| 3 | Sandbox settings not designed (paths, tool caches, Windows fallback) | M | M | no | Open: next pass of 6.1 |
| 4 | Contracts have no version, compatibility rule, limits; persistent formats have no schema | M | M | no | Open: next pass of 6.1, formats first |
| 5 | Q6 cover contradicts Q6; no data migration; Copier in no design | M | M | no | Cover fixed (named gap); design open with 4 |
| 6 | "Both sides agree" not checked for users: C01, C02, C15 differ | M | L | no | Fixed: users corrected; `iface.py check` compares users with designs |
| 7 | Evidence: E9 input not kept, result not in output; E6 timing not printed; E2 empty case off; E8 fakes | M | L | no | Fixed for E2 (it crashed), E6, E9. E8 open: chapter 7, real git |
| 8 | E9 sends proposals to SE's own repository (Q8) | M | L | no | Fixed: built as a project component (F24); nothing sent |
| 9 | Severity names: refuse and warn against info, warning, error, critical | M | L | no | Fixed: the four names of F10 in all contracts |
| 10 | Registry declares only steps and tools; step graph held twice | M | M | no | Open: next pass of 6.2 (E4) |
| 11 | Q1 ratio and both benchmarks have no owner | M | L | no | Fixed: E9 owns `se bench` and `se bench --agent` |
| 12 | F31 rests on contextgit; DEC6 tripwire already true | M | L | no | Open: DEC6 decision |
| 13 | Covers present but partial (F11, F22, F29, F8) | M | L | no | Open: chapter 7 |
| 14 | Depth rule asks only cost of change, not doubt | L | L | no | Open: backlog |
| 15 | E2 state: rework, squash, rebase, renamed step | M | M | no | Open: next pass of 6.2 (E2) |
| 16 | `.se/` files committed or ignored; background writers | M | L | no | Op-log place fixed; rest open with 4 |
| 17 | Owned paths can be the person's files (AGENTS.md, justfile) | L | L | no | Open: with 4 |
| 18 | Method: no crosscutting step; no versions in 6.1; spike against evidence | M | L | no | Open: the person |
| 19 | Data drift: 6.1 corrections not in ch4/ch5 data | L | L | no | Open: next data pass |
| 20 | Gate 5 points 4, 6, 10, 11, 17 open; trace.py does not read ch6 | L | L | no | Carried |
| 21 | C26 pushes after each checkpoint; F5 says at every gate | L | L | no | Fixed |
| 22 | Pages list used contracts by name only; some covers not design statements | L | L | no | Fixed: full text on the pages; covers rewritten |

## The change of the settings, round 7

| # | Finding | Impact | Difficulty | Blocking | Answer (round 7) |
|---|---|---|---|---|---|
| 1 | Session override at landing and release leaves no record; Q9 lists only project settings | H | L | yes | Fixed: Q9: a release uses project settings and defaults only. It lists each one off its default (C32, E8). A landing names the session settings in force (C18 trailer) |
| 2 | The F12 confirm has no channel the agent cannot answer | H | M | yes | Fixed: a loosening `se config set` gets hook "ask": the harness permission prompt asks the person. It is refused where no person can answer. Assumes: "ask" reaches the person in every mode (chapter 7 test) |
| 3 | Session file `.se/sessions/` not guarded | H | L | yes | Fixed: the guard refuses writes to the settings area except by `se config` (shell, Write, Edit); E2 checks each file's hash against the log (interpreter writes). Guard sketch iteration 4: 12/12, 4/4 |
| 4 | Who may change what: values, tools, "every guardrail"; agent's changes; locked settings; list merge | M | L | no | Open: CR-2; lock list is the person's decision |
| 5 | Session scope undefined: end, resume, workers, restart, clean-up | M | L | no | Open: CR-2 |
| 6 | Suspect rule misses consumers of a changed flow, changed neighbours, untraced items | M | M | no | Stale items fixed (E1, E6, E7, C32, 5.6 rows, DEC3, DEC6); the rule: E2 suspects iteration 3, before the next change request |
| 7 | CR-1.md has no state per suspect | M | L | no | Fixed: table in CR-1.md |
| 8 | F37 text does not match the rule; circular test | M | L | no | Open: chapter 7, seeded set with a recall number |
| 9 | Decision records DEC3, DEC6 not updated | M | L | no | Fixed: CR-1 notes in 5.4 records; Pugh marks still hold |
| 10 | K5.9 stays on E6 while f27 is on E2 | L | L | no | Fixed: K5.9 on E2; 5.6 rows and Q10 allocation |
| 11 | f37 builds trace following again; contextgit stale links | M | M | no | Open: chapter 7, try contextgit first (DEC6 tripwire) |
| 12 | f27 flow model incomplete (confirm, session start and end, f22 to f24 config) | M | L | no | Open: CR-2 |
| 13 | Settings over time: unknown keys, schema version, branches, hidden project change | M | M | no | Open: next pass of 6.1 with formats and versions |
| 14 | f27 move record thin; budget split | L | L | no | Alternative added to E2; budget split: chapter 7 |
| 15 | Review class rule ambiguous; C34 sample | L | L | no | Fixed: C34 sample and text (functions, options, allocation are decisions) |
| 16 | Form: history in data, stale trace.out.txt, F11 definition, F36 repeats F11 | L | L | no | trace.out.txt and path count fixed; rest: form pass and CR-2 |
| 17 | Stories 3.1, 3.2: process words, UC11 variation, Assumes, RAID | L | L | no | Open: CR-2 |
