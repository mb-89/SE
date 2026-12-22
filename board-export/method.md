# Methods

Methods

How we work on the book (every chapter)

**Glossary** (all chapters)
- Monitor: a background check that reports findings.
- Finding: a monitor's report, with a severity: info, warning, error or critical.
- Guard: a check that stops work, for example a push while an error is open. Each has a level in the settings; an override is logged.
- Action: one tool call of an agent.
- Dev branch: `main`, the default branch; work is merged into it through pull requests (C1.b).
- Release: a tagged version of the repository and its artifacts, prepared on the branch `release`.
- Release suite: the tests a release runs: every suite-only test, and every test without a passing result.
- Marker file: the file that makes a repository an SE project. Without it, the project is foreign.
- Private check: removes from anything that leaves a session what is on the private list.
- Field report: what a session reports when it ends, from its notes.
- Review notes: what a gate review writes for the review of a later chapter.
- Affected test: a test that a change is proven to reach.
- Contract: the tests that state what a part's users need from it.
- Region: a marked part of a file that implements one design element. Glue belongs to what it connects.
- Harness: the program that runs the agent, such as Claude Code.
- Project state: where each item stands in the process: which steps are green, out of date or unknown, and what is blessed, frozen or backlogged. Derived from the repository, never stored.
- Checkpoint: the recorded end of a step, from which a step counts as green.
- The plan: the order of the work packages, made in 6.7; the queue follows it.
- Bless: a person's approval of a work item's design input or output. A blessed input is frozen.
- Tab: one part of a work item's page that a person can send back with a note.
- Pool: the waiting actions of one role.
- Registry: the one list of SE's commands, tools and steps. The shell commands, session commands and agent tools are generated from it, each where its command declares a place.
- Operation log: the one log of what SE did, with timestamps (Q14).
- Private list: what the private check removes.
- Autonomy: what an actor may decide alone, on rungs from lowest: blocked, mechanical, operational, tactical, strategic, ideation. A reserved act needs the top rung (F64).
- Stream: a group of work packages that runs in parallel with others, with sync points (F58).
- Named value: a value defined once and used by name (F63).
- Reference machine: the cloud box; absolute times hold there (Methods: Timing budgets).
- Worker: see C1.
- Hub: the one message bus every SE function talks through (DEC17, CR-15 in changes/CR-15.md).
- Door: a function that touches the outside (the person, the agent, Git, the installation, colleagues, the benchmark).
- Fixed block: a part every candidate keeps as given, such as the hub or the RUNME script.
- Warm index: SE's in-memory picture of the project, read from memory and updated on change (Q21).
- ACP: the Agent Client Protocol, through which an editor drives a coding agent.
- APM: the Agent Package Manager, which installs one package into several harnesses.

| Gate preparation (every chapter) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - The chapter's steps: their outputs<br>- The kickoff: the chapter's goals<br>- The gate: its Passes when and its review rounds |
| Inputs | - The chapter's outputs<br>- Passes when<br>- The review rounds the gate runs |
| Process | 1. Check each Passes-when item against the outputs; fill the gaps.<br>2. Run the gate's review rounds on the own work, and fix each finding.<br>3. Prune: remove what no consumer needs, and each repeated fact. No drafts stay.<br>4. Check the handover: a fresh agent can go on from the written outputs alone. Nothing lives only in the context.<br>5. List each Passes-when item with a link to its evidence.<br>Then the gate starts outside reviewers, each with a fresh context. |
| Outputs | - The chapter's outputs, cleaned<br>- Passes when, each item with a link to its evidence |
| Customers | - The gate's reviewers: outside agents with a fresh context<br>- The next chapter's fresh agent<br>- The person, for the verdict |
| Enablers | - Gate review method (this page)<br>- Validators: form, links, traces<br>- Prose review rules<br>- The usefulness test of the step model |
| Why the step pays | The gate aims to pass without findings. A finding the author fixes costs less than one an outside reviewer must load the whole chapter to find. Pruning also keeps the next agent's reading short. |
| Skip rule | No skip. For a small chapter it is a short pass. |

**One point of truth**
Each fact lives in one place; everything else refers to it.

**Prior art before solutions**
A step that frames a solution starts from a live scan of what exists, our old systems included.

**Existing solutions are alternatives**
Where an outside framework solves a problem, we use it, or weigh it against building our own by benchmark.

**1 Understandable and in form**
First, explain the work back in your own words, from what is written alone. Write one or two lines per part under review. List each name, term or reference that the written work does not explain or link. Then: is it brief, and does it say each thing once (elephant-goldfish, left)?
Fill: the explanation, and each finding with where. Work that cannot be understood from what is written cannot be judged: the gate fails.

**2 Verify: built it right**
First: are the open points of the last review closed? Then: does every step have its outputs, and do they meet the gate's pass criteria?
Fill: one line per criterion, with its verdict.

**Each chapter answers its own question**
The vision says what and why; how belongs to design.

**Old systems are input, not answers**
Text from quack and SE is weighed like any other source.

**Bootstrapping: templates later**
While we brainstorm, the board is the template. Once a step's shape settles, it gets a template, and what the template does not ask is not answered.

**3 Validate: built the right thing**
Does the work answer this chapter's question, against the vision and a live prior art scan?
Fill: what is missing, wrong or out of scope; assumptions to log.

**Every chapter starts with a kickoff**
A fresh agent starts each chapter. It reads the guidance for the whole chapter first, then works, from what earlier chapters wrote down. If it must read much to catch up, the records are not good enough. The kickoff writes down the chapter's goals; its gate judges against them.

**No forward assertions, no history**
A part describes only itself as it stands. It holds no claims about other parts, no decisions about the method, and no account of how it got there.

**Story shape** (Cockburn's usage narrative)
One sitting, start to end. Left: one want, as "As a ___, I want ___, so that ___". Right: the steps the user takes, each with what SE does in response. Below: what it assumes.

**4 Goals and traces**
Does the work serve the goals written at the kickoff, the value propositions and the earlier chapters? A step's own claim that it is complete counts for nothing. A value proposition is met only by a step that delivers it, cited by its place (story 7, step 3); a mention does not count.
Fill: one row per value proposition or goal: met by which step; cross-cutting; or not met, which fails the gate.

**Use case shape** (Cockburn)
A goal reached in one sitting, written once: a main path, its variations and failures, and the stories it comes from.
"Touches:" names the context boxes it uses. Gate preparation checks that each box is touched by a use case, and each touch has a box. Chapter 3 writes one interface requirement per box.

**Traces point to what is consumed**
A consumer names its sources; a source never names its consumers. So every change happens in one place.

**Diagrams**
Solid arrows are the process flow. Dotted lines join a step to its work outputs.

**5 Red team**
Attack the work: where does it break, what was overlooked?
Fill: one finding per line, and the kill criterion.

**RAID register**
One per project, for what touches the outside world: risks, assumptions, issues, dependencies, decisions and debts. Each entry has a type, one statement, a probability, an impact, and where it comes from. A debt also names its repayment when it is taken. The register carries its own scales.

**Applicability matrix**
Rows: the use cases, and the quality characteristics of ISO/IEC 25010. Columns: the lifecycle phases 1 to 8. Mark each cell that applies. A marked cell with no requirement is a gap.

**Experiment** (Popper's falsification; pre-registration)
A claim is tested by trying to refute it. Written before the run:
1. Claim: one sentence.
2. Prediction: what we observe if it is true, with a number where possible.
3. Refutation: the result that proves it wrong.
4. Budget: the most tokens and time it may cost.
Then run the cheapest test that could refute it. Result: survived, refuted, or no answer within the budget. A claim that survived is not proven, only not refuted.
Test only what can change a decision (value of information).
Use: 5.2 Spikes.

**6 Steelman the opposite**
Make the strongest case for the opposite choice, such as not building this at all.
Fill: the case, in its best form.

**Requirement record**
- ID: stable, never reused
- Statement: in the template below
- Kind: functional, quality, constraint or interface; a quality names its sub-characteristic
- Phase: the lifecycle phase it applies in
- Verification: test, analysis, inspection or demonstration; a pass value only where one must be met
- Why: what we win with it and what breaks without it, readable without the sources
- From: the use case, value proposition or RAID entry it comes from
- Adds: what it says that its source does not: a condition, a number, a state or a pass value. Empty means it is a tag, not a requirement. This holds for every refinement, at every level.

**ISO/IEC 25010:2023 qualities and their sub-characteristics** (check against the standard)
- Functional suitability: completeness, correctness, appropriateness
- Performance efficiency: time behaviour, resource utilization, capacity
- Compatibility: co-existence, interoperability
- Interaction capability: appropriateness recognizability, learnability, operability, user error protection, user engagement, inclusivity, user assistance, self-descriptiveness
- Reliability: faultlessness, availability, fault tolerance, recoverability
- Security: confidentiality, integrity, non-repudiation, accountability, authenticity, resistance
- Maintainability: modularity, reusability, analysability, modifiability, testability
- Flexibility: adaptability, scalability, installability, replaceability
- Safety: operational constraint, risk identification, fail safe, hazard warning, safe integration

**7 Rate every finding**
Each finding from 1 to 6 gets its impact and difficulty, and a proposed fix with its place. A finding about a later chapter is a note for that chapter's review; it does not count in this verdict. The gate changes nothing: it only writes its report.

**Rules pull their weight** (every rule: requirements, process rules, guidance, guards)
- Admit: a rule guards a failure class, not one incident, that is likely without it and that nothing else catches. An admitted rule is also cheap to follow. One rule that blocks several classes beats several rules.
- Fields: Guards against (the classes); Cost (low, medium, high); Caught elsewhere? (must be no); Replaces (a rule), or why the deck grows; Review at (the overhaul at which it is due).
- One in, one out: a new rule replaces one, or states why the deck must grow. Detail before adding.
- Sunset: at each overhaul, one agent reviews the rules that are due; each must be argued for again. Firing data is input, never the verdict (a rule kept by everyone never fires).
- Checked: the author fills the fields; a tool refuses empty fields; the gate judges new and changed rules; the overhaul runs the sunset.
- Every register: the same holds for requirements, RAID entries and backlog lines. A new entry replaces one or states why the register grows; entries use facets; similar entries merge. The retro and the prose scans check it.
- The rule book is a view: a query over all items of kind rule, never a file.
Sources: [Google style guide goals](https://google.github.io/styleguide/cppguide.html), [NASA cockpit checklists](https://ntrs.nasa.gov/citations/19910017830), [Queensland sunset review](https://s3.treasury.qld.gov.au/files/Guidance-Note-Sunset-review.pdf), [One in, one out](https://www.bundesregierung.de/breg-de/aktuelles/die-buerokratiebremse-one-in-one-out-regel-1964512)

**Interface requirements** (ISO/IEC/IEEE 29148, INCOSE, NASA)
Chapter 2 identifies each outside box in the context diagram. Chapter 3 writes one interface requirement per box, solution-free: what crosses, which way, which fixed outside standard, "as defined in" its definition. Chapter 6 writes the definitions (the usage in 6.1, the contracts in 6.3), as an interface control document does.
Sources: [29148 SRS template](https://github.com/G7DAO/idea-submission-guidelines/blob/main/SRS-Template.md), [INCOSE 2010: Writing and managing interface requirements](https://web.mst.edu/%7Elib-circ/files/Special%20Collections/INCOSE2010/Writing%20and%20Managing%20Interface%20Requirements.pdf), [INCOSE 2010: interfaces tutorial](https://web.mst.edu/lib-circ/files/Special%20Collections/INCOSE2010/Everything%20you%20wanted%20to%20know%20avout%20interfaces,%20but%20were%20afraid%20to%20ask.pdf), [NASA IRD outline](https://www.nasa.gov/reference/appendix-l-interface-requirements-document-outline/)

**8 Verdict, by the person**
Passed; passed, once the listed fixes are made (after the gate, with no second review). The third verdict is failed, which brings a new preparation and a second gate.
Failed means one of two things. The first is that it is clear or very likely that the work does not meet its goals. The second is that the work is so incomplete that the gate cannot judge it (for example, traces or test coverage missing in large parts). Work that is complete in structure, with small flaws, does not fail.
Each point is rated: impact and difficulty; blocking is impact H, or M with difficulty H. A blocking point is a listed fix. An open point is carried, with where, and does not stop the pass. Agents always find something, so most findings are open points.

**Requirement template** (EARS, SOPHIST MASTeR, INCOSE Guide to Writing Requirements).
[Condition,] SE shall | should [provide <whom> with the ability to | be able to] <process verb> <object> [details].
- Condition: When <event>; While <state>; If <unwanted event>, then; Where <feature is present>. A requirement without one always applies.
- Middle part: none when SE acts by itself. It is "provide <whom> with the ability to" when a person acts, and "be able to" when an outside system acts.
- "shall" binds, "should" is a wish.
- Structure (as a German statute: § and Absätze): the first sentence is the general rule. Facets a, b, c each refine it with one idea in one sentence, with their own verification. Exceptions come last ("does not apply when"). Terms live only in the glossary. Cited as F4.b. Tests are atomic per facet.
- Checks: active voice; no vague words (fast, easy, user-friendly) and no escape clauses (if possible, as appropriate). Every number has a unit and a source, or is marked as a guess. The requirement says what, never how.

From quack v3's review rounds (`meth-review-rounds.md`), with form first and the steelman added. Rounds 2 to 6 run as a goldfish: a fresh session that gets the work and this method, never the author's context. The reason is that the author reads in what they meant. Round 1 has its own goldfish check. A first pass reviews everything. A later iteration reviews only what changed since the last passed gate, and what that change touches. Until tracing is mechanical, round 4 checks traces by hand.

**Template: decision criterion** (4.2, 5.1)
- Name: a few words.
- Definition: what it means for a candidate to be better here, in one sentence.
- How judged: what the marker looks at, before and after a measurement exists (a proxy is named as one).
- Source: the value proposition or requirement group it comes from.
- Requirements: the ids it holds; each requirement sits in one criterion only.
- Ratings: importance and difficulty, with the RAID entry they come from (filled groups only).
- Weight: fixed before the first candidate.
A criterion without a definition or a way of judging is a finding.

**Timing budgets**
A budget is written in seconds on the reference machine, the cloud box, where a fixed reference task takes about 2 s. On another machine, the budget scales with the reference task's time there, timed just before in the same run. No machine factor is stored (CR-4). Model and network waits are logged but never budgeted. Tests never read the clock: the times are recorded and the retro reads them.

**Gate preparation**
The last step before every gate, always done: prune, read what the gate checks, and fix what can be fixed. List the open points and notes of the last review, each with its state. Run the trace tool: every requirement reaches the chapter's level, checked both ways, with no error (`ch5/i2/fit/trace56.py` until SE's Trace function exists). A trace error fails the gate. It is the last step that changes the work before the gate. The gate should find nothing. Step model: right of the Terms.

**Words and IDs** (the prose scan checks both)
- Words we do not use, because they say too little: "land" and "landing" (say "merge into `main`", or "release"); "graft" (say "combination"). A word goes on this list when a reader has to ask what it means.
- IDs are unique, never renamed and never reused; gaps are fine. An entry's state says what became of it (open, accepted, closed, merged into, superseded by). An entry that is no longer relevant can be deleted; its ID stays used (backlog: "Link model").
- Views such as the heat map and the open list are derived by a tool, never kept by hand (`tools/raid.py` for the RAID register).

**A measure needs a case**
Add a measure only with a plausible case that it serves a goal. A number with no such case is not a requirement.

**Detail before adding**
Before a new requirement, try to sharpen an existing one: add a detail, a list item or an example. New rules pile up until everything locks itself.

**Step model** (SIPOC with enablers)
Each process step: suppliers, inputs, process, outputs, customers, and enablers (tools, guidance, templates, people). Customers are inferred: each consumer names what it takes. An output stays only if a consumer needs it and nothing else gives it.

Reference methods

**Elephant-goldfish** (Google, Oct 2026)
The elephant holds the context and writes. Goldfish are fresh sessions that see only the result: they explain it back, look for gaps and judge whether it is ready.

**RCA on an A3** (SyA 05, 12)
Go from symptom to cause to root cause with 5-Whys and an Ishikawa diagram (6M). One A3 page: background, current state, goal, root cause, actions, results, next steps.
Use: 1.2 As-is; retros.

**Function analysis and ideality** (SyA 05)
Class each function: useful, insufficient, badly controlled, excessive or harmful. Ideality = useful effects / (costs + harm). The ideal final result does the function with no system at all.
Use: 1.1, 1.2.

**Kano** (SyA 06, 13)
Basic features are expected: missing, they dissatisfy. Performance: more is better. Excitement: unasked delight. Size the investment to the class.
Use: 1.5 value propositions.

**Requirements pyramid** (SyA 04)
Business goals say why; customer requirements what users want; system requirements what we build; subsystem requirements the detail. Each traces one level up; reject one with no source.
Use: 3.2 From.

**IEEE 29148 checklist** (SyA 04)
Each: necessary, implementation-free, unambiguous, consistent, complete, singular, feasible, verifiable, traceable. The set: complete, consistent, affordable, bounded. Pitfalls: "all", "and/or", passive voice, "TBD", vague adjectives.
Use: 3.2, 3.5.

**Quality-attribute scenario** (SyA 06)
Source, stimulus, artifact, environment, response, response measure. A scenario is testable where a bare quality is not, and becomes a test in chapter 6.
Use: 3.3.

**Utility tree** (SyA 06, 08)
Utility → quality → facet → scenario. Rate each leaf for importance and risk (high, medium, low). High-high leaves drive the architecture and get tactics and tests.
Use: 3.3, 4.1.

**Planguage** (SyA 06)
Tag, scale (what you count), meter (how you measure), minimum, target, outstanding, past (the old value). Fits guessed numbers better than one value.
Use: 3.3.

**Prioritization: PICK, Wiegers** (SyA 14, 12)
Size items XS to XL by comparison; place them on value against effort: proceed, investigate, consider, kill. For close calls, Wiegers rates benefit, penalty, cost and risk.
Use: 3.2; RAID decisions.

**FMEA** (SyA 20)
For each failure mode, rate occurrence, severity and detection; RPN = O × S × D. Act on the highest, then rate again. Detection matters for guardrails on agents.
Use: 1.6; 3.1 misuse.

**Cynefin** (SyA 12, 20)
Clear, complicated, complex or chaotic. In the complex domain cause and effect show only afterwards: probe in small steps, sense, respond. Match the rigor to the domain.
Use: every kickoff.

**Architecture content spine** (SyA 01)
Context; functional partitioning with qualities; static partitioning with interfaces; allocation; element descriptions; decision rationales; governance rules.
Use: the checklist for chapter 4.

**FRAME** (SyA 02)
Feasibility (does it work?), References (what exists?), Alternatives (always several), Models (what do we draw or simulate?), Elements (what are the parts?). Then rate and decide.
Use: chapter 4.

**Function tree, element tree** (SyA 01)
Function tree: solution-neutral "verb noun" functions, what the system does. Element tree: parts and interfaces, what it is. High cohesion, low coupling, volatile apart from stable.
Use: chapter 4.

**Morphological analysis** (SyA 01, 02)
A matrix of functions against options, filled from references first. One line through it is one solution variant.
Use: chapter 4.

**Decision model** (SyA 01, 02)
Collect criteria, keep the vital few (at most 11), weight them, make variants, rate, sum, discuss the top ones, select. Record it with the requirement it serves. Set-based: keep several good-enough concepts open until the facts arrive.
Use: chapters 4, 5.

**DSM and DMM** (SyA 01, 03)
DMM: functions and qualities against elements, for allocation. DSM: dependencies between elements; sequence it to find loops, cluster it to find modules. Later it measures conformance.
Use: chapters 4, 7, 8.

**Heuristics (Maier)** (SyA 02)
A heuristic guides action; a pattern is one. A good one makes sense in its domain, generalizes, fits in five minutes, has a clearly foolish opposite, and has stood the test of time.
Use: a test for our guidance notes.

**Governance rules** (SyA 01)
State the architecture's rules from day one, each with how it is enforced. A rule is enforced by review, by a change board, or best by a tool. Without them the architecture drifts.
Use: chapter 4; for SE, the guardrails.

**Views and arc42** (SyA 21)
Pick the fewest views the readers need (stakeholder/view matrix). arc42 has 12 sections, among them decisions, a quality tree, risks and debt. "Views are for communication, not backup."
Use: chapters 4, 9.

**Risk-based testing** (SyA 10)
Exposure = probability × consequence. Find risks inside-out (weak spots) and outside-in (quality categories, past faults). Risk sets each test's priority, depth and level. No risk, no test.
Use: chapter 6.

**Test design, Right-BICEP** (SyA 11)
Equivalence classes, boundary values, decision tables, states, all-pairs (1,200 cases down to 27). Right-BICEP: right results, boundaries, inverse, cross-check, error conditions, performance.
Use: chapter 6.

**Design for testability** (SyA 10)
Testability = observe + control: observation and control points, self-tests, logging and tracing from the start.
Use: chapter 5.

**Walking skeleton** (SyA 01)
Iteration 1 builds a thin system that covers the basic function and the qualities that drive the architecture. Then feedback, refactoring and small additions.
Use: 6.7 (the first green point); chapter 7 (the enabler packages first).

**Technical debt** (SyA 22)
The gap between the actual and the best cost of change. Keep it visible and priced; put internal quality into "technically done"; take debt only with a payback plan.
Use: chapter 7; RAID debts.

**Architecture review** (SyA 08)
Choose the review by its goal: quick or full, measured or judged, 3 to 5 key areas. Each finding as context, problem, solution. ATAM when quality trade-offs are in doubt. Reviewers find; architects solve.
Use: chapter 7; every gate.

**Function structure** (Pahl & Beitz, IDEF0, INCOSE)
A function turns an input flow into an output flow. It is written as verb plus noun, and its output differs from its input. Requirements say what a person gets; flows say what passes inside.
A flow record: id, name, kind (artifact, signal, store, control), type, unit where it has one, producer, consumers. Checks: no untyped flow; types match at each join; levels balance.
The function DSM (also the N² chart) is derived from the joins, never drawn. Clustering it gives the clusters, one or two levels. With the allocation (a DMM), the element DSM follows: DSM(elements) = DMMᵀ · DSM(functions) · DMM. A flow between two box rows also marks which options fit together: a type mismatch rules the pair out. Use: 4.1, 4.4, 5.5.

**Trace view** (quack prototype, 25 Sep)
One HTML page over a code tree. Overview: the V and a 3D city (a building is a file; height and colour by links, lines, git changes, coverage). A level: tree, columns, structure matrix (clusters by IGTA-plus over Thebeau, Leiden, Louvain, or your own groups), block diagram, levelled map, onion. For code, there is a call graph.
Where: quackitect `prototype/trace-view/`. Build (the header of `build3.py`): `./RUNME.sh index`, the coverage runs, then `extract2.py`, `build3.py`, `build2.py`.
Use: 5.5, 5.6, chapter 7.

**Clustering a structure** (Baldwin and Clark 2000; Sharman and Yassine 2004; Newman 2006; Hohpe and Woolf 2003)
1. Derive the DSM from the flows; a tie counts 1 / (readers of its type).
2. Name the bus by breadth, not by score: the types that about a third of the functions or more write or read. They become design rules (owner, version, contract tests) and leave the clustering.
3. Cluster the rest. Record the share of ties inside groups, modularity Q, and the types crossing groups. These numbers propose groups; they do not score a structure: Q rewards cohesion, not change impact. Score with "Scoring a structure".
4. Push further: ask what would raise the scores, even if it looks outlandish, and judge it in the real world. Moving narrow types onto the bus raises Q but only hides real interfaces (a shared database in disguise). Narrower types raise Q honestly.
5. One big ball that will not split: split a type, move a function, or add a mediator, and run again.
6. Wiring: a hub turns up to n(n−1)/2 links into n spokes. Inside a module, add a local hub when its tied pairs exceed its members.
7. Compare with the subject grouping; regroup unless a named reason keeps it. The crossing types are the interfaces: few, narrow, each a contract.
Known bias: the person prefers a hub from experience; the benchmark runs with the hub on and off (CR-17).
Use: 4.1. Worked example: `ch4/i2/v2/clustering-study.md`.

**Scoring a structure** (Parnas 1972; Baldwin and Clark 2000; Sullivan, Griswold, Cai and Hallen 2001; MacCormack, Rusnak and Baldwin 2006; Bouwers et al. 2011; Pisch, Cai, Kazman et al. 2024)
Modularity is change impact: a change to one element has minimal impact on the others (ISO 25010). Cohesion is not modularity.
1. Decision DSM: rows and columns are the decisions (5.4) and the design rules (the hub, the message types, outside formats and services). x depends on y when a change to y may force a change to x. Depend on the shared record (the log, an item, a message type), never on whoever produces it.
2. A fresh agent checks the dependencies before any score is read.
3. Candidates group the decisions into elements; design rules stay apart. Flow clustering may propose candidates; it never scores them.
4. Scores, by tool: M-score over every element (small modules that change alone: size penalty above 5, density across layers and inside). The next score is evenness (1 minus the Gini of the element sizes) without infrastructure and side tools, which may be small. The signal is the square root of M-score times evenness, high only when both are high. A wide gap between the two shows imbalance. Propagation cost checks the whole design. Every cycle between elements is named.
5. Checks: infrastructure is used by many: one used by fewer than two elements is a bad sign. A side tool does one thing, is used directly by a person or an agent, nobody depends on it, and it depends only on infrastructure. A function repeated across several elements points to a missing infrastructure element. Every element reaches outside tools through a port with adapters (best first, a person last), behind a lean interface.
6. Choose among the candidates where neither score rises without the other falling, by drivers. For each element: the types crossing its edge, and whether each side runs without the other.
Known bias: one agent writes the dependencies (hence 2).
Use: 4.1 (proposing groups), 5.5, retro. Worked example: `ch5/i2/elements/`.
