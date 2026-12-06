# Idea mining: quack v2

Source: branch `origin/v2` of `quackitect` (22 to 25 July, 133 commits, bootstrap B0 to B6 then iterations i1 to i12). Read with `git -C /home/user/mb-89/quackitect show origin/v2:<path>`.

Path shorthands:
- `design §N`: `product/spec/bootstrap/se-v2-design.md`, section N.
- `B-log`: `product/spec/bootstrap/B-log.md`.
- `ledger/<name>`: `product/spec/ledger/se/<name>.md` (the node's `statement` and `breaks_if_removed` fields carry the content).
- `i12:<path>`: tag `iter/i12-tool-surface` (the i12 record never reached the branch tip).
- `v3plan`: `e5bb0aaae:product/spec/v3-plan.md`, the v2 post-mortem.

Measured against: concept book chapters 1 to 3, the RAID register, the Backlog, the Modularity proposal and the Methods page (6 Dec), plus the two new value propositions (Modularity; Without an agent). v1 ideas and the person's verdicts on them (`quack-v1.md`) are not repeated. Where v2 changed a v1 idea, only the delta is given.

Verdicts: **adopt**, **adapt**, **reject**. "In v2" says how it went: worked, failed or unclear.

v2 in one paragraph: a TypeScript engine behind one MCP server, a ledger of Markdown nodes, a state machine drawn as an Obsidian canvas, gates blessed through channels the agent does not control. It lasted four days. Its own post-mortem: "enforcement without guidance regresses below convention"; enforcement landed in B0 to B6, guidance was planned for i13 and never shipped (`v3plan`, "Guidance over ledger"). Its last iteration, i12, is the most useful part: it reviewed itself and wrote down why its gates had gone green on broken work.

---

## The five most valuable ideas for us

### 1. A rule that no form collects is absent, not weak

- **Idea:** Every review round and every rule names the template field, monitor or test that collects it. Gate review rounds are required fields injected into every gate's form at one source, never written per gate.
- **Where:** `ledger/adr-rounds-are-injected-at-the-compiler`, `ledger/meth-review-rounds`, `ledger/meth-gate-review`; commit `cbd2b1de1`; `ledger/raid-mandatory-rounds-degrade-into-ceremony`.
- **In v2:** The gate method required verify, validate and red-team rounds from day one and said "the compiler will inject" them. Nothing did. "NOT ONE round had been filled in any gate of any iteration", and every gate went green, including one whose design broke its own requirement R3. After injection, eight fixture tests broke at once (the machine began refusing gates without rounds), and in the same rewalk three gates found what their authors had missed. Same pattern elsewhere: "the word 'reopen' appeared zero times in the engine while twelve ledger nodes specified it". **Result: failed for a month of process, then worked within one rewalk.** Follow-up risk, ruled: a red-team round that only agrees is ceremony; it must name the kill criterion and report what was found, and the retro counts red-team rounds that changed nothing.
- **Fit: adopt.** Our gate method has eight steps with "Fill:" lines, but they live on the Methods page, not in a form that refuses a gate without them. Put the rounds into one gate template that every gate uses. Add a lint: each rule in guidance names its collector, or is marked "by judgment". Add the retro count of red-team rounds that changed nothing.
- **Touches:** Methods (review steps 1 to 8, "Gate preparation"); Backlog "Templates as tools"; F22 (retro); R2.

### 2. A requirement is never weakened to fit a solution; tests are written against the register

- **Idea:** If a chosen solution cannot meet a requirement, the solution changes. The tell: a design note that explains why a requirement does not apply is a rewritten requirement and goes to the person. Tests are authored from the requirement register, never from the design in mind.
- **Where:** `ledger/law-requirements-are-never-weakened`; `ledger/adr-locate-and-read-are-separate` (the witnessed case); `ledger/meth-review-rounds` ("watch for asks that no check covered").
- **In v2:** i12 wrote R3 (a search match carries surrounding lines), chose a search tool that could not do it, then wrote an elegant ADR saying context belongs in a separate read. The tests followed the design, so "the suite went green with no context test in it at all". The owner's verdict on the slow day that followed: "you need context search … you didn't have it, and that's when you were slow today". The ADR was superseded (`ledger/adr-search-is-two-jobs`). **Result: failed, then ruled as law; the law itself is unmeasured.**
- **Fit: adopt.** F31 reports tests that trace to nothing, but not a requirement that no test verifies. Add that finding. Add the tell to the design guidance for Part II, and route such notes to the person as a decision, not as an ADR.
- **Touches:** F31; F27; Methods "Requirement record" (Verification); gate step 4 (goals and traces); Part II design decisions.

### 3. Decisions, laws and corrections must reach the step that needs them

- **Idea:** Each decision, law and correction carries a machine-readable `applies_to` (step ids, step kinds or tags). The next-step answer joins the matching ones in. The join is measured: guidance must stay shorter than the step's instruction; the rest travel as links.
- **Where:** `ledger/adr-applies-to-becomes-a-selector`; `ledger/raid-a-recorded-decision-did-not-reach-the-state-that-contradicted-it`; `ledger/raid-the-killer-story-that-could-not-be-demonstrated`; `ledger/raid-the-guidance-join-buries-the-instruction`; `i12:product/spec/iterations/i12-tool-surface/evidence/onboard_retro-1.json` (waste_leads); design §20c ("Meta-finding for emit.handover").
- **In v2:** Four failures of one shape. (a) A decision recorded two hours earlier was contradicted by the same agent in the same iteration; only a red-team probe caught it. (b) "Three owner rounds spent re-deriving what was already written down" in the design document. (c) Four laws minted in one afternoon could reach no packet, so the killer story "the law minted this afternoon" ended unfillable. (d) A 546 KB session compressed to a handover that lost the whole method discussion; the owner noticed from memory. The join was designed (hash-bearing links, the agent declares which hashes it holds) but never built. **Result: the failure is well measured; the fix is unbuilt.**
- **Fit: adopt.** This is the v2 delta to v1's "push the step's slice" (v1 F2). F8 says a correction "holds in every later session" but nothing carries it there. Corrections land in templates (v1 C5); decisions and laws need the selector. Add the size cap as a measure. Add a coverage check to any handover or summary: list the session's topics and mark each covered, dropped on purpose or dropped by accident.
- **Touches:** F8; UC4 ("you correct SE"); F5, F6 (state between sessions); Modularity ("provides: guidance"); R2 (rule bloat).

### 4. A returned form is bound to the state it was rendered from, and only SE says it landed

- **Idea:** A form handed to a person carries a hash of the state it shows. The answer comes back as selections plus that hash. SE turns the selections into the change itself, applies it only if the base still matches, and otherwise shows what moved. The form never shows "done"; only SE's receipt does. No free-text path inside the structured answer: if ticking boxes is not enough, the person rediscusses.
- **Where:** design §7 ("The diff hash is the grant", "Bless with changes"), §8 ("CAS and the diff hash are one mechanism"), §11 (copy-as-answer from an artifact page), §20 ("Evidence forms as the next work packet": one form machinery for the agent's fill and the person's adjudication); `ledger/raid-hosted-page-claims-a-bless-it-did-not-land`; `ledger/adr-verify-before-announce`; `product/deliverable/engine/brief.ts`.
- **In v2:** The hash grant worked: a mid-air collision "dies at the write with a one-turn-recoverable rejection" (B-log B2); a console bless and a phone bless both landed hash-bound with their channel (B-log B5; commit `e95d99c01`). The page failed in the way this idea guards against: it said "Blessed. You can close this page." on a relay 200 while the engine had bound nothing, whenever the gate was decided elsewhere first. Bless-with-changes was designed, never built. **Result: binding worked; the page's own success claim was a shipped defect.**
- **Fit: adopt.** This is the missing return path for our "Without an agent" value proposition: templates render to HTML forms that people fill in and return. The answer file carries the base hash; SE validates it like any tool input (F33, Q5). Record per answer whether the proposal was taken as offered or changed; that rate measures proposal quality (v2's "default-accuracy" retro metric).
- **Touches:** value proposition "Without an agent"; Backlog "Templates as tools"; F11, F16 (the person's own confirmations); v1 ideas 1 and 2 (prefill, proposed answers).

### 5. Ask for the missing tool, and never hide a workaround

- **Idea:** When no tool fits, the agent first calls a help command with its intent. A miss is logged as demand. A workaround is then legal, but it must leave a note naming the missing tool.
- **Where:** design §5 (`se.help`), §15 ("Every ad-hoc script the agent writes is a missing SE tool"); `ledger/law-workaround-then-record-the-gap`; `ledger/raid-se-run-bypasses-the-lane`; `i12:…/onboard_retro-1.json` (call_log_mined, waste_leads).
- **In v2:** 17 misses over three days. Every missed category was built within days (a run lane, a note lane, `git restore --staged`, canvas edits), except one: reading and searching, missed six times over three days. That gap then caused the slow day of i12 and three hand-rolled scripts, each traceable to one named missing tool. Measured alongside: the most-used product tool (645 calls) could do one edit per call and failed most often (28). **Result: worked as a demand signal; one demand was left unserved and it cost the most.**
- **Fit: adopt.** F23 proposes tools only from repeated steps in the logs; that finds demand late. A help call with stated intent finds it at the first miss. F28 warns when a known tool is skipped, but nothing covers tools that do not exist yet. The retro ranks misses and tools by calls times failures.
- **Touches:** F23, F28; UC9; value proposition Tools; Backlog "Self-improvement loop"; R3 (agents get around blocks: a recorded workaround is not an evasion).

---

## The rest, by theme

### A. Gates, review and decisions

**A1. Inherit, don't redraft (delta to "a later iteration reviews only what changed")**
- **Where:** `ledger/req-state-inherit`; "INHERIT where the frame is unchanged" in `ledger/machine-systematic-frame-delta`; i4 evidence `03-draft_vision.json` ("INHERIT [[vision]] … unchanged").
- **In v2:** When a step targets a product artifact that already exists, the work is "check sufficiency, then amend"; the evidence is a pointer plus the delta, or "unchanged". **Result: worked**; i4 and i5 inherited the vision and framed only the delta.
- **Fit: adopt.** Our gate method narrows review to the change but not the work. Each step gains an inherit answer.
- **Touches:** Methods (review rounds, "a later iteration…"); F7, F8.

**A2. Refine mode: design reuse shrinks design input, never delivery (delta to the light path)**
- **Where:** `ledger/decision-refine-mode`; `ledger/req-lean-strike`; design §12 (policies as strike lists, the irreducible floor).
- **In v2:** An iteration that realizes an already-ruled design skips most design-input steps; any new decision still takes its gate. The light path is a strike list over the full machine, so a diff shows exactly which gates were skipped. **Result: unclear**; ruled after i8 and i8b paid the full design cost twice, rarely walked.
- **Fit: adapt** into the rigor matrix the person asked for: "design reuse" is one row; strike lists make skipped gates visible for free.
- **Touches:** rigor matrix (v1 idea 3, to be designed); R1; Q9 (what was switched off).

**A3. A reopen supersedes, never deletes, and says its size first (delta to the computed cone)**
- **Where:** `ledger/adr-reopen-supersedes-and-rearms`; `ledger/raid-reopen-can-erase-work-by-cone`.
- **In v2:** Reopening an early state superseded 30 fills across a 46-state cone in one call. Superseded evidence stayed and was used: a gate read a superseded frame to recover the register it judged. Two engine deadlocks were found only by using reopen. **Result: worked, after two defects.**
- **Fit: adopt.** When a passed gate reopens, mark old verdicts superseded; report the cone size before a wide reopen.
- **Touches:** Methods (verdict, step 8); v1 idea 4 (computed cone).

**A4. A decision criterion names an observable**
- **Where:** `ledger/raid-a-criterion-ran-at-full-weight-with-no-definition`; `ledger/decision-one-click-means-runme-on-three-platforms`.
- **In v2:** "One-click installability" decided an architecture at top weight for two milestones without a definition. Asked, the owner closed it in one answer: three named platforms, exotic distributions out. **Result: failed, then fixed by asking.** Second lesson: a flip that turns on the person's intent outweighs one that turns on a measurement; ask before walking on.
- **Fit: adopt** for Part II decisions: a criterion's definition must be a condition a candidate can meet or miss.
- **Touches:** Part II (decisions); Methods "Requirement template" (vague words); v1 A10.

**A5. Absolute scores beside the ranking, from someone who did not build**
- **Where:** `ledger/req-score-absolute`; `ledger/meth-scoring-anchors`.
- **In v2:** After each evaluation, a research agent, never the builder, scores each criterion 0 to 5 against fixed anchors; the brief shows it beside the relative ranking. Owner reason: "the best of three terrible candidates ships invisibly". **Result: unclear**; ruled at the i4 retro with a calibration round planned.
- **Fit: adapt** for Part II, as a goldfish task.
- **Touches:** Part II; Methods (goldfish, steelman).

**A6. Show the served story above every decision**
- **Where:** design §8f ("The intent spine"), §19 item 8.
- **In v2:** Every item links up to the story it serves; the gate brief shows that story above the decision, so the person rereads their own intent at each verdict. **Result: unclear**; ruled, partly rendered.
- **Fit: adopt.** Cheap with F31 traces and the "From" field.
- **Touches:** gate step 8; v1 idea 2 (lettered questions); F31.

**A7. Stories double as the validation container**
- **Where:** `ledger/meth-validation-container`, `ledger/meth-story-slideshow`; `ledger/machine-systematic-fill-story-evidence`.
- **In v2:** Each story step has an evidence side filled from the shipped system at validation; an unfillable step is a finding. **Result: worked**: i5 and i8 filled all their stories from the shipped lane; i12 honestly ended with one story unfillable.
- **Fit: adopt.** Add an evidence column to our "You do | SE does" tables, filled at release.
- **Touches:** chapter 2 stories; UC7; F15.

**A8. Split the next work into mechanical and judgment parts**
- **Where:** `ledger/guidance-retro-independence`.
- **In v2:** At the retro, the first cut is mechanical work (engine fixes, tools) versus work that needs the person. The mechanical part may run unattended; the rest waits. **Result: unclear**, used once in planning.
- **Fit: adopt** for retro output and the autonomy slider.
- **Touches:** F22; "Later: autonomy"; C3.

**A9. Prior art on the requirement set**
- **Where:** `i12:…/onboard_retro-1.json` (process_stale, item 1).
- **In v2:** v2 dropped v1's check "what does the standard checklist for this kind of deliverable demand that the set is missing?". i8d lost a design rule (controls on the page) that way; every later gate checked the build against the incomplete register. **Result: failed by omission.**
- **Fit: adopt** as a line in gate 3: the set is compared with its sources and with a standard checklist (our ISO 25010 matrix is one).
- **Touches:** gate 3 "Passes when"; Methods "Prior art before solutions".

**A10. Already ours:** the review rounds (Methods), the kill criterion in the red team, "pass with open points" as override with dissent, risk-weighted review (v1 A3), and `breaks_if_removed` (our requirement "Why" field already says what breaks without it).

### B. Guidance and the step

**B1. One step, one note: guidance plus output form, compiled from the drawn process**
- **Where:** `ledger/machine-systematic.canvas` and its 45 state notes; `ledger/machine-tutorial-start` ("the work packet se_loop_next serves is exactly this note, compiled"); `product/deliverable/engine/machines/compile.ts`; design §6.
- **In v2:** Each step is a Markdown note: frontmatter for the step facts, a Guidance section, an Evidence form (`field | what | required`, killers marked). The canvas defines order and parallel joins; a compiler turns it into the machine. **Result: worked**; v3 made the canvas compiler "required, not optional" (`v3plan`, ruling 3).
- **Fit: adapt.** Our book is already a board with steps and outputs. Each step becomes one note in this shape; F7 computes the next step from the board; the output form is the template. Keep it after "templates later" settles.
- **Touches:** F7, F8; Methods "Bootstrapping: templates later"; Backlog "Templates as tools", "SIPOC for the process".

**B2. Steps seed their own sub-plans**
- **Where:** `ledger/machine-systematic-plan-build`, `-enumerate-space`, `-rank-unknowns`; `ledger/machine-tutorial-sidetrack`.
- **In v2:** Three steps draw an iteration-local machine at run time: candidates, spikes, build chunks (small, resumable, one kind of output each). **Result: worked** for i4, i5, i8; i5b built inline and recorded that as debt.
- **Fit: adapt** for the integrator (C2, C4): the build plan is a small drawn graph of chunks, so a stopped session resumes at a chunk.
- **Touches:** C2, C4; F5.

**B3. Every step can escape to a person, with a cap on retries**
- **Where:** design §6 ("Implicit transitions", "Extended state"); `ledger/machine-systematic-fix-findings`; B-log B4 (`verify_attempts < 3`).
- **In v2:** Every state has an implicit "ask a person" edge; retry loops carry a counter; when it runs out, the machine escapes and records which guard ran out. **Result: worked** in tests.
- **Fit: adopt.** Story 5 says SE "checks again, until everything passes", with no limit. Add a cap and a hand-back. The v5 benchmark found that a stopping rule was what helped.
- **Touches:** story 5; UC7; F15.

**B4. A first question before the retro gathers anything**
- **Where:** `ledger/machine-systematic-onboard-retro`.
- **In v2:** The retro opens with "what came back from the field since the last ship?", then drains notes, then mines the log. In i12 the answer named a hypothesis and its test, and the retro acted on it. **Result: worked.**
- **Fit: adopt** as the first line of F22.
- **Touches:** F22; v1 E4.

### C. Templates, forms and working without an agent

**C1. One schema, four renderers**
- **Where:** design §5 ("Schemas"); §20 (evidence forms).
- **In v2:** One JSON Schema generates the MCP tool, CLI flags and help, shell completion, and an interactive prompt for missing fields; the same form serves the agent's fill and the person's review. Field-targeted errors; "schema pass is never work pass". **Result: unclear**; the MCP half was built, the rest stayed design.
- **Fit: adopt** the delta: our gateway already generates MCP tool and CLI from one definition. Add the HTML form and the CLI prompt for missing fields as renderers of the same schema.
- **Touches:** value proposition "Without an agent"; Modularity (SE gateway); Backlog "Templates as tools".

**C2. Narrow schemas only where they change slowly**
- **Where:** design §5 ("Schemas", caveat on prompt caching); B-log post-B6 ("trim tool descriptions to one line").
- **In v2:** Enums of open items make bad calls impossible, but the tool list sits at the front of the context, so changing it breaks the prompt cache. Guidance belongs in the next-step answer, not in tool descriptions. **Result: unclear.**
- **Fit: adapt.** Our rule "every rule the check enforces is visible in the schema" must keep schemas stable; volatile values go to validation. Deferred tool loading softens this.
- **Touches:** Backlog "Templates as tools"; Modularity (deferred loading).

**C3. Human edits are authoritative and found by exclusion**
- **Where:** design §8 ("Attribution by exclusion", "CAS write-guard"); B-log B1.
- **In v2:** SE knows the last hash it wrote per file; a different hash it did not write is a human edit, recorded as human, never "fixed back". Every agent write carries its expected old hash, so a human edit cannot be clobbered. No log, no watcher. **Result: CAS worked; attribution unclear** (v3 kept the stance, deferred the marking).
- **Fit: adopt.** People will edit protected files in Obsidian (UC10). The template write gate must not overwrite them.
- **Touches:** Backlog "Templates as tools" (protected files); IF3; UC10; v1 H2.

**C4. Notes: validate at the consumer, stable ids at capture (delta to the capture lane)**
- **Where:** design §13; `ledger/req-retro-drain`.
- **In v2:** Many capture paths, so SE validates at drain and quarantines what does not parse; ids assigned at capture; drained notes move to a folder; drain is idempotent; "notes are claims to be adjudicated, never directives". The inbox grew 25 to 30 during one retro until draining moved notes out. **Result: worked** (i4: "first zero-inbox retro").
- **Fit: adopt** the deltas on v1 E1.
- **Touches:** Backlog page; F22.

### D. Tools, refusals and the gateway

**D1. Three failure kinds, handled differently**
- **Where:** design §6 ("Failure kinds").
- **In v2:** Rejected (illegal: never retry, send the corrected call), Failed (legal, did not work: opens the fallback), Errored (infrastructure: retry with backoff). **Result: worked** as the engine's error model.
- **Fit: adopt** in the gateway contract, next to our finding severities.
- **Touches:** Q5; F10 (severity); Modularity (gateway).

**D2. The remedy is the corrected call, and a weak model must recover in one turn**
- **Where:** design §7 ("Errors"); B-log B2, B6; `v3plan` ("Standing laws").
- **In v2:** A rejection cannot be built without clause, expected, got, remedy and source; clause ids are stable and countable; the remedy is the ready-to-send call. Test: give the rejection to a weak model cold. In i12: 3.7% of 4,131 calls refused, "no refusal is systematically fighting the agent". A wrong argument name that was silently coerced cost four turns; a refusal would have cost one. **Result: worked.**
- **Fit: adopt** as the verification of Q5 and F33.
- **Touches:** Q5; F33.

**D3. Truncate honestly**
- **Where:** design §5 ("Cross-cutting rules"); `v3plan` ("Standing laws").
- **In v2:** Every response takes a size budget and says what was cut: "14 more matches, narrow with X". **Result: worked**; v3 kept it as law.
- **Fit: adopt** for every gateway response.
- **Touches:** Modularity (gateway); Speed.

**D4. Speed is round trips (delta: what to pre-assemble)**
- **Where:** design §15.
- **In v2:** Levers in order: the next-step answer carries its context; one batched transaction instead of many edits; named operations for determined cases; outline reads; a warm index "removes the reason to grep"; query languages the model already knows (SQL, not a DSL). **Result: unclear as a whole**; the measured case for batching is idea 5.
- **Fit: adopt** "pre-assembled context" and "known notation" as design rules for F7, F8 and the query tool.
- **Touches:** Speed; F7, F8; Backlog "Filterable traces".

**D5. Seed the first tool list from old logs**
- **Where:** design §16 ("First milestone"), §17 (P5); §19b (the raw v1 log was deleted).
- **In v2:** Cluster the old agent's shell commands; the recurring ones are the tool list. v1 had deleted its raw call log, so counts were lower bounds. **Result: partly worked** (`se.wait`, `se.set.migrate` came from it).
- **Fit: adopt** for our first tool set: SE's and kern's agent logs exist now.
- **Touches:** Tools; F21, F23; Backlog "Idea mining".

### E. Tests and verification

**E1. A test run that ran nothing is a failure; children inherit an allowlist**
- **Where:** `ledger/raid-the-engine-inherits-everything-by-default`; `ledger/adr-engine-promotes-to-trunk`.
- **In v2:** A suite spawned inside a test inherited the runner's context variable, ran zero files and reported 0 passed, 0 failed: green. A second leak gave a test the live session's admission. Each was fixed by deleting one variable: a blacklist. Ruled fix: one place builds every child's environment from an allowlist. **Result: failed silently twice in one day.**
- **Fit: adopt.** The test tool (F29) treats an empty run as a failure and spawns tests with an allowlisted environment.
- **Touches:** F27, F29; R1; R3.

**E2. Guards are whitelists**
- **Where:** `ledger/law-whitelist-guards`; commit `ee0bf98fb`.
- **In v2:** A guard names the one state it accepts; anything else fails. Ruled after two failures of the same shape in one day: a ship that reported success while merging nothing, and a close that made a one-parent commit because the merge had failed for an unlisted reason. **Result: worked as a rule.**
- **Fit: adopt** for every monitor, landing check and refusal.
- **Touches:** F10, F26; Q10; R2.

**E3. Never auto-resolve a conflict; adopt leftovers**
- **Where:** `ledger/req-conflict-stops`, `ledger/req-adopt-leftover`.
- **In v2:** A landing that hits a textual conflict stops and leaves it to a person; a start that finds its branch or worktree already there adopts it instead of making a duplicate. **Result: worked.**
- **Fit: adopt** for landing (F26) and crash recovery (F5).
- **Touches:** F5, F26; UC2 failures.

### F. Modularity, packages and the host

**F1. An import is read-only; the direction of writes is the rule**
- **Where:** `ledger/law-imports-are-read-only`; commit `e95d99c01`.
- **In v2:** The kb module was linked as an npm `file:` dependency, which npm made a symlink; a routine `git worktree remove --force` followed it and deleted the sibling repo's working tree and its `.git`. Ruled generally: nothing declared as an import may be written, moved, built in or linked so that another operation can reach it. **Result: failed destructively, then ruled.**
- **Fit: adopt.** Our local packages ("your machine") and components in development must never be reached through links from a project tree.
- **Touches:** Modularity ("Find", "Install", "Component in development"); Q16.

**F2. Qualified ids from day one; presentation hides the qualifier**
- **Where:** design §1b (Pillar 4), §16 ("Day-one anyway"); `ledger/adr-dotted-module-ids`.
- **In v2:** Every id carries its module even when there is one module; views hide it. Adding a second module changes no data. **Result: worked**; v3 kept it.
- **Fit: adopt.** Rule ids, finding ids and template ids carry their package, so a switch-off (F11) or a `why` names one thing across packages.
- **Touches:** Modularity; F11; Q9.

**F3. Derived files inherit the most restrictive privacy of their inputs**
- **Where:** design §8e ("Three privacy tiers", "The index inherits the tier of what it indexes"; "the module travels, the content never does").
- **In v2:** Tiers no-remote, private, shareable; an index or digest takes the tightest tier of its sources; a pre-push hook refuses items above the repo's tier. **Result: unclear**; designed for the kb, partly built.
- **Fit: adapt.** The generated plugin, caches and the lock file are built from private packages; they must not reach a project repository pushed elsewhere.
- **Touches:** Modularity ("your org: private", plugin generation, lock); Q8.

**F4. A changed component swaps in only after a canary loads it**
- **Where:** `ledger/req-shim-canary`, `ledger/req-hot-reload`, `ledger/adr-mcp-supervisor`.
- **In v2:** A thin parent never exits; on change it starts the new child only after it loads, else keeps the last good one and reports the error. Before that, a half-written edit hung the lane until a person fixed a file. **Result: worked.**
- **Fit: adopt** for hot reload of a component in development.
- **Touches:** Modularity ("Component in development", "A crashing component").

**F5. The judge is shared**
- **Where:** `ledger/adr-engine-promotes-to-trunk`; `ledger/raid-an-iteration-cannot-run-its-own-build`.
- **In v2:** A per-worktree engine would let two iterations be judged by different rules, "and a gate would stop meaning one thing". v2 kept one engine and promoted engine changes under strict rules instead. Six declared workarounds in one day came from the engine being unable to run its own build. **Result: unclear**; the parallel case never ran (`ledger/raid-the-parallel-agent-scenario-is-unexercised`).
- **Fit: adapt as a RAID entry.** Our component in development replaces a monitor for one session. Landings (F26) and releases (F15) must use the locked versions only; a development component may advise but not judge.
- **Touches:** Modularity; F15, F26; RAID.

**F6. Sticky skips per version, pulls only at the start**
- **Where:** design §8c ("Two sync points, frozen between").
- **In v2:** Upstream changes are pulled only at the start of a piece of work; a new version gets one pull-or-skip decision; a skip is sticky for that version only. **Result: unclear**, never built.
- **Fit: adapt** for package updates: F3 updates SE silently, but a package update that moves the lock asks once per version.
- **Touches:** F3; Modularity ("Lock").

**F7. Facts for the harness adapters** (checked July 2026; re-check)
- Tool names allow only `^[a-zA-Z0-9_-]{1,64}$`; dotted names fail on the Anthropic API (B-log B2). The gateway's namespacing must use `_` or `-`.
- Copilot CLI had no repository-level MCP config (github/copilot-cli#2528); v2 merged its server into `~/.copilot/mcp-config.json` idempotently (B-log post-B6).
- `push.followTags` pushes only annotated tags; lightweight release tags were silently dropped (`ledger/adr-the-hash-is-the-pointer-the-tag-is-the-name`). F16 tags must be annotated.
- A cloud session's git proxy did not scope pushes per branch; only server-side branch protection stops a direct push (design §16). Our F26 refusal is local and can be bypassed.
- Cloud VMs (Cowork) were reclaimed after about 10 to 15 minutes idle (design §16): a cloud worker cannot wait on a person.
- `git stash` is shared across worktrees (design §4); workers must not use it.
- **Touches:** IF1, DEP1, DEP4; F16, F26; "Later: cloud delegation".

### G. Observability, retro and self-improvement

**G1. Log the version of everything with every entry**
- **Where:** design §9 ("Log everything raw; derive at read time").
- **In v2:** Each call logs SE version, contract hash and calling model, so a change in a metric can be traced to our change or to model drift. Successes are logged too ("a full read where an outline would have done"). Rank by turns to recover, not by refusal count. **Result: unclear**; raw logging worked and fed the i12 retro.
- **Fit: adopt.** Our self-improvement loop and "re-test rules on each new model" need it.
- **Touches:** F21, Q14; Backlog "Self-improvement loop"; chapter 1 prior art ("re-test rules on each new model").

**G2. Retro counts are queries, not scripts**
- **Where:** `ledger/req-log-aggregate`.
- **In v2:** "Every retro hand-writes throwaway scripts over the logs – witnessed twice in one session." **Result: worked** once built.
- **Fit: adopt.**
- **Touches:** F22; Tools.

**G3. ETAs come from measured history**
- **Where:** `ledger/req-eta-measured`, `ledger/raid-eta-quote-discipline`; design §10.
- **In v2:** The agent's ETAs ran 3 to 10 times too long ("intuition scaled to human teams"); ETAs then came from a query over estimated versus actual time per step kind. Risk recorded: they slide back to intuition unless every hand-off quotes the table. **Result: worked while quoted.**
- **Fit: adopt** for "what do we do next?" (F7) and long delegated steps (F19).
- **Touches:** F7, F19, F21; Q15.

**G4. Liveness is inferred, and a view says when it is blind**
- **Where:** design §10.
- **In v2:** Stuck means silence past the step's usual time, from the log, never self-reported. A pane with no signal says "blind", not "quiet". State and "what needs me" are separate panes. **Result: unclear**; the board took six owner redline rounds in one day (i2e).
- **Fit: adapt** for obs and obs-html: honest "no signal" labels and a short "needs you" list. Not a board.
- **Touches:** Modularity (obs, obs-html); F19.

### H. Autonomy and responsibility

**H1. Involvement is a slider; responsibility is not (delta to v1 B5, B6)**
- **Where:** `ledger/law-responsibility-never-delegates`; `ledger/decision-delegated-adjudication`; `ledger/raid-a-lint-that-cannot-decide-parks-an-unattended-run`, `ledger/adr-a-lint-decides-or-defers`; `i12:…/onboard_retro-1.json` (process_stale, "on adjudication").
- **In v2:** The owner delegated whole iterations: i5 and i8 ran unattended and self-blessed six gates each; i8d self-blessed nine, every killer included. The i12 retro found the owner's quality complaints of those days were "precisely about killers that passed". The ruled answer was not "put the person back": check mechanically everything that can be, mark computed checks apart from asserted ones, and let a lint only pass, fail or defer to judgment, never wait for a person. **Result: delegation worked mechanically; quality failed on the killers.**
- **Fit: adopt** for our autonomy slider. Raising it must follow more computed checks, and the record must show which verdicts were computed and which were asserted.
- **Touches:** "Later: autonomy"; F16; Q9; v1 B6 (grants).

**H2. The person confirms through a channel the agent does not drive**
- **Where:** design §7 ("Out-of-band channels"); B-log B5 (`bin/se-gate.ts`); `ledger/raid-i1-bless-audit-open`.
- **In v2:** A bless came through a console prompt on a real terminal, a phone tap or chat, and each grant recorded its channel. The one chat bless stayed open for audit as the weakest. **Result: worked.**
- **Fit: adapt.** F11 (switch off a rule), F12 and F16 (confirm a release) are person-only acts. Our CLI is also callable by the agent, so these commands need an interactive confirmation or a returned form (top idea 4), and the record names the channel.
- **Touches:** F11, F12, F16; Q9; value proposition "Without an agent".

**H3. Push the question only when the run will wait**
- **Where:** `ledger/adr-announce-by-adjudicator`.
- **In v2:** Notify the person exactly when the agent is about to stop and wait for them; never for decisions the agent makes under delegation. Both halves failed on one day before the ruling. **Result: worked as a rule.**
- **Fit: adopt** for delegated work (story 3).
- **Touches:** story 3; F19.

### I. Operating SE

**I1. Requirements for using SE, not only for what it records**
- **Where:** `ledger/raid-the-register-is-silent-about-operating-the-system`; commit `5adfe2b25`.
- **In v2:** 38 requirements, none about being quiet or self-explaining while a person works. Found by complaint: engine-spawned console windows stole focus "badly enough to stop the owner's voice dictation working" (16 call sites); a refusal that fired five times was diagnosed by hand each time. **Result: failed, found three times by people, never by a gate.**
- **Fit: adopt.** Our to-be world is "we talk into the mic". Add a requirement: SE opens no window and takes no focus while it works (on Windows, every spawn hidden). Add a value proposition or story for the operator.
- **Touches:** chapter 1 to-be world; chapter 3 (interaction capability); Q5, Q16; IF2.

**I2. Never test git operations on the repository SE runs from**
- **Where:** design §16 ("Bootstrap session"); B-log B0.
- **In v2:** A bug in `worktree remove` while working inside a worktree of the same repo deletes the working directory. Git tests run against throwaway fixture repos; SE refuses to operate on its own repo unless flagged. **Result: worked.**
- **Fit: adopt** for SE's own test suite.
- **Touches:** developer stakeholder (Backlog); Q11.

**I3. Decide when the decision is needed**
- **Where:** design §16 ("Decision-timing principle"); B-log B2.
- **In v2:** "Not without data, not when nobody waits for it." The MCP transport was left open until B2, then decided with implementation data. **Result: worked.**
- **Fit: adopt** as a Methods line. It answers I3 in our register (design fixed inside requirements).
- **Touches:** Methods; I3.

---

## Rejected, and why

- **The update toll** (design §1b Pillar 3; `ledger/req-toll-grace`): the server refused a call when the agent had not posted an update for N minutes. Its update field was the top refusal clause, and each cold toll cost about 30 seconds "for zero information gained". v3 deferred it. Liveness from the log (G4) gives the same signal at no cost.
- **The cage: MCP-only lane, deny rules and a fence hook** (design §1b Pillar 2, §14; `workspace/.claude/settings.json`): v2's own post-mortem says enforcement without guidance fell below convention; v3's cage later cost about 29,300 tokens a turn. We keep native tools plus hooks.
- **The ledger hidden on its own branch, outside the repo** (design §4, §14): it hides the work from git status and from readers. IF3 wants the work readable in Obsidian.
- **Events stay on branches; main holds only live claims** (design §4 "Close and merge"): solves a size problem we do not have; our records are small documents. Keep only the annotated-tag fact (F7).
- **The phone loop, ntfy, Cloudflare KV and encrypted pages** (design §11, §18): the person confirmed v1's rejection of the phone lane. Kept from it: the binding and "only SE says it landed" (top idea 4).
- **The board as a product surface** (design §10; i2e, i7): six owner redline rounds in one day, more rounds planned. Same lesson as v1's rendering iterations.
- **kb, wings, tasks and recurrence** (design §8e): out of scope. Kept: tier inheritance (F3).
- **The commit window** (`ledger/req-commit-window`): commits only between a bless and the next step. Ceremony; F26 already guards the default branch.
- **Boot admission with a contract hash** (`ledger/adr-boot-admission`): a lighter form of v1's attest ritual, which the person rejected. F2's greeting suffices.
- **"Zero watchers; checks only in reviews"** (design §1c, §8): aimed at agent-run check storms (v1 G2). Our monitors run without agent turns (F10), so the reason does not apply.
- **No baseline against another system; v2 judged only against itself** (design §16 "Measure v1 is superseded"): v5's benchmark against a plain agent was the measure that decided. Q1 and I1 stand.
- **TypeScript for the engine** (design §16, owner queue 00): argued from training density. The later lines returned to Go; our Modularity proposal is Go.
- **Engine promotion to trunk from an open iteration** (`ledger/adr-engine-promotes-to-trunk`): a workaround for one engine serving all work. Our component in development solves it more simply; the shared-judge risk is kept (F5).
- **Agent-delegated killers without mechanical checks** (`ledger/decision-delegated-adjudication` as used in i8d): see H1; the quality failed.
- **Term-link law with a lint on every abbreviation** (design §16; `ledger/note-termlint-noise`): the first run gave 139 noisy candidates and stayed "a worklist, not a gate". Our F32 "no inside baseball" covers the need.

## For the person's review (6 Dec)

Verdicts pending; the person reads this on 7 Dec. Proposed for a closer look, besides the top five:
- C3 Human edits win: a file version SE did not write is the person's edit, never "fixed back" (Obsidian, UC10).
- D1 and D2 Three failure kinds (rejected, failed, errored); a rejection carries the corrected call, and a weak model must recover in one turn (verifies F33, Q5).
- D3 Every answer has a size limit and says what it cut.
- E1 A test run that ran nothing is a failure; tests start with an allowlisted environment.
- F4 A changed component goes live only after a trial copy loads (hot reload).
- F5 A component in development may advise, not judge: landings and releases use locked monitors.
- A7 Story steps get an evidence column, filled at release.
- B3 Every step can hand back to the person, with a cap on retries (story 5 has no limit).
- G1 Every log entry carries the versions of SE, the contract and the model.

## The person's verdicts (6 Dec)

General rule: prefer detailing an existing requirement (a list item, a detail, an example) over adding a new one. Too many rules lock everything.

- **1, a rule no form asks for:** reframed. Build templates for everything; a template given back must be filled in properly. New: a checklist template. Each item names what to check. A mechanical item is checked and marked by the engine itself; a judgment item by an agent.
- **2, never weaken a requirement:** yes. Untested requirements show up once the trace exists.
- **3, decisions reach the step:** yes, through guidance. Decisions and learnings go into the guidance and travel with its tagging, as a template pulls the guidance it needs. SE has open issues on the tagging system.
- **4, a returned form is bound by a hash of what it showed:** adopt.
- **5, ask for the missing tool:** agreed; nothing new.
- **C3 human edits win:** not important.
- **D1 three failure kinds:** no; warning, error and critical cover it.
- **D2 the rejection carries the corrected call:** no. If a correction exists, SE applies it (F33).
- **D3 a size limit that says what it cut:** no. But a voice rule: bottom line up front, the most important first, details after (now in F32).
- **E1 an empty test run is a failure; an allowlisted environment:** no. The monitor decides whether the state is clear, not the test runner.
- **F4 swap a changed component only after a trial copy loads:** adopt.
- **F5 a component in development may advise, not judge:** no.
- **A7 an evidence column in stories:** adopt as validation: the stories must be executable, and the result feeds the story slides.
- **B3 hand back with a cap on retries:** adopt as an escalation ladder. Only the first fix is free; each further failure escalates: worker, then integrator, then the SE agent, then the person.
- **G1 versions on every log entry:** no. Log all versions at session start and at each update; that is enough to reconstruct.
