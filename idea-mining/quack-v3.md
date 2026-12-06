# Idea mining: quack v3

Source: branch `origin/v3` of `quackitect` (26 July to 28 August, 1,568 commits, iterations i1 to i69). Read with `git -C /home/user/mb-89/quackitect show origin/v3:<path>`.

Path shorthands:
- `milestones`: `spec/retros/2026-08-25/milestones.md`
- `contract-check`: `spec/retros/2026-08-25/contract-check.md`
- `ovh-plan`: `spec/overhauls/2026-08-20/plan.md`
- `overhaul.md`, `retro.md`, `subagents.md`, `front-desk.md`: under `guidance/method/`
- `contract.md`: `guidance/contract.md`
- `portability §N`: `spec/harness-portability.md`, part N
- `vplan`: `spec/version-planning.md`
- `gate-review`: `deliverable/machines/methods/meth-gate-review.md`
- `iNN`: `spec/iterations/iNN-*/record.md`

Measured against: concept book chapters 1 to 3, the RAID register, the Backlog, the Modularity proposal and the Methods page (6 Dec), plus the value propositions Modularity and Without an agent. Ideas mined from v1 and v2, and the person's verdicts on them, are not repeated. Where v3 changed one, only the delta is given.

Verdicts: **adopt**, **adapt**, **reject**. Each idea says whether it **sharpens** something we have (named) or **adds new**. Per the person's rule, "adds new" is rated strictly.

v3 in one paragraph: the agent was caged. Its native tools were blocked, and its only tools came from one MCP server, which walked it through state machines with gates, review rounds, retros and overhauls. It lasted a month, but it was large: 69 iterations (27 shipped, 39 seeded and never started, 2 open, 1 abandoned), 272 backlog items and 482 RAID entries at the end. Its tool list and rules stood at about 29,300 tokens before any work began (`portability §18`), and v4 brought the native tools back. The most useful parts of v3 are its measurements of itself: where the calls went, what the host cuts off, and what its own tests do not catch.

---

## The five most valuable ideas for us

### 1. The retro reads the cost of each step from a table, and asks what a machine could do

- **Idea:** The retro shows one row per process step: what the step produced, what it cost in calls, and what check or tool would remove the cost. It drops any improvement that is already planned.
- **Where:** `retro.md` step 9 ("Walk the milestones"); `milestones` (the first full table); i61 ("Retrospective Correction").
- **In v3:** **Worked as an instrument.** The first table (i60, 1,533 calls) showed three things:
  - The six gates cost 698 calls (46%), one of them 365. The cost was moving text, not judging: 208 of 549 reads only paged back an answer that was too big for one reply.
  - Ten "spawn a helper" steps cost 105 calls and each produced one blank field, because the helper limit was zero.
  - All design input, from stories to assumptions, cost 155 calls (10%). i62 found the same shape on its own: 335 of 985 calls in four gates.

  It also showed how retros fail: i61's first retro drained the inbox, skipped the table, and had to be redone.
- **Fit: adopt.**
  - Sharpens F22 ("reports where the time went"): this table is the shape of that report. The "produced" column finds steps that produce nothing (input to Backlog "Pruning run"). The "mechanizable" column feeds F23.
  - Evidence for R1: our design input is cheap. Gates, and the text they move, are the cost. Reviews should arrive whole and under the host's size limit (see D1).
- **Touches:** F21, F22, F23; Backlog "Pruning run", "Self-improvement loop"; R1.

### 2. Past work is the benchmark: rewind to the commit before it started, and do it again

- **Idea:** A finished piece of work is replayed from the commit before it started. Its goal and inputs already exist, so nothing has to be written. The question is: does a weaker model on today's SE do the work that a stronger model did on the old one?
- **Where:** `spec/training-iterations.md`; i37 (shipped); `deliverable/machines/items/benchmark-run.md`; `spec/references/ref-agent-benchmark-harnesses-2026.md`; `spec/trace/value-prop/vp-rigor-without-toil.md` (the criterion i37 added).
- **In v3:** Built in i37: the rewind, a git limit so that later commits cannot be read, and a report that is refused without its conditions (work item, rewind commit, SE version, model, effort). No run is recorded in v3, so **unclear in v3**. The same idea later decided v5's fate: `archive/bench-2026-10-10:RESULTS.md` re-ran the owner's own closed tickets against a plain agent and found no quality gain at 11 to 16 times the cost.
- Details worth keeping:
  - The unit is a median over at least three runs, never one run (tau-bench's pass^k).
  - It measures process overhead, never production behaviour.
  - Guidance that drifted from the code shows up only under a small model: "a capable model reads a wrong instruction, ignores it … a smaller one believes the instruction" (`vp-rigor-without-toil.md`).
- **Fit: adopt.**
  - Sharpens I1 ("No benchmark problem yet") and Backlog "Example project": our own landed work is the benchmark set, at no writing cost.
  - Sharpens Q1 (verification: "timed benchmark runs"), A2 and chapter 1 "re-test rules on each new model": re-run the set when the model changes, with and without SE.
- **Touches:** I1, Q1, A1, A2; Backlog "Example project"; F25 (an overhaul can prove a switch-off with it).

### 3. What SE serves the agent is paid on every turn: only what it can act on

- **Idea:** Text that SE hands to the agent carries only what the agent can act on. History, dates, attributions and anecdotes move to a page the agent does not load. A tool description is a note on its arguments; the method lives in guidance. The test for splitting text out: **a hop pays when it moves text from always loaded to loaded on demand, and costs when the text was already on demand.**
- **Where:** i61; `overhaul.md` ("The markdown the agent runs is code"); `portability §16`, `§18`, `§19`, `§20`; overhaul commits `80caf1361`, `8118e9755`, `6fb8bc634` (25 Aug).
- **In v3:** Measured, then partly done.
  - The rules loaded on every turn ran to 9,229 words. 63 tool descriptions ran to 2,461 words. One 888-byte argument description, repeated on 34 tools, was 44% of the whole tool list.
  - Claude Code cuts tool descriptions at 2 KB. The main tool's description lost its last 377 bytes, and nobody noticed.
  - The 25 Aug overhaul moved the backstory out of the contract, 20 machine cards and 317 test comments. i61 shipped. Whether the agent then got faster was not measured.
  - The per-step guidance (55 words on average) was not the problem. Measure before cutting.
- **Fit: adopt.**
  - Sharpens F8 ("load only the guidance and tools that step needs"): the hop rule is its test.
  - Sharpens F32: apply its rules to SE's own guidance, not only to project prose. Our Methods rule "No forward assertions, no history" already says this for the book.
  - Sharpens Backlog "Templates as tools": "every rule the check enforces is visible in the schema" must still fit the host's cap on descriptions. The field rule goes into the schema; the method stays in guidance.
- **Touches:** F8, F32; Backlog "Templates as tools"; Modularity ("provides: skills, guidance"); Speed.

### 4. Delete a working part, and see whether any test turns red

- **Idea:** Remove one mechanism at a time and run the tests. If every test still passes, the tests do not check that mechanism, or the mechanism does nothing.
- **Where:** i69 (seeded); `spec/trace/work-token/wt-prove-the-suite-would-notice-if-a-mechanism-vanished-deletin.md`.
- **In v3:** Five working parts were deleted one at a time, and all of more than 1,600 test cases still passed: "a whole green board says only that nothing threw". The tool for it was never built. **Failed** as a finding about v3's tests; the remedy is unbuilt.
- **Fit: adopt.**
  - Sharpens Q10, whose verification already reads "Inspection, then a trial removal": the trial removal runs the full suite, and a removal that nothing notices is a finding.
  - Sharpens F25: a guardrail whose removal nobody notices is the first candidate to switch off, unless its test is missing. It fights R2 directly.
- **Touches:** Q10, F25, F29 (contract tests), C6; R2; Backlog "Pruning run".

### 5. A gate judges the work against what it was for, never against a list made during the work

- **Idea:** A gate or release check starts from the original request and goal, not from an aims list that the work itself wrote or rewrote.
- **Where:** `contract-check` ("Rule 5"); `spec/trace/raid/raid-debt-i15-gate-implementation-reached-with-five-goals-unbuilt.md`; `contract.md` rule 5.
- **In v3:** **Failed twice.** i61 set out to shorten three things and touched none of them. Every gate passed, because 16 minutes in, the aims list had been replaced with four other aims. Earlier, i15 reached its implementation gate with five goals unbuilt. Closing the first RAID entry did not prevent the second, "because the entry was about one round and the cause is in the mechanism". The proposed fix (compare the aims with the stated purpose; a second agent reviews the opening) was never built.
- **Fit: adopt.**
  - Sharpens Methods step 3 ("Validate: built the right thing"): the reviewer starts from the request as the person gave it (the story's "want"), not from the plan.
  - Sharpens F15, F16 and UC7: the release lists the original goals and what delivers each, the same way gate step 4 does for value propositions.
- **Touches:** Methods steps 3 and 4; F15, F16; UC7; story 5.

---

## The rest, by theme

### A. Retro and overhaul (F22 to F25)

**A1. Fix what produced the error; a new tool is the last resort**
- **Where:** `retro.md` ("Fix what produced it, never only what it produced"; step 13, "A new verb is the last resort").
- **In v3:** Each retro lead answers "what would have stopped this from being produced at all?": the prompt, the guidance, the template, the refusal or the tool. When a repeated script shows a missing capability, try in this order: a check SE runs by itself; an argument on an existing tool; only then a new tool, saying why the first two did not fit. **Unclear:** an owner ruling with no measure, and v3 still ended with 63 tools.
- **Fit: adopt.** Sharpens F23 and F24, and F8's "apply each correction": the correction lands in what produced the error (v1 C5 said this for templates). The order is the person's standing rule, applied to tools.
- **Touches:** F8, F23, F24; C5.

**A2. Count the right shell commands (delta to v2 idea 5)**
- **Where:** `retro.md` step 8.
- **In v3:** Two piles. A shell command that does a job a tool exists for (read, list, search, parse the log) is a lead. A program the agent writes for real work is not, and counting it down "teaches the agent that thinking costs". Retire a tool only when something replaced it, never because it is rarely used ("rare but right").
- **Fit: adopt** as a detail. Sharpens F23 and the tool ladder in Backlog "Self-improvement loop" ("step down when unused").
- **Touches:** F23, F28; Backlog "Self-improvement loop".

**A3. Read the cost per tool as a distribution, and list every interface first**
- **Where:** i60 ("The distribution, measured 2026-08-24"); i68; i33.
- **In v3:** Read per tool rather than against a threshold, the log showed three problems, not one:
  - Pointing the walk at a target took 20.7 seconds at the median.
  - Every call paid a floor of about 300 ms, which was 16% of all measured time. One search answered in 13 ms, so the floor was avoidable.
  - 68.5% of 3,677 calls took 1 to 2 seconds, whatever they did (i68).

  Before timing anything, i60 listed every interface a person or agent meets, so "slow" had a denominator. **Worked:** three hops fell from 15.4 s to 2.6 s cold after a profiler found reads repeated hundreds of times.
- **Fit: adopt** as a detail. Sharpens F21 and F22: report the median, the 90th percentile and the floor per tool. Sharpens Q2 and Q15: they need the list of interfaces they cover.
- **Touches:** F21, F22, Q2, Q14, Q15.

**A4. A zero must say where it looked**
- **Where:** `retro.md` steps 1, 6 and 9 (`group_by_reached_nothing`); v3's last commit `c6aebb03f`.
- **In v3:** **Failed four times in one shape:**
  - A retro read the memory folder under the wrong project name and found it empty; eight files sat under the old name.
  - After the log rotated, a window looked short: 103 records where 1,413 stood.
  - On a fresh clone, an empty inbox read as "drained" and was skipped. The closing pass over the same window found nine findings.
  - A grouping by a missing field looked like one bucket.

  "A count cannot tell an absent inbox from a drained one."
- **Fit: adapt,** as one line in F22's report: each count names its source and how many items it read. This is about what the retro reports. It is not the test-runner rule the person rejected (v2 E1).
- **Touches:** F22; Q5.

**A5. Overhaul: every finding goes to one of four homes, and refactors are done in the run**
- **Where:** `overhaul.md` ("Every finding goes to one of four places", "The criteria — SORTED", "Severity"); `ovh-plan`; the `overhaul:` commits of 18, 20 and 25 Aug.
- **In v3:** Each finding is one of four things:
  - a refactor: done now, in the run;
  - a new function: seeded as one piece of later work;
  - a defect: fixed now if its cause is visible;
  - a ruling: for the person only. Deletion is always a ruling.

  Each candidate gets one letter from a fixed list: Superseded, Orphaned, Redundant, Trivial, Erroneous, Drifted. A candidate that fits no letter is kept. **Mixed:** the refactors done in the run landed (dozens of commits). The 20 Aug overhaul seeded nine iterations (i39 to i47); one shipped and one started. In all, 39 of 69 iterations stayed seeded.
- **Fit: adapt.** Sharpens F25: the overhaul's output is the four homes, and its switch-off proposals are its rulings. The SORTED letter is the one field of the overhaul's template. Do not seed later work by default; v3's pile of unstarted work is the warning.
- **Touches:** F25; R2; Backlog "Pruning run".

**A6. A new check: freeze the old count, budget false positives, carry the fix (delta to v1 H5)**
- **Where:** `overhaul.md` ("A new lint lands frozen", "Every lint owes a false-positive budget", "The finished form of a mechanised finding is lint plus fix"); i66 (seeded).
- **In v3:** Taken from prior art: ArchUnit's frozen rules and Betterer; Google turns off analysers above about 5% false positives; at Google, 84% of filed tool findings were never fixed, while fixes that came with the finding were applied. **Never built** in v3 ("NOT BUILT YET").
- **Fit: adopt** as details of F10 and of the person's verdict on retired words:
  - A new monitor reports only findings above its frozen count.
  - A monitor whose findings are often dismissed is a switch-off candidate at the overhaul.
  - Where the fix is mechanical, the finding carries it (F33).
- **Touches:** F10, F25, F33; R2.

**A7. Overhaul scope: the rules that changed, plus the files that changed; mark the boundary in git**
- **Where:** `overhaul.md` ("Scope it by the standard", "There are two deltas", "And stamp the boundary").
- **In v3:** Two sweeps make up the scope: each rule changed since the last overhaul is checked against everything, and each file changed since then is checked against every rule. The boundary is a commit whose subject starts with `overhaul:`, because a fresh clone has no log. "The trigger is a moved standard, never elapsed time." **Worked:** all three overhauls are found by `git log --grep '^overhaul:'`.
- **Fit: adapt.** Sharpens F25 and our gate method's "a later iteration reviews only what changed". Keep F25's trigger ("every third retro"); take the scope and the git boundary.
- **Touches:** F25; Methods (review rounds).

**A8. Read failed reviews one at a time, for their shape**
- **Where:** `retro.md` ("Every failed gate review is read, one at a time").
- **In v3:** Five failed reviews in one piece of work were "one shape wearing five costumes": a cheap proxy passing for the real thing. A label stood in for a statement, a summary for the steps, a note for a fix, a signature for current evidence, a promise for an act. "Each reads as diligence."
- **Fit: adopt** as one question on the red-team list (Methods step 5): "is a proxy standing in for the thing?"
- **Touches:** Methods step 5; F22.

**A9. Field feedback is a stop (delta to v2 B4)**
- **Where:** `retro.md` step 2.
- **In v3:** The agent walked past the question in several retros running. The owner: "you never asked me for field feedback". It became the retro's only sanctioned stop.
- **Fit: adopt** as a detail of F22: the retro asks and waits for the answer before it reports; its mechanical parts run meanwhile.
- **Touches:** F22; story 7.

**A10. Drain the harness memory into the repository**
- **Where:** `retro.md` step 6; `contract.md` rule 8.
- **In v3:** The agent's harness memory is a scratchpad. Each retro moves rules and project facts out of it into guidance, then deletes them. **Worked once:** the rules for subagents moved from memory into `subagents.md`. **Failed once:** the wrong folder was read (A4).
- **Fit: adapt.** Sharpens F8 ("apply each correction … in every later session"): a correction kept in one machine's harness memory never reaches another machine (story 3). The retro moves it into guidance.
- **Touches:** F8, F22; story 3.

### B. Gates and review (Methods steps 1 to 8)

**B1. A finding is a sample, not the full extent: search for the claim before and after the fix**
- **Where:** `gate-review` ("A ruling that changes behaviour owes a claim sweep", "Sweep after the fix too", "Read the whole form before submitting an amended one").
- **In v3:** **Worked,** measured on i63:
  - Round one fixed two files. Round two found the same claim in a design spec, a test spec and the gate's own form, all of which one search would have found.
  - A fix created a new contradiction one layer down, and only a second search would have caught it.
  - Three amended forms contradicted themselves, because the author edited one field at a time.
- **Fit: adopt.** Sharpens Methods step 7 ("Answer every finding"): a fix searches for the sentence it replaces, fixes every hit, then searches again.
- **Touches:** Methods step 7; Methods "One point of truth".

**B2. The reviewer reads, scopes, grades and ranks on its own (delta to the goldfish rounds)**
- **Where:** `gate-review` ("Three hands read a gate", "The reviewer reads, scopes, grades and ranks"); `subagents.md` ("The reviewer never implements").
- **In v3:** Owner rulings came after a review ran on the author's own summary, and after one agent wrote and passed the same gate:
  - The reviewer reads the artifacts itself, and nobody narrows its search.
  - It ranks its findings worst first, before any answer exists.
  - A different agent applies the fixes.
  - Nobody rules on text they wrote in the same pass. This was caught twice on one gate.

  **Unclear:** rules only, no measure.
- **Fit: adopt** as details of the goldfish rule (Methods): the goldfish gets pointers, never a summary, and the author does not fix anything while the verdict is open.
- **Touches:** Methods rounds 2 to 6; C1 (reviewers).

**B3. A verdict quotes the text it rests on; without a quote, the verdict is "not answered" (delta to v1 A4)**
- **Where:** `contract.md` rule 5.
- **In v3:** "The defect gets named accurately … and then the work continues past it as though naming were fixing. It reads as rigour." A judgment on unfinished work is not a judgment. **Unclear.**
- **Fit: adopt** as one line in Methods step 2.
- **Touches:** Methods step 2.

**B4. The last review's open points are the next gate's first check**
- **Where:** `vplan` ("What the research settled", from NASA NPR 7123.1A, appendix G; "Two mechanical checks for i11's bundle").
- **In v3:** Ruled: every review's first entry criterion is that the previous review's open items are closed or carry a plan. A "pass with overrides" is refused while no RAID entry is added. **Unclear** whether it was built.
- **Fit: adopt.** Sharpens Methods step 8 ("pass with open points, which are fixed with no second review"): the next gate first checks that they were fixed.
- **Touches:** Methods step 8, "Gate preparation".

**B5. Ask questions of the requirement set as a whole; sweep the qualities with nine one-line answers**
- **Where:** `deliverable/machines/rigor_matrix/rows/M3_10_write-requirements.md` (`set_criteria`, `quality_groups_swept`).
- **In v3:**
  - The set is checked as a whole: complete, consistent, affordable, bounded, comprehensible, no TBD. Each answer is an argument.
  - The ISO 25010 sweep is "nine answers, never nine scenarios". A quality the change does not touch is a recorded answer.
  - "Coverage is checked, never written down": SE refuses while a requirement refines no use case or a use case has no requirement.

  **Unclear.**
- **Fit: adopt** as details of gate 3's "Passes when" and of the applicability matrix. Fits Backlog "Generated applicability matrix".
- **Touches:** gate 3; applicability matrix; F31.

**B6. The gate one-pager is a view of the gate form**
- **Where:** `vplan` ("The milestone one-pager").
- **In v3:** Each gate renders a one-page HTML view: the conclusion first, the evidence beneath it, links to the live artifacts. It writes nothing of its own; a field it needs that the form lacks is a finding about the form. **Never built** (i19 seeded).
- **Fit: adapt.** Sharpens "Without an agent" (templates render to HTML) and the person's ruling that SE's documentation is HTML: the gate card is one more rendering of the template, not a new document.
- **Touches:** value proposition "Without an agent"; Methods step 8; v1 D6.

### C. Tailoring, autonomy and delegation

**C1. The rigor matrix as v3 built it (delta to the adopted rigor matrix)**
- **Where:** `deliverable/machines/rigor_matrix/README.md`, `rows/*.md`; `front-desk.md` ("Size first, then vehicle"); i63.
- **In v3:**
  - The columns are change sizes (patch, minor, major, product), plus one column for how the step is documented.
  - Each cell is full, tailored, or `none` with its reason. An empty cell is refused.
  - A floor is never cut: the kickoff, green verification, docs that match, and the accepted handover.
  - How to tell the size: "a reworded line is a patch, a new or deleted line is not".
  - The agent proposes the size with its reasons; the person decides.
  - Each cell carried two difficulty ratings. v3 later cut them to one (complexity), which sits beside autonomy (i63).

  **Worked** as a source SE read live. The ratings were guessed per row, not per cell.
- **Fit: adapt,** into the rigor matrix that is "to be designed later". Take the `none`-with-reason rule, the floor and the size test. Leave the ratings out until there is a need.
- **Touches:** rigor matrix (v1 verdict); F7; R1; Q9.

**C2. Delegate when the reading is long and the answer is short; never delegate a judgment**
- **Where:** `subagents.md`.
- **In v3:** "Spawn one to save context or to raise quality, never to go faster." A worker on the same model, doing what you would have done, costs the job twice. **Measured once:** a session fixed about forty test failures and spawned no worker until asked, although reading was most of its cost.
- **Fit: adopt.** Sharpens C2 ("Delegation only where it pays"): this is the test for "pays".
- **Touches:** C1, C2, C4; F19.

**C3. Escalation is triggered by something SE sees, never by the worker noticing its own failure (delta to v2 B3)**
- **Where:** i64 (seeded).
- **In v3:** In an earlier design, a weak walker escalated when it "did not do something properly". That design **failed** and was "hard to diagnose", because it depends on the weak model noticing its own failure. i64's new design was never built:
  - a fresh worker for each segment;
  - the worker sends a wake-up, never a report;
  - the next worker is briefed from the repository's state, not from the parent's prompt.
- **Fit: adopt** as a detail of the escalation ladder the person adopted (worker, integrator, SE agent, person): each step up is triggered by a count SE keeps (failed checks, retries), never by the worker's own report. It also details C4: a fresh worker reads the project state (F6), not a summary.
- **Touches:** escalation ladder (v2 verdict on B3); C2, C4; F6.

**C4. Autonomy rungs by kind of work, and a separate setting for how far the agent goes before it stops (delta to "Autonomy, a slider")**
- **Where:** `deliverable/machines/scale.md`; `deliverable/machines/stopat.md`.
- **In v3:**
  - Rungs named by kind of work, each including the ones below it: blocked, mechanical, operational, tactical, strategic, ideation. Ideation is marked as dangerous, because it creates work and has no natural stop.
  - A second setting says how far the agent goes before it hands back: at each state end, by the agent's judgment, at the next sign-off, or only on blockers.
  - Why two settings: on one day, the stop hook was right eight times and wrong five, and "a rule that is right eight times and wrong five cannot be tuned into seeing the difference. The person can".

  **Partly worked:** the two settings that ask for fewer stops did not respond when pressed (i60).
- **Fit: adapt, later.** It gives "Autonomy, a slider" its two axes. Record it now so that it slots in; build nothing yet. Adds new, so only as a note under "Later, and must slot in".
- **Touches:** chapter 1 "Later, and must slot in"; F12; v1 B6, v2 H1.

**C5. A bug you can see and fix is not a stray**
- **Where:** `contract.md` rule 4.
- **In v3:** The owner ruled after agents left visible bugs alone because they were "outside of your diff". Note the bug, finish the step, then fix it. A fix you do not know, or one the size of a redesign, stays a note. **Unclear.**
- **Fit: adopt** as one example under UC4, for the capture lane (v1 E1).
- **Touches:** UC4; Lean output (the step ends first, so nothing creeps in).

### D. Harnesses and the gateway (IF1, DEP1, DEP4, Q13, Modularity)

**D1. Host limits are data, and one check measures SE against the tightest**
- **Where:** `portability §6`, `§10` (milestone M2); i36 (shipped).
- **In v3:** Five breaks were found "by arithmetic, not by opinion", each a number over a documented limit:
  - A tool description over Claude Code's 2 KB cap.
  - Two guidance pages over Copilot CLI's 20 KiB output limit, beyond which it hands the model a file path instead of the text.
  - The rules file 31% over Codex's 32 KiB cap on AGENTS.md.
  - Five Copilot built-in tools missing from the block list.

  The designed fix: one file of host limits, each with its source and date, and a preflight check that measures everything against the tightest limit and fails loudly.
- **Fit: adopt.** Sharpens the verification of IF1 and Q13 ("a test against a table of host limits") and DEP4.
- **Touches:** IF1, Q13, DEP1, DEP4; Modularity (plugin generation, gateway).

**D2. Three tiers: a config file, a host feature, or the agent choosing to comply**
- **Where:** `portability §1`, `§5`.
- **In v3:** A mechanism that rests on a config slot ports with a file. One that rests on a host feature ports or does not. One that rests on the agent choosing to comply "does not port at all … it varies by model and fails silently". The audit corrected v3's own claim that porting was only "configuration".
- **Fit: adopt** as one field in DEP4: each SE mechanism names its tier per harness. A third-tier mechanism is guidance, never a guardrail.
- **Touches:** DEP1, DEP4, IF1; value proposition "Guardrails".

**D3. Facts for the hook adapter (checked August 2026; check again)**
- **Where:** `portability §7`, `§9`, `§11`, `§12`, `§17`, `§19`; `vplan` ("The prompt layer and the recital").
- **Facts:**
  - Copilot CLI runs the hooks in `.claude/settings.json` (PascalCase events, Claude's payload). It also runs `.github/hooks/*.json`, so a hook in both files fires twice.
  - VS Code runs `.github/hooks/*.json` by default. It runs Claude-format hooks only behind a preview setting that cannot be committed, and it ignores matchers.
  - The Copilot cloud agent reads only `.github/hooks/*.json`. Its limits: 59 minutes, one pull request, one repository, a disk that is deleted at the end.
  - Copilot CLI overrides a Stop hook after 8 blocks in a row.
  - VS Code's tool names differ from Copilot CLI's. v3's VS Code block list matched nothing, so on the host in daily use, the cage was off.
  - Claude Code cuts tool descriptions and server instructions at 2 KB, and skill descriptions at 1,536 characters.
  - JetBrains reads none of the instruction files.
  - A UserPromptSubmit hook fires once per user message, not once per agent turn.
  - The harness, not the model, decides which files are read.
- **Fit: adopt** as design input for Modularity's "one catch-all hook per harness":
  - Generate both hook files.
  - Each hook script reads its own trigger from the payload, and running it twice does no harm.
  - Each harness's block list uses that harness's tool names and is checked by a probe that lists them.
- **Touches:** Modularity (hook adapter, plugin generation); IF1; DEP4; F28, F29 (the blocks).

**D4. Keep the tool list byte-stable (delta to v2 C2)**
- **Where:** `portability §18`.
- **In v3:** A change to the tool list makes the whole prompt cache invalid. v3's tool order was stable only by accident; nothing pinned it. Do not filter the tool list per step. Count tokens with the API, not by dividing bytes.
- **Fit: adopt** as one gateway test: the tool order is fixed and tested, and deferred loading only appends.
- **Touches:** Modularity (SE gateway); Speed.

**D5. The harness's name goes into the session record (delta to v2 G1)**
- **Where:** `portability §3` (milestone M1); i36.
- **In v3:** The MCP handshake names the client, but v3 threw the name away, so no failure rate could be split by harness. Built in i36.
- **Fit: adopt,** within the person's ruling to "log all versions at session start": add the harness and its version.
- **Touches:** F21, Q14; DEP1.

### E. RAID, backlog and notes

**E1. A RAID trigger is a message to a future moment, and nothing delivers it**
- **Where:** `retro.md` ("The check that would have caught four of five"); `ovh-plan` ("Honest gaps": 202 of 220 open entries with no date of their last review, about 20 open entries already fixed); `vplan` ("Claims are assumptions, cited by id"); i60 (the stop-at control: "a note and not a register entry").
- **In v3:** The register grew to 482 entries. Entries whose triggers had fired went unread, and four of five failures in one piece of work were already named in it. Rulings:
  - Give each assumption a date beside its event trigger.
  - The retro lists the entries whose trigger fired.
  - "An assertion about the system is checkable, so check it rather than citing it."
  - A live defect that is about to be fixed is a note, not an entry.
- **Fit: adapt.** Sharpens Methods "RAID register": a check settles what it can, and the retro (F22) lists the entries whose condition came true. No fields beyond v1 C7.
- **Touches:** RAID register; F22; A3, A5, A6 (probes owed).

**E2. Debt as a kind of RAID entry, with its repayment named when it is taken**
- **Where:** `deliverable/machines/items/raid.md` (kind `debt`, section "Repayment").
- **In v3:** "Debt is visible or it is lying." There were 19 debts by i61, and the retro swept them. **Unclear.**
- **Fit: adapt** as one more value in the RAID Type column, not a new mechanism. Our "Guess" lines and the numbers marked * are the debt we carry now.
- **Touches:** RAID register; I2, I3.

**E3. Notes stay local; rewriting a note into the backlog is the privacy line (delta to v1 E1 and E3, v2 C4)**
- **Where:** `vplan` ("Notes, triage, and the options pool"); `contract.md` rule 4 ("You never write the backlog yourself"); i17 (shipped).
- **In v3:** Raw notes never enter git. The retro rewrites each note it keeps as a backlog item "for a reader who never saw the note"; an item that shares a six-word run with its note is refused. "Something nobody can state cleanly for another machine was never worth standing." **Worked:** built and used. Agents still wrote to the backlog directly until the owner ruled it out.
- **Fit: adopt.** Sharpens Q8 (project content stays with the person) and the Backlog page: only the retro writes the backlog.
- **Touches:** Backlog page; Q8; F22; Modularity ("your org: private").

### F. Smaller details, one line each

- **F1. "What a change needs before you see it":** a table from the kind of file changed to the restart it needs (none, restart the host, re-run the install). `README.md`. Adopt as one line in the docs for a component in development. Sharpens Modularity ("Component in development").
- **F2. `--version` answers first, before any config is read:** it is the question people ask when the install is broken. `guidance/method/engineering.md`. Adopt as an example under F2 and F18.
- **F3. The SE marker is a committed file, found by walking up the folders; when it is missing, SE says so loudly.** v1's answer, kept in `vplan` ("The `.se` folder"). Adopt as a detail of F13 and F14.
- **F4. Hash a canonical form, never file times (delta to v1 B3, B4).** `vplan` ("Hashing — a ladder"): hash at the level the change should ripple at; normalize line endings, whitespace and key order. Adopt: it keeps the ripple small, as the person asked.
- **F5. Split the computed change set, and maybe check it later (delta to v1 idea 4).** `vplan` ("The blast radius"); i18 and i65, both seeded. "Needs a new ruling" (its own subject moved) is kept apart from "probably still holds" (pulled in by a named root). i65 also lets the work go on while a background check tests the candidates until the next gate. Unbuilt. Adapt: take the split now; park the deferred check.
- **F6. Architecture is whatever is hard to revert.** `vplan` ("Architecture versus detailed design"). Adopt for Part II and for I3 (deciding which of C1 to C4 are architecture).
- **F7. Every artifact is readable text; figures are SVG, Mermaid or ASCII.** `vplan` ("Captured images"). Adopt as an example under IF3.
- **F8. Measure the person's time spent judging against the time spent writing artifacts.** `vp-rigor-without-toil.md` ("the share of a session's person-minutes spent on redlines and adjudications"). Adopt as a second measure under Speed or Guidance; v3 never took a reading.

**Already ours** (v3 confirms; one line each):
- A check at write time costs one call, a hunt costs four (`vp-rigor-without-toil.md`, measured on 16 Aug): F10, F33.
- The engine checks and fixes a written file without asking (`guidance/method/engineering.md`): F33.
- Past one second, say what is happening and finish in the background (i60): Q15.
- The position is recomputed from the repository (`ovh-plan`, "What was KEPT"): F6 and v1 B2.
- v1's "ten laws" (`vplan` Part 4: template first, no embedded data, discover once and fix in one pass, and the others) were mined in `quack-v1.md`.

---

## Rejected, and why

- **The cage and its tool lane** (`README.md`, `portability §11`): v3's own measurements confirm the earlier rejection. The cage was off in VS Code (wrong tool names), five Copilot tools stayed outside it, Copilot subagents were not caged, and the tools and rules cost about 29,300 tokens before any work.
- **The reading proof and the recital at the front desk** (`front-desk.md` §0, `vplan` "The prompt layer and the recital"): this is v1's attest ritual again, which the person rejected. v3 also found that a subagent inherits the reading credit with an empty context (i64). Our F2 greeting is enough.
- **The narration argument on every call** (`portability §18`, `§20`): it was 16% of all records, and its 888-byte description was repeated on 34 tools; "a toll paid with empty briefs is paid". Our logs (F21) come from the harness.
- **Steps that exist only to ask for helpers** (`spawn-for-*`, `milestones`): 105 calls for blank fields. Under C2, the decision to delegate happens inside a step.
- **Work tokens as the unit of work, with counts shown on states** (i63): built for an engine-walked state machine, which we do not have. It adds an object.
- **Drawn and compiled state machines (canvas, PlantUML, an own Cytoscape renderer) and the mirror UI** (`vplan` D1, `ovh-plan` "The code, by the numbers"): presentation was 12,300 of 47,000 production lines (26%). Same lesson as the v1 and v2 boards.
- **"Churn is acceptable" and "migration cost is never a reason to keep something wrong" as standing rules** (`guidance/method/engineering.md`, `overhaul.md`): they push toward rewrites. One overhaul seeded nine hygiene iterations and one shipped. F25's switch-off is the lighter answer.
- **Dropping the waiver** (`vplan` "The waiver — NOT adopted"): v3 dropped waivers because "the engine refuses". Our F11 switch-off is a waiver and stays; F12 and Q9 keep it visible.
- **The rule of cool** (`guidance/method/engineering.md`): a tiebreaker for a hobby project. Our design decisions use criteria (Part II).
- **The unattended run that invents work in batches** (`guidance/method/autonomous-run.md`): ideation is the dangerous rung, and autonomy waits (C4).
- **Re-owing the reading after a small edit, at a finer grain** (i60): we have no reading proof.
- **Declared departures for each module ("doors")** (`deliverable/machines/doors.md`): our components talk only over the bus. A list of departures would be a second rule beside the contracts.
- **The comment system everywhere, by voice** (`vplan` "The comment system — the vision"): out of scope for now.

## The person's verdicts (6 Dec)

- **1 Cost table in every retro:** adopt, per step, with calls as the metric. (SE's retro tried it per chapter.)
- **2 Past work as the benchmark:** agreed in principle, not a decision: there is no good past work to replay yet.
- **3 What SE hands the agent costs tokens every turn:** nothing new.
- **4 Delete a working part, see what turns red:** the traces should show it; the overhaul may do it.
- **5 A gate judges against what the work was for:** adopt. The kickoff of every chapter writes down its goals; the gate judges against those goals and the value propositions, never against a step's claim that it is complete. Now in the Methods page (kickoff, round 4).
- **B4 The last review's open points are the next gate's first check:** adopt. Now in round 2.
- **C3 Escalation triggered by counts SE keeps:** obviously. The engine is the deterministic part, and checks everything it can.
- **C2 Delegate when the reading is long and the answer short:** adopt: delegate when the work is its own context and only its result is needed.
- **C1 Rigor matrix:** similar to v3, different in detail; designed later.
- **D1 Harness limits as data:** adopt, especially the maximum size of a call.
- **E1 A RAID trigger nothing delivers:** adopt. The retro reads the RAID entries and lists those whose condition came true (now in F22). General rule: a condition that can be checked mechanically carries its check as code, and the engine runs it; this holds for RAID conditions and for checklist items alike (Backlog: Templates as tools).
- **E2 Debt as a RAID type, its repayment named when taken:** adopt. Now in the RAID register card and the scales.
- Other ideas in this file: no verdict given.
