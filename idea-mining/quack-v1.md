# Idea mining: quack v1

Source: branch `origin/v1` of `quackitect` (28 June to 19 July, iterations i0001 to i0027). Read with `git -C /home/user/mb-89/quackitect show origin/v1:<path>`. Paths below are on that branch unless marked `v2:` or `v3:`.

Measured against: concept book chapters 1 to 3, the RAID register, the Backlog page, the Modularity proposal and the Methods page (6 Dec).

Verdicts: **adopt** (take as is), **adapt** (take the core, change the form), **reject**. "Result" says how it went in v1: worked, failed or unclear.

---

## The five most valuable ideas for us

### 1. Every field comes prefilled, with its source on record

- **Idea:** SE proposes a value for every template field and records per field where it came from (schema default, agent proposal, person's ruling); the person works the reds, skims the yellows and trusts the greens.
- **Where:** `spec/iterations/i0021_field_ux/M1-frame.md`, `M7-validation.md`; `spec/decisions/adr-provenance-in-node.md`; a live example: the `provenance:` block in `spec/raid/raid-grant-rubberstamp.md`.
- **In v1:** i0021 turned "hundreds of blank slots per iteration" into proposals; the frame's line was "filling a spec is now vetoing". **Result: worked.** The owner used it for a full working day and closed gates with it; one approval recorded four RAID rulings at once. Named risk: an agent proposal reads green because it says it is grounded (`spec/raid/raid-provenance-gamed.md`).
- **Fit: adopt.** Our pages are full of "Guess: … correct them" lines; this makes that mechanical and per field, and it is the Speed case for the person. Colours must come only from recorded provenance, and a core field the person has not ruled on stays red.
- **Touches:** Backlog "Templates as tools"; F8 (ask instead of assume, record decisions); I2 (numbers marked *); Speed.

### 2. A decision reaches the person as a proposed, lettered question

- **Idea:** An open point becomes a question record (open, proposed, decided); before it reaches the person it must carry the agent's preferred answer: the problem in one or two sentences, options `A) B) C)` one line each, and "yes selects B".
- **Where:** `product/quackitect/method/templates/items/question.md`; `product/quackitect/method/prompts/engage.md` (ADJUDICATE, "DECISION FORMAT", "An open ruling is a PROPOSED QUESTION"); `spec/decisions/adr-question-nodes-provenance.md`; `spec/iterations/i0027_book_feedback/req-pager-open-questions.md`.
- **In v1:** The hand-off refused to show a question still `open`. One "y" accepted the proposed letters and recorded `decided_via`. **Result: worked.** The format went through nine owner rounds in i0021 and was ruled final; decided questions reopened what was built on them.
- **Fit: adopt.** We say SE asks and records decisions (F8, story 2), but not in what shape. This shape costs the person one word per decision.
- **Touches:** F8; UC4; story 2 step 3; Speed; gate method step 8 (the verdict).

### 3. A light path, chosen by rule, that keeps every mechanical check

- **Idea:** Three rigor levels: throwaway, lean, systematic. Lean keeps one person-review per concern but every mechanical trace and test check; its concerns map one-to-one onto the full steps, so a project can step up without rework.
- **Where:** `product/quackitect/method/rigor/{vibe,lean,systematic}/`, `rigor/_shared/implementation.md`; `spec/decisions/planning.md`.
- **In v1:** The rigor was picked per iteration and confirmed with the owner; a plausibility check pushed back on a mismatch. **Result: unclear, mostly unused.** Only 5 of 27 iterations ran lean, none ran vibe; even the cleanup iterations ran systematic (`iteration.md` of each). v1 still became slow (v2 design §1: "The agent is slow").
- **Fit: adapt.** R1 is our top risk, and we have only one heavy path. Take the lean shape (fewer person gates, all mechanical checks), but make SE pick the path from the size of the change, not ask for it each time, so the light path is the default it never was in v1.
- **Touches:** R1; Q2 (a one-file change lands in 5 minutes); UC3, UC4; the gate method ("a later iteration reviews only what changed").

### 4. Impact of a change: a computed cone that names its root

- **Idea:** When an input changes, everything downstream reads as suspect. A propagated suspect names the root that drags it; the person re-approves only roots, and the cone clears; `why` says what changed.
- **Where:** `spec/decisions/suspect-bless.md`, `state-model.md`; `spec/iterations/i0011_geronticide/M1-frame.md`, `M4-build.md` ("Suspect root"); `product/quackitect/method/prompts/engage.md` ("Bless only roots").
- **In v1:** **Result: worked, after two failures.** Before root naming, a propagated suspect looked like a direct one, and that cost 28 wasted approvals in i0010. v2 suspected a second flaw: old gate records joined the propagation, so the suspect set grew with project age (`v2:product/spec/bootstrap/se-v2-design.md`, "Suspected v1 bug").
- **Fit: adapt.** Our gate method says a later iteration reviews "only what changed since the last passed gate, and what that change touches", but nothing computes "touches". Compute the cone on demand from the F31 traces; never store it as state; let only live artifacts join it, never gate records.
- **Touches:** gate method (review rounds); F31; A5; Backlog "Filterable traces".

### 5. Retired words: when a mechanism dies, its names go on a list

- **Idea:** A config file lists dead terms, each with the reason; a lint flags them in guidance, templates and docs. Retiring a mechanism means a config line plus fixing the findings.
- **Where:** `product/quackitect/method/config/retired-vocabulary.json`; `spec/guides/guide-pruning.md` ("Pruning prose and rules"); the "consistency swept" step in `spec/iterations/i0022_engine_laws/M7-validation.md`.
- **In v1:** **Result: worked.** It was a success criterion of the pruning iteration and ran clean at i0022. The lesson behind it came later: in v4, 59 rules faced 4,627 counter-examples in the tree ("the tree teaches louder than the prompt", `v4:spec/design_input/prose-under-control.md`).
- **Fit: adopt.** Our overhaul (F25) switches things off but nothing stops old guidance from teaching the dead way. Cheap, mechanical, and it fights R2 directly.
- **Touches:** F25; R2; Q10; F32.

---

## The full list, by theme

### A. Process, gates and review

**A1. The light path** — see top idea 3.

**A2. Few person-gates, at real pause points**
- **Where:** `product/quackitect/project_types/default/guides/writing-killer-checks.md`; `spec/raid/raid-reviewer-habituation.md`, `raid-grant-rubberstamp.md`.
- **In v1:** At most nine "killer" checks per gate; they could be reworded but never tailored away. The risk entry cites a study: approvals rose 14.5 points while review comments fell 28%. **Result: unclear.** The scarcity bet was never measured; v3 later dropped killer checks for its state machine.
- **Fit: adapt.** Our "Passes when" lists are short today; add a cap on what the person must judge, and move everything mechanical out of the person's list. Drop the killer label (see Rejected).
- **Touches:** gate method step 8; "Passes when" lists; R2.

**A3. Risk-weighted, size-scaled review**
- **Where:** `product/quackitect/project_types/default/guides/milestone-review.md`.
- **In v1:** Deepest scrutiny first on the riskiest and most central items (many traces, past reversals, judgment verdicts); executed checks are trusted; "do not red-team a trivial gate". **Result: unclear**, no measure recorded.
- **Fit: adopt.** Our rounds 5 and 6 (red team, steelman) run at full size on every gate; scaling them to risk is a direct R1 lever.
- **Touches:** gate method rounds 5 and 6.

**A4. An inspection verdict names its referent**
- **Where:** `product/quackitect/project_types/default/guides/evidence-and-suspect.md`.
- **In v1:** Three verifier classes: executed (a run decides), grounded review (must point at file and line), judgment (taste). A compound check passes only when every part passes. **Result: worked** as a rule; it shaped every evidence document.
- **Fit: adapt.** Keep our four verification methods; add that an inspection or analysis verdict cites file and line, and that a list-type requirement passes only as a whole.
- **Touches:** gate method step 2 ("one line per criterion"); requirement record "Verification"; F16.

**A5. Expeditions: explore freely, promote narrowly**
- **Where:** `product/quackitect/method/prompts/refine.md`; `spec/decisions/adr-expedition-promotion-gate.md`, `refine-track.md`.
- **In v1:** A spike lives outside the repository with "unlimited reach, zero authority". A finding becomes real only when the owner promotes it into a design-input record; the proof needed scales with the cone it reopens. Inner churn moves nothing. **Result: worked**; v3 listed it among "ten laws worth adopting" (`v3:spec/version-planning.md`, Part 4).
- **Fit: adopt.** Our stories go from asking straight to building. A spike that cannot land without a promotion keeps exploration cheap and keeps unneeded code out.
- **Touches:** UC4 (a new variation); Lean output; F26 (landing).

**A6. A bugfix path**
- **Where:** `product/quackitect/method/prompts/engage.md` ("bugfix").
- **In v1:** Reproduce first; guard the class of bug, not the instance, with one test that covers the unit and the end-to-end route; the test verifies the existing requirement the bug broke, so a bug rarely needs a new requirement; re-run the original repro. **Result: worked** as a rule; no counter-evidence.
- **Fit: adopt.** We have no bugfix use case. This one is short and fits F27.
- **Touches:** UC4 (variation) or a new use case; F27; Lean output (no new requirement per bug).

**A7. Discover once, fix in a batch, confirm once**
- **Where:** `product/quackitect/method/rigor/_shared/implementation.md`; `spec/decisions/adr-fail-at-end.md`; `spec/iterations/i0022_engine_laws/M1-frame.md`.
- **In v1:** The full run collects every failure; all are fixed in one pass; one confirmation run follows. **Result: failed as prose, worked as a refusal.** The law existed, yet i0021 logged 72 self-test calls, 35 of them failing; i0022 made the engine refuse a full run outside a gate. v3 kept the law but its stored verdict cut the failure list short.
- **Fit: adopt.** Our release run (F15) reports open findings; add that the stored result keeps the complete list, and that the fix loop is one pass, not one run per finding.
- **Touches:** F15; F29; R1.

**A8. A build step must earn its checkpoint**
- **Where:** `product/quackitect/method/prompts/engage.md` ("Entering M6").
- **In v1:** Split work by unit of durable progress: one design region, one test hook or one behaviour. Files written together and checked together are one step. **Result: unclear.**
- **Fit: adapt.** F5 records state "at the end of every step"; this defines what a step is, so the records stay few.
- **Touches:** F5; C4.

**A9. Plans state real dependencies only, and what defers if time runs out**
- **Where:** `product/quackitect/method/templates/M6-build-plan.md`; `spec/raid/raid-scope-deadline.md`.
- **In v1:** "Order is not dependency": a dependency is a real producer-consumer link, never display order. Each plan names a "relief valve" that defers stage tails to a later version. **Result: worked**; v3 adopted the first; the valve was never needed.
- **Fit: adapt.** For Part II planning steps.
- **Touches:** Backlog "SIPOC for the process"; R1.

**A10. Decide with the strongest rival as the baseline**
- **Where:** `product/quackitect/method/templates/M3-candidates.md`, `M4-decision.md`; `product/quackitect/method/map/pugh-matrix.md`, `reverse-argumentation.md`.
- **In v1:** One card per open axis; settled axes are named with what settled them and never reopened. Pugh run against the strongest viable rival; flip the weights; find the first plausible change that makes the winner lose and record it as a tripwire. **Result: worked**; SE already carries the Pugh rule (`SE:docs/harvest-2026-11.md`, "Already in SE").
- **Fit: adapt** for Part II design decisions; the "settled axes are never reopened" line is new for us.
- **Touches:** gate method round 6 (steelman); Part II.

**A11. Architecture is approved as a model before the build fills it**
- **Where:** `product/quackitect/project_types/default/guides/milestone-review.md` ("The M4 gate is a DIAGRAM review").
- **In v1:** Elements are allocated in a model first; the build fills them and invents no element the model did not sanction; a lint checks it. **Result: unclear**; the onion render around it took several iterations.
- **Fit: adapt.** F31 already traces regions to design elements; the reverse check (no region without an approved element) is the same trace read the other way.
- **Touches:** F31; Lean output; Part II.

**A12. Already ours**, one line each:
- Override with dissent recorded, never a clean pass (`milestone-review.md`): we have "pass with open points".
- Cold reader with zero project knowledge (`milestone-review.md`, "The stranger's read"): we have goldfish rounds.
- Backward-cumulative verification, every earlier test re-run (`engage.md`): F15 runs the full suite at release.

### B. Ledger, state and change impact

**B1. Change impact cone with root naming** — see top idea 4.

**B2. State is derived from evidence, never stored**
- **Where:** `spec/decisions/state-model.md`; `product/quackitect/method/prompts/review.md` ("report").
- **In v1:** A fresh session recomputes "where am I" from the files; two renders of the same state are byte-identical. **Result: worked**; v2 and v3 kept it.
- **Fit: adopt** as a design rule for F5 to F7: record facts, compute status.
- **Touches:** F5, F6, F7; UC3.

**B3. A verdict goes stale when its evidence changes**
- **Where:** `spec/decisions/adr-evidence-hash.md`; `spec/iterations/i0011_geronticide/M4-build.md` ("Evidence hashed").
- **In v1:** The gate folds its evidence document's hash; editing blessed evidence turns the gate suspect; whitespace changes move nothing. **Result: worked.**
- **Fit: adapt.** A gate verdict, or a person's decision, should name the version of what was reviewed, so a later edit is visible.
- **Touches:** gate method step 8; F16; Q9.

**B4. Cache test results by content, not by time or version number**
- **Where:** `spec/decisions/adr-verdict-cache.md`, `adr-build-identity.md`, `adr-standalone-suite.md`; `v3:spec/version-planning.md` ("Hashing — a ladder").
- **In v1:** A result is keyed by the input hash plus the hash of the running binary, not a version constant ("a forgotten bump would serve stale verdicts"). Tests may opt out of the cache (`suite: never-cached`). v1 dropped file times after a fresh clone made the engine rebuild itself backward. **Result: worked**; v3 added "hash a canonical form, not raw bytes".
- **Fit: adopt** inside the test tool.
- **Touches:** F27; F29; Backlog "Test tool layering".

**B5. Who filled and who decided are separate fields**
- **Where:** `spec/decisions/fill-adjudicate.md`; `product/quackitect/method/prompts/contract.md` (rule 3).
- **In v1:** Each check records `filled_by` and `adjudicated_by`; the actor is stamped by channel, not by the agent's claim. **Result: worked**; v2 loosened it so the decider is a named role, delegable per run.
- **Fit: adapt.** F8 and F11 record decisions and switch-offs; record the decider with each, so the autonomy slider can later move without a rewrite.
- **Touches:** F8; F11; "Later, and must slot in: Autonomy".

**B6. Unattended runs under a scoped, expiring grant**
- **Where:** `spec/decisions/adr-grant-ledger-events.md`; `spec/iterations/i0022_engine_laws/M7-validation.md`.
- **In v1:** The owner opened a grant with a scope and an expiry; the agent walked overnight and approved under it; each approval carried the grant stamp; the morning review listed all of them for confirmation. **Result: worked once** (15 approvals collected and confirmed); rubber-stamping was the named risk.
- **Fit: adapt, later.** This is a concrete form for our autonomy slider. Record the design now so it slots in.
- **Touches:** "Later, and must slot in: Autonomy"; B5.

**B7. No exemption without a decision**
- **Where:** `spec/iterations/i0011_geronticide/M1-frame.md`; `spec/decisions/adr-grandfathers-historical.md`.
- **In v1:** Silent "grandfathered" exemptions piled up; i0011 forced each to cite a decision; a bare `exempt` was not honoured; a lint failed on a marker without a resolvable reason. **Result: worked**, after the pile-up failed.
- **Fit: adopt.** Our switch-off (F11) already records who and when; add that a switch-off without a reason is itself a finding, and that the overhaul lists them.
- **Touches:** F11; F25; Q9; R2.

### C. Templates, schemas and records

**C1. Prefilled fields with provenance** — see top idea 1.

**C2. Two field tiers, and TBD that is counted**
- **Where:** `product/quackitect/method/config/schemas/*.json` (`tier_*: core | deferrable`, `default_*`); `product/quackitect/method/templates/items/requirement.md` ("TBD is a legal value").
- **In v1:** Core fields must be filled at once; deferrable fields take a default. TBD is legal, counted, and none may survive the detail gate. **Result: worked** as a schema; but many RAID entries kept defaults for good (`mitigation: TODO`, `probability: 0.5`).
- **Fit: adopt**, with one fix: a default that reaches a gate counts as a TBD.
- **Touches:** Backlog "Templates as tools"; I2.

**C3. Each template section says why it exists**
- **Where:** `spec/man-motivation.md`, `spec/man-project.md` (the `<!-- fill [mandatory|judgment] Contents / Motivation / Form / Sources -->` comments).
- **In v1:** Every chapter section carried what goes in, why the section exists, its form and its sources, and whether it is mandatory or a judgment call. **Result: worked**; the book was written from these.
- **Fit: adopt.** The "Motivation" line is exactly the argument our Pruning run asks each step to make; writing it into the template makes the pruning run a read, not a debate.
- **Touches:** Backlog "Pruning run"; Methods "Bootstrapping: templates later".

**C4. Templates carry their maturity**
- **Where:** `product/quackitect/method/templates/README.md`.
- **In v1:** "The M3 and M4 card shapes are field-tested; the other six are AI-drafted and awaiting owner correction at first use." **Result: unclear.**
- **Fit: adopt.** A template marked as drafted makes its first use a correction round, by plan.
- **Touches:** Backlog "Templates as tools"; our "Guess:" lines.

**C5. Fixes land in the template first, and flow both ways**
- **Where:** `product/quackitect/method/templates/README.md`; `spec/decisions/adr-template-first.md`; `product/quackitect/method/prompts/note.md` ("Owner feedback carries a second question").
- **In v1:** A fix lands in the template and the instance re-derives; straying from a template is allowed but questioned at review with its reason; "doing something often earns a template"; owner feedback asks for the general pattern. **Result: worked**; v3 adopted it.
- **Fit: adopt.** F8 says a correction holds in later sessions; this says where it goes.
- **Touches:** F8; Backlog "Templates as tools", "Self-improvement loop".

**C6. Read the template at use time, never a copy**
- **Where:** `spec/raid/raid-seeding-drift.md`; `spec/decisions/adr-seed-from-rigor-source.md`, `adr-m3zsxta.md` (no embedded data).
- **In v1:** The engine embedded no templates or guidance; it read them from the live layer. **Result: worked**; v3 adopted it ("an embedded copy freezes at compile time").
- **Fit: adopt.** The Go host must not `go:embed` guidance or templates; packages provide them live.
- **Touches:** Modularity proposal (SE host, packages).

**C7. RAID entries with mitigation, owner, status and probe status**
- **Where:** `product/quackitect/method/templates/items/raid.md`; `product/quackitect/method/templates/M2-inputs.md` ("each with probe status: PROBED how / PROBE OWED where").
- **In v1:** Each entry had a mitigation in avoid-then-detect-then-limit order, an owning role, and a status (open, accepted, closed). Assumptions carried whether they were probed. **Result: worked** for structure; values often stayed defaults.
- **Fit: adapt.** Our register has no mitigation, owner or status. Add them, and add "probe owed" to assumptions (A3, A6 are probes owed). Keep our 1-to-5 scales (see Rejected).
- **Touches:** RAID register; Methods "RAID register".

**C8. Decisions are born made and change only by being superseded**
- **Where:** `spec/decisions/adr-decision-model-v2.md`, `adr-veto-status-lifecycle.md`; `product/quackitect/method/templates/items/decision.md`.
- **In v1:** No proposed/accepted/deprecated status; a decision is never edited; a new one supersedes it. Weights are fixed before options are scored; "?" is a legal verdict. **Result: worked.**
- **Fit: adopt** for DEC entries and design decisions.
- **Touches:** RAID register (DEC1); F8.

**C9. Stakeholder classes per project type, each covered or marked N/A**
- **Where:** `product/quackitect/project_types/default/type.md`, `default/software/type.md`, `classes/*.md`; `product/quackitect/method/templates/M2-inputs.md` ("Stakeholder coverage").
- **In v1:** Every project serves an always-on set: acquirer, user, newcomer, communicator, assessor, project owner, and the agent. Software adds developer-maintainer, operator, integrator, tester. Each class gets a serving row or a recorded N/A. **Result: worked** as a checklist; a cold run once mistook the classes folder for a project type (i0020).
- **Fit: adopt.** Our chapter 2 names one stakeholder, and the Backlog adds a second. A class checklist with N/A makes the gap visible; "the agent as a stakeholder" fits SE well.
- **Touches:** chapter 2 context; Backlog "Developer stakeholder".

**C10. Project types add phases and classes**
- **Where:** `product/quackitect/project_types/default/type.md` and its subtypes; `spec/decisions/guidance.md`.
- **In v1:** A type cascade (default, then software, cyber-physical, manufactured good) added phases, disciplines and stakeholder classes. **Result: failed to prove itself**: "v1's problem with types was that it never really used them" (`v3:spec/version-planning.md`, "Types").
- **Fit: adapt.** Do it through packages: a "software" or "CAD" package provides its phases, classes and guidance. No separate type axis.
- **Touches:** Modularity proposal; applicability matrix (phases).

**C11. Already ours:** engine-owned skeletons (`adr-deterministic-mint.md`) are in "Templates as tools"; quality requirements with measures (`items/requirement.md`, six-part scenario) are covered by our pass values; switch-off as a recorded waiver (`items/decision.md`) is F11.

### D. Asking the person

**D1. Proposed, lettered questions** — see top idea 2.

**D2. A deferred topic is requirement input**
- **Where:** `product/quackitect/method/prompts/engage.md` ("An owner 'later' is M2 input").
- **In v1:** When the owner says "later", the agent records a question at once and puts it before the requirements gate. **Result: worked** as a rule; it came from a late answer that cost rework.
- **Fit: adopt.**
- **Touches:** F8; gate 3 ("Passes when").

**D3. Research is shown, with links, before a verdict**
- **Where:** `product/quackitect/method/prompts/engage.md` ("Research evidence is SHOWN").
- **In v1:** A fill that rests on research shows its findings with source links in chat or on the hand-off card before approval. **Result: worked** as a rule.
- **Fit: adopt.**
- **Touches:** Methods "Prior art before solutions"; gate method round 3.

**D4. A referenced file is part of the requirement**
- **Where:** `product/quackitect/method/prompts/engage.md` ("A referenced artifact IS the requirement's content").
- **In v1:** When a requirement points at a drawing or file, the agent reads that file, never a second-hand description. **Result: worked**; it came from a diagram reworked twice.
- **Fit: adopt** as one line of guidance.
- **Touches:** F8; IF3.

**D5. A boot verdict: green, yellow or blocked**
- **Where:** `product/quackitect/method/prompts/onboard.md`; `spec/iterations/i0027_book_feedback/req-boot-sequence.md`.
- **In v1:** One command prints the boot checklist and a verdict. A red board is yellow, not blocked, if the next step can be named; blocked names the one blocker. **Result: worked**, after earlier sessions chased red rows during boot.
- **Fit: adopt.** It gives F2 and F6 a fixed, short shape and keeps boot from turning into repair.
- **Touches:** F2; F6; UC1, UC2 failures; Q5.

**D6. One hand-off page per gate**
- **Where:** `spec/decisions/adr-handoff-html.md`, `adr-pager-handoff.md`.
- **In v1:** One page shows the gate's cone as prefilled rows with the yes/no on the page; several approvals may share one page, but each is recorded alone and a split answer stays possible. **Result: worked**; v3 adopted "merge the hand-off, never the records".
- **Fit: adapt.** Our gate verdict (step 8) has no fixed presentation; a short gate card in chat or Obsidian is enough. Drop the phone lane (see Rejected).
- **Touches:** gate method step 8; UC7.

### E. Notes, backlog, retro and pruning

**E1. A capture lane for strays**
- **Where:** `product/quackitect/method/prompts/note.md`; `spec/decisions/notes-pipeline.md`; contract rule 4 in `product/quackitect/method/prompts/contract.md`.
- **In v1:** One command writes one note; the origin is asked, never inferred; at most one batched question; "a note is never a check". The agent keeps walking. **Result: worked**: "nine notes captured without leaving a check" in one night (`i0022/M7-validation.md`).
- **Fit: adopt.** Our design has no way to park an idea mid-step; the agent either chases it or loses it.
- **Touches:** UC4 (variation); Backlog page; Lean output.

**E2. Triage to four homes, and rejections that stick**
- **Where:** `product/quackitect/method/prompts/triage.md`.
- **In v1:** Each note goes to this iteration (rare), the backlog with a "ready when …" line, the method (harvest into a template), or the archive with its reason, "so it is never re-litigated". Inbox zero. **Result: worked**; i0025 drained the inbox to zero.
- **Fit: adopt.** Our Backlog items have no "ready when" and rejected ideas have no home.
- **Touches:** Backlog page; F22.

**E3. Notes live on the main branch**
- **Where:** `spec/decisions/versioning.md`.
- **In v1:** The backlog lives above iterations, so notes survive a discarded experiment. **Result: worked.**
- **Fit: adapt.** Notes captured on a work branch must reach the default branch even when the branch is dropped.
- **Touches:** F5; F22 (removes leftover branches).

**E4. The retro scores the last retro's changes**
- **Where:** `product/quackitect/method/prompts/review.md` ("retro", step 3).
- **In v1:** Tally the previous retro's improvements, promote the wins, dismiss the duds with a reason so they are not proposed again. Weigh at least one quality signal, never cost alone. **Result: unclear**; later systems repeated the lesson ("an improvement nobody scored is a guess", `v4:spec/guidance/methods/retro.md`).
- **Fit: adopt.** F22 looks at time and repeats but not at whether earlier fixes worked.
- **Touches:** F22; F23; Backlog "Self-improvement loop".

**E5. Pruning as a kind of iteration, with a baseline and a target**
- **Where:** `spec/guides/guide-pruning.md`; `spec/iterations/i0017_pruning/M1-frame.md`.
- **In v1:** Frame it with a number and a target; prune by deterministic migrations, never hand edits; compact shipped iterations into one archive file. **Result: worked**: about 1,000 requirements clustered, 699 files became 78, all recorded hashes held.
- **Fit: adapt.** Our Pruning run and overhaul (F25) have no baseline or target; add both.
- **Touches:** Backlog "Pruning run"; F25.

**E6. Ask whether anyone ever consulted it**
- **Where:** `spec/decisions/adr-iuwwmaa.md`; `spec/iterations/i0017_pruning/M1-frame.md`.
- **In v1:** Three metrics were deleted after both the owner and the agent testified they never consulted them in ten iterations. **Result: worked.**
- **Fit: adopt** as the overhaul's first question for every measure, report and rule.
- **Touches:** F25; Methods "A measure needs a case"; R2.

**E7. A consistency sweep when behaviour changes**
- **Where:** "Consistency swept" in `spec/iterations/i0021_field_ux/M7-validation.md` and `i0022_engine_laws/M7-validation.md`.
- **In v1:** Every doc that taught the old behaviour was found and rewritten in the same iteration. **Result: worked**; the sweep found stale prompts each time.
- **Fit: adopt**, paired with top idea 5.
- **Touches:** F25; F32; gate preparation.

**E8. Retired words** — see top idea 5.

### F. Guidance, layers and delegation

**F1. Override by file path, and a `resolve` that names the winner**
- **Where:** `product/quackitect/project_types/default/guides/vehicles-and-overlays.md`; `product/engine-go/resolver.go`; the `resolve` case in `product/engine-go/cli.go`.
- **In v1:** Resources resolve most-specific first: the workspace's local overlay, then the vehicle's committed overlay, then the read-only engine. Drop a file at the same relative path to override it; `quack resolve <path>` prints the winning file. **Result: worked, but layers piled up**: i0011 had to retire two legacy lanes (`.quack/overlay`, `engine.local`); v3's "vehicle overlay" iteration was seeded and never shipped.
- **Fit: adapt.** Our Modularity proposal resolves contracts by your priority order, but guidance, templates and skills are files, not contracts. Use the same order for files: the first package in your order that has the path wins; `se packages why` takes a path too. Keep the layer count fixed: the order you write, nothing else.
- **Touches:** Modularity proposal ("Choose", "Resolve", `se packages why`); Q10.

**F2. A guide catalog that loads bodies on demand**
- **Where:** `spec/decisions/guidance.md`; guide frontmatter (`scope: always`, `statement:`) in `product/quackitect/project_types/default/guides/*.md`.
- **In v1:** A one-line catalog of guides loads; a body loads by trigger: always, by type, by rigor, browse, or recommended by a check. **Result: unclear**; v2's verdict was that the agent still loaded whole method files and should get the slice pushed ("push, not search").
- **Fit: adapt.** Skills already load this way. Take the trigger kinds as package metadata, and push the step's slice with the "next step" answer.
- **Touches:** F8; UC3; Modularity ("provides: guidance").

**F3. Rules split into data, shapes and code**
- **Where:** `spec/decisions/adr-rules-as-config.md`; `product/quackitect/method/config/`.
- **In v1:** Data (word lists, vocabularies) in config files; shapes in templates; logic in code. **Result: worked.**
- **Fit: adopt.** Removing a word list is then a config change, not a code change.
- **Touches:** Q10; Modularity ("monitor rules, hook rules").

**F4. No rule keyed on a local circumstance**
- **Where:** `AGENTS.md` ("No local shortcut rules").
- **In v1:** Behaviour may key only on durable metadata, never on an iteration id, check id, file name or a today-only case; a local exception goes first into the design input. **Result: unclear**; the rule existed because such shortcuts had appeared.
- **Fit: adopt** as a review rule for every new guardrail.
- **Touches:** R2; Q10; F25.

**F5. Roles that another framework can fill**
- **Where:** `product/quackitect/method/roles/README.md`.
- **In v1:** Test designer, implementer and tester are roles with a file interface; each binds to inline, sub-agent or an outside tool such as Spec Kit, which must emit the design markers. **Result: unclear**; only inline was used.
- **Fit: adapt.** Our scope says the output stage can host another framework; this gives the hand-off contract: files in, files with region markers out.
- **Touches:** Scope; F31; C1, C2.

**F6. A weaker model gets only bounded steps**
- **Where:** `product/quackitect/method/prompts/engage.md` ("Weak-model delegation").
- **In v1:** A weaker model may take only a bounded substep with a named artifact and a mechanical check; never a review, a plan, an architecture decision or an evidence judgment. **Result: unclear.**
- **Fit: adopt.** It gives C1 and C2 a rule for cheap workers.
- **Touches:** C1, C2; A1 ("weaker models still struggle"); Speed.

**F7. Already ours:** the learning ladder instance → prompt → tool (`AGENTS.md`) is our tool ladder in the Self-improvement loop; short sub-agent briefs with a pointer to one role charter (`roles/README.md`) fit C1; harness pointer files that all route to one source (`CLAUDE.md`, `.github/copilot-instructions.md`) are covered by the generated plugin.

### G. Tools, guardrails and speed

**G1. All-or-nothing edits and a rename that follows every reference**
- **Where:** `spec/decisions/adr-io-lane-default.md`; `spec/iterations/i0027_book_feedback/req-quack-mv.md`, `req-apply-undo.md`; `AGENTS.md` (`quack apply`, `quack mv`).
- **In v1:** `apply` took a manifest of byte-exact replacements, dry-ran first, applied all or nothing, and kept an undo journal. `mv` renamed a record and every reference to it: file name, links, ids, edges and code markers. **Result: worked**; PowerShell round-trips had corrupted UTF-8 three times before.
- **Fit: adopt `mv`; adapt `apply`.** A rename tool keeps IF3's links whole. Native edit tools are fine for single edits.
- **Touches:** IF3; Tools; F33.

**G2. Status must be cheap, and waits poll files**
- **Where:** `AGENTS.md` ("Wait loops poll FILES, never status"); `v2:product/spec/bootstrap/se-v2-design.md` (`se.wait`).
- **In v1:** Every `status` call ran the uncached checks live; poll loops called it 2,355 times in i0024. **Result: failed**, then fixed by rule.
- **Fit: adopt.** "What do we do next?" (Q2: 30 seconds) and any status read must run no checks; the monitors (F10) write results, readers only read them.
- **Touches:** F10; Q2; UC3; R1.

**G3. Prose laws fail; refusals hold**
- **Where:** `spec/iterations/i0022_engine_laws/M1-frame.md`.
- **In v1:** Five drift incidents in three days while the laws lived in prompts; i0022 turned each enforceable law into an engine refusal that names the lawful route. **Result: worked.**
- **Fit: already ours** (F28, F29, Q5); the v1 data is evidence for them.
- **Touches:** F28; Q5.

**G4. Help never has side effects; unknown input is refused, not reinterpreted**
- **Where:** `product/quackitect/project_types/default/guides/cli-help.md`.
- **In v1:** `-h`, `--help`, `-?` print usage and exit; a bare or unknown call never writes. Origin: a help flag parsed as an id ran a side-effecting command. **Result: worked.**
- **Fit: adopt** for every SE command; it fits F33 (correct only when there is no doubt).
- **Touches:** F33; Q5; Modularity (gateway CLI).

**G5. Generated output may be stale; the reader regenerates**
- **Where:** `AGENTS.md` ("Static outputs may be stale; the consumer regenerates").
- **In v1:** No machinery keeps a render fresh on every change; render on demand or in watch mode. **Result: worked.**
- **Fit: adopt.** It keeps the generated matrix and the obs-html views from becoming background work.
- **Touches:** Backlog "Generated applicability matrix"; Modularity (obs, obs-html).

**G6. One data folder per workspace, deletable in one step**
- **Where:** `product/engine-go/data.go` (header comment); `spec/decisions/adr-no-quack-data-home.md`.
- **In v1:** Logs, caches, notes inbox and spikes live in one folder per workspace outside the repository; the repository carries no cache; "the amnesia test is a single rm -rf". **Result: worked.**
- **Fit: adopt.** It makes F17 (uninstall) and Q16 (touch nothing else) testable.
- **Touches:** F17; Q16; Modularity (workspace per session).

**G7. A long-lived server serves stale reads**
- **Where:** `spec/raid/raid-stale-child-memo.md`.
- **In v1:** The resident MCP child kept cached results after a spec change; seen twice; it was the highest-rated entry in v1's register (0.7). v3 hit the same class. **Result: failed**, twice.
- **Fit: adopt as a RAID entry** for our one host per machine.
- **Touches:** RAID register; Modularity ("Host, one per machine").

**G8. A tiny project walked end to end, timed**
- **Where:** `spec/ifus/ifu0002-pong.md`.
- **In v1:** From an empty folder to a shipped Pong game in a measured 4:46. **Result: worked as a demo**, but the published timeline dropped friction that had been fixed (the full run took 10:24).
- **Fit: adapt.** A small, fixed smoke project for every release, timed in full.
- **Touches:** Backlog "Example project"; I1; Q1, Q2.

**G9. Already ours:** guards in one dispatch pass (`adr-guard-dispatch-layer.md`) is our hook adapter; every refusal names the lawful route (`raid-over-blocking.md`) is Q5; long runs report progress (`responsiveness.md`) is Q15; the battery only at the gate is F29; the call log aggregate for the retro (`adr-call-log.md`) is F21.

### H. Prose and documents

**H1. Derived sections are queries, not prose**
- **Where:** `spec/decisions/adr-derived-prose.md`; `spec/queries/*.base` (25 Obsidian Bases views).
- **In v1:** Any mechanically derivable section renders from a query over record frontmatter; agent-drafted section prose was rejected because it drifts. **Result: worked** in Obsidian and in the book.
- **Fit: adopt.** Obsidian Bases over frontmatter is the cheapest form of our filterable traces and generated matrix, and it stays IF3-compatible.
- **Touches:** Backlog "Generated applicability matrix", "Filterable traces"; Methods "One point of truth"; IF3.

**H2. Mark how much of a block the AI wrote**
- **Where:** `spec/decisions/adr-provenance-involvement.md`; the `<!-- ai:3 -->` marks in `spec/man-*.md`.
- **In v1:** Each block carries 1 to 3 for AI involvement, never for trust; the AI raises it on a core edit, and only a person lowers it. **Result: unclear**; v3 deferred it and noted that EU law requires marking AI text.
- **Fit: adapt.** A per-block mark could replace our free-text "Guess: … correct them" lines and stays invisible in Obsidian.
- **Touches:** IF3; F8 (corrections); our "Guess:" lines.

**H3. The sycophancy guard**
- **Where:** `product/brand/voice.md` ("The sycophancy guard").
- **In v1:** State what the other side does better first; never dress a trade-off as a win; a validation-shaped question gets the falsifying question offered back. **Result: worked**; SE's November harvest took it.
- **Fit: adopt** for review rounds 5 and 6 and for the prior-art step.
- **Touches:** gate method rounds 5, 6; Methods "Existing solutions are alternatives".

**H4. Three items joined by commas are a list**
- **Where:** `spec/decisions/adr-ke46cra.md`; `product/quackitect/method/config/weasel-words.json`.
- **In v1:** The prose lint counted items on any separator; three or more joined items is an unrendered list. Vague words lived in a config list. **Result: worked**, though the voice lint found 564 to 566 old findings it first had to drain.
- **Fit: adopt** as a mechanical part of F32 and the Rendering rule.
- **Touches:** F32; Backlog "Rendering rule".

**H5. A new lint switches on only at zero debt**
- **Where:** `spec/decisions/adr-voice-ratchet.md`.
- **In v1:** The voice lint stayed advisory until the old findings were fixed, never exempted; then it failed the lint. **Result: worked**, slowly (i0024 and i0025 spent effort on the drain). v3 later chose "a new lint lands frozen".
- **Fit: adapt.** Pick one: drain first, or freeze the old findings; never let a new rule shout at the whole tree.
- **Touches:** F32; R2; F10 (severity).

**H6. Review criteria for instructions**
- **Where:** `review-82079:` frontmatter in `spec/ifus/ifu0002-pong.md`; `spec/references/ref-82079.md`.
- **In v1:** Each instruction deck was judged on completeness, correctness, conciseness, comprehensibility, minimalism, accessibility and target-group fit (IEC/IEEE 82079-1). **Result: unclear.**
- **Fit: adapt.** F32 covers form; add completeness, correctness and target-group fit for user-facing docs such as the README.
- **Touches:** F32; Q4.

**H7. Already ours:** each fact once, a reader named, no jargon in entry documents (`voice.md`) are in F32; "a choice that must survive edits gets a test or a lint, not a comment" (`voice.md`) matches our Guardrails stance.

---

## Rejected, and why

- **The contract recital and the attest challenge** (`product/quackitect/method/prompts/contract.md`, `spec/decisions/adr-attest-ritual.md`): the agent paraphrased the contract, then answered a word challenge for a session key with a command budget. It is ritual on every start, and field data showed a weak model with the full contract embedded still skipped the recital (`adr-pointer-entry-unveto.md`). Our F2 greeting already proves the guidance loaded, at no cost.
- **The golden root** (one hash over the whole spec): no locality; it says something moved, never what (`v3:spec/version-planning.md`). Git gives us the rest.
- **The phone lane** (ntfy asks and approvals, `spec/decisions/adr-ntfy-actions.md`): it brought four security risks of its own (forgery, lock-screen taps, stale notifications, relay retention, all in `spec/raid/`). Out of scope now; the autonomy slider (B6) covers being away.
- **Deleting the call log after each retro** (`adr-call-log.md`): v2 kept logs "with its measured loss" of the deleted data. Our F21 and F22 need the history.
- **A forward-only binary** (`adr-global-ratchet.md`): conflicts with F3, which must move to an older version after a bad update.
- **Killer checks as a label** (`fill-adjudicate.md`): v3 rejected them; the useful part is the cap on person-gates (A2).
- **Edges as separate files** (`spec/connections/`, `adr-connections-reified.md`): v3 rejected them; frontmatter and Obsidian links serve IF3 better.
- **Reader presets** (five reading paths over one book, `spec/man-preset-*.md`): v3: "not missed".
- **The HTML book with in-page comments, decks and the onion render** (`spec/book.html`, i0012, i0013, i0016, i0019, i0027): seven of 27 iterations went mainly into rendering (i0012 to i0014, i0016, i0019, i0026, i0027). Our IF3 Obsidian Markdown is the cheaper answer; a renderer can come later as a package.
- **Trust above speed** (`spec/man-motivation.md`: Trust > Durability > Speed, "trust wins"): v1 became slow, and our ruling is "no trade-off".
- **Scales from 0 to 1** (`items/raid.md`): most entries kept the default 0.5 and "TODO"; our 1-to-5 scales with defined bands say more.
- **Trimming the measured time** (`spec/ifus/ifu0002-pong.md`: 10:24 shown as 4:46): a benchmark (Q1, I1) shows the full time.
- **Dated "owner law" citations in prose**: v1 itself retired them as "provenance smear" (`retired-vocabulary.json`). Our Methods rule "no history" already says so.

## The person's verdicts (6 Dec)

- **Retired words:** adopt, generalized. A word block list feeds a linter; a listed word is a warning. The list needs no reason per entry.
- **Change impact as a computed set that names its root:** adopt. The system computes it on request; the agent does not argue it.
- **A light path that keeps every mechanical check:** adopt the principle. The paths come from a rigor matrix, as in the old systems; to be designed later.
- **Lettered questions with a proposed answer:** adopt, for every comparison of options, not only decisions. SE's blessing flow is the better model to start from.
- **Prefilled fields with their source recorded:** adopt. SE prefills every field and asks only where its confidence is low. The person chooses the depth: bless the whole, review the agent's proposals, or check every field.
- **Explore freely, promote narrowly:** adopt in a simple form: run an agent that is not SE, and let it report back.
- **Bugfix path:** covered by the rigor matrix.
- **Find all failures, fix them in one pass, confirm once:** adopt.
- **Status is computed, never stored:** adopt.
- **A verdict goes stale when its evidence changes:** adopt, while keeping the ripple small.
- **Test results cached by content:** adopt.
- **Review scaled to risk:** covered by the rigor matrix.
- **Override layers through the Modularity priority order, for files too:** parked; this is how it was imagined.
- **Rejected, confirmed:** trust above speed (did not work out); the golden root (not needed); the contract recital, the phone lane and deleting the call log (each answered a technical limit that no longer exists).
- **Rejected, overturned:** the HTML book. SE's documentation will be HTML.
