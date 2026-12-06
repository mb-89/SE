# The self-improvement loop in quack v1-v5, kern and SE: what it did, what it cost

Research note, 2026-12-06. Read-only survey of the old repositories. Refs are `repo@ref:path`; open with
`git -C <dir> show <ref>:<path>`. Q = `/home/user/mb-89/quackitect`, K = `/home/user/mb-89/kern`,
S = `/home/user/SE`. `S#n` = GitHub issue mb-89/SE#n (read through the REST API). "(uncertain)" marks inference.

## 1. Retros

**What and where.** Q v3 `guidance/method/retro.md` (704 lines); Q v4 `spec/guidance/methods/retro.md` (171, the
clearest version); Q v5 `spec/guidance/retro/*.md` (9 small notes); S Go line `ff012043:spec/retro.md`; S
`origin/main:guidance/work/retro/01-procedure.md`, `agents/retro.md`, `docs/fleet.md#Retro due`,
`templates/standing-questions.md`; K `docs/retro-*.md`.

**Trigger.** v3: a "needs retro" note after each iteration; the next iteration's entry gate refused until drained.
v4: "Run it when nobody else holds work. The engine refuses otherwise." S Go line: every 10 closed issues (`21960f12`).
SE: due by what comes back (landing = 1, escalation = 5), filed before any other issue, and **filing is refused while
a retro runs** (`ffdb53df`, 11-23). 11-29: one trigger with a min gap so retros take ~7% and overhauls ~3% of time
(`534bf614`, a major release, 42 files, +2,091/-768). 12-02: the owner raised it to 1,000 landings and exempted the open
retro from holding filing "so filing is not held while testing is reworked" (`83c96f00`, `S@origin/main:se.toml [retro]`):
in practice switched off.

**Inputs.** Field reports (sec. 3), the person's field feedback (asked first), landed issues, rule checks, metrics
(`~/.se/metrics.jsonl`), session transcripts (`93876b5e`), SE's own notes, ad hoc script counts (sec. 4).

**Outputs.** Findings -> classes -> "home" -> issues. The home order is fixed: Go line "a check, a refusal, a gate, a
prefilled field, and only last a sentence" (`ff012043:spec/retro.md`); same in Q v4 retro.md §8; SE retro 1810 classes use
"check, refusal, gate, prefill, checklist line, command, setting, sentence" (`S@origin/main:docs/retro-2026-11-13-to-24.md#5`).

**Frequency and size (SE, 11-12..12-04).** Six SE retros (S#864, #1810, #1961, #2067, #2326, #2413), two overhauls
(#1993, #2423), two kern retros (#56, #97). Retro docs: 2,287 / 6,496 / 2,527 lines in `docs/` (draft of #1810 was 346 KB,
"over hygiene's 200 KB limit"); kern #97 wrote 1,203 lines about a window of **11** landed issues. Machinery: `scripts/retro.py`
3,508 + `overhaul.py` 1,859 + Go `components/review-due` ~1,300 lines, ~4,800 lines of tests; 59 of 647 commits on
`origin/main` are about retros/overhauls. Each run fills a 16-question x N-source matrix (`2e05f0be:docs/retro-2326.md#3`).
Issue open time (an upper bound on filing blocked, uncertain): #1961 53 h, #1810 3 h, #2326 20 h (gate lifted after ~2 h).

**Verdict: worked in small doses, failed as an institution.** Worked: v3 retro 2026-08-25's per-step cost table found gates
= 698 of 1,533 calls and 10 "spawn" steps that always produced a blank field (`Q origin/v3:spec/retros/2026-08-25/milestones.md`);
retro #2326 led to measured fixes in one night (commit 94 s -> 8 s, battery 91 min -> 13 min, template calls 6-29 s -> <1 s;
`docs/retro-2326.md#4`). Failed: findings outran delivery (sec. 8); the retro gate blocked work and was switched off; the
owner: "the last [retro] took forever to finish, and that's really not acceptable" (`guidance/work/retro/01-procedure.md`).

## 2. Overhauls

**What.** "Is the design still right?" against the rule book and the outside world, rarer than a retro.
Q v3 `guidance/method/overhaul.md` (448; "step zero: overhaul the method", "a new lint lands frozen", "every lint owes a
false-positive budget", "if an overhaul finds the same thing twice, it was always a lint", "the trigger is a moved
standard, never elapsed time"); S Go line `ff012043:spec/overhaul.md` (every N retros; **"Pruning is part of every
overhaul"**: deadcode, duplicates, one-user abstractions, unused commands); SE `docs/fleet.md#Overhaul due` (3 retros or 30 days).

**Cost and output.** Q v3 overhaul 2026-08-20: 12 sweep reports, 252 findings, 8 iteration seeds, 1,068-line findings file;
its verdict on 47k lines of TS was "overwhelmingly KEEP", a real cut being "a product decision"
(`Q origin/v3:spec/overhauls/2026-08-20/plan.md#The code, by the numbers`). SE overhaul #1993 -> ~27 issues; #2423 -> ~6
(issue search for "overhaul #N finding"; approximate).

**Verdict: unclear, leaning failed for removal.** The pruning half did remove things (S#273 "First pruning run ... spent
scripts"; v19 drafts folder gone, v20 "prune repeated tests"), but the big removals came from the owner or from a new
generation (harvest dropped 119 + 82 ideas and 63 principles: `S@origin/main:docs/harvest-2026-11.md#What is dropped, and why`),
not from overhauls. Overhauls mostly filed more work (e.g. S#2428, port one operation of a 12,191-line script).

## 3. Field reports and PR evidence

**What.** One per work issue: v1.0.0 a separate issue (`S@v1.0.0:.github/ISSUE_TEMPLATE/field-report.md`), from v4 the PR
description (`S@origin/main:templates/field-report.md`). It carries Delivered / Not delivered / Decisions / Learnings and a
"Retro" block answering all 16 standing questions. Friction must be reported, "None only when there truly was none"
(`guidance/work/05-friction-and-observation.md`, wrk-010). Example PR S#2343: 18 KB body.

**Verdict: worked where it carried numbers, failed as a form.** The best retro evidence was measured before/after in field
reports: "Measured fixes landed one per delivery, because each worker had one goal with a number to hit" (`docs/retro-2326.md`,
"What goes well"). But collect parsed the standing-question headings that "8 of 250 reports carry"
(`docs/retro-2026-11-13-to-24.md#Collect misses the record it has`); agents edited reports by shell (kern #97 class "Field report
sections edited by shell"); "field-report-fills-itself" is still open (S#2396). Cost: every worker writes ~16 retro answers per PR.

## 4. Mechanization (repeated work -> deterministic tools)

**Principle.** S gen-001 "Mechanize first" (`guidance/rules/gen/gen-001.md`): ad hoc while it serves one agent, promoted when the
system needs it. Q v4 retro §6 "Every shell command is a tool that is missing" (one session ran ~1,000 shell commands) and §9 "A
script written twice is a capability asking for a name" (home: check, then flag on an existing verb, then new verb).

**Detection, three kinds.** (a) Per-step cost tables with a "mechanizable" column (Q v3 milestones retro) - worked. (b) Standing
questions "Which scripts did the AI write that a machine could own?" / "What did the shell do that a command could have done?"
read by a judge - worked (retro #2326 named timing loops, dry runs, sample runners; they became `se hooks time`, `se bench`,
`suite --at/--dry-run/--sample`). (c) Automatic counting: kern logs runs of untracked scripts and ad hoc components on PostToolUse;
collect lists those run 3+ times (`S@origin/main:docs/go-core.md#Scripts are ad hoc, components are long-term`; `29a7aef2`, `d88f2ecd`,
11-13, ~1,600 lines). **Every retro read printed "Ad hoc scripts to promote: None"** (SE retros 1810, 2026-11-24-to-25; kern
#56, #97) while the same retros list hand-scripted work. Likely cause: agents use inline `python -c`, heredocs and PowerShell
loops, which are not script files ("a script that writes from inside (`python -c`) is not seen", `K docs/mcp.md`) (uncertain).

**Porting tracked scripts.** `docs/scripts-become-components.md`: every tracked script must declare a fate (Go / Python / ad hoc /
door / launcher / data), enforced by hygiene. Owner 2 Dec: "get rid of all these Python scripts" -> S#2353 "Port work_tickets.py
into Go and log every ad hoc script" (work_tickets.py >11,000 lines). By 12-06: 16 port issues open; "both languages are about
100k lines each; the port doubles the code until it ends" (S#2434).

**Verdict: mechanizing a measured hot path worked; the general machinery did not.** Counting never fired; the port of SE's own
tooling became the largest open workstream.

## 5. kern: doors, MCP, hooks

**What.** Go core: an index of names, a NATS bus, a host running one core per checkout; components read/write names, one writer per
name; fakes plus a contract suite (`K main:README.md`). Born in SE 11-13, standalone 11-17; four majors in 16 days (`K docs/upgrading.md`).
**Doors.** I/O modules; since 11-22 each declares a **forbid list** (calls, imports, commands, hosts) that a static scan refuses in any
other component (`K docs/tests.md#Forbid lists`, `7272d0a`). v3: an I/O module does no I/O unless wired.
**Serving tools.** `<name> mcp` serves the catalog over stdio; tool-list size measured and budgeted because it "rides in every turn"
(`K docs/mcp.md#The tool list's size`).
**Refusing raw actions.** `kern hook PreToolUse`: lean routing refuses only writes to managed files (naming the tool to use) and answers
Grep/Glob from the warm model; the hooks door (11-23) refuses `gh issue create/comment` and named git subcommands, naming the replacement
command; `hooks switch --off all` is god mode; kern down -> everything passes (`K docs/mcp.md#What is refused`, `#The hooks door`).
**Verdict: the refusal-with-a-named-alternative shape worked; reliability did not.** Retro #2413 finding 25: the test door never fired
because the host's batched payload was never parsed; #2326: "agent shells do not run through it ... so the blocklist does not apply".
Open: S#2351 "prove the block lists work against real agent sessions", S#1823 raw filing hook, S#2385 a harmless `git push --dry-run`
refused. Q precedent: v3's cage of 41 replacement tools cost ~29,300 tokens/turn (`Q 26c4e7be4:docs/level-0-design.md`); v5 doors
"refused honest work" (`Q archive/experiment-cleanroom-b:COMPARE.md#What level zero cost this session`).

## 6. Rules and gates as the output of learning

**Rule book.** Go line `spec/principles.md` (22 principles, each "Checked by") -> `rules.md` (51 rules at v4.2.0, 61 at v12, 74 at v24)
-> 75 notes in `guidance/rules/*` (`S@origin/main:guidance/rules/rule-ids.md`). Retirement exists on paper ("a retired rule keeps its id");
in practice **one** rule is retired, and only because it moved (p-go-001 -> doc-006). Adding a rule touches ~8 files (note, generated
skill, pins, docs: `6e3c5375`). gen-007 "Fix, don't refuse" was added and withdrawn 8 minutes later "for the retro" (`93d0f988`).
**Process growth.** Prose lines: skills 720 -> 6,364, docs 0 -> 21,262, guidance 0 -> 6,030 between v1.0.0 and main
(`content-map/se.md`). Quack: "59 rules stand against 4627 examples ... the tree teaches louder than the prompt"
(`Q origin/v4:spec/design_input/prose-under-control.md`); v2 post-mortem: "Prose rules do not change agent behavior; refusals do" and
"each mechanism must name the failure it is load-bearing for" (`Q e5bb0aaae:product/spec/v3-plan.md`).
**Verdict: failed.** Rules only accumulated; the home order steered every finding to a check/refusal/gate.

## 7. Metrics

Used: per-command wall time, GitHub calls, waits, budget overruns (`S docs/running.md#Metrics`; 29 overruns, integrate 273 runs / 35,525 s
in retro 1810's window); class "rate before / rate now" scoring of the last retro's fixes; Q v3 call counts per step; Q v4 "an improvement
nobody scored is a guess", "a number nobody watches is a number that grows"; Q v5 `retro/effect.md` ("retire a class whose failure no longer
occurs"). The one decisive measurement was external: **v5 vs plain vs plain + stop rule**, v5 no quality gain, 11-16x cost, 2-13x slower,
10/12 runs ending needing the owner (`Q archive/bench-2026-10-10:RESULTS.md#Verdict`).
**Verdict: mixed.** Operation timings worked and drove the real speed-ups. Fix scoring failed: every class in SE 1810 and kern #97 reads
"no pattern", and all 12 findings of #864 and 11 of kern #56 show "issues: none". No metric tracked process vs product share or tokens spent
on the system itself; the only such count is S#2434 (below).

## 8. The loop failing, as recorded

- **Findings outran delivery.** #864's 12 findings never filed; "Retro findings are no longer filed after a retro" (`docs/retro-2026-11-13-to-24.md#Has
  the process gone stale?`). Retros 2326 + 2413 + overhaul 2423 filed ~45 issues in 2-4 Dec (S#2434). End state 12-06: **139 open items, 3 of them
  product work**; categories "Landing, delivery and test speed (the system's own retros say gates cost more than they save)" 28, "Doors, hooks and
  guards" 20, "Retro, overhaul, decks and guidance process" 24 (S#2434).
- **Every fix is more machinery.** Retro #2326's nine classes are all homed in a check, refusal, command or door (`docs/retro-2326.md#4`); #1810's
  answer to "retro debt" was another gate ("the next filing waits until the findings are named"), and to a bypassed gate a hook against the bypass.
- **Gate -> bypass -> godmode.** SE bypassed its own retro gate with raw `gh issue create`; the battery bypass hid 11 red tests and ~110 Windows failures;
  godmode leases now skip "the field report's guard, the project checks, the surface proof ... and the review gate" (`docs/fleet.md#Godmode`).
- **Rules nobody retired.** Kern #97: worker still told to time the suite although #56 decided against it.
- **The retro becomes its own product.** Q v5: 34 tickets about the retro machinery itself (`origin/v5:spec/tickets/retro-*`); SE: 38 of 508
  commits since v5.0.0. S#2419 class: "Rules and gates still cost more than they save" (owner: "2-4 Dec were failed days for SE's agents").

## Lessons for a lean loop

1. **Measure the loop's own share and cap it with a hard stop, not a gate on work.** SE's 10% budget came late and the retro gate that held filing had to be
   turned off (`534bf614`, `83c96f00`). A retro must never block the product queue.
2. **Default home for a finding is "delete or simplify", not "add a check".** The fixed order check > refusal > gate (`ff012043:spec/retro.md`) produced
   S#2434's 136-to-3 ratio. Make removal the first home and require each new rule to retire or merge one (only 1 of 75 rules ever retired).
3. **A finding without an owner and a date dies; cap findings per run.** 12/12 of #864 and 11/11 of kern #56 unfiled. Keep ~3 per retro, one issue per class
   (owner, 4 Dec, S#2419).
4. **Detect repetition from the transcript's commands, not from script files.** File-based counting printed "None" in every retro; reading shell commands by
   job (Q v4 retro §6) and per-step cost tables (Q v3 milestones) found real candidates.
5. **Mechanize only a measured hot path with a number to hit.** Retro #2326's night (94 s -> 8 s commit, 91 -> 13 min battery) worked; porting all tooling to Go
   (16 open ports, code doubled, S#2434) did not.
6. **Keep guardrails outside tools, fail open, and test them on real host payloads.** The test door never fired (#2413 f25); v5 doors refused honest work
   (cleanroom-b); a door must name the alternative (`K docs/mcp.md`) and be cheap to switch off.
7. **Score every fix once, then keep or drop it.** v5 `effect.md` and v4 "an improvement nobody scored is a guess" were right; SE's scoring read "no pattern" for
   every class. Without a pattern recorded at filing, there is no score.
8. **Field reports: generate the mechanical part, ask few questions, keep the numbers.** 16 answers per PR were rarely parsed (8 of 250); measured before/after
   was the evidence that mattered.
9. **Validate the whole system against a plain agent, periodically.** Only the external bench (`Q archive/bench-2026-10-10:RESULTS.md`) caught 11-16x cost; no
   internal retro did.
