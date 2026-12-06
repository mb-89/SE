# Lessons: where the old systems recorded why something failed or was dropped

Fetch: `git -C <repo> show <ref>:<path>`. Repos: Q = `/home/user/mb-89/quackitect`,
K = `/home/user/mb-89/kern`, S = `/home/user/SE`. Markers: **[overhead]** process overhead,
**[tests]** tests eating time, **[rules]** rules piling up / not holding, **[cost]** tokens, money, wall-clock.

## Measured verdicts (start here)

- Q `archive/bench-2026-10-10:RESULTS.md#Verdict` — **[overhead][cost]** v5 vs plain session vs plain + stopping rule on the owner's own tickets: v5 no quality gain (Haiku 8/12 vs plain 10/12 vs stop rule 12/12), 11-16x cost, 2-13x slower, 10/12 runs ended needing the owner. "What helps is a stopping rule." See also `#Failures, task by task`, `#Threats to validity`.
- Q `origin/v3:spec/retros/2026-08-25/milestones.md` — **[overhead]** gates cost half the round (698 of 1,533 calls), and it is transport (paging spilled forms, re-reads) not judgment; 10 steps asking for a helper, answer always zero; "the design input is cheap and it is not the problem".
- Q `origin/v3:spec/retros/2026-08-25/contract-check.md` — contract rules checked one by one against a window; rule 5/6 broken, rule 11 never exercised.
- Q `26c4e7be4:docs/level-0-design.md#Why this layer exists` — **[cost]** v3's cage of 41 replacement tools cost ~29,300 tokens every turn; natives come back, guards move to hooks.
- Q `origin/v4:spec/design_input/prose-under-control.md#Why the rules do not hold` — **[rules]** 59 rules vs 4,627 counter-examples in the tree ("the tree teaches louder than the prompt"); gate covers markdown only; checkable rules unchecked; rules linking to files that do not exist.
- Q `archive/audit-tests-2026-10-06:audit/test-audit-go.txt` and `audit/test-audit-goldens-rules.txt` — **[tests]** 1,880 Go tests; ~95% of golden/fixture lines (15,400 of 16,181) and 6% of Go test lines removable; shadow/parity tests still guarding migration phases long switched on; ~5,900 lines of JS twins.
- Q `origin/v3:spec/trace/value-prop/vp-rigor-without-toil.md` — the value proposition that the later systems kept missing: "the rigor without the paperwork", with metrics (person-minutes on judging vs producing artifacts; waiting is toil too).
- S `2e05f0be:docs/retro-2326.md#Answers to the standing questions` — **[tests][overhead][cost]** 2 Dec "absolutely insane how long this landing takes", "a terrible day. We got nothing done": 91-min silent battery (67 processes), 60-min wait on hosted CI, ~110 hidden Windows failures behind a bypass; temp worktree per landing and waiting on CI "no longer earn their cost"; owner rejects "overhead" as an excuse because another host runs the same work fine. Doc deleted next day (`ac22a49f`).

## quack v1

- Q `origin/v1:spec/decisions/pivot.md` — autonomy dropped as foundation: "a human-driven gate ledger ... Autonomy is a future knob".
- Q `origin/v1:spec/iterations/i0011_geronticide/M1-frame.md` — "the board still tells small lies and carries old exemptions": tripwire flashes red on legit authoring, propagated suspect looked like direct one (28 wasted blesses), false-alarm pagers, grandfathered exemptions. **[rules]**
- Q `origin/v1:spec/guides/guide-pruning.md` — reusable pruning method incl. "Pruning prose and rules", "Pruning code". **[rules]**
- Q `origin/v1:spec/iterations/i0017_pruning/` (M1..M5) and `i0024_hygiene/`, `i0025_clean_state/` — iterations spent cleaning the system itself. **[overhead]** (content not read in detail; uncertain how much is lesson vs task list)
- Q `origin/v1:spec/raid/raid-reviewer-habituation.md`, `raid-over-blocking.md`, `raid-metadata-sprawl.md`, `raid-register-scope-creep.md`, `raid-grant-rubberstamp.md` — risks that later came true (human rubber-stamping gates, over-blocking, sprawl). **[overhead]**
- Q `origin/v1:spec/man-excluded-history.md` — curation record of historical nodes excluded from the book.

## quack v2

- Q `origin/v2:product/spec/bootstrap/se-v2-design.md#14. Enforcement — what is actually load-bearing` — contract text is the weakest layer; schema and consumer-side validation are load-bearing; "threat model: careless agent, honest human"; designing against an absent adversary breeds setup nobody understands. **[rules]**
- Q `...se-v2-design.md#15. Speed — where the time actually goes` — **[cost]** round trips, not compute; levers: pre-assembled `next`, transaction documents, named operations.
- Q `...se-v2-design.md#16. Open questions` → `### Unverified — cheap, and three of them can invalidate whole sections`.
- Q `e5bb0aaae:product/spec/v3-plan.md` (and `origin/v3:README.md`) — **the v2 post-mortem**: "enforcement without guidance regresses below convention"; enforcement landed B0-B6, guidance scheduled for i13 and never shipped; "Prose rules do not change agent behavior; refusals do (P5, proven twice)"; "each mechanism must name the failure it is load-bearing for; anything that cannot is deferred". **[rules][overhead]**

## quack v3

- Q `origin/v3:spec/overhauls/2026-08-20/plan.md` — `## Honest gaps`, `## Corrections to earlier claims`, seeds incl. "green is computed once, and right", **"the suite carries its own weight"** **[tests]**, "one home per idea"; `## What was KEPT with sources`.
- Q `origin/v3:spec/overhauls/2026-08-20/findings.md` — per-file findings (8 to 46 each) of the first overhaul. **[rules]**
- Q `origin/v3:guidance/method/overhaul.md` — "the markdown the agent runs is code"; "a new lint lands frozen, never shouting"; "every lint owes a false-positive budget"; "migration cost is never a reason to keep something wrong". **[rules]**
- Q `origin/v3:guidance/method/retro.md#Fix what produced it, never only what it produced`, `#Has the process gone stale?`, `#EVERY FAILED GATE REVIEW IS READ, ONE AT A TIME`.
- Q `origin/v3:spec/harness-portability.md#Part 5 — the claim this audit corrects`, `#Part 6 — five breaks found by arithmetic`, `#Part 7 ...` — the cage leaked (stop hook overridable after 8 blocks, 5 built-in tools outside the cage, AGENTS.md too big for Codex); "the cloud agent cannot walk an iteration". **[rules]**
- Q `origin/v3:spec/version-planning.md` — "NOT adopted" decisions with reasons: `## The golden root — NOT adopted`, `## The waiver — NOT adopted`, `## Reified connections — NOT adopted`.
- Q `origin/v3:spec/iterations/i45-the-suite-carries-its-own-weight-helpers/`, `i60-the-walk-gets-fast-and-it-is-measurable-/`, `i68-the-walk-gets-fast-the-fixed-per-call-to/`, `i61-everything-served-to-an-agent-gets-short/` — iterations spent on suite weight and walk speed. **[tests][cost]**
- Q `origin/v3:spec/iterations/i69-the-method-checks-what-it-claims-to-chec/` — the method did not check what it claimed (title; contents not read).
- Q `origin/v3` last commit `c6aebb03f` "retro: re-probe the empty-inbox assumption, and it is worse than recorded".

## quack v4

- Q `origin/v4:spec/design_input/nothing-broken-lands.md#Why absolute red is the wrong test` — absolute red gates the wrong agent; gate on new failures vs baseline. **[tests]**
- Q `origin/v4:spec/design_input/one-box-many-agents.md#What collides on one box` — six collisions of parallel agents on one box. 
- Q `origin/v4:spec/design_input/one-core-many-satellites.md#Red team: the case against building this`.
- Q `origin/v4:spec/guidance/methods/retro.md` — "an improvement nobody scored is a guess"; "a number nobody watches is a number that grows"; "every shell command is a tool that is missing".
- Q `origin/v4:spec/guidance/behaviour.md#1. Ruminating reads like working` — agent behaviour failures (ruminating, halting on concerns, fear as design input).
- Q `origin/v4:spec/guidance/software-development/testing.md#8. A guard that has never found anything`. **[tests]**
- Q `origin/v4:spec/rationale/*.md` — each has `## revisit when` (the conditions under which the decision would be wrong).

## quack v5

- Q `archive/experiment-cleanroom-b:COMPARE.md#What level zero cost this session` — **[overhead]** v5's doors refused honest work (commit, tests, reviewer runs); "a guard that blocks honest work costs more than the cheat it stops".
- Q `archive/experiment-cleanroom-b:DESIGN.md#0. Where the framing goes wrong` — long runs fail through *state*, not missing process; table of failure → cause → mechanism.
- Q `archive/experiment-cleanroom-b:EVAL.md#v2 to v4: what each round fixed, and what it found next`, `#The harness's own faults`.
- Q `archive/experiment-cleanroom-c:DESIGN.md#8. Rejected trade-offs`, `#10. What building and piloting it changed`; `EVAL.md#4. Reading the results honestly`; `COMPARE.md`.
- Q `archive/experiment-cleanroom-a:COMPARE.md#The strongest objection to each, and the answer`.
- Q `archive/review-2026-10-10:README.md` + `groups/tests-and-ci-hold.md`, `groups/hooks-and-v1-hold-the-line.md` — 92 confirmed defects in v5 at its end.
- Q `origin/v5:spec/rationales/one-implementation-survives.md#4. What it gave up`, `#5. What would make it wrong`; other `spec/rationales/*.md` follow the same Why / gave up / would make it wrong form.
- Q `origin/v5:spec/design_input/the-cloud-runs-itself.md#The known costs`, `#What the owner rejects`.
- Q `origin/v5:spec/design_input/the-migration-runs-in-slices.md#The settled rulings` (and the test audit shows the slices' scaffolding outliving them). **[tests]**

## SE Go line (October)

- S `ff012043:spec/index.md#What v5 learned` — seven lessons from quack v5: one value computed twice drifts (11 files to fix), runtime names escape the start check, a fake without a contract suite drifts, ...
- S `ff012043` commit history: `6704bc07` "Pause the fleet until the retro (#536)", `f663b7f5` "Give each principle's Checked by line a real check, or say by judgment (#535)". **[rules]**
- S `ff012043:spec/retro.md`, `spec/overhaul.md` — retro/overhaul as rule checks over what landed.

## SE (November onward)

- S `origin/main:docs/harvest-2026-11.md#What is dropped, and why` — **[overhead]** old cages, engine-walked state machines, records on tagged branches, reading proofs dropped: "The old record itself says these forms made the work slower without making it safer." 119 + 82 ideas dropped, 63 old principles dropped.
- S `origin/main:docs/retro-2026-11-12-to-13.md` — first retro (#864): 63 closed, 34 landed; rule checks, "Not delivered".
- S `origin/main:docs/retro-2026-11-13-to-24.md#1. Field feedback` — "you're not auditing; you're just merging"; reset button wanted; "doing one retro needs to clear the retro debt overall". `#What goes badly`: refusals found only in the complete suite (~45 steps), hand GitHub work (~33), suite over budget 5x, status over 1 s budget 11x. `#Has the process gone stale?`: retro findings no longer filed (12 of #864 never named), procedure drifted from parser, suite crept past target. **[tests][rules][overhead]**
- S `origin/main:docs/retro-2026-11-24-to-25.md#Has the process gone stale?` — hand-maintained interface inventories duplicate the template catalog; superseded steps. **[rules]**
- S `v21.0.0` commit "one-retro-trigger-logic ... keeps retros near 10% of the time" — retro overhead capped. **[overhead]**
- S `v19.0.0` "drafts-folder-goes" and `v20.0.0` "prune-repeated-tests" — systematic-engineering draft skill dropped; repeated tests pruned. **[tests]**
- S `93d0f988` (12-02) "Leave the rule changes for the retro" after `6e3c5375` "Add rule gen-007 Fix, don't refuse" — rule added then withdrawn the same day. **[rules]**
- S `v18.0.0:drafts/skills/systematic/references/requirements.md#What quackitect learned` — four failure modes of model-written requirements (11 of 36 records duplicated a standing demand).
- S `origin/main:docs/method.md#Why` — why SE stopped making projects pin its method ("obs doesn't argue about the way an agent works over it").
- S `origin/main:docs/what-should-be-templates.md#Skills and agents that get smaller` — what shrinks when prose becomes templates. **[rules]**
- S `origin/main:docs/upgrading.md` — each major's breaking changes; reads as a log of churn (24 majors in 3 weeks). **[overhead]**

## kern

- K `docs/retro-2026-11-22-to-24.md` (#56) and `docs/retro-2026-11-24-to-29.md` (#97) — `#Has the process gone stale?` (#97: worker still told to time the suite before/after although retro #56 decided against it; baselines ran on a mixed tree) **[tests][rules]**; `#5. Classes and homes`; `#6. The person decides`.
- K `AGENTS.md#Learnings` — accumulated environment one-liners (the pattern of rules accreting).
- K commit `6e247b5` "No kern test waits on wall-clock time" (and S `tst-003`). **[tests]**

## Recurring patterns (synthesis; my reading, verify before quoting)

1. Enforcement before guidance fails (v2 → v3), and guidance as prose fails too (v4 prose-under-control) — only refusals/checks move behaviour, but checks that block honest work cost more than they save (cleanroom-b, bench).
2. Each generation measures its own overhead late: v3 gates = half the calls; v4 cage tokens; v5 bench 11-16x; SE 91-min battery.
3. Test suites grow scaffolding that outlives its purpose (v3 i45, v5 audit, SE prune-repeated-tests, kern timing rule).
4. Retros produce findings faster than they are filed or applied (SE retro 11-13..24, kern #97).
5. Rules move house repeatedly (principles.md → rules.md → guidance/rules/*), each move adding structure.
