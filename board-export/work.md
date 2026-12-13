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
Seed: the 7 value propositions. Fill: 4 requirement groups rated by importance and difficulty from the RAID register. Order by pairwise comparison; weights fixed before the first candidate. Each requirement sits in one criterion. Definitions, how each is judged, the comparison and the ratings: `ch4/i2/criteria-pairwise.md`.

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
- **Doors:** D1 Talk to the person, D2 Bind the agent, D3 Keep the repository, D4 Manage the installation, D5 Exchange with colleagues, D6 Run the benchmark.
- **Core:** C1 Derive state, C2 Propose next, C3 Resolve step, C4 Keep settings, C5 Explain, C6 Check work, C7 Guard actions, C8 Trace, C9 Select and run tests, C10 Bless and merge, C11 Dispatch packages, C12 Release, C13 Learn, C14 Render.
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
- What it gives: each module has one interface, its link to the hub; the wiring grows with the number of modules, not its square; a new module plugs in by reading and writing message types, touching no other; every message is logged in one place (the operation log); a module can be swapped for a fake in tests (CR-15).
- What NATS adds: parts on other machines and in other languages connect the same way; key-value and queues are built in.
- Where it runs: one embedded hub per machine, inside the SE program, listening only on this machine until the person opens it.
- Workspaces: each project is its own workspace (a NATS account), sealed off from the others on the same hub. A workspace has a token, a plain random value. A program without it can start its own workspace but cannot join an existing one. A program inside a workspace asks it for the token and hands it to the processes it starts, so they join. The token guards against misuse (a forgotten script changing settings), not against malice, and no person ever handles a login.
- Opening up: a leaf node links a machine's hub to a shared hub (for colleagues or cloud sessions); only the subjects the person allows cross it.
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
Each subject group searched in its own session; each of the seven finders (prior art, TRIZ, analogy, trimming, heuristics, SCAMPER, probes) ran or was skipped with a reason. Options found (pruned): Person and pages 34 (13) · Agent binding 25 (9) · Record and state 40 (10) · Process engine 36 (9) · Settings and guards 34 (10) · Checks 40 (8) · Landing 40 (8) · Learning 48 (8). 25 probes run, 1 skipped (needs a person at a terminal).
Box: the 4 modules of 4.1 plus the small tools, with 47 facets and 170 alternatives; 1 excluded pair, 6 cells with a condition; the fit check runs in `box.py`. Candidates: **A** old SE on the hub (baseline) · **B** files first · **C** hub-centred, live · **D** SE drives the agent · **E** borrowed tools.
Coverage, box and candidate cards: `ch4/i2/step-4.3-4.4.md`, `ch4/i2/box/box.png`, `ch4/i2/rows/`.


# Chapter 1 · Vision and value propositions: the steps to the first gate

Blue boxes are the steps, top to bottom; steps side by side run in parallel. White boxes beside a step are its work outputs; pink ones are the value propositions. Steps follow quack v2's state machine (`quackitect@origin/v2:product/spec/ledger/se/machine-systematic.canvas`, "M1 Frame"), reordered. Prior art details: branch `concept-research` of SE, `prior-art-ch1.md`.

**Goals**
- The problem is named, with evidence.
- What SE is for and why, not how: vision, goal system, the bet.
- Each value proposition answers a need and has a success measure.
- Scope and non-goals are clear, and the pitch survives a hostile FAQ.

Kickoff

**Big idea**
SE teaches an agent, and the engineer who works with it, systematic engineering: skills, guidance, tools and guardrails make the agent work like a system architect.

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
Measure: corrections we have to make twice in one session (none: a correction holds for the rest of the session), and steps skipped without the person's word. For the engineer: steps they do alone after the agent showed them once.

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

For us, building with coding agents and wanting engineering-grade results: SE is a system that teaches the agent, and you, systematic engineering and architecting, and gives the agent the tools and the QA to do it properly. Unlike a prompt or a spec framework, it carries the method with the agent and checks what comes out.

1.10 Gate preparation

**Passes when**
- every step above has its outputs
- the problem is agreed; it may stay unsolved here
- each value proposition has a success measure, without numbers
- each risk is in the RAID register

Gate 1: passed


# Chapter 5 · Architecture: the steps to the fifth gate

Steps after quack v3's gate M5 "architecture" (`rigor_matrix/rows/M5_*`), with merges and two moves. An outlined step is optional.
- 5.1 Pugh matrix: mark every option per facet against what exists today, pick the best per facet that fits, and check the result as a whole against the lines. Fresh agents score, without the composer's reasoning. Only conflicts need a judgment. Feasibility is no criterion. The matrix proposes a winner and shows how few changes flip it.
- 5.2 Spikes (optional): an experiment for each guessed mark that can flip the winner, and for each feasibility doubt of a candidate that can win; then back to the matrix. Skipped when the choice holds and nothing that can win is in doubt.
- 5.3 Synergies: search the box for options that do more together than apart, and for combinations that show something chapters 3 and 4 missed (flagged as findings); then the winner is declared, here and not before.
- 5.4 Decision records: one per architectural decision, in the RAID register, with its rejected options and the requirement that forced it.
- 5.5 Element structure: the winner becomes elements. A tool seeds one element per option of the winner and proposes clusters; the agent merges or splits, each move with its driver. The allocation (functions to elements), the element DSM and the interfaces follow.
- 5.6 Allocation and fit: every requirement reaches the structure level by level: through its functions, or through a design rule of chapter 4; no path jumps to an element. A number budget is split over the elements on its path. A fresh agent walks the quality scenarios: addressed, at risk (a RAID risk) or unaddressed (a RAID issue). A failure sends the work back to 5.5, 5.1 or 4.4.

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
- each guessed mark that can flip the winner, and each feasibility doubt of a candidate that can win, was spiked, or the skip has a reason
- the matrix computes the winner against what exists today
- the combination search was done in the box, each combination kept, dropped or flagged with its reason
- each architectural decision has a record with its rejected options and its requirement
- each function sits on an element, each flow between elements has an interface, and each split or merge names its driver; each element has a case (its value proposition, the requirements only it carries, what breaks without it)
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
- Outside interfaces (technical): Benchmark suites (story 9); Teams calls (day 8); Foreign projects (story 6); Operating system (story 1); Version control and its host, with pages (stories 1–5, 7, 9, 11); Package managers (story 1); Other tools and agents (story 8)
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

| ID | Requirement | Kind, phase | Verification, pass | Why | From | Adds |
|---|---|---|---|---|---|---|
| F1 | Start. SE shall start in a session:<br>a. First run: when a person runs the install line from the README, the RUNME script installs every missing dependency and starts a session with the person's agent.<br>b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is.<br>c. Later runs: where SE is installed, RUNME skips installed dependencies without output, installs missing ones, and upgrades older ones after the person confirms the list.<br>d. Untested system: on an operating system its release was not tested on, SE warns at start, naming the system. It stops no work. Each release lists the operating systems its tests ran on.<br>e. Updates: when a newer SE version exists, SE tells the person; it never updates silently. It updates, or moves to the version the person names, only when the person runs the upgrade (`se/RUNME setup upgrade`). Before a move to an older version, SE warns that this is a fallback from a broken newer one. | Functional, 4, 5a and 6; flexibility: installability | a. Demonstration on a clean Linux machine and a clean Windows 11 machine: a session starts<br>b. Test: the first message or the status bar shows both<br>c. Test: a second run prints no install lines; an upgrade waits for confirmation<br>d. Test with a faked operating system that the release does not list: SE warns at start; work goes on<br>e. Test: a newer version is announced and nothing changes without a yes; a downgrade warns first | One line is all a newcomer tries. You see SE runs. Shared programs change only with your yes. SE is tested on the systems each release lists; elsewhere it warns at start | UC1 | First and later runs: silent skips, confirmed upgrades, no silent update, a warning before a downgrade, a warning on an untested system |
| F4 | Project state. SE shall keep each project's state in its repository and its GitHub issues, so a person can stop at any point:<br>a. Create: when a person describes a new problem, SE creates a Git repository for the project.<br>b. Keep: SE records the state at the end of every step, writes a handover before every compaction or clear, and pushes at every gate.<br>c. Resume: when a session starts or resumes after a compaction or a clear, SE reads the state and the last handover, and reports what is done and where the work goes on, on any machine.<br>d. Version: SE records the SE version the project runs on.<br>e. Recover: when the state is incomplete or conflicting, or a change breaks the work, SE names what broke and the last good state. On the person's yes, SE undoes the breaking change, or, where that fails, goes back to the last good state. Nothing recorded is lost.<br>f. Derived: SE derives the project state from the repository and the plan's issues at each read and may cache it in memory; it never stores the state on disk. For results and "done", the repository wins; the plan comes only from the issues. | Functional, 5a and 6; reliability: recoverability | a. Test: the repository exists after the step<br>b. Test: a session killed after a step loses nothing on this machine; a new machine gets the state of the last gate<br>c. Test on a clone on another machine, and after a forced compaction<br>d. Inspection of a project<br>e. Test: a seeded breaking change is undone; a seeded conflicting state goes back to the last good state<br>f. Test: the state derived after a restart equals the state before; no state file exists | You can stop at any point and go on anywhere; a mistake costs one undo | UC2, UC3, UC15 | When the state is recorded, resume on any machine, undo on the person's yes, the state derived from the repository and the issues, never stored |
| F7 | What next. When a person or an agent asks what to do next, SE shall answer without changing any state:<br>a. Propose: the earliest step that is out of date, or that the work is done when every step is green.<br>b. States: a step is green when its inputs are unchanged since its last checkpoint and every step it reads from is green; unknown when its inputs are unchanged but a step it reads from is not green; out of date when its inputs changed since its last checkpoint, or it has no checkpoint.<br>c. By role: the answer shows what waits for the caller's role: the person sees the reviews that wait for them; an agent sees the open work of its own pool, such as the design front or the build front.<br>d. From the flow: where a flow runs (F57), SE reads its waiting actions for that role through the flow's interface; without a flow, from the steps alone.<br>e. The one thing: each answer says whether SE needs the person, and if so names the one decision with the most impact.<br>f. Lost: when SE cannot tell where the work stands, it says so and asks. | Functional, 5a | a, b. Demonstration on the benchmark project; test: a changed step and the steps that read from it are out of date or unknown, the rest green; two calls give the same answer<br>c. Test per role<br>d. Test with and without a flow<br>e. Test: every answer ends with the need or none<br>f. Test with a broken state | Nobody needs to know the process; each caller sees only its own work | UC3 | The step states (green, unknown, out of date) and which step comes next; asking changes nothing |
| F8 | Step work. While working on a step, SE shall:<br>a. Load: only the guidance and tools that step needs.<br>b. Tools first: run the tool for each part of the step that a tool exists for. When an agent starts such a part by hand, SE warns with the tool's name, or refuses before it runs, as the project settings set for that step.<br>c. Ask: ask the person for information it lacks, for example concrete examples of what they expect, instead of assuming it.<br>d. Record: record a design decision the person makes in the project's repository, with its options and its reason. Record it when the chosen option is not obviously the better one. A choice about the order of work is not recorded.<br>e. Corrections: apply a correction the person makes for the rest of the session, and note it. The next retro decides whether it becomes a rule.<br>f. Gaps: in an SE project, report each gap between the step's outputs and the step's template as a finding.<br>g. Help: one help shows, on request, what a command does, which guidance a step follows and why a guard refuses. It also shows what a term means and how a value is resolved (template, parent template, step or override). Each answer links the book section or the glossary. Help runs no command. Where a command gives the answer, such as the resolved value of a setting, help names the command and shows how to call it.<br>h. Chat: in the chat, SE leads with the point, in simple technical English, and ends each answer by saying whether it needs the person, and for what. | Functional, 5a | a. Inspection of a session's loaded guidance<br>b to f. A test per facet<br>g. Test: each kind of question gets help with a working link, and help runs no command<br>h. Test on recorded answers: a judged, suite-only test (C6) | The work is guided, recorded and checked, nothing unneeded loads, and SE can always say why | UC3, UC4, UC5, UC6, Guidance, Tools | What working a step means, testably: load only what is needed, tools first, ask instead of assume, note corrections, one help, the chat style |
| F10 | Monitors. While work goes on in an SE project, SE shall run its monitors in the background, without agent turns of their own:<br>a. Report: each finding reaches the agent within 1 minute*, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and cause, expectation, remedy and why (Q5). Where no agent runs, `se status` in the shell shows their counts, and the cockpit lists them.<br>b. Machinery: SE's own machinery is not in force when the installed SE differs from its lockfile, its guard of the agent's shell calls or its Git hooks are not registered or do not answer, or a module's block list is missing or cannot be read. SE checks this at each session start, and within 1 second* before each push, merge and release; it reports a critical finding first.<br>c. Other failures: any other failure of SE is a warning. | Functional, 5a; performance: time behaviour | a. Test with a known breach, timed; inspection: the monitors add no turns; test without an agent: `se status` counts the finding<br>b. Test: a changed installed file gives a critical finding, reported first at the next session start; a removed hook is found before the next push, within 1 second*; the repair closes it<br>c. Test with a faked failure | Checks cost no working time, and the agent fixes a finding while the work is fresh | UC4, Guardrails | Severities, a 1-minute report, when SE's machinery is not in force, a 1-second check before each push |
| F11 | Settings. SE shall let a person change how it behaves through settings:<br>a. Command: one settings command, `cfg get` and `cfg set`, typed in the chat by the person or by an agent the person asked, changes a setting at once for this chat (a session override). A project setting is changed on the cockpit's settings view or in the shell (`se cfg set --project`). A key may be a query in the filter language (IF4.e); a change to more than one setting needs `--batch`, else SE warns and changes nothing.<br>b. Hold: a chat setting holds for the rest of that chat, also after a compaction, a resume or a restart of its machine.<br>c. Record: SE records who changed it, when and why: in the operation log, and for a project change also in the project's repository.<br>d. Reserved: changing a project setting is a reserved act (F64); a session override is not, and is logged.<br>e. Resolve: every setting has a default; a chat setting wins over a project setting over the default, each as it is on disk at the time of the read. Settings are: guidance, tools, rules and components, each switched on or off; the level of each finding; values such as counts and budgets.<br>f. Show: on request (`cfg get`), SE shows each setting with its value, its scope and who set it; `cfg get *` shows all.<br>g. Unclear: when it is unclear which setting the person means, SE asks.<br>h. Components: SE finds component repositories on the project's Git remotes, `origin` first. Only `RUNME setup` installs or removes a component, never a session. The project lists the components it requires in `se.yaml`, each pinned; an optional one and a development-only one are marked, and a development-only one is installed only in its host's own clone. An installed component is on until the person switches it off. The person's own components stay in their own repository.<br>i. Guards: a guard is a setting; changing it needs a reason (`--why`) and is a reserved act (F51, F64).<br>j. Editable: a component can be installed from a local path in editable mode; SE then builds against that source. The record is per clone. | Functional, 5a and 5b | a. Test per scope; a query that matches two settings changes nothing without `--batch`<br>b. Test: it holds after a resume in the same chat and is gone in a new chat<br>c. Test: the record exists<br>d. Test: an agent's project-setting change is refused and the person's applies; an agent's session override applies and is logged<br>e. Test: one setting in all three places resolves to the chat value, then the project value, then the default; a hand edit applies at the next read<br>f. Test: `cfg get *` shows both changes with their scope and who set them<br>g. Test with an ambiguous command<br>h. Test: a component on a remote is found, installed, switched off and removed; a development-only component is installed only in its host's clone<br>i. Test: a guard change without a reason, or by an agent, is refused<br>j. Test: two clones on one machine, one editable, run different builds | You change SE without editing it, and you always see what is set | UC5 | Two scopes, their order, settings that survive a compaction, a record of each change, every setting shown on request with its source; components from the remotes, pinned, editable per clone; guards as reserved settings |
| F13 | Foreign project. While working in a repository without SE's marker file, SE shall:<br>a. House rules: follow the project's house rules, written or shown by its code and history, over its own guidance.<br>b. Advisory: its monitors and guards only advise; nothing is refused.<br>c. Unclear: ask when a house rule is unclear.<br>d. Recommend: still recommend SE's way where it differs, without enforcing it; this holds also for an SE project whose marker file was removed. | Functional, 5a | a. Demonstration in a foreign project<br>b. Test: a breach gives advice and no refusal<br>c. Test with a contradicting rule pair<br>d. Test: after the marker file is removed, a recommendation appears and nothing is refused | Other projects keep their ways, and SE's rules do not leak into them | UC6 | House rules win; SE's rules only advise; a removed marker file makes a project foreign |
| F15 | Release. When a person starts a release, SE shall, in the background while work goes on:<br>a. Merge: merge the committed work of the default branch into the release branch on the local machine: the branch `release`, or the branch the project settings name.<br>b. Suite: run the release suite on the release branch: every suite-only test, and every test without a passing result for its current inputs.<br>c. Strict: run every monitor on it at full strictness.<br>d. Report: report each open finding, then fix it or ask. A failed suite-only test also starts an overhaul (F22.g).<br>e. Ship: when the person confirms a release with no open warning, error or critical finding, push the release branch and tag the release on it. The confirmation is a reserved act (F64): the person answers the shell's prompt or presses the button on the release confirmation page.<br>f. Publish: publish the release's artifacts and documentation pages to the places the project settings name, with the pages of the development version beside them. | Functional, 5a | a, b. Test with passing and failing release branches: the suite runs on the release branch; work goes on meanwhile; a second run reuses passed results<br>c. Test: a warning-level rule reports at full strictness<br>d. Test: each finding is fixed or asked about<br>e. Test: a warning blocks the push and the tag; a clean branch gets both after the person confirms; an agent's confirmation is refused<br>f. Test: artifacts and both page versions reach a fake target | Delivered work can be relied on, and a release never stops the work | UC7 | A release branch built in the background, the release suite, full strictness, no open finding at the tag, pages beside the development pages |
| F17 | Remove. When a person removes SE through its uninstall command, SE shall:<br>a. Remove: remove everything it installed that no other program uses.<br>b. Deregister: deregister itself from every harness.<br>c. Leftovers: name each thing it could not remove, and how to remove it by hand. | Functional, 8 | a, b. Demonstration on Linux, and on Windows through F1.d: nothing of SE remains<br>c. Test with a locked file | Leaving must be as easy as arriving | UC8 | Only what no other program uses is removed; each leftover is named with a way to remove it |
| F22 | Retro. Every 3* iterations, or earlier when a person asks, SE shall run a retro:<br>a. Measure: when an agent finishes, SE extracts from its log the time of each step, the commands it ran, and the tokens of each step where the harness logs them.<br>b. Report: as a retro report page, from the logs, notes, field reports and findings since the last retro, the retro reports where the time went, which steps repeated, which release failures the impact check missed, and which guards were overridden (F51.d).<br>c. RAID: it lists the RAID entries that came true.<br>d. Propose: for each of the 3* costliest steps by time, and for each step repeated 3* times or more, it proposes a tool or a change to the guidance. For each correction noted in a session (F8.e), it proposes whether it becomes a rule.<br>e. Build: when a person accepts a proposed tool, on the retro report page or in the chat, SE builds it and runs that step through it from then on.<br>f. Tidy: it removes leftover branches and pull requests of work that was pushed or dropped.<br>g. Overhaul: before a retro starts, SE checks whether an overhaul is due (every third* retro). If it is, the overhaul runs first, and the retro report includes it. Where the benchmark component is installed, the overhaul asks whether to run the benchmark (F55.a). It runs the sunset review of the rules that are due, and proposes guidance, tools or guardrails to switch off.<br>h. Gaps: a missing or unreadable log: the retro names it and works from the rest. It collects the open notes of the local sessions on its machine (F54.c).<br>i. Scripts: the retro lists each ad hoc script committed since the last retro; for each, on the person's yes, it promotes it to a tool (e), keeps it frozen as evidence, or drops it. | Functional, 6 | a. Test on a recorded session<br>b, c, h. Test, with one log missing and one session without a field report<br>d. Test on a sample log: the proposals name the top steps and the repeated ones<br>e. Test: the step runs through the tool<br>f. Test with a leftover branch<br>g. Demonstration<br>i. Test: a sample repository with two scripts; each gets one disposition | Improvement needs a regular, measured look; what no longer pays can go before it becomes scar tissue | UC9, Tools, R2 | A 3* iteration trigger, the report's contents, the top 3* and repeated 3* rule, an overhaul with a sunset review |
| F26 | Push guard. SE shall keep the dev branch sound:<br>a. Refuse: while an error or critical finding is open, SE refuses to push work to it, and names the count of each.<br>b. Affected tests: each test that a change is proven to affect and that has not passed since the change is an error finding.<br>c. Flaky tests: each test that gives different results on unchanged inputs is an error finding.<br>d. Everyone: the guard runs as a Git hook for every person and agent who works in the project with SE installed, also on a push or a merge by hand.<br>e. Agent: an agent pushes only through SE's push tool. SE refuses the agent's raw `git push` and names the tool. | Functional, 5a | a. Test: an error blocks the push; a warning does not<br>b. Test: change a file, check the finding, run the test, check it closes<br>c. Test with a deliberately flaky test<br>d. Test: a push by hand from a terminal is refused while an error is open, with the counts<br>e. Test: an agent's raw `git push` is refused and names the push tool; the tool pushes | Untested work does not reach the dev branch; a flaky test is a failure; work never waits on warnings | R1, UC2, UC7 | Which findings block a push, affected and flaky tests as errors, a hook for everyone, one push tool for agents |
| F29 | In an SE project, SE shall run tests only through its test tool:<br>a. Affected only: it runs only the affected tests among those an agent asks for.<br>b. Proof: it treats a test as affected only when a change is proven to reach it; in doubt, it is not.<br>c. Contracts: it treats the users of a part as not affected while that part's contract tests keep their results.<br>d. Background: it runs open tests in the background only where the project settings allow it. | Functional, 5a | a. Test: a direct test command is refused; after a one-file change, asking for all tests runs a small subset<br>b. Test with a change of unclear reach<br>c. Test: a helper change with unchanged contract results leaves its users closed<br>d. Test both settings | Test runs a change does not need eat the working time; the release run catches the misses (R4) | R1 | Test selection by proof, the contract shortcut, background runs as a setting |
| F31 | SE shall trace each requirement in two branches, and check every reference:<br>a. Design: each design element to the requirements it serves, and each region of code, build scripts included, to the design element it implements.<br>b. Tests: each test to the requirement it verifies.<br>c. Orphans: SE reports as a warning each region, design element or test that traces to nothing.<br>d. Sole use: SE lists for each requirement what serves only it.<br>e. References: SE reports as an error each reference to an item that does not exist. | Functional, 5a and 6 | a, b. Inspection of a traced sample project<br>c. Test with an untraced region and an untraced test<br>d. Test with a removed requirement<br>e. Test with a reference to a deleted item | The design branch shows that code is needed, the test branch that it is verified; what no requirement needs can go | Lean output, UC4, A5 | Two trace branches, orphans as warnings, what serves only one requirement, broken references as errors |
| F32 | SE shall check each prose output against these rules, by a tool where a tool can decide, and by one review agent that reads all prose outputs together at the end of the implementation step, and report each break at the severity set for that rule (default: warning):<br>a. Bottom line up front: the most important first, details after.<br>b. Once: each fact is written once; what SE does not own is referenced, not restated.<br>c. Simple English: simple technical English after ASD-STE100: short sentences, short paragraphs, common words, for engineers whose first language is not English.<br>d. Shape: lists, tables and diagrams wherever they fit.<br>e. Reader: written for a named reader, with only what that reader can act on or use.<br>f. No inside baseball, and no markers of the author's guesses: a source is cited where one exists; otherwise the work is its own source.<br>g. References: a reference says only "For details, see X", without foreshadowing. | Functional, 5a | Demonstration with a document that breaks each rule; a tool decides b, d and g where it can | Agents write too much; prose that breaks these rules costs every later reader | Lean output, UC4 | Seven prose rules, one review at the end, warning by default |
| F33 | When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer. | Functional, 5a | Test: a near-miss input is corrected and reported; an input with two possible corrections is refused (Q5) | A correction the tool can make costs the agent no turn | Tools, Efficiency | Inputs corrected without doubt, and reported |
| F37 | Late ideas. When a person names an idea that belongs to an earlier chapter, SE shall:<br>a. Record: record it as a change request at once, without stopping the current work.<br>b. Enter: enter it in the earliest chapter it touches, now or at the next gate, as the person says.<br>c. Suspects: mark as suspect each later item that traces to a changed item, and rework only those.<br>d. Prune: list what no requirement needs any more, and remove it on the person's yes.<br>e. Review: give each gate it crosses a delta review, or the tools only when it touches no requirement, interface, budget or decision; a full review when it overturns that gate's decision.<br>f. Unreached: name each chapter the traces do not reach, and ask the person.<br>g. Keep: a dropped or deferred idea keeps its change request, closed or open. | Functional, 5a | a to c. Demonstration on a seeded change; test: the suspects are exactly the items that trace to the change<br>d. Test: an orphaned item is listed and removed only on yes<br>e, f. Test per case<br>g. Test: a dropped idea's request is closed, not deleted | A late idea reaches the work without a new iteration, and the review costs only what changed | UC11 | Recorded at once, entered in the earliest chapter, only suspects reworked, a delta review per gate |
| F43 | SE shall let a person define a process step once and use it at several places in the process. Each use sets only the parameters that the step declares. A change to the step reaches every use, and each use is then out of date (F7). | Functional, 5a | Test: a gate step used in two chapters with different parameters; a use that sets an undeclared parameter is refused; a change to the step makes both uses out of date | Kickoff and gate run in every chapter; one change reaches every use | UC3, UC4 | One step definition, parameters per use, a change makes each use out of date |
| F44 | Templates. SE shall check every item against its template:<br>a. Derive: a person derives a template from another and states only the differences; a template may nest other templates.<br>b. Freeze: when work on an item starts, SE records the version of each template and step it uses, and checks it against those until the work ends, unless a person moves it to newer ones.<br>c. One home: each item a person reviews has one home: a work package's design input and output in its issue body (IF6.b), every lasting item as one file in the repository. SE reads only its data fields and derives every view, form and tool schema from it, committing none of them.<br>d. Check: each data field that does not match the template is an error.<br>e. Editor: while a person edits an item, SE checks its data fields and offers completion for each field. | Functional, 5a | a. Test: a child that changes one field resolves to the parent with that change; a nested template is checked as part of its parent<br>b. Test: a template changes during work; the item is still checked against the old version, then the new one after the move<br>c. Inspection; test: a commit that adds a derived file is refused<br>d. Test: a wrong type, an unknown field and a missing required field give three errors<br>e. Demonstration in VS Code; test of the checker through the language server protocol | Each fact has one home, work is judged by the rules it started under, and an error shows where it is made | UC2, UC10, UC14 | Derived templates, versions frozen per item, one file per reviewed item |
| F47 | Backlogged: rigor levels are not defined yet. SE shall let a person set the rigor for each chapter in each iteration. | Functional, 5a | Test: two chapters at different rigor; each step follows the rigor of its chapter | A small change to one chapter does not pay for the rigor of a large one | UC5 | Backlogged |
| F51 | Guards. SE shall stop each action that a guard blocks:<br>a. Wall: a guard refuses by default.<br>b. Level: the error level of each guard is a setting (F11.e).<br>c. Override: only a person overrides one guard, or every guard at once.<br>d. Log: SE logs each override: who, when, which guard and why. The retro reads the log (F22). | Functional, 5a | a, c. Test: a guarded action is refused; after the person's override it runs; an agent's override is refused (F11.d)<br>b. Test: a lowered level turns the refusal into a warning<br>d. Test: an override is logged with all four; the next retro lists it | Guards are a wall by default; only the person opens it | UC5, UC9 | A wall by default, the level as a setting, each override logged with four fields |
| F53 | Backlog. SE shall let a backlog mark with a reason take an item out of the current work:<br>a. Who: backlogging is a reserved act (F64); SE refuses an agent's mark and tells the person.<br>b. Clip: SE clips the item and the items below it from the trace and the reviews.<br>c. Links: a link from outside into a clipped branch is a missing-reference error; a link from inside out is ignored.<br>d. Gate: the gate lists each backlogged item with its reason and asks: keep it backlogged, or work on it.<br>e. Later: a person may unbacklog an item in a later iteration, and backlog a part below it. | Functional, 5a and 5b | a. Test: an agent's mark is refused and the person told<br>b. Test: a clipped item is missing from the trace and the reviews<br>c. Test: a link in errs, a link out is ignored<br>d. Test: the gate lists the item and its reason<br>e. Test: unbacklog a parent, backlog a child | The person decides what is cut | UC16 | What a backlog mark clips, how links behave, what the gate shows |
| F54 | SE shall keep notes per session. A note is an observation that a person or an agent keeps without stopping the current work.<br>a. Capture: SE records the note with its source (the session, and the step or file) and returns to the work.<br>b. Keep: notes stay private and out of Git: in one private notes artifact per project where the harness offers artifacts, else in local files outside the repository. A retro deletes each note it collected.<br>c. Close: a note stays open until a collector gives it a disposition (F61.g): a worker's field report when its work is done, a gate, or a retro, which collects the notes of the local sessions on its machine. Duplicates merge. Accepted gaps, only for notes in local files: a worker that stops before its field report; a session on a machine where no later gate or retro runs.<br>d. Private check: nothing leaves the session before the private check has run on it.<br>e. Scripts: a session commits each ad hoc script that made a step output, with that output, and names it in its field report. | Functional, 5a | a. Test: a note mid-step is recorded with its source, and the step goes on<br>b. Inspection per harness; test: a note in the notes artifact outlives its session, and a retro on another machine collects and deletes it<br>c. Test: every note of a worker is in its field report; an open note of the main session is collected by the next retro and by the next gate<br>d. Test: a seeded private item is removed<br>e. Test: a session that ran a script leaves it committed and named | An observation is kept without breaking the flow, and none is lost | UC9 | A note with its source, private until its digest, open until it has a disposition |
| F55 | SE's benchmark component, a dev dependency of SE, shall benchmark a version of SE against a plain agent (Q1):<br>a. Trigger: a run starts only on a person's yes. SE asks at each release, with a recommendation to run or skip and its reasons, from the last run and the changes since; a person may also ask at any time. A change too small to measure gets skip. Before an overhaul, SE asks whether to run the benchmark first or to use the last run, as evidence for the overhaul.<br>b. Same setup: each run uses the same tasks, harness and settings, in its own session.<br>c. History: each result goes to the benchmark history, the one owner of benchmark numbers. A new model starts a new baseline.<br>d. Fault stop: when the same harness fault hits more than 2* jobs, the run stops and reports the fault.<br>e. Hub: while the hub can be switched off (DEC17), each run also runs its tasks with the hub off. | Functional, 1 and 6 | a. Test: a release asks and runs nothing without a yes; a tiny change gets skip<br>b. Inspection of two runs' setups<br>c. Test: the result is in the history; a new model gets a new baseline<br>d. Test with a faked harness fault in three jobs<br>e. Test: a run with the hub off runs the same tasks and records both results | Runs are expensive, so a person decides; numbers have one owner | UC13 | A run only on a yes, a recommendation, the same setup, one owner of numbers, a stop after 2* faults |
| F56 | Inner loop. SE shall bring each work item to the person twice, through one queue that waits for the person:<br>a. Queue: SE lists the items that wait for the person in the plan's order; the person may open any other item. An item joins the queue only once its mechanical checks pass. After a bless, the next item opens.<br>b. Input bless: the person sets each decision or writes what they want, and blesses. SE freezes the design input.<br>c. Output bless: SE shows the output with the evidence of its own test run and each deviation from the frozen input. While that test run fails, SE refuses the bless and says why. On the bless, SE merges the work into the dev branch (C1.b).<br>d. Send back: the person sends a tab back with a note. SE reworks it and counts a round (Q1).<br>e. Reserved: blessing is a reserved act (F64). A trivial work package (g) gets no bless of its own: the person's bless of the plan covers it, so no agent blesses.<br>f. Merge: when the merge needs no change to the blessed output, the bless stands; when the output must change, the bless lapses and the item returns to the queue with the cause (Q5).<br>g. Trivial: the plan may mark a work package as trivial. A trivial package is boilerplate: it meets the person nowhere (no page, no command, no message) and uses only fixed contracts. The person's bless of the plan (F57.b) covers both its tabs. Its agent freezes the design input and builds the output, and SE merges it when SE's own test run passes. When the work needs a decision or changes an interface, the mark lapses and the item joins the queue. The person may open any trivial package and send it back (d). | Functional, 5a | a. Test: the queue follows the plan's order; an item with a failing check is not listed<br>b. Test: a blessed input refuses changes<br>c. Test: a failing test run blocks the bless; a deviation is listed<br>d. Test: a sent-back tab is reworked and the round counted<br>e. Test: an agent's bless is refused<br>f. Test: a merge after a tool fix keeps the bless; a changed output returns to the queue<br>g. Test: a trivial package merges without the queue once SE's test run passes; one that needs a decision loses the mark and joins the queue; a mark on a page package is refused | The person reviews in one place, in order; only boilerplate that the plan marks trivial merges without a bless of its own | UC14 | One queue in the plan's order, two blesses, test evidence, counted rounds, when a bless survives the merge, trivial packages under the plan bless |
| F57 | Two fronts (the flow). SE shall build what the person blessed while the person designs what comes next:<br>a. Cut: after the architecture is blessed, SE cuts it into work packages and schedules them in the plan.<br>b. Red first: the person blesses the plan and the acceptance tests before any build starts; the tests start red.<br>c. Buffer: the person is the only bottleneck. SE counts the items that wait for the person (F56), design inputs and outputs together. Between a low mark of 5* and a high mark of 10*, SE keeps the number of workers. When the count falls to the low mark, SE starts more workers. Above the high mark, SE lets workers finish their current work and then stops them, until the count is back under the high mark. Each new worker goes to the front with fewer items waiting, so design inputs and outputs wait about one to one. Both marks are settings.<br>d. Take: one taker owns a package at a time: a cloud worker, a local session, a colleague's agent on their machine, or a person by hand in the HTML form. The output waits in the queue.<br>e. Findings go forward: a package's finding goes into the input of a later package, never back into the blessed plan. Instead of sending an output back, the person may attach a fix it needs as an open point of a later work package.<br>f. Green point: at each green point (an integration test passes at the last package it needs), SE checks the whole build against the architecture and names each departure.<br>g. Offer: the flow offers its waiting actions per role through one interface. Each action names its item, what is missing and the tool that does it. The flow runs without the what-next answer (F7), and F7 without the flow.<br>h. Size: each work package does one thing: one process sentence, one output, the few files it owns and the tests that show it. Things that fit together stay in one work package. Each work package gets its own worker. SE measures its design input and its design output from start to done and never estimates them. Measured times stay private: in the local log, never in the repository or an issue. The retro lists the slowest work packages, and the next cut splits such work.<br>i. Change travels: when the person sends an output back, the work packages built on it go back too. When an input of a frozen design changes, the agent aligns the design itself while no decision, goal or test changes; the bless stands, and the version history shows the change. Only when the design no longer holds (a decision, goal or test must change) does SE put an align note on it for the person. | Functional, 5a | a. Test: a blessed architecture gives packages in the plan<br>b. Test: a build start before both blessings is refused<br>c. Test: with 7 items waiting, the number of workers stays; at 5, SE starts a worker; at 11, a worker finishes its current work and stops; the new worker goes to the front with fewer items waiting<br>d. Test per taker, the hand-filled form included; a second take is refused<br>e. Test: a finding goes into a later package's input, the plan is unchanged; a fix attached at an output bless shows as an open point of the named later package<br>f. Test with a seeded departure<br>g. Test: the interface lists the waiting actions per role; each system runs alone<br>h. Test: a worker's start and done give its measured time in the local log and in no file of the repository or issue; the retro lists the slowest work packages<br>i. Test: sending an output back sends its dependants back; a trivial input change is aligned without a note and shows in the version history; a change that breaks a decision puts an align note on the design | The person designs while the work is built; nobody waits on the other | UC3, UC15 | Red tests first, a buffer between 5* and 10* waiting items, one taker per package, findings go forward, a green point check, size by shape, only substantial changes reach the person |
| F58 | Streams. SE shall run the work packages of chapter 8 in parallel streams:<br>a. Plan: chapter 7 groups the packages into streams with sync points. Streams exist only inside chapter 8 and never cross a gate or an iteration.<br>b. Projection: SE shows each stream's projection, against a deadline the person names, if any: its work packages left, times the measured time per work package. SE computes it on the person's machine; no time goes into the repository.<br>c. Sync: at a sync point, each stream waits until every stream named there reaches it. | Functional, 5a | a. Test: a stream that crosses a gate is refused<br>b. Test: projections show, with and without a deadline; no measured time is in the repository<br>c. Test: a fast stream waits at the sync point | Independent work runs at the same time; the person sees early whether it fits | UC16 | Streams only in chapter 8, projections against a deadline, the sync rule |
| F59 | Share for review. SE shall let a person get comments from colleagues who do not use SE:<br>a. Export: SE exports a document as one self-contained HTML file that opens offline in a browser.<br>b. Comment: a colleague adds comments in that file with only a browser, saves the file with the comments in it, and sends it back.<br>c. Bring back: SE reads the returned copies, several at once, and puts each comment at its place in the source as a review comment, not as an edit.<br>d. Lost place: SE lists a comment whose place no longer exists, with the nearest place. | Functional, 5a | a. Test: the file opens with the network off<br>b. Demonstration in a common browser<br>c. Test: two copies, each comment at its place<br>d. Test: a comment on a deleted paragraph is listed with the nearest place | Reviewers need no SE, and no comment is lost | UC17 | One offline HTML file, comments never edits, several copies at once, the lost-place rule |
| F60 | Call listener (side tool, Windows). SE shall let the agent follow a call as text:<br>a. Call microphone: on the person's start, the tool offers one recording device that carries both sides of the call, the person's microphone and the call's playback. Any dictation app can select it; the dictation app makes the text.<br>b. No admin: it runs as a standard user, with no driver to install. Where the machine has no such route, it names the others (a signed virtual cable that IT installs, or a loop cable).<br>c. Untouched: the call app and other apps keep their devices. The tool restores every default and level it changes, also after a crash.<br>d. Tee only: the tool only routes audio from one device to another. It stores nothing and sends nothing off the machine; what the receiving app does is outside the tool. The tool reminds the person to tell the others on the call.<br>e. Control: start, stop and a setup check from the editor.<br>f. Work in: the agent maps what was said to the open comments and items, and proposes answers for the person to confirm. | Functional, 5a | a. Demonstration in a test call: both sides arrive in dictation<br>b. Test: the check runs without admin rights and names the routes<br>c. Test: the defaults and levels are back after a stop and after a killed process<br>d. Inspection: no file is written<br>e. Demonstration<br>f. Test on a recorded transcript | Unclear feedback is settled in a call, and the answers reach the work | UC17 | No admin rights, defaults restored after a crash, a tee only, control from the editor |
| F61 | Gates. SE's shipped process shall end each chapter with a gate:<br>a. Preparation: gate preparation is the last step that changes the work.<br>b. Fresh reviewer: a reviewer with a fresh context gets only the exported chapter and the method.<br>c. Rounds: the review runs the rounds of the method and changes nothing; it only writes its report.<br>d. Verdict: the verdict is a reserved act (F64).<br>e. Review notes: the review writes notes about later chapters; their review reads them, and their gate preparation lists each with its state.<br>f. Delta: a late change gets a delta review at each gate it crosses (F37).<br>g. Notes: before a gate opens, every open note has one disposition: applied, dropped, backlogged, or open point for a later chapter; only open points enter the gate, and they do not block it.<br>h. Pruning: gate preparation asks of every item in the gated work "what do we lose without it?" and folds or removes each item without an answer (Methods: Rules pull their weight).<br>i. Process followed: the review checks that every step of the chapter produced every output its step model names, and that each finder, check or round a step requires ran or names its skip reason. A missing or partial output fails the gate; it is never a pass with open points. | Functional, 5a | Test per facet on a sample chapter; g: the gate refuses to open while a note has no disposition; i: a sample chapter with one step output missing fails | Each chapter is checked by someone who did not write it, and nothing found is lost | UC4, UC11, UC16 | A fresh reviewer, review rounds, a disposition for every note, the pruning question, a fail when the process was not followed |
| F62 | Side tools. SE shall ship small side tools beside its process:<br>a. Callable: SE and each side tool are callable from any folder once SE is installed, as `se` and `se tool <name>`.<br>b. Standalone: a side tool runs without an SE session, without the SE agent, and with any agent or none.<br>c. Source only: the repository holds each tool's source and no binary. A tool is built on its first call.<br>d. Systems: each tool declares the operating systems it runs on. Elsewhere, `se tool <name>` says so and why (Q5). | Functional, 4 and 5a | a. Test: both commands run from a folder outside any project<br>b. Test: a tool runs with no session and no agent<br>c. Test: the first call builds the tool, the second does not<br>d. Test with a faked operating system | Small helpers are at hand everywhere, also outside SE's process | UC17, UC1 | Callable from any folder, runs without SE, source only, its systems declared |
| F63 | Named values. SE shall let a person define a value once and use it by name:<br>a. Define: any item may name a value: a number, a text or a date, with its unit where it has one.<br>b. Use: a document or a field uses the value through a link to its name; the reader sees the current value with the link.<br>c. Change: when a value changes, every use shows the new value, and each item that uses it is out of date (F7).<br>d. Guess: a value may be marked as a guess; every use shows the mark.<br>e. Broken: a link to a missing name is a missing-reference error. | Functional, 5a | a, b. Test: a named value shows in two documents<br>c. Test: a change reaches both uses, and both items are out of date<br>d. Test: a guess shows its mark at each use<br>e. Test: a link to a deleted name gets an error finding | A value changes in one place, and nothing is moved by hand | UC4 | Define, use by link, change everywhere, guess marks, broken links as errors |
| F64 | Autonomy. SE shall let only an actor at the top rung of autonomy do a reserved act:<br>a. Reserved acts: changing a project setting (F11.d), overriding a guard (F51), backlogging (F53), blessing (F56), the gate verdict (F61) and confirming a release (F15).<br>b. Top rung: a person is at the top rung; no agent is.<br>c. Refusal: SE refuses a reserved act from any other actor and tells the person (Q5).<br>d. Backlogged: lower rungs for agents (a worker lowest, the SE agent above it) and an agent raised to the top rung. Reason: the autonomy scale is not built in this iteration. | Functional, 5a and 5b | a, c. Test per act: an agent's act is refused and the person told; the person's act applies<br>b. Inspection of the defaults | One rule for who decides; agents can earn more later | UC4, UC5, UC14, UC16 | One list of reserved acts and who may do them |
| IF1 | Agent. SE shall work with the person's agent (Claude Code, local or in the cloud) through its harness:<br>a. Tools: SE offers its tools through MCP, generated from the one registry.<br>b. Hooks: SE takes the harness's events: session start, before and after a tool call, compaction, session end.<br>c. Guidance: SE gives the agent only the guidance and agent files that the step needs (F8).<br>d. Child sessions: SE starts delegated work as child sessions with a brief, and takes back their DONE and field report.<br>e. Transcript: SE reads the harness's transcript for times, commands and tokens (F22.a).<br>f. Notes: SE keeps notes in a session artifact where the harness offers one (F54.b).<br>g. Registration: SE registers with the harness at install and removes itself at uninstall. | Interface, 4, 5a and 8; compatibility: interoperability | Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1 | The agent does the work; SE steers it through the doors the harness has | UC1 to UC9, UC11 to UC16, DEP1 | The harness channels SE uses: MCP, hooks, child sessions, transcript, registration |
| IF2 | Package managers. SE shall need on the machine only winget on Windows or the system package manager on Linux:<br>a. Install: the RUNME script installs every other dependency through a tool installed from there.<br>b. Upgrade: only after the person confirms the list (F1.c).<br>c. Remove: SE removes what it installed (F17).<br>As defined in chapter 6.1. | Interface, 4, 6 and 8 | Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d | The bare host: nothing to install by hand | UC1, UC8, DEP2 | Only winget or the system package manager is needed |
| IF3 | Other tools and agents. SE shall keep its work readable without SE:<br>a. Documents: Obsidian-compatible Markdown with YAML front matter and wiki links, each link resolving to an existing document.<br>b. Templates and data: YAML files (C10) that another tool can read with the template alone.<br>c. Logs: plain text lines with timestamps (Q14).<br>As defined in chapter 6.1. | Interface, 5a and 8; compatibility: interoperability | Test: a link check over a project; open a sample project in Obsidian (demonstration) | The work outlives SE and any one tool | UC10 | The formats other tools read: Obsidian Markdown, YAML, plain-text logs |
| IF4 | You and the SE developer. SE shall talk to a person through these channels; the SE developer uses the same ones:<br>a. Chat: the agent's chat: the status bar (spike SP6; until it holds, a start report), the next step, refusals with cause and remedy (Q5), progress (Q15), commands (`/se:<command>`), help (`/se:help`), notes.<br>b. Commands: each command declares what it does in the shell (`se <command>`), in a session (`/se:<command>`) and as an agent tool, and appears only where it declares something. A command exists only where it has a mechanical part; the rest is plain words to the agent (Q20).<br>c. Pages: HTML pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work item page, template form, retro report, benchmark ask, release confirmation, documentation. Each page's usage is in the stories (6.1).<br>d. Install line: one line in the README (F1.a).<br>e. Filter: every list in the shell, the session and the pages takes one filter language: words, `name: value`, `and`, `or`, `not`, brackets, wildcards and regular expressions.<br>f. Cloud: every act of a person is reachable without a shell: as a session command or on a page. | Interface, 4 and 5a; interaction capability | a, b. Test per facet<br>c. Test: every template renders as a view and a form from the base; demonstration per page<br>d. Demonstration (Q4)<br>e. Test: one filter gives the same items in the shell, the session and the cockpit<br>f. Inspection: each act of a person in the stories has a session command or a page | One way to talk, one look for every page | UC1 to UC9, UC11 to UC17 | The four channels, commands that declare their places, the page set on one base template, one filter language, every act reachable without a shell |
| IF5 | Colleagues. SE shall exchange work with people who do not use SE through files and branches they can handle without SE:<br>a. Review: the review copy goes out and comes back as one HTML file, by any channel (F59).<br>b. Fill in: a template form goes out as one HTML file; the colleague fills it in offline in a browser and returns the saved file; SE checks the answers against the template (IF4.c).<br>c. Take: a taken package comes back as a branch of the project's repository (F57.d).<br>As defined in chapter 6.1. | Interface, 5a | a, b. Demonstration with a browser only, offline<br>c. Test: a package branch from a colleague enters the queue | A team works with SE even where only one person runs it | UC15, UC17 | The files and branches exchanged with colleagues |
| IF6 | Version control and its host. SE shall keep the project in Git on GitHub:<br>a. Git: commits, branches, trailers and tags. The dev branch is `main`, the default branch; releases go to the branch `release`.<br>b. Plan and progress: GitHub issues hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders as HTML. The dispatcher reads its queue with conditional requests. Only SE closes an issue, after its package's pull request is merged; agents cannot close issues. A pull request names its issue without a closing keyword.<br>c. Repository: results and permanent documentation go into the repository, which stands on its own without the issues. Issues may refer to the repository; the repository refers to an issue only with good reason, and a decision taken in an issue is written down as a decision in the repository.<br>d. Host: pull requests, releases, pages (F15.f). A project needs a GitHub remote; SE works neither offline nor with another host.<br>e. Layout: the repository's layout and how a person works with it.<br>As defined in chapter 6.1. | Interface, 5a and 6 | Test per facet against the Git and GitHub fakes; once against GitHub; test: the dispatcher's repeated reads are conditional (ETag); inspection: the repository's documentation reads without the issues; test: an issue closes only after its package's pull request is merged | The repository holds the results and the lasting documentation; GitHub issues hold the plan, its progress and the package work | UC1, UC2, UC7, UC9, UC12, UC14, UC15 | What SE uses of Git and GitHub; plan, progress and package work in issues, lasting documentation in the repository |
| IF7 | Benchmark suites. SE shall exchange with a benchmark suite:<br>a. In: the suite's tasks, read unchanged.<br>b. Out: each run's result as one record in the benchmark history, with SE's version, the model, the harness and the settings (F55.c).<br>As defined in chapter 6.1. | Interface, 1 and 6 | a. Test with a recorded suite: the tasks are unchanged<br>b. Inspection of a record | Numbers have one owner | UC13 | Tasks read unchanged; one record per run with its setup |
| IF8 | Teams calls. SE shall meet a call only at the audio devices (F60):<br>a. Audio: speech that people can understand; 16-bit is enough, music quality is not needed.<br>b. Both sides: the person's microphone and the call's playback, mixed into one recording device.<br>As defined in chapter 6.1. | Interface, 5a | a. Demonstration: the dictation of a test call can be understood<br>b. Demonstration: both sides arrive in the dictation | Feedback from a call reaches the work | UC17 | Speech quality, and both sides in one device |
| IF9 | Foreign projects. SE shall read from a foreign project only its house rules: its agent files, its contribution guides, and what its code and history do (F13.a).<br>As defined in chapter 6.1. | Interface, 5a | Inspection of a session's reads in a foreign project | Others' projects keep their ways | UC6 | What SE reads in a foreign project |
| IF10 | Operating system. SE shall read the system facts its self-test needs (F1.d): the system's name and version, the processor architecture and the shell.<br>As defined in chapter 6.1. | Interface, 4 and 5a | Inspection of the self-test's reads | Your machine stays yours | UC1, UC8 | The system facts SE reads |
| C1 | Delegation. SE shall run its work through the SE agent the person talks to and the workers, reviewers and researchers SE starts, each at its default rung of autonomy (F64); dispatching and merging are mechanical:<br>a. Dispatch: the dispatcher, a deterministic part of SE and no agent, starts a fresh worker for each ready package.<br>b. Merge: when a worker thinks its package is done, it opens a pull request into the dev branch that names the package's issue without a closing keyword. Its SE program merges the package onto the dev branch, runs the local quality gate on the merged result and pushes that tested commit. Git refuses the push when the dev branch has moved; the program then merges and tests again. GitHub marks the pull request merged, and SE closes the issue. Merging needs no central SE running.<br>c. Escalate: what a worker cannot do goes to the SE agent, by field report or message; where it needs one repository's whole context, SE starts a fresh session scoped to that repository.<br>d. Number of workers: outside the flow, at most as many workers at a time as a setting allows (default 1). Inside the flow (F57), there is no fixed number: the buffer (F57.c) sets it, so the person's pace is the throttle. With nothing to do, no worker starts; when the person stops reviewing, the workers finish their work and stop.<br>e. SE-started sessions: delegated work runs in sessions SE starts and the person can watch, never as sub-agents.<br>f. Free to talk: while delegates work, SE answers the person within 1 minute*. | Constraint, 5a; performance: time behaviour (f) | a, c, e. Inspection<br>b. Test: two workers merge at once; one merge is refused and that worker merges after a fresh merge and a retest; test: an agent's command to close an issue is blocked<br>d. Test: outside the flow, a second worker waits for the first; inside the flow, the number of workers follows F57.c and falls to none while the person reviews nothing<br>f. Test: a message during a long step is answered in time | One agent to talk to; mechanical parts dispatch and merge; each session holds only its own scope | UC4, UC5, A4, DEC11 | One agent to talk to, mechanical dispatch, workers merge their own packages, child sessions only, the person's pace sets the number of workers in the flow, an answer within 1 minute* |
| C5 | SE shall keep each of its tools deterministic, and state for each what it is for and which manual steps it replaces. | Constraint, 6 | Inspection | The agent finds the tool and knows what it stands in for; a tool gives the same result every time | UC9, Tools | Deterministic tools that name the manual steps they replace |
| C6 | Every test that SE runs during work shall be code that needs neither a person nor a model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or a judged test (a model judges the result), shall be marked suite-only; it runs in the release suite (F15). A judged test shall be used only where no mechanical test can substitute, and shall say why. | Constraint, 1 | Inspection of the suite; test: a suite-only test never runs during work | Only mechanical tests on clean interfaces stay fast and repeatable; the rest runs once per release | R1 | Tests without a person, a model or the clock; suite-only marks; judged tests last |
| C10 | Each file that people or agents edit as data shall be YAML, alone or as Markdown front matter. JSON only where a protocol requires it, such as MCP. Where a chosen outside tool requires its own format, that format comes with the tool, and the decision that chose the tool names it. | Constraint, 5a | Inspection; test: the check finds no other data language outside the list of protocol files and the formats of chosen tools | One language for files that do the same job; YAML holds lists and maps | DEC12 | One data language |
| C11 | Data shall hold inputs and derivations, never results that can be derived:<br>a. Inputs: a value is stored as a plain value only where it cannot be derived, such as a decision, a measurement or a guess.<br>b. Derive: every other value is stored as its derivation from named values (F63), never as its result.<br>c. Calculation only: a derivation computes; it has no conditions, loops, side effects, input or output, and always ends. Logic with flow lives in the Go binary.<br>d. Cache: a result is stored only where it is expensive to compute; it names its derivation and is out of date when an input changes. | Constraint, 5a | a, b. Inspection of the templates and a sample project<br>c. Test: a derivation with a condition is refused<br>d. Test: a changed input marks the cached result out of date | A stored result is a golden copy that breaks on the next change (as in parametric CAD, SysML v2, the FAST standard); flow in data turns it into an untested language (the configuration complexity clock) | DEC13 | Inputs or derivations, calculation only, the cache rule |
| C12 | SE shall develop itself as an SE project, with the same process and tools as any other project. No step, tool or path serves only SE's own repository. | Constraint, 1 | Inspection: SE's repository has the marker file; no code path checks for SE's own repository | Dogfooding: what SE needs, every project gets | UC12 | No path that serves only SE's own repository |
| C13 | SE shall rely on no CI: in cloud and in local sessions, SE runs every check that gates a push to the dev branch or the release branch itself, before the push. CI is a setting of the hosting organization, outside SE. | Constraint, 5a | Test: a push to the dev branch without network access to CI, once in a local and once in a cloud session | Work goes on where the person works, and SE does not depend on what an organization switches off | UC2, UC7, UC15, DEC15 | Every gating check runs before the push, in both session kinds |
| C14 | The RUNME script shall be one file that runs unchanged from cmd and PowerShell on Windows and from a shell on Linux; all of its logic is shell code. | Constraint, 4 and 6 | Test: the same file runs the setup on Windows 11, from cmd and from PowerShell, and on Ubuntu | One installer to read and fix, for both systems | Q12, Q17, DEC16 | One RUNME file for both systems, all shell code |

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

| ID | Requirement | Quality, phase | Verification, pass | Why | From | Adds |
|---|---|---|---|---|---|---|
| Q1 | SE should give the person the same or better quality than a plain agent, at a lower total effort: the tokens, and the person's answers, blessings, tabs sent back and correction rounds. | Performance: resource utilization, 5a | Analysis of benchmark runs over a build and a few changes, at each overhaul (F22.g). Judged by three zones, not thresholds:<br>- clear failure: far more cost and no clear gain in quality<br>- clear win: the same quality at clearly lower cost, or much better quality at a cost in proportion<br>- the middle: not clear; SE starts here, and iterations move it toward the win | Efficiency is a value proposition, and review is today's bottleneck | Efficiency, I1 | Three zones, judged at each overhaul; the person's effort counted |
| Q2 | On the reference machine, SE shall:<br>- finish the install line on a clean machine within 5 minutes*<br>- answer "what do we do next?" within 30 seconds*<br>- push a one-file change whose tests pass to the dev branch within 5 minutes* of the agent's request<br>Model and network waits are logged, not counted (Methods: Timing budgets). | Performance: time behaviour, 4 and 5a | Suite-only tests, timed, per item | The first run sets the tone; what is done often must stay fast | UC1, UC3, Efficiency | Three timed budgets |
| Q3 | SE shall change no file outside its bounds unless a person asks for the change:<br>a. Machine: nothing outside SE's own installation and the project's repository.<br>b. Foreign project: no file in a foreign project (IF9). | Compatibility: co-existence, 5a and 8 | Test per facet: run a sample session and compare the file trees before and after | Your machine and other projects stay yours | UC6, UC8 | Nothing changed outside the installation, the repository or, unasked, a foreign project |
| Q4 | SE shall give a newcomer a fast start:<br>a. Landing page: the README fits on one A4 page; it gets a person started and points to the learning path and the details.<br>b. Newcomer: a person who has never used SE reaches a running session with the README and the learning path alone. | Interaction: appropriateness recognizability and learnability, 4 | a: inspection of a print; b: demonstration with a newcomer | You start fast and know where to learn more | UC1 | A README of one A4 page; a newcomer demonstration |
| Q5 | When SE stops, blocks, refuses or fails, or reports a finding, SE shall say:<br>a. Cause: what is wrong.<br>b. Expectation: what right looks like, with an example where one fits.<br>c. Remedy: one action that resolves it.<br>d. Why: a link to the explanation (F8.g). | Interaction: user error protection, 5a | Test: every stop, refusal, failure and finding carries all four | A stop without a way out blocks you | UC1, UC2, UC3, UC4, UC8, UC9 | The four parts of every stop |
| Q6 | When SE moves to another version, SE shall bring every SE project to that version without manual migration. | Flexibility: installability, 6 | Test: update and fall back across releases | Moving SE must not break running projects | UC1 | No manual migration between versions |
| Q7 | SE shall install only from its own repository and from official package sources. Official package sources are the system package manager (winget, apt) and, for an outside tool, the release channel named in the decision that chose it. | Security: integrity, 3 | Inspection of install sources | Nothing foreign enters your machine | UC1 | The allowed install sources |
| Q8 | SE shall send project content only to the person's agent and to the project's own repository and its issues. A field report or a finding leaves only after the private check (F54.d). | Security: confidentiality, 4 and 5a | Inspection | Your work stays yours | UC2 | Where project content may go |
| Q9 | SE shall keep lowered rules and decisions visible:<br>a. Release: When SE tags a release, SE shall use only the project settings and the defaults, not chat settings, and list in the release every project setting that differs from its default.<br>b. Who and when: SE shall record who gave each blessing, gate verdict and override, and when. | Security: accountability and non-repudiation, 5a and 5b | a: switch off a rule for the project; in a chat switch off a second and push a violation of it to the dev branch; release: the record lists the first, and the release refuses the tag for the violation of the second<br>b: inspection of the record after a blessing, a verdict and an override by two persons | Switched-off rules and lowered levels stay visible | UC5, UC7, UC15 | Changed settings listed in the release; who blessed, decided or overrode, and when |
| Q10 | SE shall let a person remove a guardrail without changing any other guardrail or tool. | Maintainability: modifiability, 1 and 6 | Inspection, then a trial removal | Bad rules can go again | R2 | A guardrail removable alone |
| Q11 | SE shall be testable in parts:<br>a. Speed: on the reference machine, SE's full test suite should finish within 2 minutes*.<br>b. Test points: each component shall be testable alone, against its contract (Q17).<br>c. Expectations as tests: each component states what it expects from the other components. SE collects, for each component, every expectation the others state of it, and makes them that component's contract tests. The component that states an expectation tests against a stand-in of the other side.<br>d. Boundaries: only boundary modules reach the outside world (files, Git, other programs, the network, the clock and models); each has a contract.<br>e. Stand-ins: each boundary has a stand-in held to the real one by the same contract suite, so every other test runs without the outside world.<br>f. Check: SE reports as an error each use of the outside world outside its boundary module. | Maintainability: testability, 1 | a: suite-only test, timed<br>b: run each component's tests with every other component removed<br>c: test: an expectation stated by one component appears among the contract tests of the component it names; one that no component meets is an error<br>d. Inspection of the module list<br>e. Test: with the network and Git cut off, every test outside the boundary suites passes; a stand-in whose suite has not passed against the real module since either changed is an error<br>f. Test: a file outside the Git boundary that runs git directly gets an error finding | Tests must not eat the work, and every part can be tested on its own | R1, Modularity | A 2* minute suite, components tested alone, the users' expectations as each component's tests, boundaries with stand-ins |
| Q12 | SE shall install on Windows 11 and on the current Ubuntu LTS*. | Flexibility: adaptability and installability, 4 | Demonstration on the current Ubuntu LTS; on Windows 11 through F1.d | Both systems you use | UC1 | The two supported systems |
| Q13 | SE shall be able to support another harness without a change to its guidance. | Flexibility: adaptability, 6 | Analysis | Harnesses come and go | DEP1 | Another harness without a change to the guidance |
| Q14 | SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript. | Maintainability: analysability, 1 and 5a | Inspection of a log | You see where the time goes, with the findings in the same timeline | R1, UC9 | One clock for the log and the transcript |
| Q15 | If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*. | Interaction: self-descriptiveness, 5a | Test with a slow operation | Nobody waits in the dark | R1 | Progress at least every minute* after 1 second* |
| Q18 | SE shall keep the Q2 timings with 3* workers in parallel and 2,000* trace items in the project. | Performance: capacity, 5a | Test: timed, on a generated sample project | Colleagues and streams do not slow SE down | UC15, UC16 | Q2's budgets hold at 3* workers and 2,000* items |
| Q19 | SE shall lose no blessed work:<br>a. Fault tolerance: If a session or a worker crashes, then the next session shall resume from the last checkpoint.<br>b. Recoverability: SE shall make every change it makes undoable (F4.e); where undo is not possible, SE shall name the fallback before it acts. | Reliability: fault tolerance and recoverability, 5a | a: test: stop a worker in the middle of a package, then start a new session<br>b: test per kind of change: undo works, or the fallback was named first | A crash or a wrong step costs minutes, not work | UC2, UC14, UC15 | Resume from the last checkpoint; undo, or a fallback named first |
| Q17 | SE shall consist of components that a person can add, remove or reorder without a change to any other component. A component is a part the setup command installs on its own: the SE binary, each side tool, and each outside tool SE uses.<br>a. Setup: the RUNME script's setup command installs, removes, lists, repairs and upgrades components (C14); SE itself installs nothing, and a remedy that needs an install names the setup command.<br>b. Clean: with every component removed, only the RUNME script and the folders in use remain.<br>c. Missing: when a removed component is missing for another, SE names both. | Maintainability: modularity, 5a | a. Test: add, remove and reorder a sample component through the setup command; no file of another component changes<br>b. Test: with every component removed, only the RUNME script and the folders in use remain<br>c. Test: remove a component that another needs | You choose, order and add the components you need | Modularity, DEC16 | Components set up through the RUNME script; a clean removal |
| Q20 | SE shall be operable through the person's agent, its commands and the HTML pages of IF4; SE has no other graphical interface of its own. Every act of a person is reachable without a shell, as a session command or on a page, because a cloud session has no shell. Reserved acts (F64) are made on an SE page or at the shell, never through the agent (DEC22). | Interaction: operability, 5a | Inspection: each command in the stories declares its places. Test: each act of a person runs once without a shell, through a session command or a page | You work where you already are | UC2 | Every act of a person without a shell; no own interface beyond the pages |
| Q21 | SE shall stay fast where the disk is slow and the project is large:<br>a. Slow disks: SE meets its time budgets on a machine whose security software scans every file read and every process start, which can make both 100 times* slower than on the reference machine.<br>b. Queries: SE answers searches, the links to and from an item, and state queries over the whole project, as a database answers them from an index, the way a vault tool such as Obsidian does.<br>c. Scale: a and b hold for a project of 50,000* items.<br>d. Fresh: a change on disk reaches every answer within 1 second*.<br>e. Derived results: SE recomputes a derived result, such as the state, only when one of its inputs changed. | Performance: time behaviour and resource utilization, 5a | a: time budgets scale with the reference task, timed in the same run (Methods: Timing budgets)<br>b and c: test at 50,000* items: a search, a link query and a state query each answer within 100 ms*<br>d: test: a file changed on disk reaches the answers within 1 second*<br>e: test: two state queries with no change between them compute once | Managed machines scan every file read and process start, so the disk can be 100 times slower (the person's observation; it cannot be measured without admin rights). Small projects hide this, so the budget holds at 50,000 items, the size measured in quackitect | UC2, UC3, Efficiency | Fast on slow disks and at 50,000* items; database queries like a vault tool's; fresh within 1 second*; derived results recomputed only on change |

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

Numbers marked * are guesses (I2 in the RAID register). Times hold on the reference machine, the cloud box, where the reference task takes about 2 s*; on another machine they scale with the reference task. See "Timing budgets" on the Methods page.


# Chapter 7 · Implementation: the steps to the seventh gate

Steps after the flow direction (`ch8/flow-direction.md`), the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8) and the "not rocket science" rule. Draft; walked with the person when chapter 7 starts. The parallel work follows the plan of 6.7, on two fronts. The enabler packages and spikes go first, through the same design input and output reviews as every package. The tests and the tools decide what is done, not the agent.
- 7.1 Design input: the design front writes the next package's design input and its tests, as late as possible; a review blesses it on the work item page.
- 7.2 Build: the build front makes the package's tests green and writes its output.
- 7.3 Output and merge: a review accepts the output, and SE merges it into main. Findings move forward into later packages.
- 7.4 When stuck (optional): a question for the person, a change request or a parked item. The work goes on with the next ready package.
- 7.5 Gate preparation, then Gate 7.
- Not here: new interfaces or integration tests (a change request goes back to chapter 6); the proof that SE meets its requirements (chapter 8).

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
- each spike held or failed; a failed one is a change request
- every green point is green: its integration test passes on main (tool)
- every test passes on main (tool)
- no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)
- no open error or critical finding (tool); every note has a disposition (F61.g)
- every parked item and question is answered by the person, or carried to chapter 8 as a named gap
- the prose review read all prose outputs together; each break is a finding at its rule's severity (F32)
- no test or contract changed during the work except through a change request (tool: diff against the gate 6 tag)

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
- each package is in the plan with its stream, estimate and reviewer; each integration test has a green point; the person blessed the plan
- every test is red for the right reason (tool)
- every note has a disposition (F61.g); trace, cases, RAID, reuse and plan exit 0 (tools)

6.7 Work plan

6.8 Red for the right reason

6.9 Gate preparation

Gate 6: not yet reviewed


# RAID register

RAID register

| Impact ↓ / Probability → | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| 5 severe |  | A1, DEC19 |  | R1 |  |
| 4 major | DEC22, DEP3 | DEC1, DEC18, DEC20, DEC21, DEP1, R20 | A4, A13, A15, A19, A26, R2, R5, R6, R22 |  | I1 |
| 3 moderate |  | A7, DEC11, DEC12, DEC13, DEC14, DEC15, DEC16, DEC17, DEC25, DEC27, DEC28, DEC29, DEP2, A27, DEP6 | A2, A5, A6, A8, A10, A14, A16, A17, A18, A20, A21, A23, A24, A25, D1, DEC23, DEP4, DEP5, R3, R10, R12, R15, R19, R21 | A11, A22 |  |
| 2 minor |  | DEC26, R18 | A28, DEC24, R14 | R4 | I2 |
| 1 negligible |  |  |  |  |  |

| ID | Type | Entry | P | I | From | State |
|---|---|---|---|---|---|---|
| R1 | Risk | The process degenerates and costs too much effort (tokens, the person's corrections), as it did twice before | 4 | 5 | 1.6 Top risks; benchmark lesson L2 (branch bench-results) | open |
| R2 | Risk | Guardrails grow back into scar tissue | 3 | 4 | 1.6 Top risks | open |
| A1 | Assumption | Models are good enough for this work since mid-2026 | 2 | 5 | 1.3 Why now | open |
| I1 | Issue | ICAE-Bench and SlopCodeBench do not test the bet: they give a full spec or a one-shot task, and their simulated person holds no facts the agent would not ask for. A benchmark with hidden requirements and correction rounds is designed (designs/loop-tuner.md, branch bench-results), not built | 5 | 4 | Benchmark results, branch bench-results | open |
| DEP1 | Dependency | Claude Code can load SE as an agent | 2 | 4 | Story 2 | open |
| DEP2 | Dependency | winget and the Linux package managers install SE's dependencies | 2 | 3 | Story 1 | open |
| DEC1 | Decision | Design input matters more than design output (the bet) | 2 | 4 | 1.1 Vision | open |
| A2 | Assumption | A plain agent on the benchmark problem is a fair baseline for efficiency | 3 | 3 | 1.5 Efficiency | open |
| DEP3 | Dependency | GitHub hosts SE's repository and releases, and is where packages are found; the install line installs `gh` | 1 | 4 | F1, Q7 | open |
| I2 | Issue | The numbers marked * in the requirements are guesses | 5 | 2 | 3.3 | open |
| I3 | Issue | Design inside the requirements is kept where the person decided it (DEC11 to DEC16) | 5 | 2 | Gate 3 | closed: Gate 3 |
| A4 | Assumption | Parallel workers: outside the flow, one cap, a setting, default 1 (C1.d). Inside the flow there is no fixed number: the person's pace sets it through the buffer of 5* to 10* waiting items (F57.c). The assumption: that buffer keeps the person busy without running more workers than SE can run well. | 3 | 4 | Gate 3 | open |
| DEP4 | Dependency | The agent's harness offers what SE's monitors and logs need: hooks that refuse a command or pass findings to the agent, agent logs, and child sessions. Without hooks, blocks fall back to warnings. | 3 | 3 | F8.b, F10, F22.a, C1 | open |
| R3 | Risk | Agents get around the test block, for example by running a test from an inline script | 3 | 3 | F29 | open |
| R4 | Risk | What the impact check misses shows up only in the release run; the retro learns from it | 4 | 2 | F29 | open |
| A5 | Assumption | Code can be traced to requirements cheaply enough to pay for itself; if not, the tracing requirement goes | 3 | 3 | F31, Lean output | open |
| A6 | Assumption | Go can be installed through uv where corporate firewalls block the Go download | 3 | 3 | Modularity proposal | open |
| A7 | Assumption | One package with two manifests (Agent Plugins 1.0 for Copilot and VS Code, Claude's own plugin.json) registers SE in both harnesses; only skills and MCP servers are shared | 2 | 3 | 4.4 L1 to L3 | open |
| A8 | Assumption | A hook can refuse `git push --no-verify` in both harnesses, so a pre-push gate cannot be skipped | 3 | 3 | 4.4 L1, L3, L4 | open |
| A9 | Assumption | Language-native test selection gives one deterministic interface for Python, Go and TypeScript | 3 | 2 | 4.4 L1, L4 | superseded by DEC25 (CR-18) |
| A10 | Assumption | MCP tools, with the native tools still allowed, cost fewer tokens than shell for frequent work | 3 | 3 | 4.4 L2 | open |
| A11 | Assumption | The outside frameworks (Spec Kit, OpenSpec, Superpowers) keep stable interfaces for a year | 4 | 3 | 4.4 L4 | open |
| DEC2 | Decision | K1 Install and remove: Old SE: RUNME and session bootstrap (baseline); Claude Code plugin marketplace; Copilot agent plugins and repo files; No machine factor: budgets relative to a reference task in the same run; Microsoft APM (Agent Package Manager). Rejected: K1.13, K1.4, K1.8, K1.9. Tripwire: APM changes its manifest format, or stops writing hooks for one harness; fallback: write the two harness formats from SE's own registry (K1.2, K1.3) | 3 | 3 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC3 | Decision | K2 Session and project state: AGENTS.md as the one house-rules file; Harness session hooks plus default agent; No state file: the state is read from the repository; Checkpoint commit per step (HPC checkpoint and restart); Dispatcher session; House rules from code: Claude Code `/init`, Spec Kit constitution; Copier (`copier copy` / `copier update`); Next step from the process model, not from the agent. Rejected: K2.1, K2.4, K2.6, K2.8. Tripwire: resume needs more than the git log to find the open step; fallback: add a derived state view (K2.4 pattern), still from the repository | 2 | 3 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC4 | Decision | K3 Step guidance: Path-scoped guidance files; Claude Code InstructionsLoaded hook; VS Code chat customization Diagnostics and References; Provenance frontmatter plus load ledger (own); Agent Skills (`SKILL.md`, loaded on demand); MADR / adr-tools; A correction becomes a check. Rejected: K3.1, K3.10, K3.17, K3.20, K3.3, K3.4, K3.6, K3.9. Tripwire: a correction made twice (the Guidance measure); fallback: move the step's guidance into the step tool (K3.9) | 3 | 4 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC5 | Decision | K4 Step work: Harness subagents and custom agents; Task runner (`just`, go-task); CLI generated from the component registry; Scaffold first: a tool writes the frame, the agent fills it; Steps as build targets. Rejected: K4.1, K4.3, K4.4, K4.9. Tripwire: a harness lowers or removes subagent nesting; fallback: workers as separate sessions started by the task runner (old SE pattern, K4.1) | 3 | 4 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC6 | Decision | K5 Checks: contextgit; Harness PreToolUse/PostToolUse hooks; Vale, plus the Vale agent-tools plugin; Config-level severity, changed only by the person; Ratchet baseline: findings may only shrink; Harness OS sandbox (K5.21, first write guard; the hook guards where no sandbox exists). Rejected: K5.1, K5.10, K5.12, K5.4, K5.5, K5.8. Tripwire: contextgit cannot report what traces to nothing (F31); fallback: OpenFastTrace (K5.5), with Java | 3 | 3 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC7 | Decision | K6 Tests: pytest-testmon; Go test cache plus `go list -deps`; Jest `--onlyChanged` / `--changedSince`; Background runner on change; kern and quack test rules. Rejected: K6.1, K6.7. Tripwire: a selector misses an affected test (F29); fallback: run the whole suite of that language at landing | 3 | 3 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC8 | Decision | K7 Land and release: Pre-push hook managers: lefthook, prek, pre-commit; "Not rocket science" rule, run locally; cocogitto (`cog bump`) / git-cliff; Accepted deviations in the release record; One release command: check, confirm, tag. Rejected: K7.1, K7.2. Tripwire: a push lands with --no-verify (A8); fallback: a server-side branch protection that requires the gate's signed status | 3 | 4 | 5.4 | superseded by the 5.4 records (iteration 2) |
| DEC9 | Decision | K8 Learning: Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app); ccusage; Repeated-sequence miner; Overhaul inside every retro; Anthropic skill-creator. Rejected: K8.1, K8.10, K8.12, K8.2, K8.8. Tripwire: a retro proposes nothing for three rounds; fallback: rule ablation trials (K8.10) | 2 | 3 | 5.4 | superseded by the 5.4 records (iteration 2) |
| R5 | Risk | Q3: the pre-tool hook is the only wall, with no sandbox; cloud boxes bound the agent by design. Accepted. A tool that allows it keeps its cache in an untracked folder under the project root. Tripwire: the first write outside the bounds; then sandboxes are discussed | 3 | 4 | 5.6 walk; CR-16 | accepted |
| R6 | Risk | Q6: a project with an edited template file gets a merge conflict on update (DEC-4e). Tripwire: the update and fallback test stops on a conflict | 3 | 4 | 5.6 walk; CR-16 | open |
| R7 | Risk | Q8 at risk: The Copilot OpenTelemetry exporter stays set to a local file, not an OTLP endpoint, and no tool (Vale plugin, contextgit, APM) sends project content to a third party | 3 | 4 | 5.6 walk | merged into A19 |
| R8 | Risk | Q3 at risk: The guard can find the target path of every shell command (redirects, scripts, `python -c`, variables make this hard), and SE's own tools stay inside the two areas: the E7 K6.3 Go build cache, npm/pip caches and Vale styles write under the user's home by default | 3 | 4 | 5.6 walk | merged into R5 |
| R9 | Risk | Q1 at risk: SE's own overhead (hooks on every tool call, checks, checkpoint commits, guidance loading) is smaller than what on-demand guidance, tools and test selection save | 3 | 3 | 5.6 walk | closed: Q1 addressed; the hook verdict and the monitors are small mechanical calls; the benchmark measures it (CR-16) |
| R10 | Risk | Q2: the push holds only while test selection keeps the run short (DEC-8f); outside installs add to the install line. A managed machine (Q21.a) makes every process start and file read slower. Tripwire: a timed run exceeds a Q2 limit | 3 | 3 | 5.6 walk; CR-16 | open |
| R11 | Risk | Q5 at risk: Every refusal and failure goes through one of these two formats; refusals and failures in E1 (install), E2 (session start, restore), E8 (release refused) and harness hook refusals (agent-notice) are not allocated | 3 | 3 | 5.6 walk | closed: Q5 addressed by the 5.5 rules for every element (CR-16) |
| R12 | Risk | Outside tools at install (risk theme T1):<br>a. Q12: a tool fails on one system;<br>b. Q7: a tool has no official package source on one system.<br>Tripwire: a tool has no Windows or Ubuntu build, the RUNME script holds a source outside the allowed list, or the self-test fails on Windows | 3 | 3 | 5.6 walk; CR-16 | open |
| R13 | Risk | Q13 at risk: A new harness reads Agent Skills and AGENTS.md; E3 also uses harness-only options (K3.16 Claude Code InstructionsLoaded hook, K3.18 VS Code diagnostics) and E5/E6 depend on harness subagents and hooks | 3 | 3 | 5.6 walk | closed: Q13 addressed (CR-16) |
| R14 | Risk | Q15: a long operation shows nothing for a minute in the agent's chat (DEC-3d). Tripwire: the slow-operation test through a real harness | 3 | 2 | 5.6 walk; CR-16 | open |
| R15 | Risk | Q17: a component cannot be added or removed without a change to the binary or another component. Tripwire: the Q17.a test changes a file of another component | 3 | 3 | 5.6 walk; CR-16 | open |
| R16 | Risk | Q4 at risk: One line works on both Windows (winget) and Ubuntu (apt) and in both harnesses, and the harness is already installed and signed in | 3 | 2 | 5.6 walk | closed: Q4 addressed (CR-16) |
| R17 | Risk | Q11 at risk: Each element's tests finish in 11 s (10 elements, 10 s reserve), which needs fakes for slow parts (E1 real install takes minutes, E8 git push and tag, E5 real subagents); the fakes of E10 carry it (CR-3) | 3 | 2 | 5.6 walk | closed: Q11 addressed; the Q11.suite budget tracks it (CR-16) |
| A13 | Assumption | A hook that fires only when a person types a command (Claude Code UserPromptExpansion) sees `/se:cfg` with its arguments; turns the harness starts itself do not fire it. Spike SP7 tests it (`prelim/design-input/SP7.md`); if it holds, DEC22 changes (DEC-U6) | 3 | 4 | CR-2, F11; package review; SP7 | open |
| A14 | Assumption | A chat keeps its session id and its transcript across a compaction, a resume and a restart of its cloud machine, so a chat setting can be kept or rebuilt | 3 | 3 | CR-2, F11 | open |
| A15 | Assumption | A plain agent needs many correction rounds on work with requirements that only the person holds. No benchmark has counted them yet | 3 | 4 | 1.5 Efficiency | open |
| A16 | Assumption | A session can keep its notes in a private artifact attached to it where its harness offers one (Claude); elsewhere they stay local files | 3 | 3 | Story 7, UC9 | open |
| R18 | Risk | Where notes are in local files (no artifacts in the harness): a worker stops before its field report (crash, timeout, archive) and its notes are lost; or a session's notes stay on a machine where no later gate or retro runs. Accepted (DEC-U9): a crash is rare, and gates and retros collect the notes of the main session | 2 | 2 | Story 7, UC9, DEC-U9 | accepted |
| R19 | Risk | SE drives the agent on the person's own subscription, but Anthropic's terms ask tools built on the Agent SDK to use API keys; if that is enforced, driving Claude needs a key billed per token (fallback: the agent calls SE, which stays in every line) | 3 | 3 | 5.1 facet 3c, spike 1 | open |
| R20 | Risk | Q19: a kind of change has no undo and no fallback named first; jj is the only undo, and a sunset review can remove it (DEC-4d). New: no entry covers undo. Tripwire: the per-kind test finds one, or a sunset review proposes to remove jj | 2 | 4 | 5.6 walk; CR-16 | open |
| R21 | Risk | Q9: the who and when of an act on another machine or in an ended cloud session cannot be found (DEC-10d). New: no entry covers accountability records. Tripwire: the Q9.b inspection misses an entry | 3 | 3 | 5.6 walk; CR-16 | open |
| DEP5 | Dependency | Claude Code runs cloud agents on queued work overnight | 3 | 3 | Story 11, UC15 | open |
| A17 | Assumption | A colleague can comment in an exported HTML file without installing anything | 3 | 3 | UC17 | open |
| A18 | Assumption | Comments from the exported HTML file merge back into the work without loss | 3 | 3 | UC17 | open |
| A19 | Assumption | The private check finds private content well enough that field reports and findings can be public:<br>a. findings;<br>b. issue bodies and field reports.<br>The pattern scrub is the only check; accepted (DEC20). Tripwire: a private detail is found in a public finding or an issue | 3 | 4 | Story 7, UC9; 5.6 walk Q8; CR-16 | open |
| DEC11 | Decision | Agents work in roles: the SE agent the person talks to and the workers SE starts. Dispatching and merging are mechanical; there is no standing integrator. Delegated work runs as child sessions, never as sub-agents | 2 | 3 | The person; C1 | open |
| DEC12 | Decision | Data that people or agents edit is YAML, alone or as Markdown front matter | 2 | 3 | The person; C10 | open |
| DEC13 | Decision | SE's logic lives in one Go binary | 2 | 3 | The person; C11 | open |
| DEC14 | Decision | Projects live in Git on GitHub; the plan lives in GitHub issues, the designs in the repository. No offline work, no other host | 2 | 3 | The person; F4, IF6 | open |
| DEC15 | Decision | SE relies on no CI, because the hosting organization does not offer it | 2 | 3 | The person; C13 | open |
| DEC16 | Decision | Installation and SE's life cycle live in one RUNME script outside SE, which runs on Windows and Linux | 2 | 3 | The person; C14, Q17 | open |
| D1 | Debt | Windows is tested only by the self-test after a release reaches a user (F1.d); accepted while no Windows machine is in the build loop. Repayment: a Windows run in the release suite | 3 | 3 | F1, F17, IF2, Q12 | open |
| A20 | Assumption | A hand push that skips the client-side push hook need not be stopped: SE finds it afterwards (at the next session start, each commit on the dev branch that no guard passed) and logs it as an override (F51.d) | 3 | 3 | 4.4 candidates B, E | open |
| A21 | Assumption | The hub runs on each machine where SE works; someone without a hub (a colleague by hand) claims work by branch | 3 | 3 | 4.4 candidate C; the hub's card | open |
| A22 | Assumption | The agent protocols and SDKs (ACP, the harness SDKs) stay stable enough in Claude Code for SE to drive the agent | 4 | 3 | 4.4 candidate D | open |
| A23 | Assumption | Outside tools that need Python, Node or Rust may be installed by the RUNME script | 3 | 3 | 4.4 candidate E | open |
| DEC17 | Decision | The hub is an embedded NATS server: fast, parts can run on other machines, and other languages can connect. Kept by convergence. The hub can be switched off, as an experiment (CR-17): off, the subjects resolve at start to direct calls inside the process, and the hook client reaches the daemon directly. The next benchmark round runs with and without the hub. Tripwire: the run without the hub is clearly cheaper or faster | 2 | 3 | The person; CR-15 | open |
| A24 | Assumption | The borrowed tools (CUE, Doorstop, beads, jj, git-cliff, Harbor, ccusage, gitleaks) stay maintained and keep their formats for a year | 3 | 3 | 4.4 candidate E | open |
| DEC18 | Decision | Separate dispatcher (Work queue).<br>Why: A deterministic SE component, no agent. GitHub issues hold the plan and its progress: one issue per package, blocked-by links, the assignee for whose turn it is; each package's design input and output, with their blesses, are written into its issue body (agent-readable, rendered as HTML by the cockpit). The repository holds results and lasting documentation and stands on its own: issues may refer to it, it refers to issues only with good reason, and a decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, no other host (IF6, F4, F44.c, DEC14 reworded). The dispatcher replaces the integrator's dispatch act; with 9a there is no standing integrator (C1 reworded in 5.4).<br>Binds: A deterministic dispatcher reads the plan from GitHub issues and sends "start a session for package X" up to the cap to a start port, whose adapters are tried best first (ACP, the harness's headless command line, a ticket for a person), so the dispatcher stays deterministic and runs without an agent; Git and GitHub are required, no offline work; Each issue carries the label of its iteration, so the plan filters by iteration; the blocked-by links are the dependencies, and no plan file exists beside the issues. Issue traffic stays low: a worker reads its issue once when it starts and works locally (template edits never go to GitHub as they happen). After each larger piece of work it checks the issue with a conditional request (ETag); if the issue changed, it merges the change and goes on. It writes no progress updates: before it writes back it checks again and writes once; a changed issue is merged first. The dispatcher polls with conditional requests, which GitHub does not count against the limit when nothing changed. The repository wins for results and "done"; the plan comes only from the issues. An issue left open after its code is merged is accepted; nothing repairs it automatically.<br>Rejected: T10 Integrator dispatches (scored 0 against 1 for the choice); T8 Issues as a projection (Project state and recovery -1: The cockpit reads the issues back. Row 4 prunes open host issues as a source of the state because issues are a view never read back (IF6.b) and the state must work without a remote (IF6.c).).<br>Tripwire: GitHub's API limits or outages stop dispatch for a working day, or the issue bodies cannot hold the design input and output.<br>Fallback: The plan in the repository with issues as a projection (runner-up of 9d). | 2 | 4 | 5.4 record 9d | open |
| DEC19 | Decision | R3.13 SE drives the agent (ACP) (Agent binding).<br>Why: Accepted after spike 1; SE sets the session mode; R19 terms risk.<br>Binds: SE starts every agent session it runs and speaks ACP to it; a harness without ACP needs an adapter. The person's own chat sessions stay outside and report through hooks. It is also the largest enabler: SE sees and steers every session it runs.<br>Rejected: Agent calls SE (MCP, hooks) (scored 0 against 10 for the choice); R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.); R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness versions.).<br>Back-check: Zed and the ACP adapters drive Claude Code and Copilot CLI this way; they learned that the session mode must be set and permissions answered, which spike 1 confirmed.<br>Tripwire: An agent we need drops ACP, the adapter breaks on an update, or the terms forbid driving a subscription (R19).<br>Fallback: The person starts the agent, and the agent calls SE through its MCP tools and hooks (the path of DEC-3e); where SE must start it, through the agent's headless command line by the start port. Neither drives a subscription through the SDK (R19).<br>Watch: Cost and timing with ACP are measured in each of the first iterations (benchmark replay, 10g) and compared with the agent run alone; the spike measured the adapter at under 1% and about 1 s per turn from the cloud's post-turn summary. | 2 | 5 | 5.4 record 3c | open |
| DEC20 | Decision | R5 Pattern scrub (Learn).<br>Why: The person does not read drafts.<br>Binds: Findings go public after a pattern scrub alone; what the patterns miss can leak.<br>Rejected: R7 Pattern scrub plus the person reads (Efficiency -1: The person is asked once more per closed session.); R6 gitleaks (Version moves -1: An outside binary and its rule set that RUNME installs and every update must keep in step (row 10 R6).).<br>Back-check: Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy checks.<br>Tripwire: A private detail is found in a public finding.<br>Fallback: Pattern scrub plus the person reads (runner-up of 10c). | 2 | 4 | 5.4 record 10c | open |
| DEC21 | Decision | L9 Output content hash (Work queue).<br>Why: Accepted.<br>Binds: A bless binds to the hash of the package's output, so an unrelated merge into main ahead of it keeps it valid.<br>Rejected: L11 Exact tree, fast-forward (scored 0 against 6 for the choice).<br>Tripwire: A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output).<br>Fallback: Exact tree, fast-forward (runner-up of 9b). | 2 | 4 | 5.4 record 9b | open |
| DEC22 | Decision | C4 Act on an SE page (Pages).<br>Why: Accepted (a bless button on the page). Session overrides are free (chat, logged); a project setting is a reserved act on the page or the CLI (F11.a, F11.d, F64 reworded; 5.3 finding).<br>Binds: A reserved act (bless, project setting) needs the SE page or CLI; a chat message never counts as a person.<br>Rejected: C1 Typed command caught before the model (Without an agent -1: The act exists only inside an agent chat; a person working by hand with the CLI has no route through it, where C3 is a plain command.); C3 Terminal command (scored 0 against 9 for the choice); C7 Harness ask (Two fronts -1: The yes needs the person at that agent's chat, so a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot CLI hooks reference, row 7 C7).); C5 OS user (Efficiency -1: Each reserved act adds an OS check (sudo or UAC) the person must pass.); C6 Signed act (Efficiency -1: Each reserved act costs the person a passphrase or a key touch on top of the act.).<br>Tripwire: A reserved act is done without a person, for example an agent pressing the page's button through a browser tool.<br>Fallback: Typed command caught before the model (runner-up of 7c) as a second proof. | 1 | 4 | 5.4 record 7c | open |
| DEC23 | Decision | ACP session stream (new, from 3c) (Agent binding).<br>Why: Every agent is started by SE, so the ACP stream (tool calls, usage) is the one source; no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream; their hooks feed the same log module (5.3 finding).<br>Binds: The ACP stream is the only observation source for SE-run sessions; platform-started sessions feed the same log through hooks. Usage numbers are as good as what the agent reports over ACP.<br>Rejected: R3.18 Transcript reader (the person chose an option outside the box (see Why)); R3.19 OpenTelemetry receiver (the person chose an option outside the box (see Why)); R3.17 Model API proxy (the person chose an option outside the box (see Why)).<br>Tripwire: An agent reports no usage, or wrong usage, over ACP, so a step's cost is unknown.<br>Fallback: OpenTelemetry receiver (runner-up of 3e) for that agent. | 3 | 3 | 5.4 record 3e | open |
| DEC24 | Decision | N7 Marker in the transcript (Agent binding).<br>Why: A note is a tagged line in the agent's output; SE takes it out of the ACP stream as it passes and keeps it in memory and the local log (private). A person uses `se note` or `/se:note`. SE keeps it in a private notes artifact where the harness offers artifacts, else in the local log (DEC-U9). A worker's field report, a gate and a retro collect notes and give each a disposition; until then a note stays open (F54.c). Risk: a forgotten or garbled tag loses the note.<br>Binds: Notes depend on the agent writing a tag SE recognises in its output; a garbled tag loses the note.<br>Rejected: N3 One file per note, outside the repo (scored 0 against 1 for the choice); N4 Session artifact (Version moves -1: The store depends on each harness's artifact interface, an outside tool that moves with the harness (row 10 N4).); N5 Hub note (scored 4 against 1 for the choice; the person chose otherwise (see Why)).<br>Tripwire: A collector finds note-like lines SE did not catch.<br>Fallback: Hub note (runner-up of 10a): the agent calls an SE tool. | 3 | 2 | 5.4 record 10a | open |
| DEC25 | Decision | 8.40 Go test cache (Checks).<br>Why: Changed by CR-18: two layers. Top: SE's impact layer in Checks, independent of the language. It follows a change to the message types it touches and to the tests that use them, and stops at a contract whose tests still pass. A test runs only on proof that one of its inputs changed. A non-I/O test's inputs are its module's code and the message types it uses, because only I/O modules touch the outside world. An I/O module's test inputs are its module's code and the version of the outside tool it drives; I/O tests do not run on every merge into main. Below: the language's own selector refines inside a module, through a port of Checks; Go's test cache is the first adapter. A language with no adapter runs all tests of each affected module.<br>Binds: SE's impact layer works for every language; each language adds a selector adapter below it. Code outside the I/O modules cannot touch the outside world (an import check).<br>Rejected: 8.41 Affected packages (scored 3 against 6 for the choice); 8.43 File deps per test (Guardrails -1: Files read by child processes are missed (row 8, safety study), so an affected test can be skipped and the push guard passes unproven work.); 8.42 Old test door (scored 0 against 6 for the choice).<br>Back-check: Go's cache reruns only tests whose inputs changed; it does not see files read at run time unless declared, the case old SE retested around. Only I/O modules read files now, so that case is confined to their tests.<br>Tripwire: A test the ripple skipped fails later on the merged result.<br>Fallback: Affected packages (runner-up of 8f). | 2 | 3 | 5.4 record 8f | open |
| DEC26 | Decision | L2 Serial on the merged result (Work queue).<br>Why: When a worker thinks its package is done, it opens a pull request into main that names the package's issue without a closing keyword. Its se binary fetches main, merges the package onto it, runs the checks on the merged result and pushes that tested commit to main. Git refuses the push when main has moved, and GitHub then marks the pull request merged. If main moved, it fetches, merges and retests (only affected tests, 8f; the bless holds, 9b). After the merge, SE closes the issue. Agents cannot close issues (the close command is on the block list), and GitHub refuses a pull request with no commits. A merge made outside SE leaves the issue open; that is accepted. Merging works with no central SE running and needs no train process and no integrator. The tracked pre-push hook (7e) runs the same checks. Changed from the merge train in 5.4: its gain is parallel merges, which the worker caps hardly use. Changed by CR-18 from a direct push with a lease.<br>Binds: No merge train and no standing integrator: each worker merges its own package into main through a pull request, with its own se binary, on its own machine or box, never in CI (C13, DEC15). Two workers merging at once cost one of them a refetch and a retest. A fix a worker cannot make escalates to the SE agent (field report or message); where it needs one repository's whole context, SE starts a fresh session scoped to that repository.<br>Rejected: L3 Merge train (scored 12 against 9 for the choice; the person chose otherwise (see Why)); L4 Batch with bisection (scored 9 against 9 for the choice); L12 Land then test, auto undo (Guardrails -2: Untested combinations reach dev and are only reverted afterwards. That contradicts F26.a and F26.b (no push to dev while an affected test has not passed); the datum requires suite evidence for the exact tree first (row 9 L1, L11).); L1 Integrator verdict (old SE) (scored 0 against 9 for the choice).<br>Back-check: An optimistic push with a compare-and-swap on the branch is how most small teams merge without a queue; GitLab and Zuul added merge trains only when many changes arrived at once and serial retests became the bottleneck.<br>Tripwire: Workers often retry the merge because another worker merged first; an issue is closed with no merged pull request; or escalations pile up in the SE agent's context.<br>Fallback: The central merge train (L3) run by the SE program; a standing repo-scoped integrator for escalations. | 2 | 2 | The person; 5.4 record 9a | open |
| DEC27 | Decision | Modularity is scored by change impact, not by flow cohesion: a decision DSM checked by a fresh agent, M-score over every element, evenness of element sizes outside infrastructure and side tools, their signal, propagation cost, every cycle named, and fan-in of two or more per infrastructure element (Methods: Scoring a structure). The Gate 4 modules are superseded by the 5.5 structure: actors (Agent binding, Pages), process (Process steps, Checks, Learn), work (Work queue), infrastructure (Version control, Items, Settings, Log), side tools (Installation, Undo, Benchmark, Explain, Call listener). No 5.1 pick changes: every pick was made per facet | 2 | 3 | The person; 5.5 | open |
| DEC28 | Decision | Ports and adapters: an element reaches an outside tool or channel only through a port it owns, behind a lean interface; adapters are tried best first and the last is always a person. Swapping the tool swaps its adapter, never the element. Infrastructure is many small modules, each used by two or more elements; a side tool does one thing, is used directly, and nothing depends on it | 2 | 3 | The person; 5.5 | open |
| DEC29 | Decision | R4.3 Warm index, derived on read (Items).<br>Why: The file index is a module like any other; its changes ripple through the system's normal change propagation (whoever consumes a value is informed), so no separate state publishing. It gives the database queries of Q21 the way Obsidian does; SE builds its own only because Obsidian has no headless, fast interface.<br>Binds: SE keeps a warm in-memory index of the project files and keeps it on disk across restarts. A watcher and a reconcile in layers keep it in step with the disk: a fast check by size and modification time first, then a hash of only the files that check flags. Its changes ripple like any module's, and nothing is published separately. The hub stores every derived result and clears it when one of its inputs changes (Q21.e).<br>Rejected: R4.24 Input hashes in checkpoint trailers (scored 0 against 2 for the choice); R4.9 Lock file of hashes (Two fronts -1: One committed lock file of every stage's hashes conflicts when parallel branches check in (row 6 pruned list, F57).); R4.40 Published on change (scored 6 against 2 for the choice; the person chose otherwise (see Why)).<br>Back-check: Reused from quackitect: SQLite through the pure Go driver with FTS5, kept warm by a watcher. At 50,000 files a search took about 1 ms, a point read 17 µs and a full rebuild 45 s (quackitect `spec/rationales/the-index-drops-cgo.md`). At 20,000 files reads stayed under 200 ms, but `git add` took 26 s (quackitect v3, RAID entry on one file per work token).<br>Tripwire: A headless, fast interface to Obsidian's index (an MCP server or a command line) answers the queries SE needs.<br>Fallback: Use Obsidian's index and drop SE's own. | 2 | 3 | The person; 5.4 record 4a; Q21 | open |
| R22 | Risk | Q2 on a managed machine (Q21.a): the push runs outside tools as processes, `go test` (the Go command, the compiler and a test binary per package) and Vale, and each process start and file read is slower. Tripwire: a timed run on a managed machine exceeds a Q2 limit. Fallback: the pre-push hook reuses the merge step's verdict for the same tree, so the slow part runs once; SE runs inside its own process each check whose tool is a Go library | 3 | 4 | Gate 5 round 2 walk (Q21, Q2); the person | open |
| A25 | Assumption | A mod in SE's plugin shows SE's status bar beside the prompt in every surface SE runs in: the terminal, the desktop app, VS Code and a cloud session. Spike SP6 tests it (`prelim/design-input/SP6.md`). If it fails, the start report and `se check` stay (DEC-U4) | 3 | 3 | 6.1 walk; SP6 | open |
| A26 | Assumption | An SE page opens from a cloud session: the person reaches the cockpit, the work item page and the release confirmation page while the agent runs in the cloud. There, bless, backlog, the gate verdict and the release confirmation exist only on pages (DEC-U3, SP5). A spike tests it, planned in 6.4. Tripwire: the page does not open from the Claude app. Fallback: SP7's typed command caught before the model; else the shell on the person's machine | 3 | 4 | 6.2 check (C62-6) | open |
| A27 | Assumption | Component repositories are reachable on the clone's Git remotes with the clone's credentials, and each machine that builds a component has the Go tool (DEC-U11). Tripwire: `RUNME setup` cannot read a remote, or finds no Go. Fallback: RUNME names the missing credential, and installs Go from its official release (Q7) | 2 | 3 | 6.2 check (C62-25) | open |
| DEP6 | Dependency | obs, obs-html and obs-html-style-generic give the pages their frame, the Markdown dialect and its queries. They stay in their own repositories and run behind the Pages door (CR-19 6.1). Tripwire: a release of one breaks a page, or its runtime is missing on a machine. Fallback: pin their versions; port the part SE needs into Pages | 2 | 3 | 6.2 check (C62-21) | open |
| A28 | Assumption | SE keeps notes in the project's notes artifact through the agent's artifact tools, in main and worker sessions, local and cloud, at an acceptable cost per note (DEC-U9, DEC-U20). A spike tests it, planned in 6.4. Tripwire: each note needs its own model turn, or a worker's harness has no artifact tools. Fallback: the local log | 3 | 2 | 6.3 review (R63-13) | open |

**Scales**
Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.
Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.
The heat map shows every entry of the table by its probability and impact.


# Step models

| 4.1 Function structure | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 3: requirements<br>- Chapter 2: context diagram, use cases<br>- RAID register: assumptions<br>- The person: answers |
| Inputs | - F requirements: what the functions must do<br>- IF requirements and the context: the boundary flows<br>- Use cases: the order of the flows |
| Process | 1. Black box: SE's overall function with its boundary flows.<br>2. Open the box: each function turns an input flow into an output flow (verb plus noun). Each flow has a type: an artifact or a signal, with its format. State sits in stores.<br>3. Join the functions where an output's type matches an input's type.<br>4. Derive the function DSM from the joins, by tool, and cluster it. Confirm or move each function. One or two levels.<br>5. Close the flows: each flow has a producer and a consumer. Gaps go back to chapter 3. |
| Outputs | - Function structure: functions, typed flows, stores<br>- Function DSM (derived, never drawn by hand)<br>- Clusters<br>- Gaps: missing or changed requirements<br>- Renames count: functions that only restate one requirement |
| Customers | - 4.3 Option search: options per cluster<br>- 4.4 Morphological box: clusters as rows; flow types show which options fit together<br>- 5.5 Element structure: crossing flows and shared stores become interfaces<br>- Chapter 3: the gaps |
| Enablers | - Method card: Function structure (Methods page)<br>- Tools: DSM derivation and clustering<br>- Validators: flow closure, matching types, output differs from input, every F requirement has a function<br>- The person, for the clusters |
| Why the step pays | Requirements say what a person gets, not what passes inside SE. Only the typed flows give the interfaces (5.5) and the clusters (4.4). The step also finds functions no requirement names, and gaps in the requirements. |
| Skip rule | Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements. |

| 4.2 Decision criteria | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 1: goal system, value propositions<br>- Chapter 3: requirements<br>- RAID register<br>- The person: the judgments |
| Inputs | - Value propositions with their measures: the seed<br>- Requirements with their From trace: the groups<br>- RAID register: impact and probability per source |
| Process | 1. Seed: each value proposition is one criterion, with the requirements that trace to it. The vision is the same for every candidate: no criterion.<br>2. Fill up to 11: group the other requirements by their shared source (a risk, a dependency, a use case). A rating function gives each group its importance and difficulty, H/M/L, from data already collected (for a RAID source: its probability and impact). The person can change the function's weights. Take (H,H), then (H,M) and (M,H).<br>3. Each criterion gets a definition and how it is judged.<br>4. Order by pairwise judgments. The agent proposes, with a reason per place; the person decides.<br>5. Weight: two lines through the order give three bands; the band gives the weight.<br>No requirement is scored alone: 5.6 checks the winner against every requirement.<br>All before any candidate exists. |
| Outputs | - Criteria table: name, definition, how judged, source, requirement ids, ratings, weight<br>- The order, each place with its reason<br>- Groups left out, with their ratings<br>- Findings: cycles, unjudged pairs, a criterion that lost every pair |
| Customers | - 5.1 Pugh matrix: criteria and weights<br>- 5.3 Combination search: what "better" means |
| Enablers | - Method cards: Decision model, Prioritization (Methods page)<br>- Comparison tool: asks only the pairs not yet implied (10 to 26 questions for 11 criteria), computes the order, flags cycles<br>- The person, for every judgment |
| Why the step pays | Nobody can score every option on every requirement. The criteria are the few that tell candidates apart, fixed before any candidate exists, so nobody can tune them to make a favourite win. Requirements give no weights. |

| 4.3 Option search | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: clusters and typed flows<br>- 4.2: criteria and knock-outs<br>- The outside world: papers, products, open repositories, catalogs<br>- Old systems: quack, kern, old SE<br>- The person: options they know |
| Inputs | - Clusters with their flow types: what an option must take in and give out<br>- Criteria: what makes an option worth a cell<br>- Requirements: what prunes an option<br>- What exists today: the baseline and its parts |
| Process | 1. Per cluster, run the finders. Each searches a different way:<br>- prior art: written down or shipped, our old systems included. Search online, never from memory: memory only gives search words. Start from what changed (vendor changelogs, GitHub search of repositories and code, package registries, standards bodies), one query per function in its own verbs. Each option has a link and the date it was seen.<br>- TRIZ: a contradiction that looked impossible<br>- analogy: the problem solved in another field<br>- trimming: do not do it at all<br>- heuristics: old engineering rules<br>- SCAMPER: change what exists<br>- probe: the cheapest runnable try, to see if it is an option at all<br>2. A finder may be skipped, with a named reason.<br>3. Miss check: a second searcher with a fresh context, no example list and the first list in hand, searches for what is new (this year's releases and standards) and what the first search missed.<br>4. Record each option: what it does, its source, its flow types in and out, and its evidence: shipped, shown, described, or only an idea.<br>5. Merge duplicates. Prune what breaks a requirement, with the reason.<br>The search gives no scores: an agent that knows the score writes options that earn it. |
| Outputs | - Option list per cluster: name, what it does, source, flow types in and out, evidence<br>- Pruned options, each with its reason<br>- Coverage: cluster × finder, with the count or the skip reason |
| Customers | - 4.4 Morphological box: options fill the cells; flow types feed the fit check<br>- 5.3 Combination search: the whole list, pruned options included<br>- 5.4 Decision records: the roads not taken<br>- Gate 4: coverage shows the search was wide |
| Enablers | - Method cards for the seven finders (quack v3 has them)<br>- Web search and researcher workers: as many in parallel as the configuration allows (C3 allows one today)<br>- Validators: each option has a source and flow types; each coverage cell has a count or a reason<br>- The person, for options they know |
| Why the step pays | One agent asked for "options" finds the obvious ones. Each finder searches a different way, and an agent can run each catalog to the end. Without the step, the box holds near-twins and the Pugh matrix compares variants of one idea. Coverage tells the gate an empty cell from a search nobody did. |
| Skip rule | Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block. Skip a finder only with a named reason. |

| 4.4 Morphological box | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: clusters, flows, function DSM<br>- 4.3: options with their flow types<br>- Chapter 3: requirements<br>- What exists today<br>- The person: fit judgments |
| Inputs | - Clusters: the rows<br>- Options: the cells<br>- Flows between clusters: which rows must fit<br>- Flow types of each option: in and out<br>- The baseline as a line |
| Process | 1. Rows: the clusters of 4.1. Cells: the options of 4.3. A cluster with one option is a fixed block, not a row.<br>2. Fit check, by tool first. Two rows need a check only where they exchange a flow. There, the producer's output type must match the consumer's input type. The person judges what the types cannot decide (Ritchey: cross-consistency). Each excluded pair gets a reason.<br>3. Lines, by judgment: the agent draws the lines that make sense together, never a strange line only to use an option. What exists today is one line. Lines are not checked against every requirement: 5.6 checks the winner. Options no line uses are listed: likely useless or worse, open again at 5.3. The person may draw more lines, for example to use the box for ideas.<br>4. Write each candidate: how it works, the seams between its options, what it leans on, and its feasibility: in doubt where an option is only described or an idea, or a seam was never built. New assumptions go to RAID.<br>No scores here: 5.1 judges. |
| Outputs | - The box: rows, options, fixed blocks<br>- Excluded pairs, each with its reason (tool or person)<br>- Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts<br>- Options no line uses<br>- New RAID assumptions |
| Customers | - Gate 4: the candidate set<br>- 5.1 Pugh matrix: the candidates; the baseline line is the datum<br>- 5.3 Combination search: the box, its exclusions, the unused options<br>- 5.5 Element structure: the winner's seams become interfaces<br>- RAID register |
| Enablers | - Method card: Morphological box (Zwicky; Ritchey's cross-consistency)<br>- Tools: fit check by flow type; the list of options no line uses<br>- Validators: each row is a cluster, each option has a source, each exclusion a reason, each candidate is a consistent line<br>- The person, for the fits types cannot decide and for the lines |
| Why the step pays | The box shows the whole space and which parts cannot combine. Without it, the candidates are the first ideas, and the combination search has nothing to look back at. The excluded pairs are the only record of why a combination was never drawn. |
| Skip rule | No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks. |

| 5.1 Pugh matrix | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.2: criteria and weights<br>- 4.4 and Gate 4: the candidate set, the baseline line<br>- 4.3: prior art, for the marks<br>- A fresh scoring agent<br>- The person: bless and changes |
| Inputs | - Candidates with their cards and feasibility doubts<br>- Criteria with weights, fixed in 4.2<br>- What exists today: the datum<br>- Measured values, where they exist |
| Process | 1. Write the decision note (SE decision skill): current situation, the problem, what others do, then the matrix.<br>2. Datum: what exists today, facet by facet: the baseline line's option in each facet of the box. Where nothing exists: the strongest rival.<br>3. Facet matrices: a fresh agent per module marks every option of each facet against the datum's option, only on the criteria that facet touches (the rest stay 0), each mark with its reason. It gets the box, the option descriptions and the criteria, not the lines, the composer's reasoning or the person's preferences. A measured value gives its mark by ratio.<br>4. Pick per facet: the engine scores each option (weight times mark) and takes the best of each facet. Where the box excludes a pair or a condition is not met, it takes the combination that fits and loses least. The result is the optimal line, with its close facets (a lead no larger than the smallest weight) and ties.<br>5. Conflicts and close facets are the only judgments left: each is named with its options and brought to the person.<br>6. Check what adding up misses: a line-level matrix of the optimal line, the datum and the lines of 4.4, marked as wholes by a fresh agent. The engine computes totals, vetoes, the Pareto front, weak spots and sensitivity. If the optimal line does not lead, an interaction between options hides there: find it and correct the facet marks.<br>7. Feasibility is no criterion: a candidate shown infeasible is vetoed, with the reason. A veto looks ahead: where an option of another line fits in the box and removes the cause, the candidate is not vetoed. A format that a chosen outside tool forces comes with the tool (C10) and vetoes nothing. A candidate that can win and is in doubt goes to 5.2.<br>8. Answer the nine checklist items. Note each criterion on which no option differs.<br>9. A close call that rests on a guessed mark goes to 5.2, then back here.<br>10. The person blesses, or prefers another option. Then the engine names the weight changes that option needs: small changes support the preference; strange ones say it is wrong. |
| Outputs | - Facet matrices: every option of every facet marked against the datum's option, with reasons<br>- The optimal line: the best option per facet that fits, with its close facets, ties and conflicts<br>- Decision note: the line-level matrix, verdict, sensitivity, weak spots, checklist answers<br>- Each losing option with its reason<br>- Close calls and feasibility doubts for 5.2 |
| Customers | - 5.2 Spikes: the close calls and feasibility doubts<br>- 5.3 Synergies: the optimal line, its close facets and the unused options<br>- 5.4 Decision records: the note is the record<br>- Gate 5 and the person |
| Enablers | - SE decision skill: note form, checklist, rules dec-001 to dec-010<br>- obs `pugh` fence and engine: marks, gates, vetoes, sensitivity, weak spots. Seeded: the same note gives the same verdict<br>- The facet engine (`ch5/i2/facets.py`): best option per facet, fit check, close facets<br>- Fresh scoring agents, one per module, in parallel<br>- The person, to bless |
| Why the step pays | Marking per facet picks the best of everything, so no option loses for the line it was drawn in; only conflicts need a judgment. The line-level matrix shows how far the winner leads and how easily it flips. Without it, the winner is the composer's favourite. Marks with reasons name why each loser lost, so nobody proposes it again. |
| Skip rule | No skip. With one candidate, the matrix is that candidate against what exists today: keep or change. |

| 5.2 Spikes (optional) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.1: the sensitivity report, the marks with their reasons, the feasibility doubts<br>- 4.4: what each candidate leans on<br>- RAID register: open assumptions<br>- The person: the budget, and the value calls |
| Inputs | - The close call: the choice depends on the weights, or two candidates are too close to tell apart<br>- The marks behind it, with their reasons: guessed or measured<br>- Feasibility doubts of the candidates that can win<br>- The budget: the tokens a spike may cost |
| Process | 1. Sort. A weight is a value: that call goes to the person, no spike. A guessed mark, or a doubt that a candidate can be built, is a claim about a fact: it can be tested.<br>2. Spike only what can change the decision, cheapest first: the marks whose change by one step flips the winner (a tool lists them), and the feasibility doubts of candidates that can win.<br>3. Before the run, write the experiment: the claim (a mark, or "this can be built and does X"), the prediction, the result that refutes it, the budget.<br>4. Build the cheapest run that could refute the claim. The code is thrown away after.<br>5. Record the result: survived, refuted, or no answer within the budget.<br>6. Back to 5.1: a mark becomes a measured value or cites the spike; a refuted feasibility vetoes the candidate. The engine decides again. Still close, with nothing cheap left to test: the person decides, with a tripwire (dec-007). |
| Outputs | - One record per spike: claim, prediction, refutation, budget, result, the mark or veto it changed<br>- Changed marks and vetoes in the 5.1 matrix<br>- RAID assumptions confirmed or refuted<br>- What the spike taught about the technology |
| Customers | - 5.1 Pugh matrix: the changed marks and vetoes<br>- 5.4 Decision records: the evidence for a close choice<br>- RAID register<br>- Chapter 7, the package's design input: what the spike taught, not its code |
| Enablers | - Method card: Experiment (Methods page)<br>- Spike and tracer bullet (quack v3 has a card)<br>- The engine's sensitivity report; a tool for the marks that flip the winner<br>- Workers: as many in parallel as allowed<br>- The person, for the value calls |
| Why the step pays | A guessed mark that decides the winner, or a winner nobody knows can be built, is the weakest point of the choice. A spike turns it into evidence for a small, fixed cost, before the winner is declared. Only what can change the decision is spiked. |
| Skip rule | Skip when the choice holds and no candidate that can win is in doubt, or when the close call rests only on weights. Record why. |

| 5.3 Synergies (combination search, then the winner) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.1: the optimal line, its close facets, the facet marks with reasons<br>- 5.2: what the spikes found<br>- 4.4: the box, its exclusions, the unused options<br>- The person |
| Inputs | - The optimal line through the box<br>- The close facets and the unused options<br>- Exclusions and conditions: what fits<br>- What we learned since 4.4 |
| Process | 1. Search the box for combinations: options from different facets that do more together than apart (one mechanism serving two facets, one option making another free, two options that remove a seam between them). This is the box's creative purpose.<br>2. Each combination found is a finding. One that would change the optimal line is marked as one more column by a fresh agent, and the engine decides again; one in doubt is spiked (5.2) before it can win.<br>3. A combination that shows a function, requirement or use we did not think of in chapters 3 and 4 is flagged to the person as a finding and recorded in the RAID register.<br>4. Declare the winner, here and not before.<br>One search, not a loop. Each combination tried is recorded, with why it was kept, dropped or flagged. |
| Outputs | - The declared winner: its line through the box<br>- Combinations found, each kept, dropped or flagged, with its reason<br>- Findings for chapters 3 and 4 |
| Customers | - 5.4 Decision records: the winner and the dropped combinations<br>- 5.5 Element structure: the winner's line<br>- Chapters 3 and 4, through the RAID register: the flagged findings<br>- Gate 5 and the person |
| Enablers | - The facet engine and the fit check of 4.4<br>- A fresh scoring agent<br>- Prior art: combine and improve (Ulrich & Eppinger); morphological analysis as a creativity method (Zwicky); better combinations from the first variants (Pahl & Beitz) |
| Why the step pays | The box exists to find combinations nobody drew. Per-facet picking finds the best parts; only a look across facets finds parts that are better together, and ideas the requirements missed. |
| Skip rule | No skip: the search is cheap and its findings feed the next iteration. |

| 5.4 Decision records | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.3: the declared winner, its line through the box, the combinations tried<br>- 5.1: the decision note, marks with reasons<br>- 4.4: the box, the other options of each row, the exclusions<br>- 4.3: the sources of the options<br>- 5.2: the spike records<br>- The person |
| Inputs | - The winner's line: one chosen option per row<br>- The other options of each row, with their marks or exclusion reasons<br>- The requirement or criterion behind each choice<br>- The evidence: spikes, prior art |
| Process | 1. One record per row of the winner's line that had more than one option: each is an architectural decision. Fixed blocks need no record.<br>2. A tool fills each record from the box and the matrix: the choice in one line, the rejected options with their reasons, the requirement or criterion that forced it, the evidence.<br>3. The agent adds what the tool cannot know: the consequences (what the choice binds from now on) and, where the chosen option has a published ancestor, the back-check: what the original does better, what cost it paid that we have not, what it learned.<br>4. Rate each record as a RAID entry: impact if it proves wrong, and how likely that is. A high one gets a tripwire and a fallback (dec-007). |
| Outputs | - Decision entries in the RAID register: choice, rejected options, source requirement, evidence, consequences, back-check, probability and impact, tripwire |
| Customers | - 5.5 Element structure: the decisions each element hides<br>- 5.6 Allocation and fit: what binds<br>- Chapter 7, each package's design input: the constraints<br>- Later iterations: why not X, without arguing the selection again<br>- RAID review, Gate 5 and the person |
| Enablers | - RAID register: the decision type and its scales<br>- A tool that drafts the records from the box and the matrix<br>- SE decision skill: the record; quack v3 record-adrs: the back-check<br>- The person, for the ratings |
| Why the step pays | The Pugh note decides whole candidates. Later work changes one part at a time. A record per decision says what that part was chosen for and what it binds, so a changed requirement finds the decisions it touches. Without it, the next change argues the whole selection again. |
| Skip | When no row of the winner's line had more than one option. |

| 5.5 Element structure | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.3: the winner's line through the box, one option per cluster<br>- 4.1: functions, typed flows, clusters, function DSM<br>- 5.4: the decision records<br>- What exists today: its elements, its code, its git history<br>- The person |
| Inputs | - The winner's options, one per cluster<br>- The function DSM and the clusters<br>- The decisions, with what each one touches<br>- Where code exists: imports between files, changes per file, tests per file |
| Process | 1. Seed (tool): one element per option of the winner's line. Existing elements join as they are. The allocation, functions to elements (a DMM), follows from the clusters.<br>2. Compute (tool): the decision DSM: the decisions of 5.4 and the design rules (the hub, the message types, outside formats and services); x depends on y when a change to y may force a change to x, and on a shared record, never on its producer. A fresh agent checks it. Also the element DSM of flows (interface load) and, where code exists, a co-change DSM.<br>3. Propose (tool): candidate groupings: flow clusters, the person's axes, and the agent's variants. What the person placed by hand stays.<br>4. Score (tool), per candidate (Methods: Scoring a structure): M-score, evenness of element sizes, their signal (square root of the product), propagation cost, every cycle between elements; per element: the types crossing its edge, and whether each side runs without the other; size against one agent's budget.<br>5. Choose (agent, then the person): among the candidates where neither score rises without the other falling, by drivers. Each move names its driver; a move that trades one number for another goes to the person.<br>6. Black box per element: what it does, its crossing flows (the interfaces), make, reuse, buy or integrate, and its drivers. |
| Outputs | - Elements with their black boxes and their cases<br>- The allocation (DMM) and the element DSM, derived<br>- The interfaces: each element pair that a flow crosses<br>- The numbers per element, with each move and its driver |
| Customers | - 5.6 Allocation and fit: the structure to judge<br>- Chapter 6: the contracts, so that each element is tested alone<br>- Chapter 7: parallel work, each package with its design input<br>- Gate 5 |
| Enablers | - Drivers (no split without one): tested alone, change rate, hides one decision (Parnas), exchangeable, fits one agent<br>- Heuristics: deep elements (Ousterhout), low external complexity (Maier & Rechtin), no loops, depend on the slower element (Martin); the four axes that change on their own: actors (agent or person), process, work, infrastructure<br>- Tools: decision DSM scoring (`ch5/i2/elements/dl55.py`); flow clustering to propose groups; quack's trace view<br>- Method cards: Scoring a structure, DSM and DMM, Function structure, Clustering a structure, Trace view<br>- A fresh agent, for the dependencies |
| Why the step pays | A structure picked by taste is argued again at every change. Here most of it is derived from the box, the flows and the decisions, and each judgment names its driver. A change to one decision then touches one element, and one agent can build and test each element. |
| Skip | Never in a new architecture. In a small change, new functions go into the existing elements. Wanting a new element means the architecture moves. |

| 5.6 Allocation and fit | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: elements, allocation, element DSM, interfaces, the numbers per element<br>- 5.4: the decision records<br>- Chapter 3: the requirements, each quality with its scenario and measure<br>- The RAID register<br>- The person |
| Inputs | - The structure from 5.5<br>- All requirements: functions, qualities, constraints<br>- The quality scenarios, each with a measure and the damage if it fails<br>- The decisions |
| Process | 1. Trace (tool): a functional requirement reaches the structure through its functions. The tool counts what is reached and what is not.<br>2. Allocate level by level (agent): a requirement that no function carries (a quality, a constraint, a requirement on an interface) is cited by the functions it constrains; one that binds every function goes to a design rule of chapter 4. No path jumps to an element; the tool refuses a direct link. The tool counts again: every requirement reached, none left.<br>3. Budgets (tool): a quality with a number (time, tokens, cost, size) is split over the elements on its path. The parts must add up to the requirement.<br>4. Walk (fresh agent): each quality scenario, the worst damage first. Addressed: the path is the evidence; name the decision where one carries it. At risk: name the hinge and the tradeoff; a RAID risk. Unaddressed: a RAID issue.<br>5. The numbers from 5.5 stand beside the walk. Target: no loops, no untyped crossing flow, no decision shared by two elements.<br>6. Flag each scenario whose measure a test can check: a fitness test for chapter 6.<br>7. A failure sends the work back: to 5.5 when another structure meets it, to 5.1 without the candidate, to 4.4 when no candidate is left, to chapter 3 when the requirement is wrong. |
| Outputs | - The trace: every requirement reached, through functions or design rules<br>- Budgets per element<br>- The walk: each scenario with its verdict and its carrying decision<br>- RAID risks and issues<br>- Fitness test candidates |
| Customers | - Gate 5<br>- Chapter 6: the fitness tests<br>- Chapter 7, each package's design input: the qualities and budgets each element must meet<br>- Chapter 8 V&V: the trace<br>- RAID review and the person |
| Enablers | - ATAM (Kazman et al. 2000), light: scenarios, sensitivity and tradeoff points, risks; quack v3 evaluate-architecture<br>- Quack v3 decompose-structure: the two trace paths (functions, design rules)<br>- Budgets: technical performance measures (NASA SE handbook)<br>- Tools: trace count; the trace view's V shows how much of each level reaches the next<br>- A fresh agent for the walk |
| Why the step pays | 4.4 and 5.1 judged options and whole candidates against the criteria. No one has yet checked every requirement against the structure. Here most of that is counted by a tool; only the qualities are judged, by an agent who did not build the structure, before chapter 6 builds on it. |
| Skip | Never in a new architecture. In a small change: only the new requirements, and the qualities whose path changed. |

| 6.1 Usage in the stories | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 2: the stories and use cases (`stories/`, `use-cases/`)<br>- Chapter 3: the requirements<br>- 5.5: the elements and the outside interfaces<br>- quackitect: the example format (`spec/design_output/examples.md`)<br>- The person |
| Inputs | - Each story row ("You do, SE does")<br>- The learning path and the conventions (`stories/README.md`)<br>- The frame of the pages: obs, obs-html, obs-html-style-generic |
| Process | 1. Walk (agent with the person): story by story, row by row. For each row, the usage as a user would like to use it (the command, agent tool or page action) and the expected result.<br>2. Fence: each block names where it runs: shell, session, cloud or page.<br>3. Earn its keep: a command only where it has a mechanical part; each command declares its places; no interface for hyper-specific needs.<br>4. Lean: a warning or another small reaction is not a row.<br>5. Record: each design change with its reason (`ch5/i2/records.md`); each requirement change on the board. |
| Outputs | - Each story with its usage: the acceptance tests<br>- The outside interfaces: commands, agent tools, page actions<br>- The design changes with their reasons; new spikes |
| Customers | - 6.2 Integration tests<br>- 6.3 Contracts: the outside side of each element<br>- 6.4 Consistency check: what the walk changed<br>- Chapter 7: each package's design input |
| Enablers | - Specification by example (Adzic)<br>- Design-first APIs<br>- quackitect's examples and their runner; its filter language |
| Why the step pays | An interface written after the inside carries the inside's knowledge; a user does not have it. Written first, from the user's side, the inside must meet it, and the APIs stay simple. |
| Skip | Never for a change that a user sees. A change inside one element starts at 6.3. |

| 6.2 Consistency check | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.1: what the walk changed<br>- The exported board (`board-export/`)<br>- The repository: records, design inputs, plan |
| Inputs | - The design changes (`ch5/i2/records.md`, "Changes after 5.4")<br>- The requirements, the RAID register, the design inputs and the plan as they stand |
| Process | 1. Tools first: trace, cases, RAID, reuse and plan; each error is fixed.<br>2. Read (a fresh reader with the export and the repository, not one session's memory): the new work against itself and against the rest of the system.<br>3. Each new synergy: is it used? Each conflict: resolve it, or name why not.<br>4. Feed forward: each finding goes into the board and the design inputs. |
| Outputs | - The findings, each fed forward or with its reason<br>- The tools at exit 0 |
| Customers | - 6.3 Contracts<br>- 6.4 Work packages<br>- Gate 6 |
| Enablers | - Change impact analysis<br>- Tools before reviews |
| Why the step pays | The walk changes things that ripple through the rest of the system. Contracts and packages cut on a broken trace cut the wrong work. |
| Skip | Never, once 6.1 changed something. |

| 6.3 Contracts between elements | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: the interfaces (`ch5/i2/elements/interfaces.md`), the elements, the element DSM<br>- 6.1: the outside interfaces<br>- 6.2: the findings<br>- quackitect: the wiring (`spec/rationales/modules-stay-local.md`) |
| Inputs | - The 5.5 interfaces: each flow that crosses an element edge, and each shared store<br>- The message types the usage implies |
| Process | 1. Update (tool, agent): each 5.5 interface against the usage of 6.1; each crossing flow and each shared store.<br>2. Message types (agent): owner, version, fields, errors and examples, written from the readers' side; the schema in CUE (DEC-8a).<br>3. Ports (agent): each element names the types it sends and reads, locally; a wiring file binds each port to a hub subject with one writer.<br>4. Derive (tool): pool all contracts; per element, every test it must meet goes to its package.<br>5. Check (tool): both sides agree; no contract runs between two elements past the hub; each outside thing has one I/O module. |
| Outputs | - One contract per message type, with its examples<br>- The ports per element and the wiring file<br>- The contract tests per element<br>- The tool report |
| Customers | - 6.4 Work packages: a contract can change a package's shape<br>- 6.5: each package's contract tests<br>- 6.7: the hand-offs between streams<br>- Gate 6 |
| Enablers | - Consumer-driven contracts (Pact)<br>- Interface control documents (NASA SE Handbook)<br>- Small interfaces, deep elements (Ousterhout); each element hides one decision (Parnas) |
| Why the step pays | Interfaces cross the packages, so no single package can decide them. Decided before the cut, they can still reshape a package; decided once, each element is built and tested alone. The contracts replace stand-ins. |
| Skip | When a change adds no crossing flow, no store and no message type. A change to a contract starts here. |

| 6.4 Work packages | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 5.5: the elements<br>- 6.3: the contracts<br>- `prelim/`: the preliminary packages, their design inputs and the reuse index |
| Inputs | - The elements and their contracts<br>- What each requirement needs (the trace) |
| Process | 1. Cut (agent): the work into packages, each doing one thing (DEC-U26): one process sentence, one output, the files it owns, what it serves, the contracts it offers and uses, its tests, its reviewer. No estimate.<br>2. Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts (F56.g). They go from the plan to the merge under the plan bless, with no review of their own.<br>3. Prepare: each card gives its worker what it needs to start at once: the inputs with their links, the references and what to look for in them, and the open points it inherits. The design input is not written here: a worker writes it in the loop (F56), so the build starts early.<br>4. Enablers: the modules most other packages use, the tools the iteration needs, and a spike for each assumption a design rests on, each as a package.<br>5. Draft locally; publish the packages when the cut is done. |
| Outputs | - The packages, each with its prepared card and no design input<br>- The enabler packages and spikes |
| Customers | - 6.5 Package verification<br>- 6.7 Work plan |
| Enablers | - Work breakdown structure (NASA SE Handbook)<br>- `prelim/plan.yaml` |
| Why the step pays | A package that one worker can build alone, on one side of its contracts, needs no waiting and no meeting. A prepared card lets the loop start at once: the design inputs are written while earlier packages build. Trivial packages keep the build going while the person works on the pages. |
| Skip | Never. |

| 6.5 Package verification | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.4: the packages and what each serves<br>- 6.3: the contracts each package offers<br>- Chapter 3: the verification sentences<br>- The trace |
| Inputs | - Each verification sentence and the packages that serve it |
| Process | 1. Split (tool): a sentence served by one package goes to that package; one served by several goes on to 6.6.<br>2. Contracts (tool): each package gets the contract tests of the contracts it offers.<br>3. Check (agent): each proposal against the sentence's words; a sentence a story acceptance test already checks is not tested again. |
| Outputs | - Per package: the sentences and contract tests it must pass; its tests are written in its design input (chapter 7)<br>- The sentences that span packages |
| Customers | - 6.6 Integration tests<br>- Chapter 7: each package's design input |
| Enablers | - Test at the lowest level that can check it (test pyramid; NASA verification)<br>- Tools: the trace (`ch5/i2/fit/trace56.py`) |
| Why the step pays | Each check is made once, where it is cheapest and closest to the code. The rest is known exactly before any integration test is written. |
| Skip | Never. |

| 6.6 Integration tests | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.5: the sentences that span packages<br>- 6.1: the usage and the example format |
| Inputs | - Each verification sentence that no single package and no story acceptance test covers<br>- The example format and its runner |
| Process | 1. Write (agent): one integration test per such sentence, in the example format.<br>2. Judge only where no mechanical test can check: a fixture, a rubric, a pass rule, and why no mechanical test can substitute.<br>3. Read (a reader who did not write the tests): each test against its words; a gap is a change request. |
| Outputs | - The integration tests, each naming the words it serves and the packages it needs<br>- The change requests from the read |
| Customers | - 6.7 Work plan: the green points<br>- 6.8 Red for the right reason<br>- Chapter 8 Verification and validation |
| Enablers | - NASA verification matrix; ISO/IEC/IEEE 29119-3<br>- Integration strategies (Pezzè and Young) |
| Why the step pays | A test that no package owns is written by no one. Only the rest is written here, so nothing is tested twice. |
| Skip | When every sentence sits with a package or a story acceptance test. |

| 6.7 Work plan | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.4: the packages<br>- 6.3: the contracts<br>- 6.6: the integration tests<br>- The person: the deadline (`plan.deadline`) |
| Inputs | - The packages with their estimates and dependencies<br>- The integration tests and the packages each needs<br>- The number of workers |
| Process | 1. Streams (agent): group the packages; the hand-offs between streams are the contracts of 6.3.<br>2. Schedule (tool): the packages on N workers: enabler packages and spikes first, then risky packages, then the longest remaining chain.<br>3. Green points (tool): each integration test at the last package it needs; that package's acceptance runs it.<br>4. Bless (the person, in the cockpit). |
| Outputs | - The packages in streams, scheduled<br>- The green points: the only milestones<br>- The estimate against the deadline; the baseline of the progress map |
| Customers | - Chapter 7: the queue follows the plan<br>- The cockpit |
| Enablers | - Last Planner System (Ballard and Howell)<br>- Tools: `prelim/plan.py` |
| Why the step pays | Each side of a hand-off promises to meet its contract, and the other side tests against that promise. So the streams run in parallel without waiting, and progress counts what works. |
| Skip | Never. |

| 6.8 Red for the right reason | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.1: the acceptance tests<br>- 6.3: the contract tests<br>- 6.6: the integration tests |
| Inputs | - Every test written in this chapter |
| Process | 1. Run (tool): every test.<br>2. Each fails for the right reason: an element that is not built does not answer on the hub, so a test across it fails with "no responder".<br>3. Each want can fail: a test that passes before the build tests nothing. |
| Outputs | - Every test red, each with its reason<br>- The tests that failed for a wrong reason, fixed |
| Customers | - Chapter 7: what to make green<br>- Gate 6 |
| Enablers | - Red, green, refactor (Beck) |
| Why the step pays | A test that cannot fail, or fails for another reason, says nothing when it turns green. |
| Skip | Never. |

| 7.1 Design input | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 6.7: the plan and the package's card<br>- 6.3: the contracts it uses and offers<br>- 6.5: the sentences and contract tests it must pass<br>- Earlier packages: the findings handed forward |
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
| Why the step pays | Main passes its tests at every moment, and the person accepts what touches the product. |
| Skip | Never. |

| 7.4 When stuck (optional) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 7.2 and 7.3: a package that cannot pass |
| Inputs | - The package, its failure and what the worker tried |
| Process | 1. Name it (agent): a test that looks wrong; a contract that lacks something; a design input that does not say; a part of the outside world that does not answer as assumed.<br>2. Route it (agent): a choice for the person -> a question, with the options and a recommendation; a gap in an earlier chapter -> a change request (story 3.2); a test defect -> a finding on the package, with the evidence.<br>3. Park it (tool): the package and what waits on it are parked; the work goes on with the next ready package.<br>4. Stop (tool): the run stops when no ready package is left, at a cap (time, cost, tries), or when main cannot be made green. It never stops to wait for an answer. |
| Outputs | - Questions for the person<br>- Change requests<br>- Parked packages |
| Customers | - The person<br>- Chapters 3 to 6: change requests<br>- 7.2: unparked packages |
| Enablers | - Write a note and go on (practitioner reports on unattended runs)<br>- Change requests and feed forward (story 3.2, F37) |
| Why the step pays | An agent alone at night either waits, guesses or works around a test. A note keeps the work moving and the choices with the person. |
| Skip | When nothing is stuck. |
