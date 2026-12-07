

######## CH1 Chapter 1 · Vision and value propositions: the steps to the first gate

[e66 text]
Blue boxes are the steps, top to bottom; steps side by side run in parallel. White boxes beside a step are its work outputs; pink ones are the value propositions. Steps follow quack v2's state machine (`quackitect@origin/v2:product/spec/ledger/se/machine-systematic.canvas`, "M1 Frame"), reordered. Prior art details: branch `concept-research` of SE, `prior-art-ch1.md`.

[e772 shape]
**Goals** (written after gate 1)
- The problem is named, with evidence.
- What SE is for and why, not how: vision, goal system, the bet.
- Each value proposition answers a need and has a success measure.
- Scope and non-goals are clear, and the pitch survives a hostile FAQ.

[e114 shape]
Kickoff

[e76 shape]
**Big idea**
SE teaches an agent systematic engineering: skills, guidance, tools and guardrails make it work like a system architect.

[e77 shape]
**To-be world**
We talk into the mic and dump raw ideas. The agent guides us through the process, shapes good design input, then builds to it: good software, constructions and documents.

[e147 shape]
**The bet**
Design input matters more than design output. Agents and many frameworks already produce output well, but good output solves nothing if the problem was not specified.

[e67 shape]
1.1 Vision

[e78 shape]
**Goal system**
Goals: good output from raw ideas, and speed.
They conflict: guardrails slow the agent, the classic organizational problem of too many rules.
Ruling: no trade-off. SE makes the agent faster at the same quality (see Speed).

[e113 shape]
**Today, without SE**
An agent gets a prompt, a CLAUDE.md or a spec framework. It assumes instead of asking, fills what is left unstated with generic output, and writes too much code and text.

[e68 shape]
1.2 As-is

[e82 shape]
**Gap claim**
Spec stages and prompts exist. None combines a systematic-engineering method loaded with the agent, deterministic tools for the boilerplate, and checks on the output's shape.

[e83 shape]
**Why now**
Since mid-2026, models are good enough for this work. Earlier ones were not, and weaker models still struggle.

[e69 shape]
1.3 Delta

[e80 shape]
**Our own: quack v1–v5 and SE**
Worked: templates the agent fills; they enforce the shape and tell the agent what to do. Delegation to a few Claude sessions.
Unclear: the deterministic engine.
Failed: each ground down when we did too much with it. Guardrails slowed us and broke the tools (SE table at the top).

[e148 shape]
**External, to use or learn from**
- Spec frameworks: Spec Kit, OpenSpec, Kiro, Tessl, BMAD. Closest to us: Kiro's EARS requirements, BMAD's architect agent.
- Their critics name our failures: heavy workflows, unread markdown, ignored specs.
- Agents assume instead of asking, and overbuild (Ambig-SWE; HumanEvalComm; 33k agent PRs, MSR 2026; Anthropic's own docs).
- Stating what the output must do helps; format alone barely does.
- Against rule bloat: re-test rules on each new model, delete dead ones.

[e145 shape]
1.4 Prior art

[e84 shape]
**Guidance**
Need: the method is re-explained in every session.
SE: guidance loads with the agent.
Measure: corrections we have to make twice (none: a correction sticks the first time).

[e149 shape]
**Guardrails**
Need: without checks, the agent skips the tools and the output loses its shape.
SE: QA where work lands and is released, as much as needed and as little as possible: lenient while working, strict at release. You can switch any of it off, visibly and only on your request.
Measure: improper work that lands or reaches a release (none at release).

[e70 shape]
1.5 Value propositions

[e91 shape]
**Tools**
Need: the agent spends its reasoning on boilerplate.
SE: frequent work becomes a fast, deterministic tool.
Measure: time and tokens spent on boilerplate (less is better).

[e374 shape]
**Lean output**
Need: agents overbuild: code nobody asked for, padded prose.
SE: output carries only what a requirement needs; what no requirement needs is found, and can go.
Measure: code that no requirement needs, and padding in prose (less is better).

[e191 shape]
**Speed**
Need: rules, tools and guidance usually make an agent slower.
SE: the agent gets faster at the same output quality. Without SE, that quality takes much longer.
Measure: time for a benchmark problem at equal quality, against a plain agent (less is better).

[e115 shape]
1.6 Top risks

[e450 shape]
**Modularity**
Need: one SE for everyone loads what nobody needs, and private guidance and tools must stay private.
SE: everything comes as components. You choose and order them for your machine and project, and add your own without touching anyone else's.
Measure: changes that span components, and loaded parts the work does not use (less is better).

[e465 shape]
**Without an agent**
Need: engineering support must not stop when there are no tokens or no agent, and colleagues without SE must take part.
SE: every command works from a CLI. Templates render to standalone HTML that a person fills in, sends by email and returns; SE takes the answers back into the work.
Measure: steps a person cannot do without an agent (fewer is better).

[e146 shape]
1.7 Scope and non-goals

[e116 shape]
1.8 PR-FAQ pressure test

[e85 shape]
**Business case**
Internal and strategic. Not a product: it is how we will work, using AI to produce good engineering output.

[e86 shape]
**Scope**
Guidance, tools and guardrails, for design input and design output. The deliveries are virtual: documents, software, CAD designs. The design output stage can host another framework, since many do output well.

[e81 shape]
R1 and R2 in the RAID register.

[e87 shape]
**Non-goals**
- Building our own model
- A product (see Business case)
- Physical production, such as driving a 3D printer

[e88 shape]
**Press release** (draft)
*SE turns raw ideas into engineered work.* You talk; the agent asks what it needs, writes the design input with you and builds to it. Its method loads with it, routine steps are tools, every output is checked for shape, and a small change lands in minutes.

[e154 shape]
**Later, and must slot in**
- Bigger fleets and cloud delegation: more than one integrator, or several workers at once, once the system is good enough. Done too early, they make parallel bad work.
- Autonomy, a slider turned up as the system earns it.
The delegation mechanism is built now; only its scale waits.

[e71 shape]
1.9 Pitch

[e89 shape]
**Hostile FAQ**
*Why not just a good CLAUDE.md?* It has no tools. The system is too big for one file, and the agent would re-derive templates, tools and output shapes every time.
*Why does speed survive this time?* Speed is a value proposition with a measure. It may still fail (R1).

[e79 shape]
For us, building with coding agents and wanting engineering-grade results: SE is a system that teaches the agent systematic engineering and architecting, and gives it the tools and the QA to do it properly. Unlike a prompt or a spec framework, it carries the method with the agent and checks what comes out.

[e367 shape]
1.10 Gate preparation

[e90 shape]
**Passes when**
- every step above has its outputs
- the problem is agreed; it may stay unsolved here
- each value proposition has a success measure, without numbers
- each risk is in the RAID register

[e117 shape]
Gate 1: passed


######## CH2 Chapter 2 · Function and usage: the steps to the second gate

[e217 text]
Steps from quack v3's gate M2 "inputs" (`rigor_matrix/rows/M2_*`), with a kickoff. Stakeholders are part of the context.

[e774 shape]
**Goals** (written after gate 2)
- Use, not design: what a person does with SE, step by step.
- Each value proposition shows up in a story step.
- Each use case comes from stories, with its variations and failures.
- The context shows who and what SE touches.

[e239 container]
Story 1: first run

[e243 shape]
**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

[e240 table]
You do | SE does
Copy the line for your system from SE's README on GitHub | 
Run it, with only Git installed | Clones itself, installs what is missing, and starts a session with your agent, Claude or Copilot. The agent identifies itself as an SE agent, shows where the documentation is, and asks what to do next
Later: run the same line again, or name a version | Skips what is installed, updates SE silently or moves it to the version you named, and starts the session

[e224 container]
Context diagram

[e226 shape]
You: user and only stakeholder

[e200 shape]
Kickoff

[e225 shape]
**SE**

[e275 shape]
Package managers (story 1)

[e204 shape]
2.1 User stories

[e241 text]
Assumes: Git with its bash; PowerShell and winget on Windows; bash and a package manager on Linux.

[e244 container]
Story 2: start a project

[e237 shape]
Version control (stories 1–5, 7)

[e245 shape]
**Want**
As a user, I want to hand SE an engineering problem in my own words, so that it leads me to good design input and output.

[e246 table]
You do | SE does
Start a new session in your harness and pick SE as the agent | Boots and identifies itself, so you see it is running
Describe your problem freely | Loads only the guidance and tools the work needs, so the session is not filled with the rest. For something new, it creates a Git repository for the project
Answer its questions and make the decisions it asks for | Guides you with its guidance and produces outputs, kept lean: no code or prose that no requirement needs. While you work, it warns where an output breaks a guardrail, but does not stop; work lands on the default branch only while no error is open
Ask how SE works, at any point | Explains the guidance it is following
Stop whenever you like | Has everything that must persist in the project's repository

[e227 shape]
Agent (all stories)

[e381 shape]
Other tools and agents (story 8)

[e201 shape]
2.2 Context

[e266 container]
Use cases

[e205 shape]
2.3 Use cases

[e267 shape]
**UC1 Start SE**
Main path: start SE in a session; it installs what is missing, boots, and identifies itself.
Variations: the first run from the README line, or a later one, which updates SE silently or moves it to a version you name; Linux or Windows; Claude or Copilot.
Failures: a dependency fails to install, or no supported agent is found: SE says which, and how to fix it.
From: stories 1, 2, 3.

[e268 shape]
**UC2 Work on a project**
Main path: drop into a project, work, and drop out; SE runs its tools for routine steps and tracks the progress in the project's repository, so you can stop at any point.
Variations: start a new project from a problem; continue one, on any machine; stop without finishing.
Failures: the repository cannot be created, or its state is incomplete or conflicting: SE says what is wrong, and how to recover.
From: stories 2, 3.

[e294 text]
Assumes: your harness can load SE as an agent; today Claude Code and Copilot.

[e249 container]
Story 3: continue a project

[e250 shape]
**Want**
As a user, I want to pick up a project where I left it, on any machine, and be guided step by step, so that the work can span many sessions and I never need to know the process.

[e251 table]
You do | SE does
Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository
Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step
Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work
Correct SE when it gets something wrong | Takes the correction, and keeps it in later sessions
If a rule gets in the way, ask SE to switch it off | Switches it off for this session or for the project, and records visibly that you did. It never does this by itself

[e270 shape]
**UC3 Propose the next step**
Main path: ask "what do we do next?"; SE proposes a step from where the work stands.
Variations: nothing is open: SE says the work is done.
Failures: SE cannot tell where the work stands: it says so, and asks.
From: story 3.

[e271 shape]
**UC4 Work through a step**
Main path: SE loads only what the step needs, does the work itself or through agents of its own, asks what it needs, records your decisions, and produces outputs.
Variations: you overrule a proposal: SE records your decision and follows it. You ask how it works: SE explains its guidance. You correct SE: the correction holds in later sessions.
Failures: an output breaks a guardrail while you work: SE warns, and keeps going.
From: stories 2, 3.

[e252 text]
Guess: row 2 is mine; correct it.

[e272 shape]
**UC5 Switch off a rule**
Main path: ask SE to switch a rule off; it does so visibly, and never on its own.
Variations: for this session, or for the project.
Failures: it is unclear which rule you mean: SE asks.
From: story 3.

[e257 container]
Story 4: work on a foreign project

[e258 shape]
**Want**
As a user, I want SE's help in a project that SE does not manage, so that I can work there under that project's own house rules.

[e259 table]
You do | SE does
Start SE in a repository without SE's marker file | Treats it as foreign: works as usual, but the project's house rules win over its own, and its guardrails do not fire
Remove the marker file from one of your SE projects | Treats that project as foreign too: it still recommends, but its guardrails stop firing

[e273 shape]
**UC6 Work in a foreign project**
Main path: start SE in a repository without its marker file; the house rules win and SE's guardrails stay off.
Variations: the project writes no house rules down: SE follows what its code and history already do.
Failures: a house rule is unclear: SE asks.
From: story 4.

[e369 shape]
2.4 Gate preparation

[e299 shape]
**UC7 Release the project**
Main path: say the work is ready; SE checks the repository and its artifacts with every guardrail at full strictness, and releases them once all pass.
Variations: rules are switched off: the release lists them.
Failures: a check fails: SE says which, and fixes it or asks.
From: story 5.

[e206 shape]
Gate 2: passed

[e295 container]
Story 5: deliver

[e296 shape]
**Want**
As a user, I want to release my project, so that I can rely on it being right.

[e297 table]
You do | SE does
Say that the project is ready to release | Checks it with every guardrail at full strictness, and shows what passes and what does not
Fix what failed, or ask SE to fix it | Checks again, until everything passes
Confirm the delivery | Tags the release in the project's repository

[e776 shape]
**Passes when** (written after gate 2)
- every step above has its outputs
- the stories, context and use cases describe use, not design
- each value proposition has a story step
- each use case names its stories, and has a main path, variations and failures
- each assumption is in the RAID register

[e334 shape]
**UC8 Remove SE**
Main path: run SE's uninstall command; SE removes what it installed and deregisters itself from your harnesses.
Variations: Linux or Windows.
Failures: something cannot be removed: SE says what, and how to remove it by hand.
From: story 6.

[e366 shape]
**UC9 Improve SE from its own work**
Main path: SE logs each step's time and commands; after a set number of landings in a repository, a retro reads the logs, finds the costliest or most repeated steps, and proposes tools; on your yes it builds them.
Variations: some retros are overhauls that propose what to switch off.
Failures: a log is missing or unreadable: the retro says which, and works from the rest.
From: story 7.

[e327 container]
Story 6: remove SE

[e328 shape]
**Want**
As a user, I want to remove SE completely with one command, so that nothing of it is left on my machine. My projects keep their files.

[e329 table]
You do | SE does
Run SE's uninstall command, the counterpart of the line that installed it | Removes everything it installed, and deregisters itself from your harnesses

[e379 shape]
**UC10 Read the work without SE**
Main path: open the project's documents in another tool or agent; they read as Obsidian-compatible Markdown with standard links.
Variations: Obsidian; another agent; another framework for design output.
Failures: a document links to one that is missing: the reader shows the link as broken.
From: story 8.

[e277 text]
Guess: the variations and failures are mine; correct them.

[e362 container]
Story 7: SE learns from its own work

[e363 shape]
**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

[e364 table]
You do | SE does
Work as usual | Logs every step with its time and the commands it ran
Read the retro, which comes after a set number of landings | Shows where the time went and what repeated, and proposes tools for the costliest steps
Accept a proposal | Builds the tool and runs that step through it from then on
Read the overhaul, which comes after a set number of retros | Proposes guidance, tools or guardrails to switch off

[e376 container]
Story 8: read the work without SE

[e377 shape]
**Want**
As a user, I want to read and pass on my work with any tool, so that it never depends on SE.

[e378 table]
You do | SE does
Open the project in Obsidian, or hand it to another agent or framework | Has written every document as Obsidian-compatible Markdown, linked, so nothing of SE is needed to read it

[e284 container]
Gate 2 review (method on the Methods page)

[e285 shape]
**1 Form**
Passes: the stories and use cases are short, and each use case names its sources.

[e286 shape]
**2 Verify**
Every step has its outputs: five stories, the context diagram, seven use cases.

[e287 shape]
**3 Validate**
The stories, context and use cases describe use, not design. The variations and failures are first drafts; more come as we find them.

[e288 shape]
**4 Goals and traces**
- Guidance: met (stories 2 and 3; UC4).
- Tools: met (story 7; UC2, UC9).
- Guardrails: lenient but warning while you work (story 2; UC4), strict at delivery (story 5; UC7).
- Speed: cross-cutting, a quality for the requirements.

[e289 shape]
**5 Red team**
Story 2 assumes your harness lets you pick SE as the agent. Claude Code and Copilot must both allow that.

[e290 shape]
**6 Steelman the opposite**
Four short stories do not need two layers: write the requirements straight from the stories, and skip the use cases.

[e291 shape]
**7 Answers**
- Guidance: story 2 shows guidance loaded as needed and explained on request; story 3 shows a correction that sticks (UC4).
- Delivery: story 5 and UC7. Guardrails warn while you work and are strict at delivery.
- Harness: stated as story 2's assumption; support for several harnesses is open.
- Two layers: rejected. More stories will come, and value propositions are too abstract to trace requirements to directly. Without use cases between them, requirements turn arbitrary and gaps go unseen.

[e292 shape]
**8 Verdict**
Pass (you, 6 Dec).


######## CH3 Chapter 3 · Requirements: the steps to the third gate

[e302 text]
Steps after quack v3's gate M3 "requirements" (`rigor_matrix/rows/M3_*`), with an applicability matrix first.

[e336 table]
ID | Requirement | Kind, phase | Verification, pass | Why | From
F1 | When a person runs the install line from the README with only Git present, SE shall: / 1. install every missing dependency / 2. start a session with the person's agent | Functional, 4 | Demonstration on clean Linux and Windows: a session starts | One line is all a newcomer tries | UC1
F2 | When a session starts, SE shall identify itself as an SE agent and name where its documentation is. | Functional, 5a | Test: the first message has both | You see SE runs, not a bare agent | UC1
F3 | When the install line runs where SE is installed, SE shall: / - skip installed dependencies, without output / - install missing dependencies / - upgrade dependencies older than the version SE requires, after the person confirms the list of upgrades / - update itself to the latest version, or move to the version the person names; before it moves to an older version, warn that this is a fallback from a broken newer one | Functional, 6 | Test: a second run prints no install lines; an upgrade waits for confirmation; a downgrade warns first | One line for every start; noise hides problems; shared programs change only with your yes; a bad update can be undone | UC1
F4 | When a person describes a new problem, SE shall create a Git repository for the project. | Functional, 5a | Test: the repository exists after the step | Everything that persists needs a home | UC2
F5 | SE shall keep the project's state in the project's repository: / - recorded at the end of every step / - with a handover written before every compaction or clear / - pushed at every gate | Functional, 5a; reliability: recoverability | Test: a session killed after a step loses nothing on this machine; a new machine gets the state of the last gate | You can stop at any point. Work between two gates may be lost; pushing more often would run the battery more often | UC2
F6 | When a session starts, or resumes after a compaction or a clear, SE shall read the project's state and its last handover from the repository, and report what is done and where the work goes on. | Functional, 5a | Test on a clone on another machine, and after a forced compaction | Work continues anywhere, and nothing done is done twice | UC2
F7 | When a person asks what to do next, SE shall propose one next step from the project's state in the process, or say the work is done when nothing is open. | Functional, 5a | Demonstration on the benchmark project | Nobody needs to know the process | UC3
F8 | While working on a step, SE shall: / - load only the guidance and tools that step needs / - run the tool for each part of the step that a tool exists for / - ask the person for information it lacks, instead of assuming it / - record each decision the person makes in the project's repository / - apply each correction the person makes in every later session / - in an SE project, report each gap between the step's outputs and the step's template as a finding | Functional, 5a | Inspection of a session's loaded guidance; a test per item | The work is guided, recorded and checked, and nothing unneeded loads | UC3, UC4, UC5, UC6, Guidance, Tools; goal: good output from raw ideas
F9 | SE shall provide a person with the ability to ask which guidance it follows for the current step. | Functional, 5a | Demonstration | You can check how SE works | UC4
F10 | While work goes on in an SE project, SE shall run its monitors in the background, without agent turns of their own, and report each finding to the agent within 1 minute*, with: / - its severity: info, warning, error, or critical when SE itself failed / - the action it belongs to / - a remedy | Functional, 5a; performance: time behaviour | Test with a known breach, timed; inspection: the monitors add no turns | Checks cost no working time, and the agent fixes a finding while the work is fresh | UC4, Guardrails
F11 | When a person asks to switch off a piece of guidance, a tool, a rule, or every guardrail at once, SE shall: / - switch it off for the session or the project, as asked / - record who switched it off, and when, in the project's repository | Functional, 5a | Test: the record exists and the rule stays silent | A bad rule never blocks you | UC5
F12 | SE shall not switch off a rule unless a person asks for it. | Functional, 5b | Inspection and test | Guardrails keep their meaning | UC5
F13 | While working in a repository without SE's marker file, SE shall follow the project's house rules, written or shown by its code and history, over its own guidance. | Functional, 5a | Demonstration in a foreign project | Other projects keep their ways | UC6
F14 | While working in a repository without SE's marker file, SE shall not run its monitors. | Functional, 5a | Test | SE's rules do not leak into others' projects | UC6
F15 | When a person starts a release, SE shall, in the background while work goes on: / 1. run the release suite on the release branch: every suite-only test, and every test without a passing result for its current inputs / 2. run every monitor on it / 3. report each open finding; a failed suite-only test also starts an overhaul (F25) | Functional, 5a | Test with passing and failing release branches; work goes on meanwhile; a second release run reuses passed results | Delivered work can be relied on, and a release never stops the work | UC7
F16 | When a person confirms a release that has no open warning, error or critical finding, SE shall tag it in the project's repository. | Functional, 5a | Test: a warning blocks the tag; a clean branch gets it | A release has no open findings; its tag makes it findable and fixed | UC7
F17 | When a person runs SE's uninstall command, SE shall remove everything it installed that no other program uses, and deregister itself from every harness. | Functional, 8 | Demonstration on Linux and Windows: nothing of SE remains | Leaving must be as easy as arriving | UC8
F18 | SE shall record in each project the SE version the project runs on. | Functional, 6 | Inspection of a project | An update knows where to start | UC2
F19 | While delegated agents work, SE shall answer the person within 1 minute*. | Functional, 5a; performance: time behaviour | Test: a message during a long step is answered in time | You can always talk to it | UC4
F20 | SE shall measure each machine's performance factor once, in the background, with a calibration run of computing, file and process work. | Functional, 4 | Test on two machines | Time budgets hold on every machine | Q2, Q11
F21 | When an agent finishes, SE shall extract from its log the time of each step and the commands it ran, and the tokens of each step where the harness logs them. | Functional, 5a | Test on a recorded session | Measured cost, not self-report, shows where time goes | UC9
F22 | After every 20* landings in a repository, SE shall run a retro that: / - reports, from the agents' logs and the findings, where the time went, which steps repeated, which release failures the impact check missed, and which rules were switched off / - lists the RAID entries whose condition came true, running each condition that has code / - removes leftover branches and pull requests of work that landed or was dropped | Functional, 6 | Test | Improvement needs a regular look at the signals | UC9
F23 | When a retro finds a costly or repeated step, SE shall propose a tool for it. | Functional, 6 | Demonstration | Frequent work becomes a tool | UC9, Tools
F24 | When a person accepts a proposed tool, SE shall build it and run that step through it from then on. | Functional, 6 | Test: the step runs through the tool | A proposal only helps once it is used | UC9
F25 | After every third* retro, SE shall run an overhaul that proposes guidance, tools or guardrails to switch off. | Functional, 6 | Demonstration | What no longer pays can go before it becomes scar tissue | UC9, R2
F26 | While an error or critical finding is open, SE shall refuse to land work on the project's default branch. | Functional, 5a | Test: an error blocks the landing; a warning does not | Shared branches stay sound; work never waits on warnings | UC2, UC7
F27 | SE shall report an error finding for: / - each test that a change is proven to affect and that has not passed since the change / - each test that gives different results on unchanged inputs | Functional, 5a | Test: change a file, check the finding, run the test, check it closes; a deliberately flaky test | Untested work does not land; a flaky test is a failure | R1, UC7
F28 | When an agent starts by hand a step that a tool replaces, SE shall, as the project's configuration sets for that step, either: / - let it run, and warn with the tool's name; or / - refuse it before it runs, naming the tool | Functional, 5a | Test both settings with a recorded manual step | Most shortcuts only cost a little; some cost so much they must not run | C5, UC9
F29 | In an SE project, SE shall run tests only through its test tool, which: / - runs only the affected tests among those an agent asks for / - treats a test as affected only when a change is proven to reach it; in doubt, it is not / - treats the users of a part as not affected while that part's contract tests keep their results | Functional, 5a | Test: a direct test command is refused; after a one-file change, asking for all tests runs a small subset; a helper change with unchanged contract results leaves its users closed | Test runs a change does not need eat the working time; the release run catches the misses (R4) | R1
F30 | SE shall run open tests in the background only where the project's configuration allows it. | Functional, 5a | Test both settings | Tests running under a working agent cause churn, and slow machines suffer most | R1
F31 | SE shall trace each requirement in two branches: / - design: each design element to the requirements it serves, and each region of code, build scripts included, to the design element it implements / - tests: each test to the requirement it verifies / It shall report as a warning each region, design element or test that traces to nothing, and list for each requirement what serves only it. | Functional, 5a and 6 | Test with an untraced region, an untraced test and a removed requirement | The design branch shows that code is needed, the test branch that it is verified; what no requirement needs can go | Lean output, UC4, A5
F32 | SE shall have each prose output reviewed in the background against these rules, and report each break as a warning: / - bottom line up front: the most important first, details after / - each fact is written once; what SE does not own is referenced, not restated / - simple technical English after ASD-STE100: short sentences, short paragraphs, common words, for engineers whose first language is not English / - lists, tables and diagrams wherever they fit / - written for a named reader, with only what that reader can act on or use / - no inside baseball / - a reference says only "For details, see X", without foreshadowing | Functional, 5a | Demonstration with a document that breaks each rule | Agents write too much; prose that breaks these rules costs every later reader | Lean output, UC4
F33 | When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer. | Functional, 5a | Test: a near-miss input is corrected and reported; an input with two possible corrections is refused (Q5) | A correction the tool can make costs the agent no turn | Tools, Speed
IF1 | SE shall be able to run as an agent in Claude Code and in GitHub Copilot. | Interface, 4 and 5a; compatibility: interoperability | Demonstration in both harnesses | You work in the harness you use | DEP1
IF2 | SE shall install its dependencies through winget on Windows and the system package manager on Linux. | Interface, 4 | Demonstration on clean machines | No manual installs | DEP2
IF3 | SE shall write its documents as Obsidian-compatible Markdown with standard links, each resolving to an existing document. | Interface, 5a and 8; compatibility: interoperability | Inspection of the files; test with a broken link | Any tool or agent can read the work, without SE | UC10
C1 | SE shall run as three tiers of agents: the SE agent the person talks to, one integrator per repository, and the workers, reviewers and researchers below them. | Constraint, 5a | Inspection | One agent stays free; detailed guidance loads only where it is used | UC4
C2 | An integrator shall either do a step's work itself or start workers for it. | Constraint, 5a | Inspection | Delegation only where it pays | UC4
C3 | SE shall run at most one integrator, and under it at most one worker, at a time. | Constraint, 5a | Inspection | Parallel agents need coordination we cannot yet do well | A4
C4 | When the next piece of work lies in another part of the project, the integrator shall start a fresh worker for it. | Constraint, 5a | Inspection | No old context is carried along | UC4, A4
C5 | SE shall keep each of its tools deterministic, and state for each what it is for and which manual steps it replaces. | Constraint, 6 | Inspection | The agent finds the tool and knows what it stands in for; a tool gives the same result every time | UC9, Tools
C6 | Every test that SE runs during work shall be code that needs neither a person nor a model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or one with a model, shall be marked suite-only. | Constraint, 1 | Inspection of the suite; test: a suite-only test never runs during work | Only mechanical tests on clean interfaces stay fast and repeatable; the rest runs once per release | R1
C7 | SE shall run every check that gates a landing on the local machine, before the push, and depend on no hosted CI. | Constraint, 5a | Test: a landing without network access to CI | Corporate CI cannot be relied on; what is pushed is already clean. CI stays the project's choice | UC2, UC7

[e316 text]
Phases (your list): 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023.

[e778 shape]
**Goals** (written after gate 3)
- Each use case path, variation and failure becomes requirements.
- Each value proposition and goal is delivered by named requirements.
- Each requirement says what, not how, and can be verified.
- Each lifecycle phase and quality is checked for gaps.

[e315 table]
Use case or quality | 1 | 2 | 3 | 4 | 5a | 5b | 6 | 7 | 8
UC1 Start SE |  |  |  | ✓ | ✓ |  | ✓ |  | 
UC2 Work on a project |  |  |  |  | ✓ |  | ✓ |  | 
UC3 Propose the next step |  |  |  |  | ✓ |  |  |  | 
UC4 Work through a step |  |  |  |  | ✓ |  | ✓ |  | 
UC5 Switch off a rule |  |  |  |  | ✓ | ✓ |  |  | 
UC6 Work in a foreign project |  |  |  |  | ✓ |  |  |  | 
UC7 Release the project |  |  |  |  | ✓ | ✓ |  |  | 
UC8 Remove SE |  |  |  |  |  |  |  |  | ✓
UC9 Improve SE from its own work |  |  |  |  | ✓ |  | ✓ |  | 
UC10 Read the work without SE |  |  |  |  | ✓ |  |  |  | ✓
Functional suitability |  |  |  |  | ✓ |  |  |  | 
Performance efficiency |  |  |  | ✓ | ✓ |  |  |  | 
Compatibility |  |  |  | ✓ | ✓ |  |  |  | 
Interaction capability |  |  |  | ✓ | ✓ |  |  |  | 
Reliability |  |  |  |  | ✓ |  | ✓ |  | 
Security |  |  | ✓ | ✓ | ✓ | ✓ |  |  | 
Maintainability | ✓ |  |  |  | ✓ |  | ✓ |  | 
Flexibility |  |  |  | ✓ |  |  | ✓ |  | 
Safety |  |  |  |  | ✓ |  |  |  | ✓

[e303 shape]
Kickoff

[e304 shape]
3.1 Applicability matrix

[e317 text]
Guess: the marks are mine; correct them.

[e305 shape]
3.2 Functional requirements

[e306 shape]
3.3 Quality requirements

[e337 table]
ID | Requirement | Quality, phase | Verification, pass | Why | From
Q1 | SE should let an agent finish the benchmark problem in at most 80%* of the time a plain agent needs, at equal quality. | Performance: time behaviour, 5a | Analysis of timed benchmark runs | Speed is a value proposition | Speed, I1
Q2 | On the reference machine, SE shall: / - finish the install line on a clean machine within 5 minutes* / - answer "what do we do next?" within 30 seconds* / - land a one-file change whose tests pass within 5 minutes* of the agent's request | Performance: time behaviour, 4 and 5a | Suite-only tests, timed, per item | The first run sets the tone; what is done often must stay fast | UC1, UC3, Speed
Q3 | SE shall change no file in a foreign project unless a person asks for the change. | Compatibility: co-existence, 5a | Test | SE can be brought anywhere | UC6
Q4 | SE shall provide a person who has never used SE with the ability to reach a running session using only the README. | Interaction: learnability, 4 | Demonstration with a newcomer | No manual to read first | UC1
Q5 | When SE refuses or fails, SE shall name the cause and one action that resolves it. | Interaction: user error protection, 5a | Test: every refusal and failure message carries a cause field and a remedy field | A refusal without a way out blocks you | UC1, UC2, UC3, UC8, UC9 failures
Q6 | When SE moves to another version, SE shall bring every SE project to that version without manual migration. | Reliability: faultlessness, 6 | Test: update and fall back across releases | Moving SE must not break running projects | UC1
Q7 | SE shall install only from its own repository and from official package sources. | Security: integrity, 3 | Inspection of install sources | Nothing foreign enters your machine | UC1
Q8 | SE shall send project content only to the person's agent and to the project's own repository. | Security: confidentiality, 4 and 5a | Inspection | Your work stays yours | UC2
Q9 | When SE tags a release, SE shall list in it every rule that is switched off. | Security: accountability, 5b | Test | Switched-off rules stay visible | UC5, UC7
Q10 | SE shall let a person remove a guardrail without changing any other guardrail or tool. | Maintainability: modifiability, 1 and 6 | Inspection, then a trial removal | Bad rules can go again | R2
Q11 | On the reference machine, SE's full test suite should finish within 2 minutes*. | Maintainability: testability, 1 | Suite-only test, timed | Tests must not eat the work | R1
Q12 | SE shall install on Windows 11 and on the current Ubuntu LTS*. | Flexibility: installability, 4 | Demonstration | Both systems you use | UC1
Q13 | SE shall be able to support another harness without a change to its guidance. | Flexibility: adaptability, 6 | Analysis | Harnesses come and go | DEP1
Q14 | SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript. | Maintainability: analysability, 1 and 5a | Inspection of a log | You see where the time goes, with the findings in the same timeline | R1, UC9
Q15 | If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*. | Interaction: self-descriptiveness, 5a | Test with a slow operation | Nobody waits in the dark | R1
Q16 | SE shall change nothing outside its own installation and the project's repository unless a person asks for it. | Safety: operational constraint, 5a and 8 | Inspection and test | Your machine stays yours | UC6, UC8

[e340 shape]
A2, A3, A4, A5, DEP3, DEP4, I2, I3, R3 and R4 in the RAID register.

[e307 shape]
3.4 Assumptions into RAID

[e345 container]
Gate 3 review (method on the Methods page)

[e346 shape]
**1 Form**
- Said twice, history in Why, "test suite" used for two things, undefined terms: fixed. Terms are on the Methods page.
- Many small requirements: merged into lists (F8, F10, F27, F29, Q2).
- Prose rules: F32.

[e355 shape]
3.5 Gate preparation

[e347 shape]
**2 Verify**
- Pass criteria: added ("Passes when").
- Template: subjects, single conditions and starred numbers fixed.
- Testable: F8 by inspection; F19 within 1 minute*; Q5 by cause and remedy fields. Tests never involve agents (C6).
- Design inside requirements: the branches stay, because SE depends on Git. C1 to C4 and the test tool: open point, I3.

[e308 shape]
Gate 3: passed

[e348 shape]
**3 Validate**
- The bet had no requirement: fixed in F8 (ask, record, check the shape).
- Overbuilding: new value proposition Lean output; F31, F32.
- Reading the work without SE: story 8, UC10, IF3.
- Prior art for test impact: done. Layering: Backlog page.

[e372 shape]
**Passes when**
- every step above has its outputs
- each use case's main path, variations and failures have requirements
- each value proposition and goal is delivered by named requirements
- each requirement follows the template, with its record fields
- each marked matrix cell has a requirement, and each requirement's cell is marked
- each assumption is in the RAID register

[e349 shape]
**4 Goals and traces**
- Guidance: F8. Guardrails: F10 to F16, F26 to F28. Tools: F21, F23, F24, C5. Lean output: F31, F32. Speed: Q1, Q2.
- Good output from raw ideas: F8.
- Use case failures: Q5, F8.
- Matrix: each marked cell has a requirement, and each requirement's cell is marked.
- Delta review of chapters 1 and 2: pass with open points. Each value proposition now has a story step.

[e350 shape]
**5 Red team**
- Fixed: security over house rules (F13); the test block only in SE projects (F29); uninstall keeps shared dependencies and your projects (F17, story 6); code is traced per region, in two branches (F31); a downgrade warns first (F3, Q6); upgrading shared dependencies waits for your yes (F3).
- Kept: a critical finding blocks only landing; you fix it locally, then land (F10, F26).

[e351 shape]
**6 Steelman the opposite**
Adopt Kiro or BMAD, add templates and one release check; build monitors and test impact only once the benchmark shows they pay. Delta: find untraced code through the test tool's coverage, with no trace files of its own.

[e342 text]
Numbers marked * are guesses (I2 in the RAID register). The reference machine is this cloud box; see "Timing budgets" on the Methods page.

[e352 shape]
**7 Answers**
- Rejected: the steelman. The test tool and the monitors exist to cut time. Kiro and BMAD join the benchmark (I1).
- Rejected: Lean output repeats Guidance and Guardrails. It answers its own need.
- Rejected: the delta steelman. Coverage shows that code is tested, not that it is needed; that takes the design branch of the trace (F31).
- Open points: I3; A5 (tracing cost).

[e353 shape]
**8 Verdict**
Pass with open points (you, 6 Dec): I3 and A5 in the RAID register.


######## RAID p4

[e319 text]
RAID register

[e320 table]
Impact ↓ / Probability → | 1 | 2 | 3 | 4 | 5
5 severe |  | A1 |  | R1 | 
4 major | DEP3 | DEP1, DEC1 | R2, A4 |  | 
3 moderate |  | DEP2 | A2, A3, A5, A6, DEP4, R3 |  | I1
2 minor |  |  |  | R4 | I2, I3
1 negligible |  |  |  |  | 

[e321 table]
ID | Type | Entry | P | I | From
R1 | Risk | The process degenerates and takes too long, as it did twice before | 4 | 5 | 1.6 Top risks
R2 | Risk | Guardrails grow back into scar tissue | 3 | 4 | 1.6 Top risks
A1 | Assumption | Models are good enough for this work since mid-2026 | 2 | 5 | 1.3 Why now
I1 | Issue | No benchmark problem yet. Alternatives to measure against include a plain agent, Kiro and BMAD | 5 | 3 | Gate 1
DEP1 | Dependency | Claude Code and Copilot can load SE as an agent | 2 | 4 | Story 2
DEP2 | Dependency | winget and the Linux package managers install SE's dependencies | 2 | 3 | Story 1
DEC1 | Decision | Design input matters more than design output (the bet) | 2 | 4 | 1.1 Vision
A2 | Assumption | A plain agent on the benchmark problem is a fair baseline for speed | 3 | 3 | Q1
DEP3 | Dependency | GitHub hosts SE's repository and releases, and is where packages are found; the install line installs `gh` | 1 | 4 | F1, Q7
I2 | Issue | The numbers marked * in the requirements are guesses | 5 | 2 | 3.3
A3 | Assumption | A calibration run predicts a machine's speed for SE's work well enough | 3 | 3 | F20
I3 | Issue | C1 to C4, and the test tool with its contracts (F29), fix design inside the requirements; decide whether they stay | 5 | 2 | Gate 3
A4 | Assumption | One worker at a time costs no speed today, while we cannot yet run big fleets well. The goal is to make this false. | 3 | 4 | Gate 3
DEP4 | Dependency | Copilot offers what SE's monitors and logs need: hooks that refuse a command or pass findings to the agent, agent logs, and sub-agents. Without hooks, blocks fall back to warnings. | 3 | 3 | F10, F21, F28, C1
R3 | Risk | Agents get around the test block, for example by running a test from an inline script | 3 | 3 | F29
R4 | Risk | What the impact check misses shows up only in the release run; the retro learns from it | 4 | 2 | F29
A5 | Assumption | Code can be traced to requirements cheaply enough to pay for itself; if not, the tracing requirement goes | 3 | 3 | F31, Lean output
A6 | Assumption | Go can be installed through uv where corporate firewalls block the Go download | 3 | 3 | Modularity proposal

[e322 text]
**Scales**
Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.
Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.
Guess: every probability and impact is mine; correct them.
