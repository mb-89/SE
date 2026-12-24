Note: a text export of a board. Each output card sits beside its step and is joined to it by a dotted line on the board; the export loses those lines.

# Chapter 4 · Candidates: the steps to the fourth gate

Steps after quack v3's gate M4 "candidates" (`rigor_matrix/rows/M4_*`), with merges.
- 4.1 Function structure: functions as transformations of typed flows, each serving an F requirement or enabling another function. The function DSM follows from the flows; its clusters are the rows of 4.4.
- 4.2 Decision criteria: the value propositions, filled up to 11 with rated requirement groups, ordered by pairwise comparison and weighted before any candidate exists.
- 4.3 Option search: the heavy research step. For each function cluster, the finders search for options: prior art and benchmarks, TRIZ, analogy, trimming (not doing it at all), heuristics, SCAMPER, probes. Each finder runs or is skipped with a named reason.
- 4.4 Morphological box: one row per function cluster, its options in the cells. It marks which options do not fit together. Each candidate is a consistent line through the box, chosen with judgment, with one card: how it works, its seams, what it leans on.
- Gate 4 approves the candidate set, never a winner. The Pugh matrix (5.1) evaluates it.

**Goals**
- Real alternatives: outside frameworks, and the option of not building a part, sit in the box beside our own designs.
- No favourite built in: no function names a technology, and the criteria and weights stand before the first candidate.
- Each candidate is judged on what the value propositions need, through the requirements.
- Lean: options and candidates only at the grade of detail that shows feasibility.

**4.2 Decision criteria**
Seed: the 7 value propositions that say what a person can do with SE. Quality holds for every candidate alike, as the vision does, so it is no criterion. Fill: 4 requirement groups rated by importance and difficulty from the RAID register. Order by pairwise comparison; weights fixed before the first candidate. Each requirement sits in one criterion. Definitions, how each is judged, the comparison and the ratings: `ch4/i2/criteria-pairwise.md`.

**Weight 3**
1. Efficiency: Q1, Q2, F55
2. Guidance: F7, F8
3. Two fronts: F56, F57, F58, Q18, Q19.a
4. Guardrails: F10, F26, F51, F15.c

**Weight 2**
5. Tools: F8.b, F22.d, F22.e, F33, C5, F62
6. Lean output: F31, F32, F37.d
7. Project state and recovery: F4, Q19 (b on), C13
8. Stays in bounds: Q3, F13

**Weight 1**
9. Modularity: Q17, F11.h
10. Version moves: F1.e, Q6
11. Without an agent: Q20, IF4.b, IF5, F59

Left out, each mostly held by a criterion above: harness reach, install on both systems, colleagues' review, test cost.
No requirement is scored alone: 5.6 checks the winner against every requirement.

Kickoff

4.1 Function structure

4.2 Decision criteria

**4.1 Function structure**
Every function talks only to the hub (CR-15). Only doors touch the outside.
- **H0 Hub:** carries and logs the messages.
- **Doors:**
  - D1 Talk to the person
  - D2 Bind the agent
  - D3 Keep the repository
  - D4 Manage the installation
  - D5 Exchange with colleagues
  - D6 Run the benchmark
- **Core:**
  - C1 Derive state
  - C2 Propose next
  - C3 Resolve step
  - C4 Keep settings
  - C5 Explain
  - C6 Check work
  - C7 Guard actions
  - C8 Trace
  - C9 Select and run tests
  - C10 Bless and merge
  - C11 Dispatch packages
  - C12 Release
  - C13 Learn
  - C14 Render
- **Off the hub:** S1 Route call audio (side tool, F60).
- **Message types (15):** request, answer, session, action, verdict, finding, item, state, settings, step, trace, result, package, page, log.
- **The bus (design rules):** request, answer, item, settings, finding, log: the types a third or more of the functions write or read. Each gets an owner, a version and contract tests.
- **Checks:** every F requirement in force has a function; every message type has a producer and a reader.

**Modules, the rows of 4.4** (clustered with the bus taken out: 68 % of ties inside, modularity 0.39; 6 narrow types cross):
1. Agent runtime: D2, C3, C4, C7, C13
2. Cockpit: D1, D5, C14, C1, C2
3. Quality gate: C6, C8, C9, C12
4. Merge queue: D3, C10, C11
5. Small tools on the bus: D4, D6, C5
Fixed blocks: the hub, the RUNME script, S1.

Model, diagram, the cuts, the gaps and renames, and the clustering study: `ch4/i2/v2/`.

4.3 Option search

**Fixed block: the hub** (DEC17)
- What it gives: each module has one interface, its link to the hub. The wiring grows with the number of modules, not its square. A new module plugs in by reading and writing message types, touching no other. Every message is logged in one place (the operation log); a module can be swapped for a fake in tests (CR-15).
- What NATS adds: parts on other machines and in other languages connect the same way; key-value and queues are built in.
- Where it runs: one embedded hub per machine, inside the SE program, listening only on this machine until the person opens it.
- Workspaces: each project is its own workspace (a NATS account), sealed off from the others on the same hub. A workspace has a token, a plain random value. A program without it can start its own workspace but cannot join an existing one. A program inside a workspace asks it for the token and hands it to the processes it starts, so they join. The token guards against misuse (a forgotten script changing settings), not against malice, and no person ever handles a login.
- Opening up: a leaf node links a machine's hub to a shared hub (for colleagues or cloud sessions). Only the subjects the person allows cross it.
- The bus types (design rules) on it: request, answer, item, settings, finding, log.

4.4 Morphological box

4.5 Gate preparation

**Passes when**
- every step above has its outputs
- each function serves a requirement or enables another function, each F requirement has a function, and no function names a technology
- each flow is typed, has a producer and a consumer, and joins matching types
- each criterion traces to a value proposition or a requirement group, with its weight fixed before the candidates
- each cluster has options from prior art, and trimming was tried
- each excluded pair in the box has a reason, and each candidate is a consistent line through it
- the set has two or more candidates, or says why not

Gate 4: passed

**4.3 Option search and 4.4 Morphological box**
Each subject group searched in its own session. Each of the seven finders (prior art, TRIZ, analogy, trimming, heuristics, SCAMPER, probes) ran or was skipped with a reason. Options found (pruned):

- Person and pages 34 (13)
- Agent binding 25 (9)
- Record and state 40 (10)
- Process engine 36 (9)
- Settings and guards 34 (10)
- Checks 40 (8)
- Landing 40 (8)
- Learning 48 (8)

25 probes run, 1 skipped (needs a person at a terminal).
Box: the 4 modules of 4.1 plus the small tools, with 47 facets and 170 alternatives. 1 excluded pair, 6 cells with a condition. The fit check runs in `box.py`. Candidates: **A** old SE on the hub (baseline) · **B** files first · **C** hub-centred, live · **D** SE drives the agent · **E** borrowed tools.
Coverage, box and candidate cards: `ch4/i2/step-4.3-4.4.md`, `ch4/i2/box/box.yaml`, `ch4/i2/rows/`.


# Chapter 1 · Vision and value propositions: the steps to the first gate

Blue boxes are the steps, top to bottom; steps side by side run in parallel. White boxes beside a step are its work outputs; pink ones are the value propositions. Steps follow quack v2's state machine (`quackitect@origin/v2:product/spec/ledger/se/machine-systematic.canvas`, "M1 Frame"), reordered. Prior art details: branch `concept-research` of SE, `prior-art-ch1.md`.

**Goals**
- The problem is named, with evidence.
- What SE is for and why, not how: vision, goal system, the bet.
- Each value proposition answers a need and has a success measure.
- Scope and non-goals are clear, and the pitch survives a hostile FAQ.

Kickoff

**Big idea**
SE teaches an agent, and the engineer who works with it, systematic engineering. Skills, guidance, tools and guardrails make the agent work like a system architect.

**To-be world**
We talk into the mic and dump raw ideas. The agent guides us through the process, shapes good design input, then builds to it: good software, constructions and documents.

**The bet**
Design input matters more than design output. Agents and many frameworks already produce output well, but good output solves nothing if the problem was not specified.
It pays off where the work has specific requirements that only the person holds, and the agent would otherwise be corrected again and again. On unspecific or one-shot work, SE does not win.
Kill criterion: over a build and a few changes, SE costs many times more than a plain agent, and its result is not substantially better. Then the bet has failed.

1.1 Vision

**Goal system**
Goals: good output that stays good through changes, and low effort: tokens and the person's corrections.
They conflict: guardrails cost effort, and each step closer to no errors costs more than the step before.
Ruling: at the same quality, SE costs less than a plain agent over a build and a few changes. Higher quality may cost more, in proportion to the gain (see Efficiency).

**Today, without SE**
An agent gets a prompt, a CLAUDE.md or a spec framework. It assumes instead of asking, fills what is left unstated with generic output, and writes too much code and text.

1.2 As-is

**Gap claim**
Spec stages and prompts exist. None combines a systematic-engineering method loaded with the agent, deterministic tools for the boilerplate, and checks on the output's shape.

**Why now**
Since mid-2026, models are good enough for this work. Earlier ones were not, and weaker models still struggle.

1.3 Delta

**Our own: quack v1–v5 and SE**
Worked: templates the agent fills; they enforce the shape and tell the agent what to do. Delegation to a few Claude sessions.
Unclear: the deterministic engine.
Failed: each ground down when we did too much with it. Guardrails slowed us and broke the tools (SE table at the top).

**External, to use or learn from**
- Spec frameworks: Spec Kit, OpenSpec, Kiro, Tessl, BMAD. Closest to us: Kiro's EARS requirements, BMAD's architect agent.
- Their critics name our failures: heavy workflows, unread markdown, ignored specs.
- Agents assume instead of asking, and overbuild (Ambig-SWE; HumanEvalComm; 33k agent PRs, MSR 2026; Anthropic's own docs).
- Stating what the output must do helps; format alone barely does.
- Against rule bloat: re-test rules on each new model, delete dead ones.

1.4 Prior art

**Guidance**
Need: the method is re-explained in every session, and an engineer without training in systematic engineering does not know it.
SE: guidance loads with the agent and biases it to SE's tools and process. By default, a task is walked through the full process; the person can override that. The same guidance teaches the engineer the method while they work.
Measure: corrections we have to make twice in one session (none: a correction holds for the rest of the session). The second measure is the steps skipped without the person's word. For the engineer: steps they do alone after the agent showed them once.

**Guardrails**
Need: without checks, the agent skips the tools and the output loses its shape.
SE: guidance does most of the steering; walls are few. QA where work is merged and released, as much as needed and as little as possible: lenient while working, strict at release. You can switch any of it off, visibly and only on your request.
Measure: improper work that is merged or reaches a release (none at release).

1.5 Value propositions

**Tools**
Need: the agent spends its reasoning on boilerplate, and the engineer does routine steps by hand.
SE: frequent work becomes a fast, deterministic tool, for the agent and for the engineer.
Measure: tokens and time spent on boilerplate (less is better). A tool that is slower than the agent doing the same work by hand, at the same quality, has failed.

**Lean output**
Need: agents overbuild: code nobody asked for, padded prose.
SE: output carries only what a requirement needs; what no requirement needs is found, and can go.
Measure: code that no requirement needs, and padding in prose (less is better).

**Efficiency**
Need: rules, tools and guidance usually make an agent costlier, and a plain agent needs many corrections before it meets what the person wants.
SE: the agent meets the person's requirements with fewer corrections, at a lower cost for the same quality.
Measure: cost (tokens) against quality over a build and a few changes, against a plain agent. Quality is the errors left and the correction rounds. A correction round is one time the person sends delivered work back. The person's answers to questions count as effort too. Time counts with a low weight: a longer run is fine when the tokens do not grow and the result is better.

1.6 Top risks

**Modularity**
Need: one SE for everyone loads what nobody needs, and private guidance and tools must stay private.
SE: everything comes as components. You choose and order them for your machine and project, and add your own without touching anyone else's.
Measure: changes that span components, and loaded parts the work does not use (less is better).

**Without an agent**
Need: engineering support must not stop when there are no tokens or no agent, and colleagues without SE must take part.
SE: every command works from a CLI. Templates render to standalone HTML that a person fills in, sends by email and returns; SE takes the answers back into the work.
Measure: steps a person cannot do without an agent (fewer is better).

**Quality**
Need: a tool that guides and checks the work of others must hold its own work to a standard.
SE: we judge ourselves against high quality standards, and we trace and test against them.
Measure: at each release, every quality requirement has a check that passed.

**Business case**
Internal and strategic. Not a product: it is how we will work, using AI to produce good engineering output.

1.7 Scope and non-goals

1.8 PR-FAQ pressure test

**Scope**
Guidance, tools and guardrails, for design input and design output. The deliveries are virtual: documents, software, CAD designs. Nothing in SE is specific to one kind of delivery; a CAD showcase is backlogged (Story 14). The design output stage can host another framework, since many do output well.

R1 and R2 in the RAID register.

**Non-goals**
- Building our own model
- A product (see Business case)
- Physical production, such as driving a 3D printer

**Press release** (draft)
*SE turns raw ideas into engineered work.* You talk; the agent asks what it needs, writes the design input with you and builds to it. Its method loads with it, routine steps are tools, every output is checked for shape, and a small change is merged in minutes.

**Later, and must slot in**
- Bigger fleets: more than one integrator, or higher worker caps, once the system is good enough. Done too early, they make parallel bad work.
- Autonomy, a dial turned up as the system earns it. Until the top level, a person signs off every gate.
- A rigor matrix: the process scales to the size and risk of the task. Until then, every task walks the full process.
The delegation mechanism is built now; only its scale waits.

1.9 Pitch

**Hostile FAQ**
*Why not just a good CLAUDE.md?* It has no tools. The system is too big for one file, and the agent would re-derive templates, tools and output shapes every time.
*Why does efficiency survive this time?* Efficiency is a value proposition with a measure. It may still fail (R1).
*Do benchmarks show that SE is better?* Not yet. The benchmark history (LESSONS.md, branch bench-results) can neither prove nor disprove the bet today, because those benchmarks do not test it (I1). The kill criterion is in The bet.

SE is for us, who build with coding agents and want engineering-grade results. SE is a system that teaches the agent, and you, systematic engineering and architecting. It gives the agent the tools and the QA to do it properly. Unlike a prompt or a spec framework, it carries the method with the agent and checks what comes out.

1.10 Gate preparation

**Passes when**
- every step above has its outputs
- the problem is agreed; it may stay unsolved here
- each value proposition has a success measure, without numbers
- each risk is in the RAID register

Gate 1: passed


# Chapter 5 · Architecture: the steps to the fifth gate

Steps after quack v3's gate M5 "architecture" (`rigor_matrix/rows/M5_*`), with merges and two moves. An outlined step is optional.
- 5.1 Pugh matrix: mark every option per facet against what exists today. Pick the best per facet that fits, and check the result as a whole against the lines. Fresh agents score, without the composer's reasoning. Only conflicts need a judgment. Feasibility is no criterion. The matrix proposes a winner and shows how few changes flip it.
- 5.2 Spikes (optional): an experiment for each guessed mark that can flip the winner, and for each feasibility doubt of a candidate that can win. Then go back to the matrix. Skipped when the choice holds and nothing that can win is in doubt.
- 5.3 Synergies: search the box for options that do more together than apart. Also search it for combinations that show something chapters 3 and 4 missed (flagged as findings). Then the winner is declared, here and not before.
- 5.4 Decision records: one per architectural decision, in the RAID register, with its rejected options and the requirement that forced it.
- 5.5 Element structure: the winner becomes elements. A tool seeds one element per option of the winner and proposes clusters; the agent merges or splits, each move with its driver. The allocation (functions to elements), the element DSM and the interfaces follow.
- 5.6 Allocation and fit: every requirement reaches the structure level by level. It does so through its functions, or through a design rule of chapter 4; no path jumps to an element. A number budget is split over the elements on its path. A fresh agent walks the quality scenarios: addressed, at risk (a RAID risk) or unaddressed (a RAID issue). A failure sends the work back to 5.5, 5.1 or 4.4.

Kickoff

**Goals**
- A choice anyone can check: change a weight or a mark and see whether the winner holds.
- Better than today, or keep today: the datum is what exists now.
- Close calls rest on evidence, not on guesses.
- Every requirement has a home in the structure, and each decision is recorded once.

5.1 Pugh matrix

5.2 Spikes (optional)

5.3 Selection

5.4 Decision records

5.5 Element structure

5.6 Allocation and fit

5.7 Gate preparation

**Passes when**
- every step above has its outputs
- each guessed mark that can flip the winner was spiked, or the skip has a reason. The same holds for each feasibility doubt of a candidate that can win
- the matrix computes the winner against what exists today
- the combination search was done in the box, each combination kept, dropped or flagged with its reason
- each architectural decision has a record with its rejected options and its requirement
- each function sits on an element, each flow between elements has an interface, and each split or merge names its driver. Each element has a case (its value proposition, the requirements only it carries, what breaks without it)
- every requirement reaches the structure, none left; each number budget adds up
- each quality scenario has a verdict from a fresh agent; each one at risk is a RAID risk, each one unaddressed a RAID issue

Gate 5: passed


# Chapter 2 · Function and usage: the steps to the second gate

Steps from quack v3's gate M2 "inputs" (`rigor_matrix/rows/M2_*`), with a kickoff. Stakeholders are part of the context.

**Goals**
- Use, not design: what a person does with SE, step by step.
- Each value proposition shows up in a story step.
- Each use case comes from stories, with its variations and failures.
- The context shows who and what SE touches.

Context diagram
- People: SE developer (story 9); Colleagues (stories 3, 11, 12); You: user
- Outside interfaces (technical):
  - Benchmark suites (story 9)
  - Teams calls (day 8)
  - Foreign projects (story 6)
  - Operating system (story 1)
  - Version control and its host, with pages (stories 1–5, 7, 9, 11)
  - Package managers (story 1)
  - Other tools and agents (story 8)
- SE developer (story 9) ⇄ SE: changes, releases ⇄ benchmark reports
- SE ⇄ Benchmark suites (story 9): runs ⇄ results
- Colleagues (stories 3, 11, 12) ⇄ SE: reviews, comments ⇄ shared work
- SE ⇄ Teams calls (day 8): calls ⇄ notes
- SE ⇄ Foreign projects (story 6): reads house rules ⇄ changes nothing
- SE ⇄ Operating system (story 1): files, self-tests ⇄ system facts
- You: user ⇄ SE: ideas, rulings ⇄ questions, results
- SE ⇄ Agent: Claude Code, local or in the cloud (all stories): guidance, tools, checks ⇄ work
- SE ⇄ Version control and its host, with pages (stories 1–5, 7, 9, 11): commits, releases
- SE → Package managers (story 1): installs
- SE → Other tools and agents (story 8): Markdown documents

Kickoff

2.1 User stories

2.2 Context

2.3 Use cases

2.4 Gate preparation

Gate 2: passed

**Passes when**
- every step above has its outputs
- the stories, context and use cases describe use, not design
- each value proposition has a story step
- each story step is in a use case, in general form
- each use case names its stories, and has a main path, variations and failures
- each assumption is in the RAID register, and each use case names the assumptions it relies on


# Chapter 3 · Requirements: the steps to the third gate

The rows are the files in `requirements/`.

Steps after quack v3's gate M3 "requirements" (`rigor_matrix/rows/M3_*`), with an applicability matrix first.

Phases: 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023.

**Goals**
- Each use case path, variation and failure becomes requirements.
- Each value proposition and goal is delivered by named requirements.
- Each requirement says what, not how, and can be verified.
- Each lifecycle phase and quality is checked for gaps.

Kickoff

| Use case or quality | 1 | 2 | 3 | 4 | 5a | 5b | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|---|---|
| UC1 Start SE |  |  |  | ✓ | ✓ |  | ✓ |  |  |
| UC2 Work on a project |  |  |  |  | ✓ |  | ✓ |  |  |
| UC3 Propose the next step |  |  |  |  | ✓ |  |  |  |  |
| UC4 Work through a step |  |  |  |  | ✓ |  | ✓ |  |  |
| UC5 Change how SE behaves |  |  |  |  | ✓ | ✓ |  |  |  |
| UC6 Work in a foreign project |  |  |  |  | ✓ |  |  |  |  |
| UC7 Release the project |  |  |  |  | ✓ | ✓ |  |  |  |
| UC8 Remove SE |  |  |  |  |  |  |  |  | ✓ |
| UC9 Improve SE from its own work |  |  |  |  | ✓ |  | ✓ |  |  |
| UC10 Read the work without SE |  |  |  |  | ✓ |  |  |  | ✓ |
| UC11 Feed forward a late idea |  |  |  |  | ✓ |  |  |  |  |
| UC12 Develop and release SE | ✓ |  |  |  |  |  | ✓ |  |  |
| UC13 Benchmark a version | ✓ |  |  |  |  |  | ✓ |  |  |
| UC14 Bless a work item |  |  |  |  | ✓ |  |  |  |  |
| UC15 Build on two fronts |  |  |  |  | ✓ |  |  |  |  |
| UC16 Run streams and backlog work |  |  |  |  | ✓ | ✓ |  |  |  |
| UC17 Share work for review |  |  |  |  | ✓ |  |  |  |  |
| Functional suitability |  |  |  |  | ✓ |  |  |  |  |
| Performance efficiency |  |  |  | ✓ | ✓ |  |  |  |  |
| Compatibility |  |  |  | ✓ | ✓ |  |  |  | ✓ |
| Interaction capability |  |  |  | ✓ | ✓ |  |  |  |  |
| Reliability |  |  |  |  | ✓ |  | ✓ |  |  |
| Security |  |  | ✓ | ✓ | ✓ | ✓ |  |  |  |
| Maintainability | ✓ |  |  |  | ✓ |  | ✓ |  |  |
| Flexibility |  |  |  | ✓ |  |  | ✓ |  |  |
| Safety |  |  |  |  |  |  |  |  |  |

3.1 Applicability matrix

A mark means that the use case or quality applies in that phase. Settled: phases 2 (manufacture) and 7 (refurbishment) never apply, because SE is software that is copied, and renewed by an update. Safety never applies, because SE harms no person, property or environment.

3.2 Functional requirements

3.3 Quality requirements

A2, A4, A5, DEP3, DEP4, I2, R3, R4, DEC11 to DEC16 and D1 in the RAID register.

3.4 Assumptions into RAID

3.5 Gate preparation

Gate 3: passed

**Passes when**
- every step above has its outputs
- each use case's main path, variations and failures have requirements
- each value proposition and goal is delivered by named requirements
- each requirement follows the template, with its record fields
- each marked matrix cell has a requirement, and each requirement's cell is marked
- each assumption is in the RAID register

Numbers marked * are guesses (I2 in the RAID register). Times hold on the reference machine, the cloud box, where the reference task takes about 2 s*. On another machine they scale with the reference task. See "Timing budgets" on the Methods page.


# Chapter 7 · Implementation: the steps to the seventh gate

Steps after the flow direction (`ch8/flow-direction.md`), the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8) and the "not rocket science" rule. Draft; walked with the person when chapter 7 starts. The parallel work follows the plan of 6.7, on two fronts. The enabler packages and spikes go first, through the same design input and output reviews as every package. The tests and the tools decide what is done, not the agent.
- 7.1 Design input: the design front writes the next package's design input and its tests, as late as possible. A review blesses it on the work item page.
- 7.2 Build: the build front makes the package's tests green and writes its output.
- 7.3 Output and merge: the person blesses the output, and SE merges it into main. Findings move forward into later packages.
- 7.4 When stuck (optional): a question for the person, a late idea or a parked item. The work goes on with the next ready package.
- 7.5 Gate preparation, then Gate 7.
- Not here: new interfaces or integration tests (a late idea goes back to chapter 6); the proof that SE meets its requirements (chapter 8).

**Goals** (draft)
- Every test of chapter 6 passes, and no test or contract changed to make it pass.
- Main passes its tests at every moment.
- The person's queue stays small: SE does not build faster than the person can review.
- Findings move forward into later packages; nothing is detailed further ahead than needed.

Kickoff

7.1 Design input

7.2 Build

7.3 Output and merge

7.4 When stuck (optional)

7.5 Gate preparation

**Passes when** (draft)
- every step above has its inputs and its outputs
- every package of the plan is merged into main, or backlogged with its reason
- each spike held or failed; a failed one is a late idea (story 3.2)
- every green point is green: its integration test passes on main (tool)
- every test passes on main (tool)
- no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)
- no open error or critical finding (tool); every note has a disposition (F61.g)
- every parked item and question is answered by the person, or carried to chapter 8 as a named gap
- the prose review read all prose outputs together; each break is a finding at its rule's severity (F32)
- no test or contract changed during the work except through a late idea that was fed forward (tool: diff against the gate 6 tag)

Gate 7: not yet reviewed


# Chapter 6 · Interfaces, integration tests and plan: the steps to the sixth gate

Steps after CR-19 (`changes/CR-19.md`), the flow direction (`ch8/flow-direction.md`) and the Last Planner System (Ballard and Howell). Draft. From the outside in: usage first, then the contracts between elements, then the work packages, then their tests; the inside must meet the outside. Each check sits at the lowest level that can make it, so nothing is tested twice. Element design is not here: each package gets its design input just before its work (chapter 7).
- 6.1 Usage in the stories: each story row gets its usage (command, agent tool or page action) and its expected result. These are the acceptance tests, and they define the outside interfaces.
- 6.2 Consistency check: once, before the contracts and the packages. Tools first, then a fresh reader checks what the walk changed against the rest. Each finding is fed forward.
- 6.3 Contracts between elements: the 5.5 interfaces, brought up to date. They come before the cut, because a contract can change the shape of a package.
- 6.4 Work packages: the work cut into packages, drafted locally and published when done. Enabler packages and spikes are packages too.
- 6.5 Package verification: each verification sentence one package can check goes to that package, with its contract tests. The tests are written in its design input (chapter 7).
- 6.6 Integration tests: only what no single package and no story acceptance test covers.
- 6.7 Work plan: streams; a tool schedules the packages, enablers and spikes first, then risky ones. Each integration test is attached to the last package it needs: a green point, the only milestones. No waves.
- 6.8 Red for the right reason: every test of this chapter fails for the right reason, and each want can fail.
- 6.9 Gate preparation, then Gate 6. Then the parallel work starts (chapter 7).
- No stand-ins: the contracts replace them.

Kickoff

**Goals** (draft)
- The outside is written first, as a user would like to use SE; the inside must meet it. The APIs stay simple.
- Each interface between elements is decided once, before the cut, because no single package can decide it.
- Each check is made once, at the lowest level that can make it.
- A plan that workers follow without waiting: ready packages, contracts as hand-offs, green points as the only milestones.

6.1 Usage in the stories

6.2 Consistency check

6.3 Contracts between elements

6.4 Work packages

6.5 Package verification

6.6 Integration tests

**Passes when** (draft)
- every step above has its inputs and its outputs
- each story row has its usage and expected result, and runs through the runner (tool)
- the consistency check ran, tools first; each finding is fed forward or has its reason
- each message type has one owner, a version and examples; both sides agree, and no contract runs past the hub (tool)
- each package names its element, its files, what it serves and its contracts
- each verification sentence sits at one level: a package, a story acceptance test or an integration test; none at two (tool)
- each package is in the plan with its stream and reviewer (no estimate, DEC-U26). Each integration test has a green point. The person blessed the plan
- every test is red for the right reason (tool)
- every note has a disposition (F61.g); trace, cases, RAID, reuse and plan exit 0 (tools)

6.7 Work plan

6.8 Red for the right reason

6.9 Gate preparation

Gate 6: passed


# RAID register

The rows are the files in `raid/`.

**Scales**
Probability, per type. A risk: how likely it happens. An assumption: how likely it is wrong. An issue: it is happening (5). A dependency: how likely it fails us. A decision: how likely it was wrong. A debt: how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.
Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.


# Step models

| 4.1 Function structure | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 3: requirements<br>- Chapter 2: context diagram, use cases<br>- RAID register: assumptions<br>- The person: answers |
| Inputs | - F requirements: what the functions must do<br>- IF requirements and the context: the boundary flows<br>- Use cases: the order of the flows |
| Process | 1. Black box: SE's overall function with its boundary flows.<br>2. Open the box: each function turns an input flow into an output flow (verb plus noun). Each flow has a type: an artifact or a signal, with its format. State sits in stores.<br>3. Join the functions where an output's type matches an input's type.<br>4. Derive the function DSM from the joins, by tool, and cluster it. Confirm or move each function. One or two levels.<br>5. Close the flows: each flow has a producer and a consumer. Gaps go back to chapter 3. |
| Outputs | - Function structure: functions, typed flows, stores. <br>- Function DSM (derived, never drawn by hand). <br>- Clusters. <br>- Gaps: missing or changed requirements. <br>- Renames count: functions that only restate one requirement. |
| Customers | - 4.3 Option search: options per cluster. <br>- 4.4 Morphological box: clusters as rows; flow types show which options fit together. <br>- 5.5 Element structure: crossing flows and shared stores become interfaces. <br>- Chapter 3: the gaps. |
| Enablers | - Method card: Function structure (Methods page). <br>- Tools: DSM derivation and clustering. <br>- Validators: flow closure, matching types, output differs from input, every F requirement has a function. <br>- The person, for the clusters. |
| Why the step pays | Requirements say what a person gets, not what passes inside SE. Only the typed flows give the interfaces (5.5) and the clusters (4.4). The step also finds functions no requirement names, and gaps in the requirements. |
| Skip rule | Skip 4.1 when all of these hold. Most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements. |

| 4.2 Decision criteria | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 1: goal system, value propositions<br>- Chapter 3: requirements<br>- RAID register<br>- The person: the judgments |
| Inputs | - Value propositions with their measures: the seed<br>- Requirements with their From trace: the groups<br>- RAID register: impact and probability per source |
| Process | 1. Seed: each value proposition is one criterion, with the requirements that trace to it. The vision is the same for every candidate: no criterion. <br>2. Fill up to 11: group the other requirements by their shared source (a risk, a dependency, a use case). A rating function gives each group its importance and difficulty, H/M/L, from data already collected (for a RAID source: its probability and impact). The person can change the function's weights. Take (H,H), then (H,M) and (M,H). <br>3. Each criterion gets a definition and how it is judged. <br>4. Order by pairwise judgments. The agent proposes, with a reason per place; the person decides. <br>5. Weight: two lines through the order give three bands; the band gives the weight. <br>No requirement is scored alone: 5.6 checks the winner against every requirement. <br>All before any candidate exists. |
| Outputs | - Criteria table: name, definition, how judged, source, requirement ids, ratings, weight. <br>- The order, each place with its reason. <br>- Groups left out, with their ratings. <br>- Findings: cycles, unjudged pairs, a criterion that lost every pair. |
| Customers | - 5.1 Pugh matrix: criteria and weights<br>- 5.3 Combination search: what "better" means |
| Enablers | - Method cards: Decision model, Prioritization (Methods page). <br>- Comparison tool: asks only the pairs not yet implied (10 to 26 questions for 11 criteria), computes the order, flags cycles. <br>- The person, for every judgment. |
| Why the step pays | Nobody can score every option on every requirement. The criteria are the few that tell candidates apart, fixed before any candidate exists, so nobody can tune them to make a favourite win. Requirements give no weights. |

| 4.3 Option search | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: clusters and typed flows. <br>- 4.2: criteria and knock-outs. <br>- The outside world: papers, products, open repositories, catalogs. <br>- Old systems: quack, kern, old SE. <br>- The person: options they know. |
| Inputs | - Clusters with their flow types: what an option must take in and give out. <br>- Criteria: what makes an option worth a cell. <br>- Requirements: what prunes an option. <br>- What exists today: the baseline and its parts. |
| Process | 1. Per cluster, run the finders. Each searches a different way:<br>- prior art: written down or shipped, our old systems included. Search online, never from memory: memory only gives search words. Start from what changed (vendor changelogs, GitHub search of repositories and code, package registries, standards bodies). Use one query per function in its own verbs. Each option has a link and the date it was seen. <br>- TRIZ: a contradiction that looked impossible. <br>- analogy: the problem solved in another field. <br>- trimming: do not do it at all. <br>- heuristics: old engineering rules. <br>- SCAMPER: change what exists. <br>- probe: the cheapest runnable try, to see if it is an option at all. <br>2. A finder may be skipped, with a named reason. <br>3. Miss check: a second searcher with a fresh context, no example list and the first list in hand, is used. This searcher searches for what is new (this year's releases and standards). It also searches for what the first search missed. <br>4. Record each option: what it does, its source, its flow types in and out. Record its evidence too: shipped, shown, described, or only an idea. <br>5. Merge duplicates. Prune what breaks a requirement, with the reason. <br>The search gives no scores: an agent that knows the score writes options that earn it. |
| Outputs | - Option list per cluster: name, what it does, source, flow types in and out, evidence. <br>- Pruned options, each with its reason. <br>- Coverage: cluster × finder, with the count or the skip reason. |
| Customers | - 4.4 Morphological box: options fill the cells; flow types feed the fit check. <br>- 5.3 Combination search: the whole list, pruned options included. <br>- 5.4 Decision records: the roads not taken. <br>- Gate 4: coverage shows the search was wide. |
| Enablers | - Method cards for the seven finders (quack v3 has them). <br>- Web search and researcher workers: as many in parallel as the configuration allows (C3 allows one today). <br>- Validators: each option has a source and flow types; each coverage cell has a count or a reason. <br>- The person, for options they know. |
| Why the step pays | One agent asked for "options" finds the obvious ones. Each finder searches a different way, and an agent can run each catalog to the end. Without the step, the box holds near-twins and the Pugh matrix compares variants of one idea. Coverage tells the gate an empty cell from a search nobody did. |
| Skip rule | Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block. Skip a finder only with a named reason. |

| 4.4 Morphological box | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: clusters, flows, function DSM<br>- 4.3: options with their flow types<br>- Chapter 3: requirements<br>- What exists today<br>- The person: fit judgments |
| Inputs | - Clusters: the rows. <br>- Options: the cells. <br>- Flows between clusters: which rows must fit. <br>- Flow types of each option: in and out. <br>- The baseline as a line. |
| Process | 1. Rows: the clusters of 4.1. Cells: the options of 4.3. A cluster with one option is a fixed block, not a row.<br>2. Fit check, by tool first. Two rows need a check only where they exchange a flow. There, the producer's output type must match the consumer's input type. The person judges what the types cannot decide (Ritchey: cross-consistency). Each excluded pair gets a reason.<br>3. Lines, by judgment: the agent draws the lines that make sense together, never a strange line only to use an option. What exists today is one line. Lines are not checked against every requirement: 5.6 checks the winner. Options no line uses are listed: likely useless or worse, open again at 5.3. The person may draw more lines, for example to use the box for ideas.<br>4. Write each candidate: how it works, the seams between its options, what it leans on, and its feasibility. Its feasibility is in doubt where an option is only described or an idea, or a seam was never built. New assumptions go to RAID.<br>No scores here: 5.1 judges. |
| Outputs | - The box: rows, options, fixed blocks. <br>- Excluded pairs, each with its reason (tool or person). <br>- Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts. <br>- Options no line uses. <br>- New RAID assumptions. |
| Customers | - Gate 4: the candidate set. <br>- 5.1 Pugh matrix: the candidates; the baseline line is the datum. <br>- 5.3 Combination search: the box, its exclusions, the unused options. <br>- 5.5 Element structure: the winner's seams become interfaces. <br>- RAID register. |
| Enablers | - Method card: Morphological box (Zwicky; Ritchey's cross-consistency). <br>- Tools: fit check by flow type; the list of options no line uses. <br>- Validators: each row is a cluster, each option has a source, each exclusion a reason, each candidate is a consistent line. <br>- The person, for the fits types cannot decide and for the lines. |
| Why the step pays | The box shows the whole space and which parts cannot combine. Without it, the candidates are the first ideas, and the combination search has nothing to look back at. The excluded pairs are the only record of why a combination was never drawn. |
| Skip rule | No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks. |

| 5.1 Pugh matrix | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.2: criteria and weights. <br>- 4.4 and Gate 4: the candidate set, the baseline line. <br>- 4.3: prior art, for the marks. <br>- A fresh scoring agent. <br>- The person: bless and changes. |
| Inputs | - Candidates with their cards and feasibility doubts. <br>- Criteria with weights, fixed in 4.2. <br>- What exists today: the datum. <br>- Measured values, where they exist. |
| Process | 1. Write the decision note (SE decision skill): current situation, the problem, what others do, then the matrix.<br>2. Datum: what exists today, facet by facet: the baseline line's option in each facet of the box. Where nothing exists: the strongest rival.<br>3. Facet matrices: a fresh agent per module marks every option of each facet against the datum's option. The agent marks only on the criteria that facet touches (the rest stay 0), each mark with its reason. It gets the box, the option descriptions and the criteria, not the lines, the composer's reasoning or the person's preferences. A measured value gives its mark by ratio.<br>4. Pick per facet: the engine scores each option (weight times mark) and takes the best of each facet. Where the box excludes a pair or a condition is not met, it takes the combination that fits and loses least. The result is the optimal line, with its close facets (a lead no larger than the smallest weight) and ties.<br>5. Conflicts and close facets are the only judgments left: each is named with its options and brought to the person.<br>6. Check what adding up misses: a line-level matrix of the optimal line, the datum and the lines of 4.4. A fresh agent marks these lines as wholes. The engine computes totals, vetoes, the Pareto front, weak spots and sensitivity. If the optimal line does not lead, an interaction between options hides there: find it and correct the facet marks.<br>7. Feasibility is no criterion: a candidate shown infeasible is vetoed, with the reason. A veto looks ahead: where an option of another line fits in the box and removes the cause, the candidate is not vetoed. A format that a chosen outside tool forces comes with the tool (C10) and vetoes nothing. A candidate that can win and is in doubt goes to 5.2.<br>8. Answer the nine checklist items. Note each criterion on which no option differs.<br>9. A close call that rests on a guessed mark goes to 5.2, then back here.<br>10. The person blesses, or prefers another option. Then the engine names the weight changes that option needs: small changes support the preference; strange ones say it is wrong. |
| Outputs | - Facet matrices: every option of every facet marked against the datum's option, with reasons. <br>- The optimal line: the best option per facet that fits, with its close facets, ties and conflicts. <br>- Decision note: the line-level matrix, verdict, sensitivity, weak spots, checklist answers. <br>- Each losing option with its reason. <br>- Close calls and feasibility doubts for 5.2. |
| Customers | - 5.2 Spikes: the close calls and feasibility doubts. <br>- 5.3 Synergies: the optimal line, its close facets and the unused options. <br>- 5.4 Decision records: the note is the record. <br>- Gate 5 and the person. |
| Enablers | - SE decision skill: note form, checklist, rules dec-001 to dec-010. <br>- obs `pugh` fence and engine: marks, gates, vetoes, sensitivity, weak spots. Seeded: the same note gives the same verdict. <br>- The facet engine (`ch5/i2/facets.py`): best option per facet, fit check, close facets. <br>- Fresh scoring agents, one per module, in parallel. <br>- The person, to bless. |
| Why the step pays | Marking per facet picks the best of everything, so no option loses for the line it was drawn in; only conflicts need a judgment. The line-level matrix shows how far the winner leads and how easily it flips. Without it, the winner is the composer's favourite. Marks with reasons name why each loser lost, so nobody proposes it again. |
| Skip rule | No skip. With one candidate, the matrix is that candidate against what exists today: keep or change. |

| 5.2 Spikes (optional) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.1: the sensitivity report, the marks with their reasons, the feasibility doubts. <br>- 4.4: what each candidate leans on. <br>- RAID register: open assumptions. <br>- The person: the budget, and the value calls. |
| Inputs | - The close call: the choice depends on the weights, or two candidates are too close to tell apart. <br>- The marks behind it, with their reasons: guessed or measured. <br>- Feasibility doubts of the candidates that can win. <br>- The budget: the tokens a spike may cost. |
| Process | 1. Sort. A weight is a value: that call goes to the person, no spike. A guessed mark, or a doubt that a candidate can be built, is a claim about a fact: it can be tested. <br>2. Spike only what can change the decision, cheapest first. Spike the marks whose change by one step flips the winner (a tool lists them), and the feasibility doubts of candidates that can win. <br>3. Before the run, write the experiment. It holds: the claim (a mark, or "this can be built and does X"), the prediction, the result that refutes it, the budget. <br>4. Build the cheapest run that could refute the claim. The code is thrown away after. <br>5. Record the result: survived, refuted, or no answer within the budget. <br>6. Back to 5.1: a mark becomes a measured value or cites the spike; a refuted feasibility vetoes the candidate. The engine decides again. Still close, with nothing cheap left to test: the person decides, with a tripwire (dec-007). |
| Outputs | - One record per spike: claim, prediction, refutation, budget, result, the mark or veto it changed. <br>- Changed marks and vetoes in the 5.1 matrix. <br>- RAID assumptions confirmed or refuted. <br>- What the spike taught about the technology. |
| Customers | - 5.1 Pugh matrix: the changed marks and vetoes. <br>- 5.4 Decision records: the evidence for a close choice. <br>- RAID register. <br>- Chapter 7, the package's design input: what the spike taught, not its code. |
| Enablers | - Method card: Experiment (Methods page). <br>- Spike and tracer bullet (quack v3 has a card). <br>- The engine's sensitivity report; a tool for the marks that flip the winner. <br>- Workers: as many in parallel as allowed. <br>- The person, for the value calls. |
| Why the step pays | A guessed mark that decides the winner, or a winner nobody knows can be built, is the weakest point of the choice. A spike turns it into evidence for a small, fixed cost, before the winner is declared. Only what can change the decision is spiked. |
| Skip rule | Skip when the choice holds and no candidate that can win is in doubt, or when the close call rests only on weights. Record why. |

| 5.3 Synergies (combination search, then the winner) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.1: the optimal line, its close facets, the facet marks with reasons. <br>- 5.2: what the spikes found. <br>- 4.4: the box, its exclusions, the unused options. <br>- The person. |
| Inputs | - The optimal line through the box. <br>- The close facets and the unused options. <br>- Exclusions and conditions: what fits. <br>- What we learned since 4.4. |
| Process | 1. Search the box for combinations: options from different facets that do more together than apart. Such a combination can be one mechanism serving two facets, one option making another free, or two options that remove a seam between them. This search is the box's creative purpose. <br>2. Each combination found is a finding. One that would change the optimal line is marked as one more column by a fresh agent, and the engine decides again. One in doubt is spiked (5.2) before it can win. <br>3. A combination that shows a function, requirement or use we did not think of in chapters 3 and 4 is a finding. It is flagged to the person. It is also recorded in the RAID register. <br>4. Declare the winner, here and not before. <br>One search, not a loop. Each combination tried is recorded, with why it was kept, dropped or flagged. |
| Outputs | - The declared winner: its line through the box. <br>- Combinations found, each kept, dropped or flagged, with its reason. <br>- Findings for chapters 3 and 4. |
| Customers | - 5.4 Decision records: the winner and the dropped combinations. <br>- 5.5 Element structure: the winner's line. <br>- Chapters 3 and 4, through the RAID register: the flagged findings. <br>- Gate 5 and the person. |
| Enablers | - The facet engine and the fit check of 4.4. <br>- A fresh scoring agent. <br>- Prior art: combine and improve (Ulrich & Eppinger); morphological analysis as a creativity method (Zwicky); better combinations from the first variants (Pahl & Beitz). |
| Why the step pays | The box exists to find combinations nobody drew. Per-facet picking finds the best parts; only a look across facets finds parts that are better together, and ideas the requirements missed. |
| Skip rule | No skip: the search is cheap and its findings feed the next iteration. |

| 5.4 Decision records | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.3: the declared winner, its line through the box, the combinations tried. <br>- 5.1: the decision note, marks with reasons. <br>- 4.4: the box, the other options of each row, the exclusions. <br>- 4.3: the sources of the options. <br>- 5.2: the spike records. <br>- The person. |
| Inputs | - The winner's line: one chosen option per row. <br>- The other options of each row, with their marks or exclusion reasons. <br>- The requirement or criterion behind each choice. <br>- The evidence: spikes, prior art. |
| Process | 1. One record per row of the winner's line that had more than one option: each is an architectural decision. Fixed blocks need no record. <br>2. A tool fills each record from the box and the matrix. The record holds: the choice in one line, the rejected options with their reasons, the requirement or criterion that forced it, the evidence. <br>3. The agent adds what the tool cannot know: the consequences (what the choice binds from now on). Where the chosen option has a published ancestor, the agent also adds the back-check. It holds: what the original does better, what cost it paid that we have not, what it learned. <br>4. Rate each record as a RAID entry: impact if it proves wrong, and how likely that is. A high one gets a tripwire and a fallback (dec-007). |
| Outputs | - Decision entries in the RAID register: choice, rejected options, source requirement, evidence, consequences, back-check, probability and impact, tripwire |
| Customers | - 5.5 Element structure: the decisions each element hides. <br>- 5.6 Allocation and fit: what binds. <br>- Chapter 7, each package's design input: the constraints. <br>- Later iterations: why not X, without arguing the selection again. <br>- RAID review, Gate 5 and the person. |
| Enablers | - RAID register: the decision type and its scales. <br>- A tool that drafts the records from the box and the matrix. <br>- SE decision skill: the record; quack v3 record-adrs: the back-check. <br>- The person, for the ratings. |
| Why the step pays | The Pugh note decides whole candidates. Later work changes one part at a time. A record per decision says what that part was chosen for and what it binds, so a changed requirement finds the decisions it touches. Without it, the next change argues the whole selection again. |
| Skip | When no row of the winner's line had more than one option. |

| 5.5 Element structure | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.3: the winner's line through the box, one option per cluster. <br>- 4.1: functions, typed flows, clusters, function DSM. <br>- 5.4: the decision records. <br>- What exists today: its elements, its code, its git history. <br>- The person. |
| Inputs | - The winner's options, one per cluster. <br>- The function DSM and the clusters. <br>- The decisions, with what each one touches. <br>- Where code exists: imports between files, changes per file, tests per file. |
| Process | 1. Seed (tool): one element per option of the winner's line. Existing elements join as they are. The allocation, functions to elements (a DMM), follows from the clusters. <br>2. Compute (tool): the decision DSM: the decisions of 5.4 and the design rules (the hub, the message types, outside formats and services). Here x depends on y when a change to y may force a change to x. Also, x depends on a shared record, never on its producer. A fresh agent checks it. Also the element DSM of flows (interface load) and, where code exists, a co-change DSM. <br>3. Propose (tool): candidate groupings: flow clusters, the person's axes, and the agent's variants. What the person placed by hand stays. <br>4. Score (tool), per candidate (Methods: Scoring a structure): M-score, evenness of element sizes, their signal (square root of the product), propagation cost. Also compute every cycle between elements. Per element, compute: the types crossing its edge, and whether each side runs without the other. Also compute, per element, size against one agent's budget. <br>5. Choose (agent, then the person): among the candidates where neither score rises without the other falling, by drivers. Each move names its driver; a move that trades one number for another goes to the person. <br>6. Black box per element: what it does, its crossing flows (the interfaces), make, reuse, buy or integrate, and its drivers. |
| Outputs | - Elements with their black boxes and their cases. <br>- The allocation (DMM) and the element DSM, derived. <br>- The interfaces: each element pair that a flow crosses. <br>- The numbers per element, with each move and its driver. |
| Customers | - 5.6 Allocation and fit: the structure to judge. <br>- Chapter 6: the contracts, so that each element is tested alone. <br>- Chapter 7: parallel work, each package with its design input. <br>- Gate 5. |
| Enablers | - Drivers (no split without one): tested alone, change rate, hides one decision (Parnas), exchangeable, fits one agent. <br>- Heuristics: deep elements (Ousterhout), low external complexity (Maier & Rechtin), no loops, depend on the slower element (Martin). There are also the four axes that change on their own: actors (agent or person), process, work, infrastructure. <br>- Tools: decision DSM scoring (`ch5/i2/elements/dl55.py`); flow clustering to propose groups; quack's trace view. <br>- Method cards: Scoring a structure, DSM and DMM, Function structure, Clustering a structure, Trace view. <br>- A fresh agent, for the dependencies. |
| Why the step pays | A structure picked by taste is argued again at every change. Here most of it is derived from the box, the flows and the decisions, and each judgment names its driver. A change to one decision then touches one element, and one agent can build and test each element. |
| Skip | Never in a new architecture. In a small change, new functions go into the existing elements. Wanting a new element means the architecture moves. |

| 5.6 Allocation and fit | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: elements, allocation, element DSM, interfaces, the numbers per element. <br>- 5.4: the decision records. <br>- Chapter 3: the requirements, each quality with its scenario and measure. <br>- The RAID register. <br>- The person. |
| Inputs | - The structure from 5.5. <br>- All requirements: functions, qualities, constraints. <br>- The quality scenarios, each with a measure and the damage if it fails. <br>- The decisions. |
| Process | 1. Trace (tool): a functional requirement reaches the structure through its functions. The tool counts what is reached and what is not. <br>2. Allocate level by level (agent): a requirement that no function carries (a quality, a constraint, a requirement on an interface) is handled as follows. It is cited by the functions it constrains. One that binds every function goes to a design rule of chapter 4. No path jumps to an element; the tool refuses a direct link. The tool counts again: every requirement reached, none left. <br>3. Budgets (tool): a quality with a number (time, tokens, cost, size) is split over the elements on its path. The parts must add up to the requirement. <br>4. Walk (fresh agent): each quality scenario, the worst damage first. Addressed: the path is the evidence; name the decision where one carries it. At risk: name the hinge and the tradeoff; a RAID risk. Unaddressed: a RAID issue. <br>5. The numbers from 5.5 stand beside the walk. Target: no loops, no untyped crossing flow, no decision shared by two elements. <br>6. Flag each scenario whose measure a test can check: a fitness test for chapter 6. <br>7. A failure sends the work back. The work goes to 5.5 when another structure meets the requirement, or to 5.1 without the candidate. The work goes to 4.4 when no candidate is left, or to chapter 3 when the requirement is wrong. |
| Outputs | - The trace: every requirement reached, through functions or design rules. <br>- Budgets per element. <br>- The walk: each scenario with its verdict and its carrying decision. <br>- RAID risks and issues. <br>- Fitness test candidates. |
| Customers | - Gate 5. <br>- Chapter 6: the fitness tests. <br>- Chapter 7, each package's design input: the qualities and budgets each element must meet. <br>- Chapter 8 V&V: the trace. <br>- RAID review and the person. |
| Enablers | - ATAM (Kazman et al. 2000), light: scenarios, sensitivity and tradeoff points, risks; quack v3 evaluate-architecture. <br>- Quack v3 decompose-structure: the two trace paths (functions, design rules). <br>- Budgets: technical performance measures (NASA SE handbook). <br>- Tools: trace count; the trace view's V shows how much of each level reaches the next. <br>- A fresh agent for the walk. |
| Why the step pays | 4.4 and 5.1 judged options and whole candidates against the criteria. No one has yet checked every requirement against the structure. Here most of that is counted by a tool; only the qualities are judged. They are judged by an agent who did not build the structure, before chapter 6 builds on it. |
| Skip | Never in a new architecture. In a small change: only the new requirements, and the qualities whose path changed. |

| 6.1 Usage in the stories | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 2: the stories and use cases (`stories/`, `use-cases/`). <br>- Chapter 3: the requirements. <br>- 5.5: the elements and the outside interfaces. <br>- quackitect: the example format (`spec/design_output/examples.md`). <br>- The person. |
| Inputs | - Each story row ("You do, SE does")<br>- The learning path and the conventions (`stories/README.md`)<br>- The frame of the pages: obs, obs-html, obs-html-style-generic |
| Process | 1. Walk (agent with the person): story by story, row by row. For each row, the usage as a user would like to use it (the command, agent tool or page action). Also give, for each row, the expected result.<br>2. Fence: each block names where it runs: shell, session, cloud or page.<br>3. Earn its keep: a command only where it has a mechanical part; each command declares its places; no interface for hyper-specific needs.<br>4. Lean: a warning or another small reaction is not a row.<br>5. Record: each design change with its reason (`ch5/i2/records.md`); each requirement change on the board. |
| Outputs | - Each story with its usage: the acceptance tests. <br>- The outside interfaces: commands, agent tools, page actions. <br>- The design changes with their reasons; new spikes. |
| Customers | - 6.2 Consistency check: what the walk changed. <br>- 6.3 Contracts: the outside side of each element. <br>- 6.6 Integration tests. <br>- Chapter 7: each package's design input. |
| Enablers | - Specification by example (Adzic)<br>- Design-first APIs<br>- quackitect's examples and their runner; its filter language |
| Why the step pays | An interface written after the inside carries the inside's knowledge; a user does not have it. Written first, from the user's side, the inside must meet it, and the APIs stay simple. |
| Skip | Never for a change that a user sees. A change inside one element starts at 6.3. |

| 6.2 Consistency check | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.1: what the walk changed<br>- The exported board (`board-export/`)<br>- The repository: records, design inputs, plan |
| Inputs | - The design changes (`ch5/i2/records.md`, "Changes after 5.4")<br>- The requirements, the RAID register, the design inputs and the plan as they stand |
| Process | 1. Tools first: trace, cases, RAID, reuse and plan; each error is fixed.<br>2. Read (a fresh reader with the export and the repository, not one session's memory). Read the new work against itself and against the rest of the system.<br>3. Each new synergy: is it used? Each conflict: resolve it, or name why not.<br>4. Feed forward: each finding goes into the board and the design inputs. |
| Outputs | - The findings, each fed forward or with its reason<br>- The tools at exit 0 |
| Customers | - 6.3 Contracts<br>- 6.4 Work packages<br>- Gate 6 |
| Enablers | - Change impact analysis<br>- Tools before reviews |
| Why the step pays | The walk changes things that ripple through the rest of the system. Contracts and packages cut on a broken trace cut the wrong work. |
| Skip | Never, once 6.1 changed something. |

| 6.3 Contracts between elements | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: the interfaces (`ch5/i2/elements/interfaces.md`), the elements, the element DSM<br>- 6.1: the outside interfaces<br>- 6.2: the findings<br>- quackitect: the wiring (`spec/rationales/modules-stay-local.md`) |
| Inputs | - The 5.5 interfaces: each flow that crosses an element edge, and each shared store<br>- The message types the usage implies |
| Process | 1. Update (tool, agent): each 5.5 interface against the usage of 6.1; each crossing flow and each shared store.<br>2. Message types (agent): owner, version, fields, errors and examples, written from the readers' side; the schema in CUE (DEC-8a).<br>3. Ports (agent): each element names the types it sends and reads, locally. A wiring file binds each port to a hub subject with one writer.<br>4. Derive (tool): pool all contracts; per element, every test it must meet goes to its package.<br>5. Check (tool): both sides agree; no contract runs between two elements past the hub; each outside thing has one I/O module. |
| Outputs | - One contract per message type, with its examples. <br>- The ports per element and the wiring file. <br>- The contract tests per element. <br>- The tool report. |
| Customers | - 6.4 Work packages: a contract can change a package's shape<br>- 6.5: each package's contract tests<br>- 6.7: the hand-offs between streams<br>- Gate 6 |
| Enablers | - Consumer-driven contracts (Pact)<br>- Interface control documents (NASA SE Handbook)<br>- Small interfaces, deep elements (Ousterhout); each element hides one decision (Parnas) |
| Why the step pays | Interfaces cross the packages, so no single package can decide them. Decided before the cut, they can still reshape a package; decided once, each element is built and tested alone. The contracts replace stand-ins. |
| Skip | When a change adds no crossing flow, no store and no message type. A change to a contract starts here. |

| 6.4 Work packages | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: the elements<br>- 6.3: the contracts<br>- `prelim/`: the preliminary packages, their design inputs and the reuse index |
| Inputs | - The elements and their contracts<br>- What each requirement needs (the trace) |
| Process | 1. Cut (agent): the work into packages, each doing one thing (DEC-U26). Each package has: one process sentence, one output, the files it owns, what it serves, the contracts it offers and uses, its tests, its reviewer. No estimate.<br>2. Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts (F56.g). They go from the plan to the merge under the plan bless, with no review of their own.<br>3. Prepare: each card gives its worker what it needs to start at once. That is: the inputs with their links, the references and what to look for in them, and the open points it inherits. The design input is not written here: a worker writes it in the loop (F56), so the build starts early.<br>4. Enablers: the modules most other packages use, the tools the iteration needs, and a spike for each assumption a design rests on. Each is a package.<br>5. Draft locally; publish the packages when the cut is done. |
| Outputs | - The packages, each with its prepared card and no design input<br>- The enabler packages and spikes |
| Customers | - 6.5 Package verification<br>- 6.7 Work plan |
| Enablers | - Work breakdown structure (NASA SE Handbook)<br>- `prelim/plan.yaml` |
| Why the step pays | A package that one worker can build alone, on one side of its contracts, needs no waiting and no meeting. A prepared card lets the loop start at once: the design inputs are written while earlier packages build. Trivial packages keep the build going while the person works on the pages. |
| Skip | Never. |

| 6.5 Package verification | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.4: the packages and what each serves<br>- 6.3: the contracts each package offers<br>- Chapter 3: the verification sentences<br>- The trace |
| Inputs | - Each verification sentence and the packages that serve it |
| Process | 1. Split (tool): a sentence served by one package goes to that package. A sentence served by packages on one chain goes to the last of them. Its test runs against the real earlier packages. A sentence served by unordered packages goes on to 6.6. <br>2. Contracts (tool): each package gets the contract tests of the contracts it offers, generated from the 6.3 schemas. <br>3. Check (agent): each allocation against the sentence's words; a sentence a story acceptance test already checks is not tested again. <br>No package test is written here: a worker writes them in the design input, in the loop (DEC-U30). |
| Outputs | - Per package: the sentences and contract tests it must pass, on its card<br>- The sentences that span unordered packages |
| Customers | - 6.6 Integration tests<br>- Chapter 7: each package's design input |
| Enablers | - Test at the lowest level that can check it (test pyramid; NASA verification)<br>- Tools: the trace (`ch5/i2/fit/trace56.py`) |
| Why the step pays | A test is written where all it needs is known. A test across packages needs only the contracts, so it is written now. A test inside a package needs its design, so its worker writes it. Each check is made once, at the lowest level that can check it. |
| Skip | Never. |

| 6.6 Integration tests | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.5: the sentences that span packages<br>- 6.1: the usage and the example format |
| Inputs | - Each verification sentence that unordered packages serve and no story acceptance test covers<br>- The example format and its runner |
| Process | 1. Write (agent): one integration test per such sentence, in the example format.<br>2. Judge only where no mechanical test can check: a fixture, a rubric, a pass rule, and why no mechanical test can substitute.<br>3. Read (a reader who did not write the tests): each test against its words. A gap is a late idea: a note, and an issue when it waits (story 3.2). |
| Outputs | - The integration tests, each naming the words it serves and the packages it needs<br>- The gaps from the read, as notes or issues |
| Customers | - 6.7 Work plan: the green points<br>- 6.8 Red for the right reason<br>- Chapter 8 Verification and validation |
| Enablers | - NASA verification matrix; ISO/IEC/IEEE 29119-3<br>- Integration strategies (Pezzè and Young) |
| Why the step pays | A test that no package owns is written by no one. Only the rest is written here, so nothing is tested twice. |
| Skip | When every sentence sits with a package or a story acceptance test. |

| 6.7 Work plan | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.4: the packages<br>- 6.3: the contracts<br>- 6.6: the integration tests<br>- The person: the deadline (`plan.deadline`) |
| Inputs | - The packages and their dependencies (no estimates, DEC-U26)<br>- The integration tests and the packages each needs<br>- The number of workers |
| Process | 1. Streams (agent): group the packages; the hand-offs between streams are the contracts of 6.3.<br>2. Schedule (tool): the packages on N workers: enabler packages and spikes first, then risky packages, then the longest remaining chain.<br>3. Green points (tool): each integration test at the last package it needs; that package's acceptance runs it.<br>4. Bless (the person, in the cockpit). |
| Outputs | - The packages in streams, scheduled<br>- The green points: the only milestones<br>- The projection against the deadline (F58.b); the baseline of the progress map |
| Customers | - Chapter 7: the queue follows the plan<br>- The cockpit |
| Enablers | - Last Planner System (Ballard and Howell)<br>- Tools: `ch6/i2/plan67.py` |
| Why the step pays | Each side of a hand-off promises to meet its contract, and the other side tests against that promise. So the streams run in parallel without waiting, and progress counts what works. |
| Skip | Never. |

| 6.8 Red for the right reason | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.1: the acceptance tests<br>- 6.3: the contract tests<br>- 6.6: the integration tests |
| Inputs | - Every test written in this chapter |
| Process | 1. Run (tool): every test, in the acceptance runner's red mode. Before the runner is built, the tool checks the plan: each test turns green only after its case exists.<br>2. Each fails for the right reason. An element that is not built does not answer on the hub, so a test across it fails with "no responder".<br>3. Each want can fail: a test that passes before the build, or that holds if SE does nothing, tests nothing. |
| Outputs | - Every test red, each with its reason<br>- The tests that failed for a wrong reason, fixed |
| Customers | - Chapter 7: what to make green<br>- Gate 6 |
| Enablers | - Red, green, refactor (Beck)<br>- Tools: the case runner of iteration 1 (red mode, can-fail mode) |
| Why the step pays | A test that cannot fail, or fails for another reason, says nothing when it turns green. |
| Skip | Never. |

| 7.1 Design input | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.7: the plan and the package's card. <br>- 6.3: the contracts it uses and offers. <br>- 6.5: the sentences and contract tests it must pass. <br>- Earlier packages: the findings handed forward. |
| Inputs | - The package's card<br>- The findings handed to it |
| Process | 1. Write (design front, agent): the package's design input, as late as possible: the change, its tests (red), its plan. Open points and decisions are marked, each with a proposal.<br>2. Check (tool): every mechanical check runs before anyone reviews.<br>3. Bless on the work item page: the person for what touches the product, an agent for enablers, spikes and tools. A bless freezes the input with its fingerprint. |
| Outputs | - A blessed design input on the work item page<br>- Its tests, red |
| Customers | - 7.2 |
| Enablers | - Flow direction (`ch8/flow-direction.md`)<br>- The A3 report (Toyota)<br>- Story 10 |
| Why the step pays | Written just before the work, the design input takes in what the packages before it found. No element is designed twice. |
| Skip | Never. |

| 7.2 Build | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 7.1: the blessed design input<br>- The queue in the cockpit |
| Inputs | - A ready package: its input blessed, the spikes it rests on done |
| Process | 1. Take (tool): a worker takes a ready package, within the worker cap.<br>2. Build (build front, agent): until its tests are green. It changes no test and no contract.<br>3. Test (tool): SE runs the tests itself; the agent's claim is no evidence.<br>4. Output (agent): the result per goal with evidence, the deviations, the checks handed to later packages, the learnings. |
| Outputs | - The package's code with its tests green<br>- The output on the work item page |
| Customers | - 7.3 |
| Enablers | - Red, green, refactor (Beck); outside-in TDD (Freeman and Pryce)<br>- Harnesses for long-running agents (Anthropic, 2025) |
| Why the step pays | One small package at a time leaves no half-built work when a context ends, and the tests say when it is done. |
| Skip | Never. |

| 7.3 Output and merge | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 7.2: the output |
| Inputs | - The output on the work item page<br>- SE's own test run |
| Process | 1. Check (tool): every mechanical check runs before the review.<br>2. Bless the output, or send it back with a note, on the work item page.<br>3. Merge (tool, DEC26): merge the package onto main, run the affected tests on the merged result, push the tested commit.<br>4. Hand forward: each finding goes into a later package's design input.<br>5. At a green point, its integration test runs. |
| Outputs | - The package merged into main<br>- The findings handed forward<br>- The green points reached |
| Customers | - Later packages<br>- The cockpit: the progress map<br>- Chapter 8 |
| Enablers | - The "not rocket science" rule<br>- A bless binds to the output's hash (DEC21)<br>- Stories 10 and 12 |
| Why the step pays | Main passes its tests at every moment, and the person blesses what touches the product. |
| Skip | Never. |

| 7.4 When stuck (optional) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 7.2 and 7.3: a package that cannot pass |
| Inputs | - The package, its failure and what the worker tried |
| Process | 1. Name it (agent): a test that looks wrong; a contract that lacks something. It can also be a design input that does not say; a part of the outside world that does not answer as assumed.<br>2. Route it (agent): a choice for the person -> a question, with the options and a recommendation. Also: a gap in an earlier chapter -> a late idea: a note, and an issue when it waits (story 3.2). Also: a test defect -> a finding on the package, with the evidence.<br>3. Park it (tool): the package and what waits on it are parked; the work goes on with the next ready package.<br>4. Stop (tool): the run stops when no ready package is left, at a cap (time, cost, tries), or when main cannot be made green. It never stops to wait for an answer. |
| Outputs | - Questions for the person<br>- Gaps in earlier chapters, as notes or issues<br>- Parked packages |
| Customers | - The person<br>- Chapters 3 to 6: the gaps<br>- 7.2: unparked packages |
| Enablers | - Write a note and go on (practitioner reports on unattended runs)<br>- Late ideas and feed forward (story 3.2, F37) |
| Why the step pays | An agent alone at night either waits, guesses or works around a test. A note keeps the work moving and the choices with the person. |
| Skip | When nothing is stuck. |
