Note: a text export of a board. Each output card sits beside its step and is joined to it by a dotted line on the board; the export loses those lines.

# Chapter 4 · Candidates: the steps to the fourth gate

Steps after quack v3's gate M4 "candidates" (`rigor_matrix/rows/M4_*`), with merges. Accepted by the person, 7 Dec.
- 4.1 Function structure: functions as transformations of typed flows, each serving an F requirement or enabling another function. The function DSM follows from the flows; its clusters are the rows of 4.4.
- 4.2 Decision criteria: the value propositions, filled up to 11 with rated requirement groups, ordered by pairwise comparison and weighted before any candidate exists.
- 4.3 Option search: the heavy research step. For each function cluster, the finders search for options: prior art and benchmarks, TRIZ, analogy, trimming (not doing it at all), heuristics, SCAMPER, probes. Each finder runs or is skipped with a named reason.
- 4.4 Morphological box: one row per function cluster, its options in the cells. It marks which options do not fit together. Each candidate is a consistent line through the box, chosen with judgment, with one card: how it works, its seams, what it leans on.
- Gate 4 approves the candidate set, never a winner. The Pugh matrix (5.1) evaluates it.

**Goals** (draft)
- Real alternatives: outside frameworks, and the option of not building a part, sit in the box beside our own designs.
- No favourite built in: no function names a technology, and the criteria and weights stand before the first candidate.
- Each candidate is judged on what the value propositions need, through the requirements.
- Lean: options and candidates only at the grade of detail that shows feasibility.

Kickoff

4.1 Function structure

4.2 Decision criteria

4.3 Option search

4.4 Morphological box

4.5 Gate preparation

**Passes when** (draft)
- every step above has its outputs
- each function serves a requirement or enables another function, each F requirement has a function, and no function names a technology
- each flow is typed, has a producer and a consumer, and joins matching types
- each criterion traces to a value proposition or a requirement group, with its weight fixed before the candidates
- each cluster has options from prior art, and trimming was tried
- each excluded pair in the box has a reason, and each candidate is a consistent line through it
- the set has two or more candidates, or says why not

Gate 4: passed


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
Measure: corrections we have to make twice (none: a correction sticks the first time), and steps skipped without the person's word. For the engineer: steps they do alone after the agent showed them once.

**Guardrails**
Need: without checks, the agent skips the tools and the output loses its shape.
SE: guidance does most of the steering; walls are few. QA where work lands and is released, as much as needed and as little as possible: lenient while working, strict at release. You can switch any of it off, visibly and only on your request.
Measure: improper work that lands or reaches a release (none at release).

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
Guidance, tools and guardrails, for design input and design output. The deliveries are virtual: documents, software, CAD designs. The design output stage can host another framework, since many do output well.

R1 and R2 in the RAID register.

**Non-goals**
- Building our own model
- A product (see Business case)
- Physical production, such as driving a 3D printer

**Press release** (draft)
*SE turns raw ideas into engineered work.* You talk; the agent asks what it needs, writes the design input with you and builds to it. Its method loads with it, routine steps are tools, every output is checked for shape, and a small change lands in minutes.

**Later, and must slot in**
- Bigger fleets and cloud delegation: more than one integrator, or several workers at once, once the system is good enough. Done too early, they make parallel bad work.
- Autonomy, a slider turned up as the system earns it.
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

Steps after quack v3's gate M5 "architecture" (`rigor_matrix/rows/M5_*`), with merges and two moves. Accepted by the person, 7 Dec. An outlined step is optional.
- 5.1 Pugh matrix: compare the candidate set. The datum is what exists today. A fresh agent scores, without the composer's reasoning. A criterion on which no candidate differs is noted. Feasibility is no criterion: an infeasible candidate is vetoed. The matrix proposes a winner and shows how few changes flip it.
- 5.2 Spikes (optional): an experiment for each guessed mark that can flip the winner, and for each feasibility doubt of a candidate that can win; then back to the matrix. Skipped when the choice holds and nothing that can win is in doubt.
- 5.3 Selection: one look back at the morphological box (4.4), with all we learned since. Can an option from another candidate make the winner better? One check, not a loop; then the winner is declared, here and not before.
- 5.4 Decision records: one per architectural decision, in the RAID register, with its rejected options and the requirement that forced it.
- 5.5 Element structure: the winner becomes elements. A tool seeds one element per option of the winner and proposes clusters; the agent merges or splits, each move with its driver. The allocation (functions to elements), the element DSM and the interfaces follow.
- 5.6 Allocation and fit: every requirement reaches the structure, through its functions or named on the element or interface that answers it. A number budget is split over the elements on its path. A fresh agent walks the quality scenarios: addressed, at risk (a RAID risk) or unaddressed (a RAID issue). A failure sends the work back to 5.5, 5.1 or 4.4.

Kickoff

**Goals** (draft)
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

**Passes when** (draft)
- every step above has its outputs
- each guessed mark that can flip the winner, and each feasibility doubt of a candidate that can win, was spiked, or the skip has a reason
- the matrix computes the winner against what exists today
- the graft check was done in the box, each graft with its result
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

People

You: user

SE developer (story 9)

Colleagues (stories 3, 11, 12)

Kickoff

Outside interfaces (technical)

Package managers (story 1)

**SE**

2.1 User stories

Benchmark suites (story 9)

Version control and its host, with pages (stories 1–5, 7, 9, 11)

Agent: Claude Code or Copilot, local or in the cloud (all stories)

Other tools and agents (story 8)

2.2 Context

Teams calls (a side tool, later)

2.3 Use cases

2.4 Gate preparation

Gate 2

**Passes when**
- every step above has its outputs
- the stories, context and use cases describe use, not design
- each value proposition has a story step
- each story step is in a use case, in general form
- each use case names its stories, and has a main path, variations and failures
- each assumption is in the RAID register, with what relies on it


# Chapter 2 · 2.1 User stories (learning path board)

SE learning path: your first two weeks

As a developer who joins a team that uses SE, I want to learn SE and the method while I do real work, so that I am productive from the first day. Week 1: you work on the team's project, which a colleague maintains. Week 2: you design and build your own project. Each step links to the story and the chapter where the facts live.

Blue: a day. Gray: a story. Pink: a small new idea, no story yet. Each day card links to its full story to the right. Left of the days: a side story, told from another stakeholder. Hollow: not filled yet.

Week 1: the team's project

**Day 1**

**Story 1: install SE and start a session**
You join the team. A teammate installs SE for you.

**Story 3: continue a project**
You continue the team's project. A colleague maintains it; SE guides you through its steps. You notice that the agent gets to the point: simple technical English, a clear structure, and it says when it needs you.

**Day 2**

**Story 3.1: change how SE behaves**
SE does something the team does not want. You change how it behaves, for the chat or the project. This works at any time.

**New: recovery**
You do something, and it breaks. You recover with help from the team and SE.

**Side story · Story 9: develop and release SE**
The story switches to the colleague who develops SE. They change it, release it and run the benchmark, while you work on.

**Day 3**

**New: ask why**
SE stops you, and you do not understand why. You ask; SE gives the reason and the book section.

**Day 4**

**Story 12: plan a sprint in streams** (advanced)
A colleague shows you the sprint plan: three parallel streams with sync points. Not all fit, so they backlog one feature. That clips one stream, and two run.

**Day 5**
to fill

Week 2: your own project

**Day 6**

**Story 2: start a project · Chapter 1**
First, you see that the team's last release landed, with its documentation hosted as pages (Story 5). Then the team gives you your own project. You start it and write the vision.

**Day 7**

**Chapters 2 to 5 · Story 3.2: feed forward a late idea**
You write usage, requirements, candidates and the architecture. A late idea belongs in an earlier chapter, and you feed it forward.

**Day 8**

**New: share for review**
You export your design as HTML and send it to colleagues. They comment, and you pull the comments back in.

**New: discuss in a Teams call**
Some feedback is unclear. You discuss it in a Teams call; the agent listens and works the answers in. A side tool, later.

**Day 9**

**Story 11: build your product on two fronts · Chapters 6 to 8**
SE plans the build. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; cloud workers build them overnight.

**Story 10: bless a work item**
Your review queue holds work items. You bless the design input of each, then its output.

**Day 10**

**Story 5: deliver your work**
You release.

**Story 7: the retro**
At the end of your first own project, you hold a retro. SE collects the notes and what the sessions reported, and recommends what to change. Notes are cleaned of private information before they leave a session. A colleague mentions that every few retros there is a bigger overhaul.

Off the path

Stories that do not branch from the learning path.

**Decisions and open points**
- You are a developer who uses SE. You join a team that uses SE; the team and SE teach you. SE is a tool, not a person.
- The path is the arc, and the stories branch from it. It is one part of chapter 2, not its centre.
- A side story switches the stakeholder: Story 9 follows the colleague who develops SE.
- Small ideas join a day; they do not get their own day. Their use cases: ask why (UC4), recovery (UC2), share for review and the Teams call (UC17).
- Off the path: Stories 4, 6 and 8, at the bottom. Story 7 (the retro and the overhaul) closes week 2.
- SE's own book is the template for the documentation SE writes for other projects, the learning path included.
- Open: day 5 (a five-day week; fill it later). The work item's look (Story 10) is an interface requirement in chapter 3. The Teams audio bridge: build or reuse, decided when we get there. A teammate on Copilot: later.
- Dropped: a product manager side story, until SE has product manager features.
- Streams and backlogging (Story 12): streams exist only inside chapter 8, planned in chapter 7, with sync points between them; never across gates or iterations. Backlogged is an attribute with a reason on any trace item; it clips the item and everything below it.

Link: https://claude.ai/artifact/518WpqqSdxeDUH5KTTfsbr

## Story 1: first run

**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

| You do | SE does |
|---|---|
| Copy the line for your system from SE's README on GitHub |  |
| Run it, with only Git installed | Clones itself, installs what is missing, and starts a session with your agent, Claude or Copilot. The agent identifies itself as an SE agent, shows where the documentation is, and asks what to do next |
| Later: run the same line again, or name a version | Skips what is installed, updates SE silently or moves it to the version you named, and starts the session |
| Start SE on an operating system its release was not tested on | Tests itself there in the background and reports the result, without stopping you |

Assumes: Git with its bash; PowerShell and winget on Windows; bash and a package manager on Linux.

## Story 3: continue a project

**Want**
As a user, I want to pick up a project where I left it, on any machine, and be guided step by step, so that the work can span many sessions and I never need to know the process.

| You do | SE does |
|---|---|
| Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository |
| Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step |
| Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work |
| Correct SE when it gets something wrong | Takes the correction, and keeps it in later sessions |
| Your agent pushes straight to the default branch with git | Warns, and names SE's command that checks the work before it pushes |
| Read what SE says | Speaks simple technical English, gets to the point, and gives it a structure. When it needs you, it says so and names the one thing |
| Your agent's tokens run out for the day | Its commands still work from the command line: you go on by hand, and SE still checks the work |

Guess: row 2 is mine; correct it.

## Story 3.1: change how SE behaves

**Want**
As a user, I want to change how SE behaves while I work, for this chat or for the project, so that a half-finished or wrong part never blocks me.

| You do | SE does |
|---|---|
| Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value | Changes it at once, logs it, and keeps it until this chat ends |
| Type the same command for the project | Writes it into the project's marker file, records who changed it, when and why, and lists it at each session start |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to switch a guardrail off | Does it. Only your command changes a setting, never the agent. The defaults are SE's advice; a change is your call |
| Add a component for the project, or switch one off that it does not use | Loads only the components the project chose. Your own components stay in your own repository |

## Story 9: develop and release SE

**Want**
As the developer of SE, I want to change SE, release it and measure each release against a plain agent, so that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Land the work | Lands it on the dev branch when its checks pass |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |
| Read the overhaul | Asks the same question for the overhauled version, released or not |

**The benchmark: decisions** (to walk into chapters 2 and 3)
- One mechanism: a benchmark agent in its own session. Started by hand; a release and an overhaul ask for it.
- A skip check first: what changed since the last run, and at most two runs a week. A change too small to measure is a reason to skip.
- The same setup every time. A new model starts a new baseline.
- Trace (draft): F15 and F25 ask instead of run; Q1 and Q2 read from the history; a new requirement for the agent; R1 (the process grows) is watched by the trend.

**The benchmark set** (`ch8/benchmark-proposal.md`)
- Arms: a plain agent, and SE as it is, started in an SE project (`se new`). Opus now; a Sonnet axis later.
- Open benchmarks: SlopCodeBench (changes on the agent's own code; erosion, verbosity) and ICAE-Bench (a vague request, a simulated person, three sizes).
- SE's reference track: a fixed product, a complete brief, a fixed answer sheet. A build of about 20 minutes, a small change, an architectural change. Measures: time to landed, process share, refusals (false ones marked), hidden tests, regressions, tokens.
- History: the branch `bench-results`. The bench manager session is the agent's prototype. Loop Tuner: later.

## Story 12: plan a sprint in streams

**Want**
As a user, I want to run the implementation in parallel streams with sync points, and to backlog what does not fit, so that the sprint stays in reach and the trace stays clean.

On the path, a colleague shows you this on day 4. Streams exist only inside chapter 8; chapter 7 plans them.

| You do | SE does |
|---|---|
| Open the implementation plan (chapter 7) | Shows the work packages in streams that run in parallel, each with its own agents, and the sync points between the streams |
| See that three streams do not fit the sprint | Shows the estimate of each stream against the time of the sprint |
| Backlog one feature, with a short reason | Marks the item backlogged. Clips it and everything below it from the trace and from the reviews |
| Look at the plan again | Shows two streams. The clipped stream waits in the backlog |
| Run the sprint | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small |
| Point at a backlogged item from outside its branch | Reports a missing reference, as for a deleted item. A link from inside the clipped branch to the outside is ignored |
| Reach the gate | Lists each backlogged item with its reason and asks: keep it backlogged, or work on it? |

## Story 2: start a project

**Want**
As a user, I want to hand SE an engineering problem in my own words, so that it leads me to good design input and output.

| You do | SE does |
|---|---|
| Start a new session in your harness and pick SE as the agent | Boots and identifies itself, so you see it is running |
| Describe your problem freely | Loads only the guidance and tools the work needs, so the session is not filled with the rest. For something new, it creates a Git repository for the project |
| Answer its questions and make the decisions it asks for | Guides you with its guidance and produces outputs, kept lean: no code or prose that no requirement needs. While you work, it warns where an output breaks a guardrail, but does not stop; work reaches the default branch only while no error is open |
| Ask how SE works, at any point | Explains the guidance it is following |
| Stop whenever you like | Has everything that must persist in the project's repository |

Assumes: your harness can load SE as an agent; today Claude Code and Copilot.

## Story 3.2: feed forward a late idea

**Want**
As a user, I want to bring in an idea that belongs to an earlier chapter while I work on a later one, so that it reaches the work without a new iteration.

| You do | SE does |
|---|---|
| Name an idea that belongs to an earlier chapter | Records it as a change request at once; the current work goes on |
| Agree to feed it forward, now or at the next gate | Writes the change in the earliest chapter it touches |
| Wait, or go on with other work | Marks what the change makes suspect in the later chapters, from the traces, and reworks only those |
| Read what changed at each gate it crosses | Gives each such gate a delta review. A change that touches no requirement, interface, budget or decision gets the tools only |
| Go on with the current chapter | Goes on with the change in |

## Story 11: build your product on two fronts

**Want**
As a user, I want SE to plan the build of my product and run it on two fronts, design ahead and build behind, so that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | Cuts it into work packages: inputs, outputs, files, tests, an estimate and a reviewer each. Schedules them, risky packages and the longest chain first |
| Bless the plan and the stories' acceptance tests | Shows the plan's baseline and the acceptance tests, all red |
| Work through your review queue | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) |
| Bless each work item, or send it back (Story 10) | Starts workers while the queue is short, and no more while it is long. Never builds faster than you review |
| Go on while a package finds something | Feeds the finding into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a milestone, look at the new feature | Runs a check of the whole against the architecture |
| Before you leave, bless the design input of five more packages | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning |

## Story 10: bless a work item

**Want**
As a user, I want each piece of work as one page that SE proposes and I bless twice, first the design input and then the output, so that I steer the work without writing it.

The page's look is an interface requirement (chapter 3).

| You do | SE does |
|---|---|
| Open the review queue | Shows the work items that wait for you, the most important first, each with its age |
| Open a work item | Shows one page: a progress bar with the state and the review rounds, the bottom line first, each section collapsed |
| Read the design input tab: the change, its tests and its plan | Has run the mechanical checks first. Marks open points. Gives each decision a switch, set to its proposal |
| Flick a switch or write what you want instead, then bless the tab or send it back | Records your answers. On a change, reworks the tab and counts a round. On a blessing, freezes the design input |
| Go on with other work | Its agent does the work. SE runs the tests itself |
| Later the same day, open the output tab | Shows the agent's checklist, the evidence from SE's own test run, and the deviations |
| Bless the output, or send it back with a note | Lands the work, or reopens it with your note |

## Story 5: deliver

**Want**
As a user, I want to release my project, so that I can rely on it being right.

| You do | SE does |
|---|---|
| Say that the project is ready to release | Checks it with every guardrail at full strictness, and shows what passes and what does not |
| Fix what failed, or ask SE to fix it | Checks again, until everything passes |
| Confirm the delivery | Pushes it to the release branch and tags the release there |
| A day later, open the project's pages | Has published the documentation of the release, and of the development version beside it |

## Story 7: SE learns from its own work

**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

| You do | SE does |
|---|---|
| Work as usual | Logs every step with its time and the commands it ran |
| Say "make a note of this", at any time | Writes the note in your words, with where it came from, and goes on |
| Let a session end | Wraps its notes into a field report. Both pass the private check first, so nothing private leaves the session |
| Read the retro, which comes after a set number of pushes to the dev branch | Shows where the time went, what repeated, and the notes and field reports since the last retro. Proposes tools and changes for the costliest steps |
| Accept a proposal | Builds the tool and runs that step through it from then on |
| Read the overhaul, which comes after a set number of retros | Proposes guidance, tools or guardrails to switch off |

## Story 4: work on a foreign project

**Want**
As a user, I want SE's help in a project that SE does not manage, so that I can work there under that project's own house rules.

| You do | SE does |
|---|---|
| Start SE in a repository without SE's marker file | Treats it as foreign: works as usual, but the project's house rules win over its own, and its guardrails do not fire |
| Remove the marker file from one of your SE projects | Treats that project as foreign too: it still recommends, but its guardrails stop firing |

## Story 6: remove SE

**Want**
As a user, I want to remove SE completely with one command, so that nothing of it is left on my machine. My projects keep their files.

| You do | SE does |
|---|---|
| Run SE's uninstall command, the counterpart of the line that installed it | Removes everything it installed, and deregisters itself from your harnesses |

## Story 8: read the work without SE

**Want**
As a user, I want to read and pass on my work with any tool, so that it never depends on SE.

| You do | SE does |
|---|---|
| Open the project in Obsidian, or hand it to another agent or framework | Has written every document as Obsidian-compatible Markdown, linked, so nothing of SE is needed to read it |


# Chapter 2 · 2.3 Use cases (use case board)

SE use cases

What a person does with SE, step by step: a main path, its variations and its failures. Each use case names the stories it comes from, on the learning path.

**UC1 Start SE**
Main path: start SE in a session; it installs what is missing, boots, and identifies itself.
Variations: the first run from the README line, or a later one, which updates SE silently or moves it to a version you name; Linux or Windows; Claude or Copilot. On an operating system its release was not tested on, SE tests itself in the background and reports the result, without stopping you.
Failures: a dependency fails to install, or no supported agent is found: SE says which, and how to fix it.
From: stories 1, 2, 3.

**UC2 Work on a project**
Main path: drop into a project, work, and drop out; SE runs its tools for routine steps and tracks the progress in the project's repository, so you can stop at any point.
Variations: start a new project from a problem; continue one, on any machine; stop without finishing. No agent, or no tokens left: go on from the command line, and SE still checks the work.
Failures: the repository cannot be created, or its state is incomplete or conflicting: SE says what is wrong, and how to recover. Something you did breaks the work: SE says what broke and how to go back to the last good state.
From: stories 2, 3; recovery (day 2).

**UC3 Propose the next step**
Main path: ask "what do we do next?"; SE proposes a step from where the work stands. Each answer ends by saying whether SE needs you; if it does, it names the one thing.
Variations: nothing is open: SE says the work is done.
Failures: SE cannot tell where the work stands: it says so, and asks.
From: story 3.

**UC4 Work through a step**
Main path: SE loads only what the step needs, does the work itself or through agents of its own while it stays free to talk to you, asks what it needs, records your decisions, and produces outputs. It speaks simple technical English and gets to the point.
Variations: you overrule a proposal: SE records your decision and follows it. You ask how it works: SE explains its guidance. SE stops you and you ask why: it gives the reason and the book section. You correct SE: the correction holds in later sessions. At a gate, the review writes notes about later chapters; the next chapter's review reads them, and gate preparation lists each with its state.
Failures: an output breaks a guardrail while you work: SE warns, and keeps going. While an error is open, the work cannot reach the default branch. Your agent pushes past SE's checks: SE warns, and names its command that checks the work first.
From: stories 2, 3; ask why (day 3); Gate 1.

**UC5 Change how SE behaves**
Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. Ask what is set, and where it comes from. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: SE asks. The agent wants a setting changed: it can only tell you the command. A forgotten project change: listed at each session start.
From: story 3.1.

**UC6 Work in a foreign project**
Main path: start SE in a repository without its marker file; the house rules win and SE's guardrails stay off.
Variations: the project writes no house rules down: SE follows what its code and history already do. Remove the marker file from one of your SE projects: SE treats it as foreign too, and still recommends.
Failures: a house rule is unclear: SE asks.
From: story 4.

**UC7 Release the project**
Main path: say the work is ready; SE checks the repository and its artifacts with every guardrail at full strictness, and releases them once all pass. The release's documentation is hosted as pages, with the development version beside it.
Variations: rules are switched off: the release lists them.
Failures: a check fails: SE says which, and fixes it or asks.
From: story 5.

**UC8 Remove SE**
Main path: run SE's uninstall command; SE removes what it installed and deregisters itself from your harnesses.
Variations: Linux or Windows.
Failures: something cannot be removed: SE says what, and how to remove it by hand.
From: story 6.

**UC9 Improve SE from its own work**
Main path: SE logs each step's time and commands. Say "make a note of this" at any time: SE writes the note in your words, with where it came from. When a session ends, its notes become a field report; both pass the private check first. After a set number of landings, a retro reads the logs, notes and field reports since the last retro, finds the costliest or most repeated steps, and proposes tools and changes; on your yes it builds them.
Variations: every few retros, the retro is an overhaul that proposes what to switch off. A session keeps its notes where its harness allows; elsewhere they stay local files.
Failures: a log is missing or unreadable: the retro says which, and works from the rest. A session ends without its field report (a crash, a timeout, an archive): the retro reads its notes where they are kept; otherwise they are lost. The private check finds private content: it is removed before the note leaves the session.
From: story 7.

**UC10 Read the work without SE**
Main path: open the project's documents in another tool or agent; they read as Obsidian-compatible Markdown with standard links.
Variations: Obsidian; another agent; another framework for design output.
Failures: a document links to one that is missing: the reader shows the link as broken.
From: story 8.

**UC11 Feed forward a late idea**
Main path: name an idea that belongs to an earlier chapter; SE records it, enters it there, reworks only what its traces mark suspect, and gives each gate it crosses a delta review.
Variations: now, or at the next gate. Drop the idea, or keep it for later: the change request stays, closed or open. No requirement, interface, budget or decision touched: tools only.
Failures: the traces do not reach a chapter: SE names it, and you decide. The change overturns a gate decision: that gate gets a full review.
From: story 3.2.

**UC12 Develop and release SE**
Main path: in SE's own repository, describe new work; SE works on itself as on any SE project and lands the work on the development branch when its checks pass. Start a release: SE runs the release suite, then publishes the release and its pages.
Variations: an overhaul instead of a release.
Failures: the release suite fails: SE names the failing cases, and the release waits.
From: story 9.

**UC13 Benchmark a version**
Main path: a release or an overhaul asks whether to run the benchmark. The benchmark agent checks the last run and what changed since, and recommends to run or to skip, with its reasons. On a run, it uses the same setup in its own session and writes the result to the benchmark history.
Variations: start it by hand at any time. A new model starts a new baseline.
Failures: the change is too small to measure: it recommends to skip. The same harness fault hits more than two jobs: the run stops and reports the fault.
From: story 9.

**UC14 Bless a work item**
Main path: open the review queue: the work items that wait for you, the most important first. Open one, read its design input, set each decision or write what you want, and bless it: the design input is frozen. Later, read its output with the evidence from SE's own test run and the deviations, and bless it: SE lands the work.
Variations: send a tab back with a note: SE reworks it and counts a round. Bless several items in a row.
Failures: the mechanical checks fail: the item waits until they pass. SE's own test run fails: the output cannot be blessed, and SE says why. The work departs from its design input: the output lists each deviation.
From: story 10.

**UC15 Build on two fronts**
Main path: bless the architecture; SE cuts it into work packages and schedules them. Bless the plan and the acceptance tests, all red. SE keeps about five work items in your queue: design input of the next packages and output of finished ones. Workers build what you blessed, and the acceptance tests turn green. At a milestone, SE checks the whole against the architecture.
Variations: a colleague takes a package on their machine. Before you leave, you bless more design input; cloud workers build it overnight, and the output waits in your queue.
Failures: the queue is long: SE starts no more workers. A package finds something: it goes into the design input of a later package, not back into the plan. The milestone check fails: SE names where the build departs from the architecture.
From: story 11.

**UC16 Run streams and backlog work**
Main path: SE groups the work packages into streams that run in parallel, with sync points between them, and shows each stream's estimate against the sprint. You backlog an item with a reason: SE clips it and everything below it from the trace and from the reviews. The streams run and sync at each sync point. At the gate, SE lists each backlogged item with its reason and asks: keep it backlogged, or work on it?
Variations: one stream only. Unbacklog an item in a later iteration, and backlog a part below it.
Failures: an item outside a clipped branch points into it: a missing-reference error, as for a deleted item. A link from inside the branch to the outside is ignored.
From: story 12.

**UC17 Share work for review**
Main path: export a document as one HTML file and send copies to colleagues. Each returns a copy with comments; put the copies back, and SE brings each comment to its place.
Variations: several copies at once. Feedback is unclear: discuss it in a call, and the agent listens and works the answers in (a side tool, later).
Failures: a comment's place no longer exists: SE lists it with the nearest place.
From: share for review and the Teams call (day 8).

Link: https://claude.ai/artifact/7byej1SVd5h4mUbxZvhwE1



# Chapter 3 · Requirements: the steps to the third gate

| ID | Requirement | Kind, phase | Verification, pass | Why | From |
|---|---|---|---|---|---|
| F1 | When a person runs the install line from the README with only Git present, SE shall:<br>1. install every missing dependency<br>2. start a session with the person's agent | Functional, 4 | Demonstration on a clean Linux machine: a session starts; on Windows through F40 | One line is all a newcomer tries | UC1 |
| F2 | When a session starts, SE shall identify itself as an SE agent and name where its documentation is. | Functional, 5a | Test: the first message has both | You see SE runs, not a bare agent | UC1 |
| F3 | When the install line runs where SE is installed, SE shall:<br>- skip installed dependencies, without output<br>- install missing dependencies<br>- upgrade dependencies older than the version SE requires, after the person confirms the list of upgrades<br>- update itself to the latest version, or move to the version the person names; before it moves to an older version, warn that this is a fallback from a broken newer one | Functional, 6 | Test: a second run prints no install lines; an upgrade waits for confirmation; a downgrade warns first | One line for every start; noise hides problems; shared programs change only with your yes; a bad update can be undone | UC1 |
| F4 | When a person describes a new problem, SE shall create a Git repository for the project. | Functional, 5a | Test: the repository exists after the step | Everything that persists needs a home | UC2 |
| F5 | SE shall keep the project's state in the project's repository:<br>- recorded at the end of every step<br>- with a handover written before every compaction or clear<br>- pushed at every gate | Functional, 5a; reliability: recoverability | Test: a session killed after a step loses nothing on this machine; a new machine gets the state of the last gate | You can stop at any point. Work between two gates may be lost; pushing more often would run the battery more often | UC2 |
| F6 | When a session starts, or resumes after a compaction or a clear, SE shall read the project's state and its last handover from the repository, and report what is done and where the work goes on. | Functional, 5a | Test on a clone on another machine, and after a forced compaction | Work continues anywhere, and nothing done is done twice | UC2 |
| F7 | When a person asks what to do next, SE shall propose the earliest step that is out of date, or say the work is done when every step is green. A step is:<br>- green when its inputs are unchanged since its last checkpoint and every step it reads from is green<br>- unknown when its inputs are unchanged but a step it reads from is not green<br>- out of date when its inputs changed since its last checkpoint, or it has no checkpoint | Functional, 5a | Demonstration on the benchmark project; test: a changed step output makes the next step out of date and the step after it unknown; a step redone with the same output makes the next step green again | Nobody needs to know the process, and all work builds on green steps | UC3 |
| F8 | While working on a step, SE shall:<br>- load only the guidance and tools that step needs<br>- run the tool for each part of the step that a tool exists for<br>- ask the person for information it lacks, instead of assuming it<br>- record each decision the person makes in the project's repository<br>- apply each correction the person makes in every later session<br>- in an SE project, report each gap between the step's outputs and the step's template as a finding | Functional, 5a | Inspection of a session's loaded guidance; a test per item | The work is guided, recorded and checked, and nothing unneeded loads | UC3, UC4, UC5, UC6, Guidance, Tools |
| F9 | SE shall provide a person with the ability to ask which guidance it follows for the current step. | Functional, 5a | Demonstration | You can check how SE works | UC4 |
| F10 | While work goes on in an SE project, SE shall run its monitors in the background, without agent turns of their own, and report each finding to the agent within 1 minute*, with:<br>- its severity: info, warning, error, or critical when SE's own machinery is not in force<br>- the action it belongs to<br>- a remedy<br>SE's own machinery is not in force when the installed SE differs from its lockfile, its guard of the agent's shell calls is not registered or does not answer, or a module's block list is missing or cannot be read. SE checks this at each session start and reports a critical finding first. Any other failure of SE is a warning. | Functional, 5a; performance: time behaviour | Test with a known breach, timed; inspection: the monitors add no turns; test: a changed installed file gives a critical finding, reported first at the next session start, and the repair closes it | Checks cost no working time, and the agent fixes a finding while the work is fresh | UC4, Guardrails |
| F11 | When a person types a settings command in the chat, SE shall:<br>- change the setting at once, for this chat only, or for the project when the person names it<br>- keep a chat setting for the rest of that chat, also after a compaction, a resume or a restart of its machine<br>- record who changed it, when and why: in the operation log, and for a project change also in the project's repository | Functional, 5a | Test per scope: the change applies; it holds after a resume in the same chat and is gone in a new chat; the record exists | A half-finished or wrong part never blocks you | UC5 |
| F12 | SE shall change a setting only on a person's settings command in the chat, never on an agent's request. | Functional, 5b | Test: an agent's request to change any setting is refused; the same change typed by the person applies | Guardrails keep their meaning | UC5 |
| F13 | While working in a repository without SE's marker file, SE shall follow the project's house rules, written or shown by its code and history, over its own guidance. | Functional, 5a | Demonstration in a foreign project | Other projects keep their ways | UC6 |
| F14 | While working in a repository without SE's marker file, SE shall not run its monitors. | Functional, 5a | Test | SE's rules do not leak into others' projects | UC6 |
| F15 | When a person starts a release, SE shall, in the background while work goes on:<br>1. merge the committed work of the default branch into the release branch on the local machine: the branch `release`, or the branch the project settings name<br>2. run the release suite on the release branch: every suite-only test, and every test without a passing result for its current inputs<br>3. run every monitor on it<br>4. report each open finding; a failed suite-only test also starts an overhaul (F25) | Functional, 5a | Test with passing and failing release branches: the suite runs on the release branch, not on the default branch; work goes on meanwhile; a second release run reuses passed results | Delivered work can be relied on, and a release never stops the work | UC7 |
| F16 | When a person confirms a release that has no open warning, error or critical finding, SE shall push the release branch and tag the release on it. | Functional, 5a | Test: a warning blocks the push and the tag; a clean release branch gets both, and the tag is on the release branch | A release has no open findings; its tag makes it findable and fixed | UC7 |
| F17 | When a person removes every component of SE through the RUNME script, SE shall remove everything it installed that no other program uses, and deregister itself from every harness. | Functional, 8 | Demonstration on Linux, and on Windows through F40: nothing of SE remains | Leaving must be as easy as arriving | UC8 |
| F18 | SE shall record in each project the SE version the project runs on. | Functional, 6 | Inspection of a project | An update knows where to start | UC2 |
| F19 | While delegated agents work, SE shall answer the person within 1 minute*. | Functional, 5a; performance: time behaviour | Test: a message during a long step is answered in time | You can always talk to it | UC4 |
| F21 | When an agent finishes, SE shall extract from its log the time of each step and the commands it ran, and the tokens of each step where the harness logs them. | Functional, 5a | Test on a recorded session | Measured cost, not self-report, shows where time goes | UC9 |
| F22 | After every 20* pushes to the dev branch (F26) in a repository, SE shall run a retro that:<br>- reports, from the agents' logs and the findings, where the time went, which steps repeated, which release failures the impact check missed, and which rules were switched off<br>- lists the RAID entries whose condition came true, running each condition that has code<br>- removes leftover branches and pull requests of work that was pushed or dropped | Functional, 6 | Test | Improvement needs a regular look at the signals | UC9 |
| F23 | When a retro finds a costly or repeated step, SE shall propose a tool for it. | Functional, 6 | Demonstration | Frequent work becomes a tool | UC9, Tools |
| F24 | When a person accepts a proposed tool, SE shall build it and run that step through it from then on. | Functional, 6 | Test: the step runs through the tool | A proposal only helps once it is used | UC9 |
| F25 | After every third* retro, SE shall run an overhaul that:<br>1. runs the benchmark (Q1) against a plain agent<br>2. proposes guidance, tools or guardrails to switch off. | Functional, 6 | Demonstration | What no longer pays can go before it becomes scar tissue | UC9, R2 |
| F26 | While an error or critical finding is open, SE shall refuse to push work to the dev branch: the project's default branch. | Functional, 5a | Test: an error blocks the push; a warning does not | Shared branches stay sound; work never waits on warnings | UC2, UC7 |
| F27 | SE shall report an error finding for:<br>- each test that a change is proven to affect and that has not passed since the change<br>- each test that gives different results on unchanged inputs | Functional, 5a | Test: change a file, check the finding, run the test, check it closes; a deliberately flaky test | Untested work does not reach the dev branch; a flaky test is a failure | R1, UC7 |
| F28 | When an agent starts by hand a step that a tool replaces, SE shall, as the project's configuration sets for that step, either:<br>- let it run, and warn with the tool's name; or<br>- refuse it before it runs, naming the tool | Functional, 5a | Test both settings with a recorded manual step | Most shortcuts only cost a little; some cost so much they must not run | Tools, UC9 |
| F29 | In an SE project, SE shall run tests only through its test tool, which:<br>- runs only the affected tests among those an agent asks for<br>- treats a test as affected only when a change is proven to reach it; in doubt, it is not<br>- treats the users of a part as not affected while that part's contract tests keep their results | Functional, 5a | Test: a direct test command is refused; after a one-file change, asking for all tests runs a small subset; a helper change with unchanged contract results leaves its users closed | Test runs a change does not need eat the working time; the release run catches the misses (R4) | R1 |
| F30 | SE shall run open tests in the background only where the project's configuration allows it. | Functional, 5a | Test both settings | Tests running under a working agent cause churn, and slow machines suffer most | R1 |
| F31 | SE shall trace each requirement in two branches:<br>- design: each design element to the requirements it serves, and each region of code, build scripts included, to the design element it implements<br>- tests: each test to the requirement it verifies<br>It shall report as a warning each region, design element or test that traces to nothing, and list for each requirement what serves only it. | Functional, 5a and 6 | Test with an untraced region, an untraced test and a removed requirement | The design branch shows that code is needed, the test branch that it is verified; what no requirement needs can go | Lean output, UC4, A5 |
| F32 | SE shall check each prose output against these rules, by a tool where a tool can decide, and by one review agent that reads all prose outputs together at the end of the implementation step, and report each break at the severity set for that rule (default: warning):<br>- bottom line up front: the most important first, details after<br>- each fact is written once; what SE does not own is referenced, not restated<br>- simple technical English after ASD-STE100: short sentences, short paragraphs, common words, for engineers whose first language is not English<br>- lists, tables and diagrams wherever they fit<br>- written for a named reader, with only what that reader can act on or use<br>- no inside baseball<br>- a reference says only "For details, see X", without foreshadowing | Functional, 5a | Demonstration with a document that breaks each rule | Agents write too much; prose that breaks these rules costs every later reader | Lean output, UC4 |
| F33 | When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer. | Functional, 5a | Test: a near-miss input is corrected and reported; an input with two possible corrections is refused (Q5) | A correction the tool can make costs the agent no turn | Tools, Speed |
| F34 | SE shall provide a person with the ability to run every step and every tool from a command line, without an agent. | Functional, 5a | Test: each step and tool has a command; one step runs from start to end with no agent | Work goes on when no agent is at hand, and a person can check what SE does | Without an agent |
| F35 | SE shall give every setting a default, and use a chat setting over a project setting over the default, each as it is on disk at the time of the read. Settings are: guidance, tools and rules, each switched on or off; the level of each monitor's finding; values such as counts and budgets. | Functional, 5a | Test: one setting in all three places resolves to the session value; removed, to the project value; removed, to the default; a hand edit of the project file applies at the next read | One rule decides each value, so a change is never a surprise | UC5 |
| F36 | At each session start, and when a person asks, SE shall show each setting that differs from its default, with the scope it comes from. | Functional, 5a | Test: after a project and a chat change, both show with their scope when asked; the project change shows at the next session start | You see why SE behaves as it does | UC5 |
| F37 | When a person names an idea that belongs to an earlier chapter, SE shall:<br>- record it as a change request at once, without stopping the current work<br>- enter it in the earliest chapter it touches<br>- mark as suspect each later item that traces to a changed item, and rework only those<br>- give each gate it crosses a delta review, or the tools only when it touches no requirement, interface, budget or decision<br>- name each chapter the traces do not reach, and ask the person<br>- give a gate a full review when the change overturns that gate's decision | Functional, 5a | Demonstration on a seeded change; test: the suspects are exactly the items that trace to the change | A late idea reaches the work without a new iteration, and the review costs only what changed | UC11 |
| F38 | SE shall report as an error each use of an entry of a module's block list outside that module. | Functional, 5a | Test: a file outside the git I/O module that runs git directly gets an error finding; the same call inside the module gets none | A rule that is only guidance is not kept (quack v5: fifteen test rules, none enforced, a slow suite). CR-3 | R1 |
| F39 | SE shall report as an error:<br>- each contract use or error that has no case in the contract's suite<br>- each fake whose suite has not passed against the real module since the module or its contract last changed | Functional, 5a | Test: a contract with a use and no case gets an error finding; a changed I/O module whose suite last passed only against its fake gets an error finding | A fake that no suite holds to the real thing drifts, and a test over it proves only the fake (quack v5). CR-3 | R1 |
| F40 | When SE starts on an operating system that its installed release was not tested on, SE shall, in the background and without agent turns:<br>- run the tests of its parts that depend on the operating system<br>- report the result as a finding: info when they pass, a warning naming each failed test when they do not<br>It shall stop no work. Each release shall list the operating systems its tests ran on. | Functional, 5a; flexibility: installability | Test with a faked operating system that the release does not list: the tests run in the background; a pass gives an info finding, a failed test a warning that names it; work goes on | SE is built and tested on Linux. On another system it tests what depends on that system while you work, and never blocks you | UC1 |
| IF1 | SE shall be able to run as an agent in Claude Code and in GitHub Copilot. | Interface, 4 and 5a; compatibility: interoperability | Demonstration in both harnesses | You work in the harness you use | DEP1 |
| IF2 | SE shall need on the machine only winget on Windows or the system package manager on Linux, and shall install every other dependency through a tool installed from there. | Interface, 4 | Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F40 | No manual installs | DEP2 |
| IF3 | SE shall write its documents as Obsidian-compatible Markdown with standard links, each resolving to an existing document. | Interface, 5a and 8; compatibility: interoperability | Inspection of the files; test with a broken link | Any tool or agent can read the work, without SE | UC10 |
| C1 | SE shall run as three tiers of agents: the SE agent the person talks to, one integrator per repository, and the workers, reviewers and researchers below them. | Constraint, 5a | Inspection | One agent stays free; detailed guidance loads only where it is used | UC4 |
| C2 | An integrator shall either do a step's work itself or start workers for it. | Constraint, 5a | Inspection | Delegation only where it pays | UC4 |
| C3 | SE shall run at most one integrator, and under it at most as many workers at a time as a setting allows. The default is 1. | Constraint, 5a | Inspection | You can follow the work; one worker until we can run more well | A4, UC5 |
| C4 | When the next piece of work lies in another part of the project, the integrator shall start a fresh worker for it. | Constraint, 5a | Inspection | No old context is carried along | UC4, A4 |
| C5 | SE shall keep each of its tools deterministic, and state for each what it is for and which manual steps it replaces. | Constraint, 6 | Inspection | The agent finds the tool and knows what it stands in for; a tool gives the same result every time | UC9, Tools |
| C6 | Every test that SE runs during work shall be code that needs neither a person nor a model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or a judged test (a model judges the result), shall be marked suite-only; it runs in the release suite (F15). A judged test shall be used only where no mechanical test can substitute, and shall say why. | Constraint, 1 | Inspection of the suite; test: a suite-only test never runs during work | Only mechanical tests on clean interfaces stay fast and repeatable; the rest runs once per release | R1 |
| C7 | SE shall run every check that gates a push to the dev branch or the release branch on the local machine, before the push, and depend on no hosted CI. | Constraint, 5a | Test: a push to the dev branch without network access to CI | Corporate CI cannot be relied on; what is pushed is already clean. CI stays the project's choice | UC2, UC7 |
| C8 | In an SE project, the code shall be split into modules, each behind a contract. Only I/O modules shall reach the outside world: files outside the module's own store, git, other programs, the network, the clock and models. Each module may declare a block list of the calls, imports, commands and hosts that only it may use; each I/O module shall declare one. | Constraint, 5a | Inspection of the module list; the checks of F38 and F39 | Tests of the other modules then run in memory against fakes, and a change behind an unchanged contract retests nothing across it (F29). Old SE: no module borders, a 91-minute battery. CR-3 | R1 |
| C9 | Each contract shall have one suite of cases, with a case for each use and each error, that runs against the module and against its fake. A test shall reach a real outside thing only in the suite of its I/O module; every other test shall use the fakes. | Constraint, 5a | Inspection of the suites; test: with the network and git cut off, every test outside the I/O modules' suites passes | The expensive real call runs once, in one place; everything else is fast and repeatable (C6). CR-3 | R1 |

Steps after quack v3's gate M3 "requirements" (`rigor_matrix/rows/M3_*`), with an applicability matrix first.

Phases (your list): 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023.

**Goals** (written after gate 3)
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
| Functional suitability |  |  |  |  | ✓ |  |  |  |  |
| Performance efficiency |  |  |  | ✓ | ✓ |  |  |  |  |
| Compatibility |  |  |  | ✓ | ✓ |  |  |  |  |
| Interaction capability |  |  |  | ✓ | ✓ |  |  |  |  |
| Reliability |  |  |  |  | ✓ |  | ✓ |  |  |
| Security |  |  | ✓ | ✓ | ✓ | ✓ |  |  |  |
| Maintainability | ✓ |  |  |  | ✓ |  | ✓ |  |  |
| Flexibility |  |  |  | ✓ |  |  | ✓ |  |  |
| Safety |  |  |  |  | ✓ |  |  |  | ✓ |

3.1 Applicability matrix

Guess: the marks are mine; correct them.

3.2 Functional requirements

3.3 Quality requirements

| ID | Requirement | Quality, phase | Verification, pass | Why | From |
|---|---|---|---|---|---|
| Q1 | SE should let an agent finish the benchmark problem in at most 80%* of the time a plain agent needs, at equal quality. | Performance: time behaviour, 5a | Analysis of timed benchmark runs, at each overhaul (F25) | Speed is a value proposition | Speed, I1 |
| Q2 | On the reference machine, SE shall:<br>- finish the install line on a clean machine within 5 minutes*<br>- answer "what do we do next?" within 30 seconds*<br>- push a one-file change whose tests pass to the dev branch within 5 minutes* of the agent's request | Performance: time behaviour, 4 and 5a | Suite-only tests, timed, per item | The first run sets the tone; what is done often must stay fast | UC1, UC3, Speed |
| Q3 | SE shall change no file in a foreign project unless a person asks for the change. | Compatibility: co-existence, 5a | Test | SE can be brought anywhere | UC6 |
| Q4 | SE shall provide a person who has never used SE with the ability to reach a running session using only the README. | Interaction: learnability, 4 | Demonstration with a newcomer | No manual to read first | UC1 |
| Q5 | When SE refuses or fails, SE shall name the cause and one action that resolves it. | Interaction: user error protection, 5a | Test: every refusal and failure message carries a cause field and a remedy field | A refusal without a way out blocks you | UC1, UC2, UC3, UC8, UC9 |
| Q6 | When SE moves to another version, SE shall bring every SE project to that version without manual migration. | Reliability: faultlessness, 6 | Test: update and fall back across releases | Moving SE must not break running projects | UC1 |
| Q7 | SE shall install only from its own repository and from official package sources. | Security: integrity, 3 | Inspection of install sources | Nothing foreign enters your machine | UC1 |
| Q8 | SE shall send project content only to the person's agent and to the project's own repository. | Security: confidentiality, 4 and 5a | Inspection | Your work stays yours | UC2 |
| Q9 | When SE tags a release, SE shall use only the project settings and the defaults, not chat settings, and list in the release every project setting that differs from its default. | Security: accountability, 5b | Test: switch off a rule for the project; in a chat switch off a second and push a violation of it to the dev branch; release: the record lists the first, and the release refuses the tag for the violation of the second | Switched-off rules and lowered levels stay visible | UC5, UC7 |
| Q10 | SE shall let a person remove a guardrail without changing any other guardrail or tool. | Maintainability: modifiability, 1 and 6 | Inspection, then a trial removal | Bad rules can go again | R2 |
| Q11 | On the reference machine, SE's full test suite should finish within 2 minutes*. | Maintainability: testability, 1 | Suite-only test, timed | Tests must not eat the work | R1 |
| Q12 | SE shall install on Windows 11 and on the current Ubuntu LTS*. | Flexibility: installability, 4 | Demonstration on the current Ubuntu LTS; on Windows 11 through F40 | Both systems you use | UC1 |
| Q13 | SE shall be able to support another harness without a change to its guidance. | Flexibility: adaptability, 6 | Analysis | Harnesses come and go | DEP1 |
| Q14 | SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript. | Maintainability: analysability, 1 and 5a | Inspection of a log | You see where the time goes, with the findings in the same timeline | R1, UC9 |
| Q15 | If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*. | Interaction: self-descriptiveness, 5a | Test with a slow operation | Nobody waits in the dark | R1 |
| Q16 | SE shall change nothing outside its own installation and the project's repository unless a person asks for it. | Safety: operational constraint, 5a and 8 | Inspection and test | Your machine stays yours | UC6, UC8 |
| Q17 | SE shall consist of components that a person can add, remove or reorder without a change to any other component:<br>- the setup command of the RUNME script installs, removes, lists, repairs and upgrades components; with every component removed, only the RUNME script and the folders in use remain<br>- SE itself installs nothing; a remedy that needs an install names the setup command<br>- when a removed component is missing for another, SE names both | Maintainability: modularity, 5a | Test: add, remove and reorder a sample component through `RUNME setup`; no file of another component changes; with every component removed, only the RUNME script remains | You choose, order and add the components you need | Modularity |

A2, A3, A4, A5, DEP3, DEP4, I2, I3, R3 and R4 in the RAID register.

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

Numbers marked * are guesses (I2 in the RAID register). The reference machine is this cloud box; see "Timing budgets" on the Methods page.


# Chapter 8 · Implementation: the steps to the eighth gate

Steps after the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8), the "not rocket science" rule, and Anthropic's harnesses for long-running agents (2025, 2026). Sources: `ch8/sources.md`. Draft, 8 Dec. The build makes the tests of chapter 7 pass, wave by wave, in the order of 7.3. There is no separate plan: the waves, the designs and the tests are the plan. It can run without the person for hours: the tests and the tools decide what is done, not the agent.
- 8.1 Build an item: a worker takes the next item of the wave (its tests, its design, the contracts it uses, the paths it may write), makes its tests pass in its own worktree, then improves the code with the tests green. It changes no test, contract or design.
- 8.2 Land an item: a tool merges the default branch first, checks the merged tree, runs the affected tests, and moves the default branch only when all pass.
- 8.3 Close a wave: the wave's integration test (its cases through the real `se` program and the real I/O modules) and one review by an agent that did not build the wave. Then the next wave starts.
- 8.4 When stuck (optional): a question for the person, a change request or a parked item. The build goes on with the next item; it never waits and never works around a test.
- 8.5 Gate preparation: one review agent reads all prose outputs together against the prose rules (F32), then the gate review.
- Not here: new requirements or designs (a change request goes back to its chapter); the whole suite (it runs at a release); the proof that SE meets its requirements (chapter 9).

**Goals** (draft)
- Every ready test of chapter 7 passes, and no test, contract or design changed to make it pass.
- The default branch passes its tests at every moment.
- The build runs without the person for hours; it never waits for an answer.
- Each wave ends with its integration test green and one review by an agent that did not build it.

Kickoff

8.1 Build an item

8.2 Land an item

8.3 Close a wave

8.4 When stuck (optional)

8.5 Gate preparation

**Passes when** (draft)
- every step above has its inputs and its outputs
- every ready test passes on the default branch (tool)
- every wave's integration test passed through the real program and the real I/O modules (tool)
- no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)
- no open error or critical finding (tool)
- each wave had one review by an agent that did not build it; each finding is fixed or a change request
- every parked item and question is answered by the person, or carried to chapter 9 as a named gap
- the prose review read all prose outputs together; each break is a finding at its rule's severity (F32)
- no test, contract or design changed during the build except through a change request (tool: diff against the gate 7 tag)

Gate 8: passed


# Chapter 6 · Design: the steps to the sixth gate

Steps after ISO/IEC/IEEE 15288 design definition (6.4.5), Pahl & Beitz embodiment design and IEEE 1016 design descriptions; quack v3 has no design gate. Sources: `ch6/sources.md`. Draft, 8 Dec. The chapter is a loop over all elements: short for each element, broad over the system.
- 6.1 Interfaces: all at once, before the element designs, so that each interface is designed once. Each flow that crosses an element edge (data, signal, energy, material, force, command), outside actors included, gets one contract with one owner, written from the user's side. Each shared store gets one owner. A tool checks that both sides agree.
- 6.2 Element design: one element at a time, just enough. Every element: what it owns, its constraints, what it does not do. An element with a decision that is expensive to change after the build (a hard algorithm, a control loop, state and recovery) also gets its principle of operation, its behaviour, the alternatives considered and design evidence: one or two cheap iterations in a cheaper medium (a calculation, a simulation, a model, pseudocode) until it meets its requirements and budgets. Chapter 8 then builds it in the target medium and does not design it again.
- Each design is one HTML page. A query puts what exists already next to the design. Collecting is not a step.
- Not here: the case per element (part of 5.5); a new prior-art search; spikes; a check by a fresh agent. When the implementer cannot work from a design, that is recorded as a failure of the design.

Kickoff

**Goals** (draft)
- The implementer works on one side of an interface: one design, the contracts it uses and the tests, not the whole system. Where this is reasonably possible, the borders are clean at the end of the designs.
- Each interface is designed from the user's side, before anyone knows the inside.
- The hard design work is done here, in a cheap medium. Chapter 8 builds; it does not design.
- Just enough: the depth of a design follows the cost of changing its decisions after the build.

6.1 Interfaces

6.2 Element design

**Passes when** (draft)
- every step above has its inputs and its outputs
- each flow that crosses an element edge, and each shared store, has one contract and one owner; both sides agree (tool)
- each element has a design: what it owns, its constraints, what it does not do
- each element with a decision that is expensive to change also has its principle of operation, behaviour, alternatives and design evidence
- each allocated requirement is in a design, and the budgets add up (tools)
- `tools/trace.py` shows no gaps

6.3 Gate preparation

Gate 6: passed


# Chapter 7 · Tests: the steps to the seventh gate

Steps after verification planning (NASA verification matrix, 15288 verification), ISO/IEC/IEEE 29119-3 test documentation, the integration strategies of Pezzè and Young (ch. 21) and double-loop TDD (Freeman and Pryce; acceptance tests from stories, Adzic). Sources: `ch7/sources.md`. Second version, 9 Dec, after the failed gate 7 (`gate-reviews/gate7-answers.md`). Tests are written before the build, from the outside. The outer loop: each story row becomes an acceptance case. The inner loop (red, green, refactor) is chapter 8. Every case runs with no person. What depends on the operating system is tested only in the OS door's suite; another operating system is accepted test debt (CR-12).
- 7.1 Verification plan: each requirement keeps its method from chapter 3 and gets a level and its cases. Only a ready or judged case counts. Each assumption a design rests on gets a test first (wave 0).
- 7.2 Tests and stand-ins: acceptance cases from the story rows; requirement cases from each verification sentence; contract cases from each claim of each usage example and error; element cases from the behaviours; judged tests only where no mechanical test can check. A reader who did not write them looks back from each case to the words it serves. A gap goes to a change request now.
- 7.3 Waves: a tool orders the tests. Wave 0: the assumptions, against the real harnesses and bought parts. Wave 1: a walking skeleton through every element. Then what unblocks the most; then whole end-to-end paths.
- 7.4 Red for the right reason: every case fails against the stand-ins for the right reason, and its want can fail.
- 7.5 Gate preparation, then an outside review. Chapter 8 does not start before gate 7 passes.
- Not here: the code.

**Goals**
- The build starts with every test written and red for the right reason.
- Tests come from the outside (stories, requirements, contracts), not from the code. Each case checks all that its words say, and says which words it serves.
- No case needs a person, and almost none a model. Work tests (every change) need no model, no clock and no real harness. The release suite adds the suite-only tests: real headless agent runs, timed tests, and judged tests (a model judges against a rubric) where no mechanical test can substitute. The benchmark runs at overhauls.
- The waves are the build order. Each wave ends green before the next starts. The first wave is a thin path through every element.
- What a design assumes about the harnesses and bought parts is tested first, before anything is built on it.

Kickoff

7.1 Verification plan

7.2 Tests and stand-ins

7.3 Waves

7.4 Red for the right reason

7.5 Gate preparation

**Passes when**
- every step above has its inputs and its outputs
- each requirement verified by test has a ready or judged case; the matrix counts nothing else (tool)
- each story row has an acceptance case; each clause of a verification sentence and each claim of a contract line maps to a case (tool)
- each case checks its exit code; where its words name a place (branch, tag, remote, file), it checks that place and that nothing else changed; each refusal checks its remedy (tool)
- no case needs a person; only the OS door's suite depends on the operating system (tool)
- each judged test has a fixture, a run, a rubric and a pass rule, says why no mechanical test can substitute, and runs in the release suite (tool)
- no case is underspecified: each gap is in a change request (tool)
- the look-back read finds no case that checks less than its words, or that contradicts a story
- every test is in one wave; no test needs a later wave; wave 1 crosses every element (tool)
- every test is red for the right reason (tool)
- wave 0 has run: each assumption is held or failed; a failed one is a change request
- an outside review proposes a pass

Gate 7: failed (9 Dec); second review


# RAID register

RAID register

| Impact ↓ / Probability → | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| 5 severe |  | A1 |  | R1 |  |
| 4 major | DEP3 | DEP1, DEC1 | R2, A4 |  |  |
| 3 moderate |  | DEP2 | A2, A3, A5, A6, DEP4, R3 |  | I1 |
| 2 minor |  |  |  | R4 | I2, I3 |
| 1 negligible |  |  |  |  |  |

| ID | Type | Entry | P | I | From | Relied on by |
|---|---|---|---|---|---|---|
| R1 | Risk | The process degenerates and costs too much effort (tokens, the person's corrections), as it did twice before | 4 | 5 | 1.6 Top risks; benchmark lesson L2 (branch bench-results) |  |
| R2 | Risk | Guardrails grow back into scar tissue | 3 | 4 | 1.6 Top risks |  |
| A1 | Assumption | Models are good enough for this work since mid-2026 | 2 | 5 | 1.3 Why now | DEC1; all stories; UC4 |
| I1 | Issue | ICAE-Bench and SlopCodeBench do not test the bet: they give a full spec or a one-shot task, and their simulated person holds no facts the agent would not ask for. A benchmark with hidden requirements and correction rounds is designed (designs/loop-tuner.md, branch bench-results), not built | 5 | 4 | Benchmark results, branch bench-results |  |
| DEP1 | Dependency | Claude Code and Copilot can load SE as an agent | 2 | 4 | Story 2 | IF1; stories 1–3; UC1, UC2 |
| DEP2 | Dependency | winget and the Linux package managers install SE's dependencies | 2 | 3 | Story 1 | IF2, F1; story 1; UC1 |
| DEC1 | Decision | Design input matters more than design output (the bet) | 2 | 4 | 1.1 Vision |  |
| A2 | Assumption | A plain agent on the benchmark problem is a fair baseline for efficiency | 3 | 3 | 1.5 Efficiency | Q1, I1; story 9; UC13 |
| DEP3 | Dependency | GitHub hosts SE's repository and releases, and is where packages are found; the install line installs `gh` | 1 | 4 | F1, Q7 | F1, Q7; stories 1, 5, 9; UC1, UC7, UC12 |
| I2 | Issue | The numbers marked * in the requirements are guesses | 5 | 2 | 3.3 |  |
| I3 | Issue | C1 to C4, and the test tool with its contracts (F29), fix design inside the requirements; decide whether they stay | 5 | 2 | Gate 3 |  |
| A4 | Assumption | One worker at a time costs no speed today, while we cannot yet run big fleets well. The goal is to make this false; then the project raises the worker cap (C3). | 3 | 4 | Gate 3 | C3; stories 11, 12; UC15, UC16 |
| DEP4 | Dependency | Copilot offers what SE's monitors and logs need: hooks that refuse a command or pass findings to the agent, agent logs, and sub-agents. Without hooks, blocks fall back to warnings. | 3 | 3 | F10, F21, F28, C1 | F10, F21, F28, C1; UC4, UC9 |
| R3 | Risk | Agents get around the test block, for example by running a test from an inline script | 3 | 3 | F29 |  |
| R4 | Risk | What the impact check misses shows up only in the release run; the retro learns from it | 4 | 2 | F29 |  |
| A5 | Assumption | Code can be traced to requirements cheaply enough to pay for itself; if not, the tracing requirement goes | 3 | 3 | F31, Lean output | F31, Lean output; UC4, UC11, UC16 |
| A6 | Assumption | Go can be installed through uv where corporate firewalls block the Go download | 3 | 3 | Modularity proposal | IF2; UC1 |
| A7 | Assumption | One package with two manifests (Agent Plugins 1.0 for Copilot and VS Code, Claude's own plugin.json) registers SE in both harnesses; only skills and MCP servers are shared | 2 | 3 | 4.4 L1 to L3 | DEC2, IF1; UC1, UC8 |
| A8 | Assumption | A hook can refuse `git push --no-verify` in both harnesses, so a pre-push gate cannot be skipped | 3 | 3 | 4.4 L1, L3, L4 | F26, DEC8; UC4 |
| A9 | Assumption | Language-native test selection gives one deterministic interface for Python, Go and TypeScript | 3 | 2 | 4.4 L1, L4 | F29, DEC7; UC4 |
| A10 | Assumption | MCP tools, with the native tools still allowed, cost fewer tokens than shell for frequent work | 3 | 3 | 4.4 L2 | DEC5, Efficiency; UC4 |
| A11 | Assumption | The outside frameworks (Spec Kit, OpenSpec, Superpowers) keep stable interfaces for a year | 4 | 3 | 4.4 L4 | DEC3, DEC4; UC10 |
| DEC2 | Decision | K1 Install and remove: Old SE: RUNME and session bootstrap (baseline); Claude Code plugin marketplace; Copilot agent plugins and repo files; No machine factor: budgets relative to a reference task in the same run; Microsoft APM (Agent Package Manager). Rejected: K1.13, K1.4, K1.8, K1.9. Tripwire: APM changes its manifest format, or stops writing hooks for one harness; fallback: write the two harness formats from SE's own registry (K1.2, K1.3) | 3 | 3 | 5.4 |  |
| DEC3 | Decision | K2 Session and project state: AGENTS.md as the one house-rules file; Harness session hooks plus default agent; No state file: the state is read from the repository; Checkpoint commit per step (HPC checkpoint and restart); Dispatcher session; House rules from code: Claude Code `/init`, Spec Kit constitution; Copier (`copier copy` / `copier update`); Next step from the process model, not from the agent. Rejected: K2.1, K2.4, K2.6, K2.8. Tripwire: resume needs more than the git log to find the open step; fallback: add a derived state view (K2.4 pattern), still from the repository | 2 | 3 | 5.4 |  |
| DEC4 | Decision | K3 Step guidance: Path-scoped guidance files; Claude Code InstructionsLoaded hook; VS Code chat customization Diagnostics and References; Provenance frontmatter plus load ledger (own); Agent Skills (`SKILL.md`, loaded on demand); MADR / adr-tools; A correction becomes a check. Rejected: K3.1, K3.10, K3.17, K3.20, K3.3, K3.4, K3.6, K3.9. Tripwire: a correction made twice (the Guidance measure); fallback: move the step's guidance into the step tool (K3.9) | 3 | 4 | 5.4 |  |
| DEC5 | Decision | K4 Step work: Harness subagents and custom agents; Task runner (`just`, go-task); CLI generated from the component registry; Scaffold first: a tool writes the frame, the agent fills it; Steps as build targets. Rejected: K4.1, K4.3, K4.4, K4.9. Tripwire: a harness lowers or removes subagent nesting; fallback: workers as separate sessions started by the task runner (old SE pattern, K4.1) | 3 | 4 | 5.4 |  |
| DEC6 | Decision | K5 Checks: contextgit; Harness PreToolUse/PostToolUse hooks; Vale, plus the Vale agent-tools plugin; Config-level severity, changed only by the person; Ratchet baseline: findings may only shrink; Harness OS sandbox (K5.21, first write guard; the hook guards where no sandbox exists). Rejected: K5.1, K5.10, K5.12, K5.4, K5.5, K5.8. Tripwire: contextgit cannot report what traces to nothing (F31); fallback: OpenFastTrace (K5.5), with Java | 3 | 3 | 5.4 |  |
| DEC7 | Decision | K6 Tests: pytest-testmon; Go test cache plus `go list -deps`; Jest `--onlyChanged` / `--changedSince`; Background runner on change; kern and quack test rules. Rejected: K6.1, K6.7. Tripwire: a selector misses an affected test (F29); fallback: run the whole suite of that language at landing | 3 | 3 | 5.4 |  |
| DEC8 | Decision | K7 Land and release: Pre-push hook managers: lefthook, prek, pre-commit; "Not rocket science" rule, run locally; cocogitto (`cog bump`) / git-cliff; Accepted deviations in the release record; One release command: check, confirm, tag. Rejected: K7.1, K7.2. Tripwire: a push lands with --no-verify (A8); fallback: a server-side branch protection that requires the gate's signed status | 3 | 4 | 5.4 |  |
| DEC9 | Decision | K8 Learning: Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app); ccusage; Repeated-sequence miner; Overhaul inside every retro; Anthropic skill-creator. Rejected: K8.1, K8.10, K8.12, K8.2, K8.8. Tripwire: a retro proposes nothing for three rounds; fallback: rule ablation trials (K8.10) | 2 | 3 | 5.4 |  |
| A12 | Assumption | Nested subagents run at spawn depth 3 in both harnesses; SE install sets CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH and checks Copilot's depth (spike 1: Claude Code 2.1.337 ran four levels at depth 3) | 2 | 4 | 5.2 spike 1 | DEC5, F19; UC4, UC15 |
| R5 | Risk | Q3 at risk: The new path guard does not help here: a foreign project is inside 'the repository', so only the mode check protects it. The hooks must find the target of every shell command, and SE's own writers outside the hooks (E2 K2.10 checkpoint commits, E3 K2.7 /init, K2.13 AGENTS.md) must also read the mode | 3 | 4 | 5.6 walk |  |
| R6 | Risk | Q6 at risk: copier update merges the template into every project without conflicts; a project that edited a template file gets a merge conflict, which is manual migration | 3 | 4 | 5.6 walk |  |
| R7 | Risk | Q8 at risk: The Copilot OpenTelemetry exporter stays set to a local file, not an OTLP endpoint, and no tool (Vale plugin, contextgit, APM) sends project content to a third party | 3 | 4 | 5.6 walk |  |
| R8 | Risk | Q16 at risk: The guard can find the target path of every shell command (redirects, scripts, `python -c`, variables make this hard), and SE's own tools stay inside the two areas: the E7 K6.3 Go build cache, npm/pip caches and Vale styles write under the user's home by default | 3 | 4 | 5.6 walk |  |
| R9 | Risk | Q1 at risk: SE's own overhead (hooks on every tool call, checks, checkpoint commits, guidance loading) is smaller than what on-demand guidance, tools and test selection save | 3 | 3 | 5.6 walk |  |
| R10 | Risk | Q2 at risk: The parts SE does not control fit their share: winget/apt download time (3 min) and the agent's answer (20 s, 1 min) | 3 | 3 | 5.6 walk |  |
| R11 | Risk | Q5 at risk: Every refusal and failure goes through one of these two formats; refusals and failures in E1 (install), E2 (session start, restore), E8 (release refused) and harness hook refusals (agent-notice) are not allocated | 3 | 3 | 5.6 walk |  |
| R12 | Risk | Q12 at risk: Every tool and every hook script runs on Windows 11 as well as Ubuntu (Vale, lefthook/prek, cocogitto, contextgit, ccusage, pytest-testmon, hook shell scripts) | 3 | 3 | 5.6 walk |  |
| R13 | Risk | Q13 at risk: A new harness reads Agent Skills and AGENTS.md; E3 also uses harness-only options (K3.16 Claude Code InstructionsLoaded hook, K3.18 VS Code diagnostics) and E5/E6 depend on harness subagents and hooks | 3 | 3 | 5.6 walk |  |
| R14 | Risk | Q15 at risk: Task runners (just, go-task) and harness subagents emit progress during work; subagents usually return only at the end. Long operations in E1 (install 5 min), E7 (tests) and E8 (land) are not allocated | 3 | 3 | 5.6 walk |  |
| R15 | Risk | Q17 at risk: With the cycles gone, components are coupled by shared file formats (K5.9 config, K5.11 findings, the E9 log) and by direct calls: E8 calls E6 and E7, so E8 must still work when E6 or E7 is removed; reordering still means editing the K2.12 process model | 3 | 3 | 5.6 walk |  |
| R16 | Risk | Q4 at risk: One line works on both Windows (winget) and Ubuntu (apt) and in both harnesses, and the harness is already installed and signed in | 3 | 2 | 5.6 walk |  |
| R17 | Risk | Q11 at risk: Each element's tests finish in 11 s (10 elements, 10 s reserve), which needs fakes for slow parts (E1 real install takes minutes, E8 git push and tag, E5 real subagents); the fakes of E10 carry it (CR-3) | 3 | 2 | 5.6 walk |  |
| A13 | Assumption | A hook that fires only when a person types a command (Claude Code UserPromptExpansion; Copilot userPromptSubmitted in an interactive chat) sees `/se-config` with its arguments; turns the harness starts itself do not fire it | 3 | 4 | CR-2, F12; package review | F11, F12; UC5 |
| A14 | Assumption | A chat keeps its session id and its transcript across a compaction, a resume and a restart of its cloud machine, so a chat setting can be kept or rebuilt | 3 | 3 | CR-2, F11 | F11; UC5 |
| A15 | Assumption | A plain agent needs many correction rounds on work with requirements that only the person holds. No benchmark has counted them yet | 3 | 4 | 1.5 Efficiency | DEC1, Efficiency, Q1; UC13 |
| A16 | Assumption | A Claude session can keep its notes in a private artifact attached to it; a Copilot session keeps them as local files | 3 | 3 | Story 7, UC9 | story 7; UC9 |
| R18 | Risk | A session ends without its field report (crash, timeout, archive) and its notes are lost; accepted | 3 | 2 | Story 7, UC9 |  |
| DEP5 | Dependency | Both harnesses run cloud agents on queued work overnight | 3 | 3 | Story 11, UC15 | story 11; UC15 |
| A17 | Assumption | A colleague can comment in an exported HTML file without installing anything | 3 | 3 | UC17 | Without an agent; UC17 |
| A18 | Assumption | Comments from the exported HTML file merge back into the work without loss | 3 | 3 | UC17 | UC17 |
| A19 | Assumption | The private check finds private content well enough that field reports and findings can be public | 3 | 4 | Story 7, UC9 | Guardrails; story 7; UC9 |
| DEC10 | Decision | Iteration 2 builds the templates. A template is a typed class: a generic base template, and templates that inherit from it. The base has a generic HTML representation, in which people read and fill in every template; a filled template comes back from it. Agents later get a typed representation of their own (for example a tool with a schema), so filling one needs no reasoning and cannot break its types | 2 | 3 | 2.4, the person | Without an agent; stories 10, 11; UC14, UC17 |

**Scales**
Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.
Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.
Relied on by: each assumption and dependency names what relies on it, so a failed one shows what it hits.
Guess: every probability and impact is mine; correct them.
