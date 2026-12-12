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



# Chapter 2 · 2.1 User stories (learning path board)

SE learning path: your first two weeks

As a developer who joins a team that uses SE, I want to learn SE and the method while I do real work, so that I am productive from the first day. Week 1: you work on the team's project, which a colleague maintains. Week 2: you design and build your own project. Each step links to the story and the chapter where the facts live.

Blue: a day. Gray: a story. Pink: a small new idea, no story yet. Each day card links to its full story to the right. Left of the days: a side story, told from another stakeholder. Hollow: not filled yet.

Week 1: the team's project

**Day 1**

**Story 1: install SE and start a session**
You join the team. A teammate installs SE for you.

## Story 1: first run

**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

| You do | SE does |
|---|---|
| Copy the line for your system from SE's README on GitHub |  |
| Run it; it needs only the system's shell and package manager | Fetches itself, installs what is missing, and starts a session with your agent. The agent identifies itself as an SE agent, shows where the documentation is, and asks what to do next |
| Later: run the same line again, or name a version | Skips what is installed, updates SE silently or moves it to the version you named, and starts the session |
| Start SE on an operating system its release was not tested on | Tests itself there in the background and reports the result, without stopping you |

Assumes: PowerShell and winget on Windows; bash and a package manager on Linux.

**Story 3: continue a project**
You continue the team's project. A colleague maintains it; SE guides you through its steps. You notice that the agent gets to the point: simple technical English, a clear structure, and it says when it needs you.

## Story 3: continue a project

**Want**
As a user, I want to pick up a project where I left it, on any machine, and be guided step by step, so that the work can span many sessions and I never need to know the process.

| You do | SE does |
|---|---|
| Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository |
| Meet a term or an abbreviation you do not know | Explains it in one line, and links its entry in the glossary |
| Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step |
| Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work |
| Write the requirements with SE | Asks where it lacks something, instead of assuming. One way: it asks for concrete examples of what you expect, input and output |
| Correct SE when it gets something wrong | Takes the correction, and keeps it in later sessions |
| Your agent pushes straight to the default branch with git | Refuses while an error is open, and names SE's command that checks the work before it pushes |
| Read what SE says | Speaks simple technical English, gets to the point, and gives it a structure. When it needs you, it says so and names the one thing |
| Your agent's tokens run out for the day | Its commands still work from the command line: you go on by hand, and SE still checks the work |

Guess: row 2 is mine; correct it.

**Day 2**

**Story 3.1: change how SE behaves**
SE does something the team does not want. You change how it behaves, for the chat or the project. This works at any time.

## Story 3.1: change how SE behaves

**Want**
As a user, I want to change how SE behaves while I work, for this chat or for the project, so that a half-finished or wrong part never blocks me.

| You do | SE does |
|---|---|
| Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value | Changes it at once, logs it, and keeps it until this chat ends |
| Type the same command for the project | Writes it into the project's marker file, records who changed it, when and why, and lists it at each session start |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to override a guard, or every guard at once | Does it. Only your command changes a setting, never the agent. The defaults are SE's advice; a change is your call. Each override is logged, and the retro reads it |
| Add a component for the project, or switch one off that it does not use | Loads only the components the project chose. Your own components stay in your own repository |

**New: recovery**
You do something, and it breaks. You recover with help from the team and SE.

## Story 9: develop and release SE

**Want**
As the developer of SE, I want to change SE, release it and measure each release against a plain agent, so that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Land the work | Lands it on the default branch when its checks pass |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |
| Read the overhaul | Asks the same question for the overhauled version, released or not |

**Side story · Story 9: develop and release SE**
The story switches to the colleague who develops SE. They change it, release it and run the benchmark, while you work on.

**Day 3**

**New: ask why**
SE stops you, and you do not understand why. You ask; SE gives the reason and the book section.

**Day 4**

**Story 12: run the build in streams** (advanced)
A colleague shows you the build plan: three parallel streams with sync points. Not all fit before the deadline, so they backlog one feature. That clips one stream, and two run.

## Story 12: run the build in streams

**Want**
As a user, I want to run the implementation in parallel streams with sync points, and to backlog what does not fit, so that the build meets its deadline and the trace stays clean.

On the path, a colleague shows you this on day 4.

| You do | SE does |
|---|---|
| Open the implementation plan | Shows the work packages in streams that run in parallel, each with its own agents, and the sync points between the streams |
| See that three streams do not fit before the deadline | Shows the estimate of each stream against the deadline |
| Backlog one feature, with a short reason | Marks the item backlogged. Clips it and everything below it from the trace and from the reviews. Only you can backlog; SE refuses the agent |
| Look at the plan again | Shows two streams. The clipped stream waits in the backlog |
| Run the build | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small |
| Point at a backlogged item from outside its branch | Reports a missing reference, as for a deleted item. A link from inside the clipped branch to the outside is ignored |
| Sign off the gate | Shows each backlogged item with its reason and asks: keep it backlogged, or work on it? |

**Day 5**
to fill

Week 2: your own project

**Day 6**

**Story 2: start a project · Chapter 1**
First, you see that the team's last release landed, with its documentation hosted as pages (Story 5). Then the team gives you your own project. You start it and write the vision.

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

Assumes: your harness can load SE as an agent; today Claude Code.

**Day 7**

**Chapters 2 to 5 · Story 3.2: feed forward a late idea**
You write usage, requirements, candidates and the architecture. A late idea belongs in an earlier chapter, and you feed it forward.

## Story 3.2: feed forward a late idea

**Want**
As a user, I want to bring in an idea that belongs to an earlier chapter while I work on a later one, so that it reaches the work without a new iteration.

| You do | SE does |
|---|---|
| Name an idea that belongs to an earlier chapter | Records it as a change request at once; the current work goes on |
| Agree to feed it forward, now or at the next gate | Writes the change in the earliest chapter it touches |
| Wait, or go on with other work | Marks what the change makes suspect in the later chapters, from the traces, and reworks only those |
| Read the rework | Lists what no requirement needs any more, code or prose, and removes it on your yes |
| Read what changed at each gate it crosses | Gives each such gate a delta review. A change that touches no requirement, interface, budget or decision gets the tools only |
| Go on with the current chapter | Goes on with the change in |

**Day 8**

**New: share for review**
You export your design as HTML and send it to colleagues. They comment, and you pull the comments back in.

**New: discuss in a Teams call**
Some feedback is unclear. You discuss it in a Teams call; the agent listens and works the answers in. A side tool.

**Day 9**

**Story 11: build your product on two fronts · Chapters 6 to 8**
SE plans the build. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; cloud workers build them overnight.

## Story 11: build your product on two fronts

**Want**
As a user, I want SE to plan the build of my product and run it on two fronts, design ahead and build behind, so that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | Cuts it into work packages: inputs, outputs, files, tests, an estimate and a reviewer each. Schedules them, risky packages and the longest chain first |
| Bless the plan and the stories' acceptance tests | Shows the plan's baseline and the acceptance tests, all red |
| Work through your review queue | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) |
| Bless each work item, or send it back (Story 10) | Starts workers while the queue is short, up to the worker cap, and no more while it is long. Never builds faster than you review |
| Go on while a package finds something | Feeds the finding into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a milestone, look at the new feature | Runs a check of the whole against the architecture |
| Before you leave, bless the design input of five more packages | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning |

**Story 10: bless a work item**
Your review queue holds work items. You bless the design input of each, then its output.

## Story 10: bless a work item

**Want**
As a user, I want each piece of work as one page that SE proposes and I bless twice, first the design input and then the output, so that I steer the work without writing it.

| You do | SE does |
|---|---|
| Open the review queue | Shows the work items that wait for you, the most important first, each with its age |
| Open a work item | Shows one page: its state and its review rounds, the bottom line first |
| Read the design input: the change, its tests and its plan | Has run the mechanical checks first. Marks open points. Proposes an answer for each decision |
| Take each proposal or write what you want instead, then bless the design input or send it back | Records your answers. On a change, reworks the design input and counts a round. On a blessing, freezes it |
| Go on with other work | Its agent does the work. SE runs the tests itself |
| Later the same day, open the output | Shows the agent's checklist, the evidence from SE's own test run, and the deviations |
| Bless the output, or send it back with a note | Lands the work, or reopens it with your note |

**Day 10**

**Story 5: deliver your work**
You release.

## Story 5: deliver

**Want**
As a user, I want to release my project, so that I can rely on it being right.

| You do | SE does |
|---|---|
| Say that the project is ready to release | Checks it with every guardrail at full strictness, and shows what passes and what does not |
| Fix what failed, or ask SE to fix it | Checks again, until everything passes |
| Confirm the delivery | Pushes it to the release branch and tags the release there |
| A day later, open the project's pages | Has published the documentation of the release, and of the development version beside it |

**Story 7: the retro**
At the end of your first own project, you hold a retro. SE collects the notes and what the sessions reported, and recommends what to change. Notes are cleaned of private information before they leave a session. A colleague mentions that every few retros there is a bigger overhaul.

## Story 7: SE learns from its own work

**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

| You do | SE does |
|---|---|
| Work as usual | Logs every step with its time and the commands it ran |
| Say "make a note of this", at any time | Writes the note in your words, with where it came from, and goes on |
| Let a session end | Wraps its notes into a field report. Both pass the private check first, so nothing private leaves the session |
| Read the retro, which comes after a set number of landings on the default branch | Shows where the time went, what repeated, which guards were overridden, and the notes and field reports since the last retro. Proposes tools and changes for the costliest steps |
| Accept a proposal | Builds the tool and runs that step through it from then on |
| Read the overhaul, which comes after a set number of retros | Proposes guidance, tools or guardrails to switch off |

Off the path

Stories that do not branch from the learning path.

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

**Decisions and open points**
- You are a developer who uses SE. You join a team that uses SE; the team and SE teach you. SE is a tool, not a person.
- The path is the arc, and the stories branch from it. It is one part of chapter 2, not its centre.
- A side story switches the stakeholder: Story 9 follows the colleague who develops SE.
- Small ideas join a day; they do not get their own day. Their use cases: ask why (UC4), recovery (UC2), share for review and the Teams call (UC17).
- Off the path: Stories 4, 6 and 8, at the bottom. Story 7 (the retro and the overhaul) closes week 2.
- SE's own book is the template for the documentation SE writes for other projects, the learning path included.
- Open: day 5 (a five-day week; fill it later).
- Streams and backlogging (Story 12): streams exist only inside chapter 8, planned in chapter 7, with sync points between them; never across gates or iterations. Backlogged is an attribute with a reason on any trace item; it clips the item and everything below it.


# Chapter 2 · 2.3 Use cases (use case board)

SE use cases

What a person does with SE, step by step: a main path, its variations and its failures. Each use case names the stories it comes from, on the learning path.

**UC1 Start SE**
Main path: start SE in a session; it installs what is missing, boots, and identifies itself.
Variations: the first run from the README line, or a later one, which updates SE silently or moves it to a version you name; Linux or Windows; Claude, other harnesses later (Q13). On an operating system its release was not tested on, SE tests itself in the background and reports the result, without stopping you.
Failures: a dependency fails to install, or no supported agent is found: SE says which, and how to fix it.
From: stories 1, 2, 3.
Relies on: DEP1, DEP2, DEP3, A7.
Touches: You, Agent, Package managers, Version control and its host, Operating system.

**UC2 Work on a project**
Main path: drop into a project, work, and drop out; SE runs its tools for routine steps and tracks the progress in the project's repository, so you can stop at any point.
Variations: start a new project from a problem; continue one, on any machine; stop without finishing. No agent, or no tokens left: go on from the command line, and SE still checks the work.
Failures: the repository cannot be created, or its state is incomplete or conflicting: SE says what is wrong, and how to recover. Something you did breaks the work: SE says what broke and how to go back to the last good state.
From: stories 2, 3; recovery (day 2).
Relies on: DEP1.
Touches: You, Agent, Version control and its host.

**UC3 Propose the next step**
Main path: ask "what do we do next?"; SE proposes a step from where the work stands. Each answer ends by saying whether SE needs you; if it does, it names the one thing.
Variations: nothing is open: SE says the work is done.
Failures: SE cannot tell where the work stands: it says so, and asks.
From: story 3.
Touches: You, Agent.

**UC4 Work through a step**
Main path: SE loads only what the step needs, does the work itself or through agents of its own while it stays free to talk to you, asks where it lacks something instead of assuming (for example, for concrete examples of what you expect), records your decisions, and produces outputs. It speaks simple technical English and gets to the point.
Variations: you overrule a proposal: SE records your decision and follows it. You ask how it works: SE explains its guidance. SE stops you and you ask why: it gives the reason and the book section. You meet a term you do not know: SE explains it and links the glossary. You correct SE: the correction holds in later sessions. Name a value once and use it everywhere; derive other values from it; change it, and every use follows. At a gate, the review writes review notes about later chapters; the next chapter's review reads them, and gate preparation lists each with its state.
Failures: an output breaks a guardrail while you work: SE warns, and keeps going. While an error is open, nothing reaches the default branch, also not a plain push by your agent: SE refuses, and names its command that checks the work first. You can override a guard through the settings (UC5). A value links to a name that does not exist: SE reports the broken link.
From: stories 2, 3; ask why (day 3); Gate 1.
Relies on: A1, A5, A8, A9, A12, DEP4.
Touches: You, Agent.

**UC5 Change how SE behaves**
Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. Ask what is set, and where it comes from. Override a guard, or every guard at once: logged, and the retro reads it. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: SE asks. The agent wants a setting changed: it can only tell you the command. A forgotten project change: listed at each session start.
From: story 3.1.
Relies on: A13, A14.
Touches: You, Agent.

**UC6 Work in a foreign project**
Main path: start SE in a repository without its marker file; the house rules win and SE's guardrails stay off.
Variations: the project writes no house rules down: SE follows what its code and history already do. Remove the marker file from one of your SE projects: SE treats it as foreign too, and still recommends.
Failures: a house rule is unclear: SE asks.
From: story 4.
Touches: You, Agent, Foreign projects.

**UC7 Release the project**
Main path: say the work is ready; SE checks the repository and its artifacts with every guardrail at full strictness, and releases them once all pass. The release's documentation is hosted as pages, with the development version beside it.
Variations: rules are switched off: the release lists them.
Failures: a check fails: SE says which, and fixes it or asks.
From: story 5.
Relies on: DEP3.
Touches: You, Agent, Version control and its host.

**UC8 Remove SE**
Main path: run SE's uninstall command; SE removes what it installed and deregisters itself from your harnesses.
Variations: Linux or Windows.
Failures: something cannot be removed: SE says what, and how to remove it by hand.
From: story 6.
Relies on: A7.
Touches: You, Agent, Package managers, Operating system.

**UC9 Improve SE from its own work**
Main path: SE logs each step's time and commands. Say "make a note of this" at any time: SE writes the note in your words, with where it came from. When a session ends, its notes become a field report; both pass the private check first. Every 5* iterations, or when you ask, a retro reads the logs, notes and field reports since the last retro, finds the costliest or most repeated steps and the overridden guards, and proposes tools and changes; on your yes it builds them.
Variations: every third* retro, the retro is an overhaul that proposes what to switch off. A session keeps its notes where its harness allows; elsewhere they stay local files.
Failures: a log is missing or unreadable: the retro says which, and works from the rest. A session ends without its field report (a crash, a timeout, an archive): the retro reads its notes where they are kept; otherwise they are lost. The private check finds private content: it is removed before the note leaves the session.
From: story 7.
Relies on: A16, A19, DEP4.
Touches: You, Agent, Version control and its host.

**UC10 Read the work without SE**
Main path: open the project's documents in another tool or agent; they read as Obsidian-compatible Markdown with wiki links.
Variations: Obsidian; another agent; another framework for design output.
Failures: a document links to one that is missing: the reader shows the link as broken.
From: story 8.
Touches: Other tools and agents.

**UC11 Feed forward a late idea**
Main path: name an idea that belongs to an earlier chapter; SE records it, enters it there, reworks only what its traces mark suspect, and gives each gate it crosses a delta review.
Variations: now, or at the next gate. The rework lists what no requirement needs any more, and removes it on your yes. Drop the idea, or keep it for later: the change request stays, closed or open. No requirement, interface, budget or decision touched: tools only.
Failures: the traces do not reach a chapter: SE names it, and you decide. The change overturns a gate decision: that gate gets a full review.
From: story 3.2.
Relies on: A5.
Touches: You, Agent.

**UC12 Develop and release SE**
Main path: in SE's own repository, describe new work; SE works on itself as on any SE project and lands the work on the default branch when its checks pass. Start a release: SE runs the release suite, then publishes the release and its pages.
Variations: an overhaul instead of a release.
Failures: the release suite fails: SE names the failing cases, and the release waits.
From: story 9.
Relies on: DEP3.
Touches: SE developer, Agent, Version control and its host.

**UC13 Benchmark a version**
Main path: a release or an overhaul asks whether to run the benchmark. The benchmark agent checks the last run and what changed since, and recommends to run or to skip, with its reasons. On a run, it uses the same setup in its own session and writes the result to the benchmark history.
Variations: start it by hand at any time. A new model starts a new baseline.
Failures: the change is too small to measure: it recommends to skip. The same harness fault hits more than two jobs: the run stops and reports the fault.
From: story 9.
Relies on: A2, A15.
Touches: SE developer, Agent, Benchmark suites.

**UC14 Bless a work item**
Main path: open the review queue: the work items that wait for you, the most important first. Open one, read its design input, set each decision or write what you want, and bless it: the design input is frozen. Later, read its output with the evidence from SE's own test run and the deviations, and bless it: SE lands the work.
Variations: send a tab back with a note: SE reworks it and counts a round. Bless several items in a row.
Failures: the mechanical checks fail: the item waits until they pass. SE's own test run fails: the output cannot be blessed, and SE says why. The work departs from its design input: the output lists each deviation.
From: story 10.
Touches: You, Agent, Version control and its host.

**UC15 Build on two fronts**
Main path: bless the architecture; SE cuts it into work packages and schedules them. Bless the plan and the acceptance tests, all red. SE keeps about five work items in your queue: design input of the next packages and output of finished ones. Workers build what you blessed, and the acceptance tests turn green. At a milestone, SE checks the whole against the architecture.
Variations: a colleague takes a package on their machine and works it with their agent, or by hand in the HTML form. Before you leave, you bless more design input; cloud workers build it overnight, and the output waits in your queue.
Failures: the queue is long: SE starts no more workers. A package finds something: it goes into the design input of a later package, not back into the plan. The milestone check fails: SE names where the build departs from the architecture.
From: story 11.
Relies on: A4, A12, DEP5.
Touches: You, Colleagues, Agent, Version control and its host.

**UC16 Run streams and backlog work**
Main path: SE groups the work packages into streams that run in parallel, with sync points between them, and shows each stream's estimate against a deadline you name, if any. You backlog an item with a reason; only you can, never the agent. SE clips it and everything below it from the trace and from the reviews. The streams run and sync at each sync point. At the gate, which you sign off, SE shows each backlogged item with its reason and asks: keep it backlogged, or work on it?
Variations: one stream only. Unbacklog an item in a later iteration, and backlog a part below it. At the highest level of autonomy, an agent may backlog and sign off a gate; the gate still shows what was backlogged.
Failures: the agent tries to backlog an item: SE refuses, and tells you. An item outside a clipped branch points into it: a missing-reference error, as for a deleted item. A link from inside the branch to the outside is ignored.
From: story 12.
Relies on: A4, A5.
Touches: You, Agent.

**UC17 Share work for review**
Main path: export a document as one HTML file and send copies to colleagues. Each returns a copy with comments; put the copies back, and SE brings each comment to its place.
Variations: several copies at once. Feedback is unclear: discuss it in a call, and the agent listens and works the answers in (a side tool).
Failures: a comment's place no longer exists: SE lists it with the nearest place.
From: share for review and the Teams call (day 8).
Relies on: A17, A18.
Touches: You, Colleagues, Teams calls.


# Chapter 3 · Requirements: the steps to the third gate

| ID | Requirement | Kind, phase | Verification, pass | Why | From |
|---|---|---|---|---|---|
| F1 | Start. SE shall start in a session:<br>a. First run: when a person runs the install line from the README, SE installs every missing dependency and starts a session with the person's agent.<br>b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is.<br>c. Later runs: where SE is installed, the install line skips installed dependencies without output, installs missing ones, upgrades older ones after the person confirms the list, and updates SE to the latest version or moves it to the version the person names. Before a move to an older version, SE warns that this is a fallback from a broken newer one.<br>d. Untested system: on an operating system its release was not tested on, SE runs the tests of its system-dependent parts in the background, without agent turns, and reports an info finding on a pass or a warning naming each failed test. It stops no work. Each release lists the operating systems its tests ran on. | Functional, 4, 5a and 6; flexibility: installability | a. Demonstration on a clean Linux machine: a session starts; on Windows through F1.d<br>b. Test: the first message has both<br>c. Test: a second run prints no install lines; an upgrade waits for confirmation; a downgrade warns first<br>d. Test with a faked operating system that the release does not list: the tests run in the background; info on a pass, a warning naming a failed test; work goes on | One line is all a newcomer tries, and every later start uses the same line. You see SE runs. Shared programs change only with your yes. SE is tested on Linux; elsewhere it tests itself while you work | UC1 |
| F4 | Project state. SE shall keep each project's state in its repository, so a person can stop at any point:<br>a. Create: when a person describes a new problem, SE creates a Git repository for the project.<br>b. Keep: SE records the state at the end of every step, writes a handover before every compaction or clear, and pushes at every gate.<br>c. Resume: when a session starts or resumes after a compaction or a clear, SE reads the state and the last handover, and reports what is done and where the work goes on, on any machine.<br>d. Version: SE records the SE version the project runs on.<br>e. Recover: when the state is incomplete or conflicting, or a change breaks the work, SE names what broke and the last good state. On the person's yes, SE undoes the breaking change, or, where that fails, goes back to the last good state. Nothing recorded is lost.<br>f. Events: SE changes the state only through its named tools. Each change adds an event to the project's event log, and SE computes the state from the log. | Functional, 5a and 6; reliability: recoverability | a. Test: the repository exists after the step<br>b. Test: a session killed after a step loses nothing on this machine; a new machine gets the state of the last gate<br>c. Test on a clone on another machine, and after a forced compaction<br>d. Inspection of a project<br>e. Test: a seeded breaking change is undone; a seeded conflicting state goes back to the last good state<br>f. Test: a direct edit of the state is refused; the log replayed gives the same state | You can stop at any point and go on anywhere; a mistake costs one undo | UC2, UC3, UC15 |
| F7 | What next. When a person or an agent asks what to do next, SE shall answer without changing any state:<br>a. Propose: the earliest step that is out of date, or that the work is done when every step is green.<br>b. States: a step is green when its inputs are unchanged since its last checkpoint and every step it reads from is green; unknown when its inputs are unchanged but a step it reads from is not green; out of date when its inputs changed since its last checkpoint, or it has no checkpoint.<br>c. By role: the answer shows what waits for the caller's role: the person sees the reviews that wait for them; an agent sees the open work of its own pool, such as the design front or the build front.<br>d. From the flow: where a flow runs (F57), SE reads its waiting actions for that role through the flow's interface; without a flow, from the steps alone.<br>e. The one thing: each answer says whether SE needs the person, and if so names the one decision with the most impact.<br>f. Lost: when SE cannot tell where the work stands, it says so and asks. | Functional, 5a | a, b. Demonstration on the benchmark project; test: a changed step and the steps that read from it are out of date or unknown, the rest green; two calls give the same answer<br>c. Test per role<br>d. Test with and without a flow<br>e. Test: every answer ends with the need or none<br>f. Test with a broken state | Nobody needs to know the process; each caller sees only its own work | UC3 |
| F8 | Step work. While working on a step, SE shall:<br>a. Load: only the guidance and tools that step needs.<br>b. Tools first: run the tool for each part of the step that a tool exists for. When an agent starts such a part by hand, SE warns with the tool's name, or refuses before it runs, as the project settings set for that step.<br>c. Ask: ask the person for information it lacks, for example concrete examples of what they expect, instead of assuming it.<br>d. Record: record each decision the person makes in the project's repository.<br>e. Corrections: apply each correction the person makes in every later session.<br>f. Gaps: in an SE project, report each gap between the step's outputs and the step's template as a finding.<br>g. Explain: one explain system answers, on request, what SE does and which guidance it follows, why it stopped something, what a term means, and where a value comes from (the resolved value and its source: template, parent template, step or override), each with a link to the book section or the glossary. | Functional, 5a | a. Inspection of a session's loaded guidance<br>b to f. A test per facet<br>g. Test: each of the four questions gets an answer with a working link | The work is guided, recorded and checked, nothing unneeded loads, and SE can always say why | UC3, UC4, UC5, UC6, Guidance, Tools |
| F10 | While work goes on in an SE project, SE shall run its monitors in the background, without agent turns of their own, and report each finding to the agent within 1 minute*, with:<br>- its severity: info, warning, error, or critical when SE's own machinery is not in force<br>- the action it belongs to<br>- cause, expectation, remedy and why (Q5)<br>SE's own machinery is not in force when the installed SE differs from its lockfile, its guard of the agent's shell calls is not registered or does not answer, or a module's block list is missing or cannot be read. SE checks this at each session start and reports a critical finding first. Any other failure of SE is a warning. | Functional, 5a; performance: time behaviour | Test with a known breach, timed; inspection: the monitors add no turns; test: a changed installed file gives a critical finding, reported first at the next session start, and the repair closes it | Checks cost no working time, and the agent fixes a finding while the work is fresh | UC4, Guardrails |
| F11 | Settings. SE shall let a person change how it behaves through settings:<br>a. Command: a settings command in the chat changes the setting at once, for this chat only, or for the project when the person names it.<br>b. Hold: a chat setting holds for the rest of that chat, also after a compaction, a resume or a restart of its machine.<br>c. Record: SE records who changed it, when and why: in the operation log, and for a project change also in the project's repository.<br>d. Only a person: SE changes a setting only on a person's command, never on an agent's request.<br>e. Resolve: every setting has a default; a chat setting wins over a project setting over the default, each as it is on disk at the time of the read. Settings are: guidance, tools, rules and components, each switched on or off; the level of each finding; values such as counts and budgets.<br>f. Show: at each session start, and on request, SE shows each setting that differs from its default, with its scope.<br>g. Unclear: when it is unclear which setting the person means, SE asks.<br>h. Components: SE loads only the components the project chose; the person's own components stay in their own repository. | Functional, 5a and 5b | a. Test per scope<br>b. Test: it holds after a resume in the same chat and is gone in a new chat<br>c. Test: the record exists<br>d. Test: an agent's request is refused; the same change typed by the person applies<br>e. Test: one setting in all three places resolves to the chat value, then the project value, then the default; a hand edit applies at the next read<br>f. Test: both changes show with their scope; the project change shows at the next start<br>g. Test with an ambiguous command<br>h. Test: add, switch off and reorder a sample component | You change SE without editing it, and you always see what is set | UC5 |
| F13 | Foreign project. While working in a repository without SE's marker file, SE shall:<br>a. House rules: follow the project's house rules, written or shown by its code and history, over its own guidance.<br>b. No monitors: run none of its monitors.<br>c. Unclear: ask when a house rule is unclear.<br>d. Recommend: still recommend SE's way where it differs, without enforcing it; this holds also for an SE project whose marker file was removed. | Functional, 5a | a. Demonstration in a foreign project<br>b. Test<br>c. Test with a contradicting rule pair<br>d. Test: after the marker file is removed, a recommendation appears and nothing is refused | Other projects keep their ways, and SE's rules do not leak into them | UC6 |
| F15 | Release. When a person starts a release, SE shall, in the background while work goes on:<br>a. Merge: merge the committed work of the default branch into the release branch on the local machine: the branch `release`, or the branch the project settings name.<br>b. Suite: run the release suite on the release branch: every suite-only test, and every test without a passing result for its current inputs.<br>c. Strict: run every monitor on it at full strictness.<br>d. Report: report each open finding, then fix it or ask. A failed suite-only test also starts an overhaul (F22.g).<br>e. Ship: when the person confirms a release with no open warning, error or critical finding, push the release branch and tag the release on it.<br>f. Publish: publish the release's artifacts and documentation pages to the places the project settings name, with the pages of the development version beside them. | Functional, 5a | a, b. Test with passing and failing release branches: the suite runs on the release branch; work goes on meanwhile; a second run reuses passed results<br>c. Test: a warning-level rule reports at full strictness<br>d. Test: each finding is fixed or asked about<br>e. Test: a warning blocks the push and the tag; a clean branch gets both<br>f. Test: artifacts and both page versions reach a fake target | Delivered work can be relied on, and a release never stops the work | UC7 |
| F17 | Remove. When a person removes SE through its uninstall command, SE shall:<br>a. Remove: remove everything it installed that no other program uses.<br>b. Deregister: deregister itself from every harness.<br>c. Leftovers: name each thing it could not remove, and how to remove it by hand. | Functional, 8 | a, b. Demonstration on Linux, and on Windows through F1.d: nothing of SE remains<br>c. Test with a locked file | Leaving must be as easy as arriving | UC8 |
| F22 | Retro. Every 5* iterations, or earlier when a person asks, SE shall run a retro:<br>a. Measure: when an agent finishes, SE extracts from its log the time of each step, the commands it ran, and the tokens of each step where the harness logs them.<br>b. Report: from the logs, notes, field reports and findings since the last retro, the retro reports where the time went, which steps repeated, which release failures the impact check missed, and which guards were overridden (F51.d).<br>c. RAID: it lists the RAID entries whose condition came true, running each condition that has code.<br>d. Propose: for each of the 3* costliest steps by time, and for each step repeated 3* times or more, it proposes a tool or a change to the guidance.<br>e. Build: when a person accepts a proposed tool, SE builds it and runs that step through it from then on.<br>f. Tidy: it removes leftover branches and pull requests of work that was pushed or dropped.<br>g. Overhaul: every third* retro is an overhaul. It asks whether to run the benchmark (F55.a), runs the sunset review of the rules that are due, and proposes guidance, tools or guardrails to switch off.<br>h. Gaps: a missing or unreadable log: the retro names it and works from the rest. A session that ended without a field report: the retro reads its notes where they are kept. | Functional, 6 | a. Test on a recorded session<br>b, c, h. Test, with one log missing and one session without a field report<br>d. Test on a sample log: the proposals name the top steps and the repeated ones<br>e. Test: the step runs through the tool<br>f. Test with a leftover branch<br>g. Demonstration | Improvement needs a regular, measured look; what no longer pays can go before it becomes scar tissue | UC9, Tools, R2 |
| F26 | Push guard. SE shall keep the dev branch (the project's default branch) sound:<br>a. Refuse: while an error or critical finding is open, SE refuses to push work to it.<br>b. Affected tests: each test that a change is proven to affect and that has not passed since the change is an error finding.<br>c. Flaky tests: each test that gives different results on unchanged inputs is an error finding. | Functional, 5a | a. Test: an error blocks the push; a warning does not<br>b. Test: change a file, check the finding, run the test, check it closes<br>c. Test with a deliberately flaky test | Untested work does not reach the dev branch; a flaky test is a failure; work never waits on warnings | R1, UC2, UC7 |
| F29 | In an SE project, SE shall run tests only through its test tool, which:<br>- runs only the affected tests among those an agent asks for<br>- treats a test as affected only when a change is proven to reach it; in doubt, it is not<br>- treats the users of a part as not affected while that part's contract tests keep their results<br>- runs open tests in the background only where the project settings allow it | Functional, 5a | Test: a direct test command is refused; after a one-file change, asking for all tests runs a small subset; a helper change with unchanged contract results leaves its users closed; background runs: test both settings | Test runs a change does not need eat the working time; the release run catches the misses (R4) | R1 |
| F31 | SE shall trace each requirement in two branches:<br>- design: each design element to the requirements it serves, and each region of code, build scripts included, to the design element it implements<br>- tests: each test to the requirement it verifies<br>It shall report as a warning each region, design element or test that traces to nothing, and list for each requirement what serves only it. | Functional, 5a and 6 | Test with an untraced region, an untraced test and a removed requirement | The design branch shows that code is needed, the test branch that it is verified; what no requirement needs can go | Lean output, UC4, A5 |
| F32 | SE shall check each prose output against these rules, by a tool where a tool can decide, and by one review agent that reads all prose outputs together at the end of the implementation step, and report each break at the severity set for that rule (default: warning):<br>- bottom line up front: the most important first, details after<br>- each fact is written once; what SE does not own is referenced, not restated<br>- simple technical English after ASD-STE100: short sentences, short paragraphs, common words, for engineers whose first language is not English<br>- lists, tables and diagrams wherever they fit<br>- written for a named reader, with only what that reader can act on or use<br>- no inside baseball<br>- a reference says only "For details, see X", without foreshadowing | Functional, 5a | Demonstration with a document that breaks each rule | Agents write too much; prose that breaks these rules costs every later reader | Lean output, UC4 |
| F33 | When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer. | Functional, 5a | Test: a near-miss input is corrected and reported; an input with two possible corrections is refused (Q5) | A correction the tool can make costs the agent no turn | Tools, Efficiency |
| F37 | Late ideas. When a person names an idea that belongs to an earlier chapter, SE shall:<br>a. Record: record it as a change request at once, without stopping the current work.<br>b. Enter: enter it in the earliest chapter it touches, now or at the next gate, as the person says.<br>c. Suspects: mark as suspect each later item that traces to a changed item, and rework only those.<br>d. Prune: list what no requirement needs any more, and remove it on the person's yes.<br>e. Review: give each gate it crosses a delta review, or the tools only when it touches no requirement, interface, budget or decision; a full review when it overturns that gate's decision.<br>f. Unreached: name each chapter the traces do not reach, and ask the person.<br>g. Keep: a dropped or deferred idea keeps its change request, closed or open. | Functional, 5a | a to c. Demonstration on a seeded change; test: the suspects are exactly the items that trace to the change<br>d. Test: an orphaned item is listed and removed only on yes<br>e, f. Test per case<br>g. Test: a dropped idea's request is closed, not deleted | A late idea reaches the work without a new iteration, and the review costs only what changed | UC11 |
| F43 | SE shall let a person define a process step once and use it at several places in the process. Each use sets only the parameters that the step declares. A change to the step reaches every use, and each use is then out of date (F7). | Functional, 5a | Test: a gate step used in two chapters with different parameters; a use that sets an undeclared parameter is refused; a change to the step makes both uses out of date | Kickoff and gate run in every chapter; one change reaches every use | UC3, UC4 |
| F44 | Templates. SE shall check every item against its template:<br>a. Derive: a person derives a template from another and states only the differences; a template may nest other templates.<br>b. Freeze: when work on an item starts, SE records the version of each template and step it uses, and checks it against those until the work ends, unless a person moves it to newer ones.<br>c. One file: each item a person reviews is one file in the repository. SE reads only its data fields and derives every view, form and tool schema from it, committing none of them.<br>d. Check: each data field that does not match the template is an error.<br>e. Editor: while a person edits an item, SE checks its data fields and offers completion for each field. | Functional, 5a | a. Test: a child that changes one field resolves to the parent with that change; a nested template is checked as part of its parent<br>b. Test: a template changes during work; the item is still checked against the old version, then the new one after the move<br>c. Inspection; test: a commit that adds a derived file is refused<br>d. Test: a wrong type, an unknown field and a missing required field give three errors<br>e. Demonstration in VS Code; test of the checker through the language server protocol | Each fact has one home, work is judged by the rules it started under, and an error shows where it is made | UC2, UC10, UC14 |
| F47 | Backlogged: rigor levels are not defined yet. SE shall let a person set the rigor for each chapter in each iteration. | Functional, 5a | Test: two chapters at different rigor; each step follows the rigor of its chapter | A small change to one chapter does not pay for the rigor of a large one | UC5 |
| F51 | Guards. SE shall stop each action that a guard blocks:<br>a. Wall: a guard refuses by default.<br>b. Level: the error level of each guard is a setting (F11.e).<br>c. Override: only a person overrides one guard, or every guard at once.<br>d. Log: SE logs each override: who, when, which guard and why. The retro reads the log (F22). | Functional, 5a | a, c. Test: a guarded action is refused; after the person's override it runs; an agent's override is refused (F11.d)<br>b. Test: a lowered level turns the refusal into a warning<br>d. Test: an override is logged with all four; the next retro lists it | Guards are a wall by default; only the person opens it | UC5, UC9 |
| F53 | Backlog. SE shall let a backlog mark with a reason take an item out of the current work:<br>a. Who: only a person backlogs or signs off a gate, unless the autonomy setting is at its highest level. SE refuses an agent's mark and tells the person.<br>b. Clip: SE clips the item and the items below it from the trace and the reviews.<br>c. Links: a link from outside into a clipped branch is a missing-reference error; a link from inside out is ignored.<br>d. Gate: the gate lists each backlogged item with its reason and asks: keep it backlogged, or work on it. Also at the highest autonomy.<br>e. Later: a person may unbacklog an item in a later iteration, and backlog a part below it. | Functional, 5a | a. Test: an agent's mark is refused and the person told; at the highest autonomy it is accepted<br>b. Test: a clipped item is missing from the trace and the reviews<br>c. Test: a link in errs, a link out is ignored<br>d. Test: the gate lists the item and its reason<br>e. Test: unbacklog a parent, backlog a child | The person decides what is cut | UC16 |
| F54 | SE shall keep notes per session. A note is an observation that a person or an agent keeps without stopping the current work.<br>a. Capture: SE records the note with its source (the session, and the step or file) and returns to the work.<br>b. Keep: notes stay private to the session: in a session artifact where the harness has one, else in local files outside the repository.<br>c. Close: when the session ends, its notes become a field report. Each note maps to a finding or is closed with a reason; duplicates merge.<br>d. Private check: nothing leaves the session before the private check has run on it. | Functional, 5a | a. Test: a note mid-step is recorded with its source, and the step goes on<br>b. Inspection per harness<br>c. Test: every note of a session is in the report or closed with a reason<br>d. Test: a seeded private item is removed | An observation is kept without breaking the flow, and none is lost | UC9 |
| F55 | SE shall benchmark a version against a plain agent (Q1):<br>a. Trigger: a run starts only on a person's yes. SE asks at each release and overhaul, with a recommendation to run or skip and its reasons, from the last run and the changes since; a person may also ask at any time. A change too small to measure gets skip.<br>b. Same setup: each run uses the same tasks, harness and settings, in its own session.<br>c. History: each result goes to the benchmark history, the one owner of benchmark numbers. A new model starts a new baseline.<br>d. Fault stop: when the same harness fault hits more than two jobs, the run stops and reports the fault. | Functional, 1 and 6 | a. Test: a release asks and runs nothing without a yes; a tiny change gets skip<br>b. Inspection of two runs' setups<br>c. Test: the result is in the history; a new model gets a new baseline<br>d. Test with a faked harness fault in three jobs | Runs are expensive, so a person decides; numbers have one owner | UC13 |
| F56 | Inner loop. SE shall bring each work item to the person twice, through one queue that waits for the person:<br>a. Queue: SE lists the items that wait for the person in the plan's order; the person may open any other item. An item joins the queue only once its mechanical checks pass. After a bless, the next item opens.<br>b. Input bless: the person sets each decision or writes what they want, and blesses. SE freezes the design input.<br>c. Output bless: SE shows the output with the evidence of its own test run and each deviation from the frozen input. While that test run fails, SE refuses the bless and says why. On the bless, SE lands the work.<br>d. Send back: the person sends a tab back with a note. SE reworks it and counts a round (Q1).<br>e. Only a person blesses, as in F53. | Functional, 5a | a. Test: the queue follows the plan's order; an item with a failing check is not listed<br>b. Test: a blessed input refuses changes<br>c. Test: a failing test run blocks the bless; a deviation is listed<br>d. Test: a sent-back tab is reworked and the round counted<br>e. Test: an agent's bless is refused | The person reviews in one place, in order, and nothing lands unseen | UC14 |
| F57 | Two fronts (the flow). SE shall build what the person blessed while the person designs what comes next:<br>a. Cut: after the architecture is blessed, SE cuts it into work packages and schedules them in the plan.<br>b. Red first: the person blesses the plan and the acceptance tests before any build starts; the tests start red.<br>c. Buffer: SE keeps about 5* items in the inner loop queue (F56). The size is a setting. When the queue is full, SE starts no more workers.<br>d. Take: one taker owns a package at a time: a cloud worker, a local session, a colleague's agent on their machine, or a person by hand in the HTML form. The output waits in the queue.<br>e. Findings go forward: a package's finding goes into the input of a later package, never back into the blessed plan.<br>f. Milestone: at each milestone, SE checks the whole build against the architecture and names each departure.<br>g. Offer: the flow offers its waiting actions per role through one interface. Each action names its item, what is missing and the tool that does it. The flow runs without the what-next answer (F7), and F7 without the flow. | Functional, 5a | a. Test: a blessed architecture gives packages in the plan<br>b. Test: a build start before both blessings is refused<br>c. Test: a full queue starts no worker<br>d. Test per taker, the hand-filled form included; a second take is refused<br>e. Test: a finding lands in a later package's input, the plan is unchanged<br>f. Test with a seeded departure<br>g. Test: the interface lists the waiting actions per role; each system runs alone | The person designs while the work is built; nobody waits on the other | UC3, UC15 |
| F58 | Streams. SE shall run the work packages of chapter 8 in parallel streams:<br>a. Plan: chapter 7 groups the packages into streams with sync points. Streams exist only inside chapter 8 and never cross a gate or an iteration.<br>b. Estimate: SE shows each stream's estimate, against a deadline the person names, if any.<br>c. Sync: at a sync point, each stream waits until every stream named there reaches it. | Functional, 5a | a. Test: a stream that crosses a gate is refused<br>b. Test: estimates show, with and without a deadline<br>c. Test: a fast stream waits at the sync point | Independent work runs at the same time; the person sees early whether it fits | UC16 |
| F59 | Share for review. SE shall let a person get comments from colleagues who do not use SE:<br>a. Export: SE exports a document as one self-contained HTML file that opens offline in a browser.<br>b. Comment: a colleague adds comments in that file with only a browser, saves the file with the comments in it, and sends it back.<br>c. Bring back: SE reads the returned copies, several at once, and puts each comment at its place in the source as a review comment, not as an edit.<br>d. Lost place: SE lists a comment whose place no longer exists, with the nearest place. | Functional, 5a | a. Test: the file opens with the network off<br>b. Demonstration in a common browser<br>c. Test: two copies, each comment at its place<br>d. Test: a comment on a deleted paragraph is listed with the nearest place | Reviewers need no SE, and no comment is lost | UC17 |
| F60 | Call listener (side tool, Windows). SE shall let the agent follow a call as text:<br>a. Call microphone: on the person's start, the tool offers one recording device that carries both sides of the call, the person's microphone and the call's playback. Any dictation app can select it; the dictation app makes the text.<br>b. No admin: it runs as a standard user, with no driver to install. Where the machine has no such route, it names the others (a signed virtual cable that IT installs, or a loop cable).<br>c. Untouched: the call app and other apps keep their devices. The tool restores every default and level it changes, also after a crash.<br>d. Private: audio stays in memory; nothing is written to disk or leaves the machine. The tool reminds the person to tell the others on the call.<br>e. Control: start, stop and a setup check from the editor.<br>f. Work in: the agent maps what was said to the open comments and items, and proposes answers for the person to confirm. | Functional, 5a | a. Demonstration in a test call: both sides arrive in dictation<br>b. Test: the check runs without admin rights and names the routes<br>c. Test: the defaults and levels are back after a stop and after a killed process<br>d. Inspection: no file is written<br>e. Demonstration<br>f. Test on a recorded transcript | Unclear feedback is settled in a call, and the answers reach the work | UC17 |
| F61 | Gates. SE's shipped process shall end each chapter with a gate:<br>a. Preparation: gate preparation is the last step that changes the work.<br>b. Fresh reviewer: a reviewer with a fresh context gets only the exported chapter and the method.<br>c. Rounds: the review runs the rounds of the method and changes nothing; it only writes its report.<br>d. Verdict: only a person gives the verdict (F53.a).<br>e. Review notes: the review writes notes about later chapters; their review reads them, and their gate preparation lists each with its state.<br>f. Delta: a late change gets a delta review at each gate it crosses (F37).<br>g. Notes: before a gate opens, every open note has one disposition: applied, dropped, backlogged, or open point for a later chapter; only open points enter the gate, and they do not block it.<br>h. Pruning: gate preparation asks of every item in the gated work "what do we lose without it?" and folds or removes each item without an answer (Methods: Rules pull their weight). | Functional, 5a; process content | Test per facet on a sample chapter; g: the gate refuses to open while a note has no disposition | Each chapter is checked by someone who did not write it, and nothing found is lost | UC4, UC11, UC16 |
| F62 | Side tools. SE shall ship small side tools beside its process:<br>a. Callable: SE and each side tool are callable from any folder once SE is installed, as `se` and `se tool <name>`.<br>b. Standalone: a side tool runs without an SE session, without the SE agent, and with any agent or none.<br>c. Source only: the repository holds each tool's source and no binary. A tool is built on its first call.<br>d. Systems: each tool declares the operating systems it runs on. Elsewhere, `se tool <name>` says so and why (Q5). | Functional, 4 and 5a | a. Test: both commands run from a folder outside any project<br>b. Test: a tool runs with no session and no agent<br>c. Test: the first call builds the tool, the second does not<br>d. Test with a faked operating system | Small helpers are at hand everywhere, also outside SE's process | UC17, UC1 |
| F63 | Named values. SE shall let a person define a value once and use it by name:<br>a. Define: any item may name a value: a number, a text or a date, with its unit where it has one.<br>b. Use: a document or a field uses the value through a link to its name; the reader sees the current value with the link.<br>c. Change: when a value changes, every use shows the new value, and each item that uses it is out of date (F7).<br>d. Guess: a value may be marked as a guess; every use shows the mark.<br>e. Broken: a link to a missing name is a missing-reference error. | Functional, 5a | a, b. Test: a named value shows in two documents<br>c. Test: a change reaches both uses, and both items are out of date<br>d. Test: a guess shows its mark at each use<br>e. Test: a link to a deleted name gets an error finding | A value changes in one place, and nothing is moved by hand | UC4 |
| IF1 | Agent. SE shall work with the person's agent (Claude Code, local or in the cloud) through its harness:<br>a. Tools: SE offers its tools through MCP, generated from the one registry.<br>b. Hooks: SE takes the harness's events: session start, before and after a tool call, compaction, session end.<br>c. Guidance: SE gives the agent only the guidance and agent files that the step needs (F8).<br>d. Child sessions: SE starts delegated work as child sessions with a brief, and takes back their DONE and field report.<br>e. Transcript: SE reads the harness's transcript for times, commands and tokens (F22.a).<br>f. Notes: SE keeps notes in a session artifact where the harness offers one (F54.b).<br>g. Registration: SE registers with the harness at install and removes itself at uninstall.<br>h. Other harnesses join through an adapter, without a change to the guidance (Q13). | Interface, 4, 5a and 8; compatibility: interoperability | Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1 | The agent does the work; SE steers it through the doors the harness has | UC1 to UC9, UC11 to UC16, DEP1 |
| IF2 | Package managers. SE shall need on the machine only winget on Windows or the system package manager on Linux:<br>a. Install: SE installs every other dependency through a tool installed from there.<br>b. Upgrade: only after the person confirms the list (F1.c).<br>c. Remove: SE removes what it installed (F17). | Interface, 4, 6 and 8 | Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d | The bare host: nothing to install by hand | UC1, UC8, DEP2 |
| IF3 | Other tools and agents. SE shall keep its work readable without SE:<br>a. Documents: Obsidian-compatible Markdown with YAML front matter and wiki links, each link resolving to an existing document.<br>b. Templates and data: YAML files (C10) that another tool can read with the template alone.<br>c. Logs: plain text lines with timestamps (Q14). | Interface, 5a and 8; compatibility: interoperability | Test: a link check over a project; open a sample project in Obsidian (demonstration) | The work outlives SE and any one tool | UC10 |
| IF4 | You and the SE developer. SE shall talk to a person through:<br>a. Chat: the agent's chat: the start report, the next step, refusals with cause and remedy (Q5), progress (Q15), settings commands, notes.<br>b. CLI: one command per step and tool, generated from the registry (Q20).<br>c. Pages: HTML pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, gate review, retro proposals, benchmark ask, release confirmation, documentation. Each page is defined in chapter 6.1.<br>d. Install line: one line in the README (F1.a). | Interface, 4 and 5a; interaction capability | a, b. Test per facet<br>c. Test: every template renders as a view and a form from the base; demonstration per page<br>d. Demonstration (Q4) | One way to talk, one look for every page | UC1 to UC9, UC11 to UC17 |
| IF5 | Colleagues. SE shall exchange work with people who do not use SE through files and branches they can handle without SE:<br>a. Review: the review copy goes out and comes back as one HTML file, by any channel (F59).<br>b. Fill in: a template form goes out as one HTML file; the colleague fills it in offline in a browser and returns the saved file; SE checks the answers against the template (IF4.c).<br>c. Take: a taken package comes back as a branch of the project's repository (F57.d). | Interface, 5a | a, b. Demonstration with a browser only, offline<br>c. Test: a package branch from a colleague enters the queue | A team works with SE even where only one person runs it | UC15, UC17 |
| IF6 | Version control and its host. SE shall keep the project in Git and use the host only where there is one:<br>a. Git: commits, branches, trailers and tags.<br>b. Host: issues as a view of the plan, never read back as its source; pull requests; releases; pages (F15.f).<br>c. Without a remote, everything but b works, in cloud and in local sessions. | Interface, 5a and 6 | Test per facet against the Git and host fakes; once against the real host | The repository is the one home of the work; the host is optional | UC1, UC2, UC7, UC9, UC12, UC14, UC15 |
| IF7 | Benchmark suites. SE shall exchange with a benchmark suite:<br>a. In: the suite's tasks, read unchanged.<br>b. Out: each run's result as one record in the benchmark history, with SE's version, the model, the harness and the settings (F55.c). | Interface, 1 and 6 | a. Test with a recorded suite: the tasks are unchanged<br>b. Inspection of a record | Numbers have one owner | UC13 |
| IF8 | Teams calls. SE shall meet a call only at the audio devices (F60):<br>a. Audio: speech that people can understand; 16-bit is enough, music quality is not needed.<br>b. Both sides: the person's microphone and the call's playback, mixed into one recording device. | Interface, 5a | a. Demonstration: the dictation of a test call can be understood<br>b. Demonstration: both sides arrive in the dictation | Feedback from a call reaches the work | UC17 |
| IF9 | Foreign projects. SE shall read from a foreign project only its house rules: its agent files, its contribution guides, and what its code and history do (F13.a). | Interface, 5a | Inspection of a session's reads in a foreign project | Others' projects keep their ways | UC6 |
| IF10 | Operating system. SE shall read the system facts its self-test needs (F1.d): the system's name and version, the processor architecture and the shell. | Interface, 4 and 5a | Inspection of the self-test's reads | Your machine stays yours | UC1, UC8 |
| C1 | Delegation. SE shall run as three tiers of agents: the SE agent the person talks to, one integrator per repository, and the workers, reviewers and researchers below them:<br>a. Do or delegate: an integrator does a step's work itself or starts workers for it.<br>b. Fresh worker: when the next piece of work lies in another part of the project, the integrator starts a fresh worker for it.<br>c. Caps: at most one integrator, and under it at most as many workers at a time as a setting allows: default 1 outside streams, 3* inside them (F58).<br>d. Child sessions: delegated work runs as child sessions of the current session, which the person can watch, never as sub-agents.<br>e. Free to talk: while delegates work, SE answers the person within 1 minute*. | Constraint, 5a; performance: time behaviour (e) | a to d. Inspection<br>e. Test: a message during a long step is answered in time | One agent stays free; work stays visible; no old context is carried along | UC4, UC5, A4 |
| C5 | SE shall keep each of its tools deterministic, and state for each what it is for and which manual steps it replaces. | Constraint, 6 | Inspection | The agent finds the tool and knows what it stands in for; a tool gives the same result every time | UC9, Tools |
| C6 | Every test that SE runs during work shall be code that needs neither a person nor a model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or a judged test (a model judges the result), shall be marked suite-only; it runs in the release suite (F15). A judged test shall be used only where no mechanical test can substitute, and shall say why. | Constraint, 1 | Inspection of the suite; test: a suite-only test never runs during work | Only mechanical tests on clean interfaces stay fast and repeatable; the rest runs once per release | R1 |
| C8 | In an SE project, the code shall be split into modules, each behind a contract:<br>a. Borders: only I/O modules reach the outside world: files outside the module's own store, git, other programs, the network, the clock and models.<br>b. Block list: each module may declare a block list of the calls, imports, commands and hosts that only it may use; each I/O module declares one.<br>c. Check: SE reports as an error each use of a block-list entry outside its module. | Constraint, 5a | a, b. Inspection of the module list<br>c. Test: a file outside the git I/O module that runs git directly gets an error finding; the same call inside the module gets none | Tests of the other modules then run in memory against fakes, and a change behind an unchanged contract retests nothing across it (F29). Old SE: no module borders, a 91-minute battery. CR-3 | R1 |
| C9 | Each contract shall have one suite of cases:<br>a. Suite: a case for each use and each error, run against the module and against its fake.<br>b. Fakes: a test reaches a real outside thing only in the suite of its I/O module; every other test uses the fakes.<br>c. Check: SE reports as an error each contract use or error that has no case in the suite, and each fake whose suite has not passed against the real module since the module or its contract last changed. | Constraint, 5a | a. Inspection of the suites<br>b. Test: with the network and git cut off, every test outside the I/O modules' suites passes<br>c. Test: a contract with a use and no case gets an error finding; a changed I/O module whose suite last passed only against its fake gets an error finding | The expensive real call runs once, in one place; everything else is fast and repeatable (C6). CR-3 | R1 |
| C10 | Each file that people or agents edit as data shall be YAML, alone or as Markdown front matter. JSON only where a protocol requires it, such as MCP. | Constraint, 5a | Inspection; test: the check finds no other data language outside the list of protocol files | One language for files that do the same job; YAML holds lists and maps | The person |
| C11 | Data shall hold inputs and derivations, never results that can be derived:<br>a. Inputs: a value is stored as a plain value only where it cannot be derived, such as a decision, a measurement or a guess.<br>b. Derive: every other value is stored as its derivation from named values (F63), never as its result.<br>c. Calculation only: a derivation computes; it has no conditions, loops, side effects, input or output, and always ends. Logic with flow lives in the Go binary.<br>d. Cache: a result is stored only where it is expensive to compute; it names its derivation and is out of date when an input changes. | Constraint, 5a | a, b. Inspection of the templates and a sample project<br>c. Test: a derivation with a condition is refused<br>d. Test: a changed input marks the cached result out of date | A stored result is a golden copy that breaks on the next change (as in parametric CAD, SysML v2, the FAST standard); flow in data turns it into an untested language (the configuration complexity clock) | The person |
| C12 | SE shall develop itself as an SE project, with the same process and tools as any other project. No step, tool or path serves only SE's own repository. | Constraint, 1 | Inspection: SE's repository has the marker file; no code path checks for SE's own repository | Dogfooding: what SE needs, every project gets | UC12 |
| C13 | SE shall rely on no CI: in cloud and in local sessions, SE runs every check that gates a push to the dev branch or the release branch itself, before the push. CI is a setting of the hosting organization, outside SE. | Constraint, 5a | Test: a push to the dev branch without network access to CI, once in a local and once in a cloud session | Work goes on where the person works, and SE does not depend on what an organization switches off | UC2, UC7, UC15 |

Steps after quack v3's gate M3 "requirements" (`rigor_matrix/rows/M3_*`), with an applicability matrix first.

Phases (your list): 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023.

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

A mark means that the use case or quality applies in that phase.

3.2 Functional requirements

3.3 Quality requirements

| ID | Requirement | Quality, phase | Verification, pass | Why | From |
|---|---|---|---|---|---|
| Q1 | SE should give the person the same or better quality than a plain agent, at a lower total effort: the tokens, and the person's answers, blessings, tabs sent back and correction rounds. | Performance: resource utilization, 5a | Analysis of benchmark runs over a build and a few changes, at each overhaul (F22.g). Judged by three zones, not thresholds:<br>- clear failure: far more cost and no clear gain in quality<br>- clear win: the same quality at clearly lower cost, or much better quality at a cost in proportion<br>- the middle: not clear; SE starts here, and iterations move it toward the win | Efficiency is a value proposition, and review is today's bottleneck | Efficiency, I1 |
| Q2 | On the reference machine, SE shall:<br>- finish the install line on a clean machine within 5 minutes*<br>- answer "what do we do next?" within 30 seconds*<br>- push a one-file change whose tests pass to the dev branch within 5 minutes* of the agent's request | Performance: time behaviour, 4 and 5a | Suite-only tests, timed, per item | The first run sets the tone; what is done often must stay fast | UC1, UC3, Speed |
| Q3 | SE shall change no file outside its bounds unless a person asks for the change:<br>a. Machine: nothing outside SE's own installation and the project's repository.<br>b. Foreign project: no file in a foreign project (IF9). | Compatibility: co-existence, 5a and 8 | Test per facet: run a sample session and compare the file trees before and after | Your machine and other projects stay yours | UC6, UC8 |
| Q4 | SE shall give a newcomer a fast start:<br>a. Landing page: the README fits on one A4 page; it gets a person started and points to the learning path and the details.<br>b. Newcomer: a person who has never used SE reaches a running session with the README and the learning path alone. | Interaction: appropriateness recognizability and learnability, 4 | a: inspection of a print; b: demonstration with a newcomer | You start fast and know where to learn more | UC1 |
| Q5 | When SE stops, blocks, refuses or fails, or reports a finding, SE shall say:<br>a. Cause: what is wrong.<br>b. Expectation: what right looks like, with an example where one fits.<br>c. Remedy: one action that resolves it.<br>d. Why: a link to the explanation (F8.g). | Interaction: user error protection, 5a | Test: every stop, refusal, failure and finding carries all four | A stop without a way out blocks you | UC1, UC2, UC3, UC4, UC8, UC9 |
| Q6 | When SE moves to another version, SE shall bring every SE project to that version without manual migration. | Flexibility: installability, 6 | Test: update and fall back across releases | Moving SE must not break running projects | UC1 |
| Q7 | SE shall install only from its own repository and from official package sources. | Security: integrity, 3 | Inspection of install sources | Nothing foreign enters your machine | UC1 |
| Q8 | SE shall send project content only to the person's agent and to the project's own repository. | Security: confidentiality, 4 and 5a | Inspection | Your work stays yours | UC2 |
| Q9 | SE shall keep lowered rules and decisions visible:<br>a. Release: When SE tags a release, SE shall use only the project settings and the defaults, not chat settings, and list in the release every project setting that differs from its default.<br>b. Who and when: SE shall record who gave each blessing, gate verdict and override, and when. | Security: accountability and non-repudiation, 5a and 5b | a: switch off a rule for the project; in a chat switch off a second and push a violation of it to the dev branch; release: the record lists the first, and the release refuses the tag for the violation of the second<br>b: inspection of the record after a blessing, a verdict and an override by two persons | Switched-off rules and lowered levels stay visible | UC5, UC7, UC15 |
| Q10 | SE shall let a person remove a guardrail without changing any other guardrail or tool. | Maintainability: modifiability, 1 and 6 | Inspection, then a trial removal | Bad rules can go again | R2 |
| Q11 | SE shall be testable in parts:<br>a. Speed: on the reference machine, SE's full test suite should finish within 2 minutes*.<br>b. Test points: each component shall be testable alone, against its contract (Q17).<br>c. Contracts as tests: a component's contract shall become tests for the components that use it. | Maintainability: testability, 1 | a: suite-only test, timed<br>b: run each component's tests with every other component removed<br>c: inspection: each contract has tests on the side of each user | Tests must not eat the work, and every part can be tested on its own | R1, Modularity |
| Q12 | SE shall install on Windows 11 and on the current Ubuntu LTS*. | Flexibility: adaptability and installability, 4 | Demonstration on the current Ubuntu LTS; on Windows 11 through F1.d | Both systems you use | UC1 |
| Q13 | SE shall be able to support another harness without a change to its guidance. | Flexibility: adaptability, 6 | Analysis | Harnesses come and go | DEP1 |
| Q14 | SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript. | Maintainability: analysability, 1 and 5a | Inspection of a log | You see where the time goes, with the findings in the same timeline | R1, UC9 |
| Q15 | If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*. | Interaction: self-descriptiveness, 5a | Test with a slow operation | Nobody waits in the dark | R1 |
| Q18 | SE shall keep the Q2 timings with 3* workers in parallel and 2,000* trace items in the project. | Performance: capacity, 5a | Test: timed, on a generated sample project | Colleagues and streams do not slow SE down | UC15, UC16 |
| Q19 | SE shall lose no blessed work:<br>a. Fault tolerance: If a session or a worker crashes, then the next session shall resume from the last checkpoint.<br>b. Recoverability: SE shall make every change it makes undoable; where undo is not possible, SE shall name the fallback before it acts. | Reliability: fault tolerance and recoverability, 5a | a: test: stop a worker in the middle of a package, then start a new session<br>b: test per kind of change: undo works, or the fallback was named first | A crash or a wrong step costs minutes, not work | UC14, UC15, Recoverability |
| Q17 | SE shall consist of components that a person can add, remove or reorder without a change to any other component:<br>- the setup command of the RUNME script installs, removes, lists, repairs and upgrades components; with every component removed, only the RUNME script and the folders in use remain<br>- SE itself installs nothing; a remedy that needs an install names the setup command<br>- when a removed component is missing for another, SE names both | Maintainability: modularity, 5a | Test: add, remove and reorder a sample component through `RUNME setup`; no file of another component changes; with every component removed, only the RUNME script remains | You choose, order and add the components you need | Modularity |
| Q20 | SE shall be operable through the person's agent and through its command line; SE has no graphical interface of its own other than the HTML pages of IF4. | Interaction: operability, 5a | Test: run each operation once through the agent and once through the command line | You work where you already are | UC2 |

A2, A3, A4, A5, DEP3, DEP4, I2, I3, R3 and R4 in the RAID register.

3.4 Assumptions into RAID

3.5 Gate preparation

Gate 3: open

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
| 4 major | DEP3 | A12, DEC1, DEP1 | A4, A13, A15, A19, DEC4, DEC5, DEC8, R2, R5, R6, R7, R8 |  | I1 |
| 3 moderate |  | A7, DEC3, DEC9, DEP2 | A2, A5, A6, A8, A10, A14, A16, A17, A18, DEC2, DEC6, DEC7, DEP4, DEP5, R3, R9, R10, R11, R12, R13, R14, R15 | A11 |  |
| 2 minor |  |  | A9, R16, R17, R18 | R4 | I2, I3 |
| 1 negligible |  |  |  |  |  |

| ID | Type | Entry | P | I | From |
|---|---|---|---|---|---|
| R1 | Risk | The process degenerates and costs too much effort (tokens, the person's corrections), as it did twice before | 4 | 5 | 1.6 Top risks; benchmark lesson L2 (branch bench-results) |
| R2 | Risk | Guardrails grow back into scar tissue | 3 | 4 | 1.6 Top risks |
| A1 | Assumption | Models are good enough for this work since mid-2026 | 2 | 5 | 1.3 Why now |
| I1 | Issue | ICAE-Bench and SlopCodeBench do not test the bet: they give a full spec or a one-shot task, and their simulated person holds no facts the agent would not ask for. A benchmark with hidden requirements and correction rounds is designed (designs/loop-tuner.md, branch bench-results), not built | 5 | 4 | Benchmark results, branch bench-results |
| DEP1 | Dependency | Claude Code can load SE as an agent | 2 | 4 | Story 2 |
| DEP2 | Dependency | winget and the Linux package managers install SE's dependencies | 2 | 3 | Story 1 |
| DEC1 | Decision | Design input matters more than design output (the bet) | 2 | 4 | 1.1 Vision |
| A2 | Assumption | A plain agent on the benchmark problem is a fair baseline for efficiency | 3 | 3 | 1.5 Efficiency |
| DEP3 | Dependency | GitHub hosts SE's repository and releases, and is where packages are found; the install line installs `gh` | 1 | 4 | F1, Q7 |
| I2 | Issue | The numbers marked * in the requirements are guesses | 5 | 2 | 3.3 |
| I3 | Issue | C1 to C4, and the test tool with its contracts (F29), fix design inside the requirements; decide whether they stay | 5 | 2 | Gate 3 |
| A4 | Assumption | Parallel workers are governed by two caps, both settings: outside a wave, one dispatcher, one integrator and one worker (the integrator may do the work itself); inside a wave, about 3 workers. These caps cost no speed that matters today, while we cannot yet run big fleets well. The project raises them as the system earns it (C3). | 3 | 4 | Gate 3 |
| DEP4 | Dependency | The agent's harness offers what SE's monitors and logs need: hooks that refuse a command or pass findings to the agent, agent logs, and child sessions. Without hooks, blocks fall back to warnings. | 3 | 3 | F8.b, F10, F22.a, C1 |
| R3 | Risk | Agents get around the test block, for example by running a test from an inline script | 3 | 3 | F29 |
| R4 | Risk | What the impact check misses shows up only in the release run; the retro learns from it | 4 | 2 | F29 |
| A5 | Assumption | Code can be traced to requirements cheaply enough to pay for itself; if not, the tracing requirement goes | 3 | 3 | F31, Lean output |
| A6 | Assumption | Go can be installed through uv where corporate firewalls block the Go download | 3 | 3 | Modularity proposal |
| A7 | Assumption | One package with two manifests (Agent Plugins 1.0 for Copilot and VS Code, Claude's own plugin.json) registers SE in both harnesses; only skills and MCP servers are shared | 2 | 3 | 4.4 L1 to L3 |
| A8 | Assumption | A hook can refuse `git push --no-verify` in both harnesses, so a pre-push gate cannot be skipped | 3 | 3 | 4.4 L1, L3, L4 |
| A9 | Assumption | Language-native test selection gives one deterministic interface for Python, Go and TypeScript | 3 | 2 | 4.4 L1, L4 |
| A10 | Assumption | MCP tools, with the native tools still allowed, cost fewer tokens than shell for frequent work | 3 | 3 | 4.4 L2 |
| A11 | Assumption | The outside frameworks (Spec Kit, OpenSpec, Superpowers) keep stable interfaces for a year | 4 | 3 | 4.4 L4 |
| DEC2 | Decision | K1 Install and remove: Old SE: RUNME and session bootstrap (baseline); Claude Code plugin marketplace; Copilot agent plugins and repo files; No machine factor: budgets relative to a reference task in the same run; Microsoft APM (Agent Package Manager). Rejected: K1.13, K1.4, K1.8, K1.9. Tripwire: APM changes its manifest format, or stops writing hooks for one harness; fallback: write the two harness formats from SE's own registry (K1.2, K1.3) | 3 | 3 | 5.4 |
| DEC3 | Decision | K2 Session and project state: AGENTS.md as the one house-rules file; Harness session hooks plus default agent; No state file: the state is read from the repository; Checkpoint commit per step (HPC checkpoint and restart); Dispatcher session; House rules from code: Claude Code `/init`, Spec Kit constitution; Copier (`copier copy` / `copier update`); Next step from the process model, not from the agent. Rejected: K2.1, K2.4, K2.6, K2.8. Tripwire: resume needs more than the git log to find the open step; fallback: add a derived state view (K2.4 pattern), still from the repository | 2 | 3 | 5.4 |
| DEC4 | Decision | K3 Step guidance: Path-scoped guidance files; Claude Code InstructionsLoaded hook; VS Code chat customization Diagnostics and References; Provenance frontmatter plus load ledger (own); Agent Skills (`SKILL.md`, loaded on demand); MADR / adr-tools; A correction becomes a check. Rejected: K3.1, K3.10, K3.17, K3.20, K3.3, K3.4, K3.6, K3.9. Tripwire: a correction made twice (the Guidance measure); fallback: move the step's guidance into the step tool (K3.9) | 3 | 4 | 5.4 |
| DEC5 | Decision | K4 Step work: Harness subagents and custom agents; Task runner (`just`, go-task); CLI generated from the component registry; Scaffold first: a tool writes the frame, the agent fills it; Steps as build targets. Rejected: K4.1, K4.3, K4.4, K4.9. Tripwire: a harness lowers or removes subagent nesting; fallback: workers as separate sessions started by the task runner (old SE pattern, K4.1) | 3 | 4 | 5.4 |
| DEC6 | Decision | K5 Checks: contextgit; Harness PreToolUse/PostToolUse hooks; Vale, plus the Vale agent-tools plugin; Config-level severity, changed only by the person; Ratchet baseline: findings may only shrink; Harness OS sandbox (K5.21, first write guard; the hook guards where no sandbox exists). Rejected: K5.1, K5.10, K5.12, K5.4, K5.5, K5.8. Tripwire: contextgit cannot report what traces to nothing (F31); fallback: OpenFastTrace (K5.5), with Java | 3 | 3 | 5.4 |
| DEC7 | Decision | K6 Tests: pytest-testmon; Go test cache plus `go list -deps`; Jest `--onlyChanged` / `--changedSince`; Background runner on change; kern and quack test rules. Rejected: K6.1, K6.7. Tripwire: a selector misses an affected test (F29); fallback: run the whole suite of that language at landing | 3 | 3 | 5.4 |
| DEC8 | Decision | K7 Land and release: Pre-push hook managers: lefthook, prek, pre-commit; "Not rocket science" rule, run locally; cocogitto (`cog bump`) / git-cliff; Accepted deviations in the release record; One release command: check, confirm, tag. Rejected: K7.1, K7.2. Tripwire: a push lands with --no-verify (A8); fallback: a server-side branch protection that requires the gate's signed status | 3 | 4 | 5.4 |
| DEC9 | Decision | K8 Learning: Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app); ccusage; Repeated-sequence miner; Overhaul inside every retro; Anthropic skill-creator. Rejected: K8.1, K8.10, K8.12, K8.2, K8.8. Tripwire: a retro proposes nothing for three rounds; fallback: rule ablation trials (K8.10) | 2 | 3 | 5.4 |
| A12 | Assumption | Nested subagents run at spawn depth 3 in both harnesses; SE install sets CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH and checks Copilot's depth (spike 1: Claude Code 2.1.337 ran four levels at depth 3) | 2 | 4 | 5.2 spike 1 |
| R5 | Risk | Q3 at risk: The new path guard does not help here: a foreign project is inside 'the repository', so only the mode check protects it. The hooks must find the target of every shell command, and SE's own writers outside the hooks (E2 K2.10 checkpoint commits, E3 K2.7 /init, K2.13 AGENTS.md) must also read the mode | 3 | 4 | 5.6 walk |
| R6 | Risk | Q6 at risk: copier update merges the template into every project without conflicts; a project that edited a template file gets a merge conflict, which is manual migration | 3 | 4 | 5.6 walk |
| R7 | Risk | Q8 at risk: The Copilot OpenTelemetry exporter stays set to a local file, not an OTLP endpoint, and no tool (Vale plugin, contextgit, APM) sends project content to a third party | 3 | 4 | 5.6 walk |
| R8 | Risk | Q16 at risk: The guard can find the target path of every shell command (redirects, scripts, `python -c`, variables make this hard), and SE's own tools stay inside the two areas: the E7 K6.3 Go build cache, npm/pip caches and Vale styles write under the user's home by default | 3 | 4 | 5.6 walk |
| R9 | Risk | Q1 at risk: SE's own overhead (hooks on every tool call, checks, checkpoint commits, guidance loading) is smaller than what on-demand guidance, tools and test selection save | 3 | 3 | 5.6 walk |
| R10 | Risk | Q2 at risk: The parts SE does not control fit their share: winget/apt download time (3 min) and the agent's answer (20 s, 1 min) | 3 | 3 | 5.6 walk |
| R11 | Risk | Q5 at risk: Every refusal and failure goes through one of these two formats; refusals and failures in E1 (install), E2 (session start, restore), E8 (release refused) and harness hook refusals (agent-notice) are not allocated | 3 | 3 | 5.6 walk |
| R12 | Risk | Q12 at risk: Every tool and every hook script runs on Windows 11 as well as Ubuntu (Vale, lefthook/prek, cocogitto, contextgit, ccusage, pytest-testmon, hook shell scripts) | 3 | 3 | 5.6 walk |
| R13 | Risk | Q13 at risk: A new harness reads Agent Skills and AGENTS.md; E3 also uses harness-only options (K3.16 Claude Code InstructionsLoaded hook, K3.18 VS Code diagnostics) and E5/E6 depend on harness subagents and hooks | 3 | 3 | 5.6 walk |
| R14 | Risk | Q15 at risk: Task runners (just, go-task) and harness subagents emit progress during work; subagents usually return only at the end. Long operations in E1 (install 5 min), E7 (tests) and E8 (land) are not allocated | 3 | 3 | 5.6 walk |
| R15 | Risk | Q17 at risk: With the cycles gone, components are coupled by shared file formats (K5.9 config, K5.11 findings, the E9 log) and by direct calls: E8 calls E6 and E7, so E8 must still work when E6 or E7 is removed; reordering still means editing the K2.12 process model | 3 | 3 | 5.6 walk |
| R16 | Risk | Q4 at risk: One line works on both Windows (winget) and Ubuntu (apt) and in both harnesses, and the harness is already installed and signed in | 3 | 2 | 5.6 walk |
| R17 | Risk | Q11 at risk: Each element's tests finish in 11 s (10 elements, 10 s reserve), which needs fakes for slow parts (E1 real install takes minutes, E8 git push and tag, E5 real subagents); the fakes of E10 carry it (CR-3) | 3 | 2 | 5.6 walk |
| A13 | Assumption | A hook that fires only when a person types a command (Claude Code UserPromptExpansion; Copilot userPromptSubmitted in an interactive chat) sees `/se-config` with its arguments; turns the harness starts itself do not fire it | 3 | 4 | CR-2, F12; package review |
| A14 | Assumption | A chat keeps its session id and its transcript across a compaction, a resume and a restart of its cloud machine, so a chat setting can be kept or rebuilt | 3 | 3 | CR-2, F11 |
| A15 | Assumption | A plain agent needs many correction rounds on work with requirements that only the person holds. No benchmark has counted them yet | 3 | 4 | 1.5 Efficiency |
| A16 | Assumption | A session can keep its notes in a private artifact attached to it where its harness offers one (Claude); elsewhere they stay local files | 3 | 3 | Story 7, UC9 |
| R18 | Risk | A session ends without its field report (crash, timeout, archive) and its notes are lost; accepted | 3 | 2 | Story 7, UC9 |
| DEP5 | Dependency | Both harnesses run cloud agents on queued work overnight | 3 | 3 | Story 11, UC15 |
| A17 | Assumption | A colleague can comment in an exported HTML file without installing anything | 3 | 3 | UC17 |
| A18 | Assumption | Comments from the exported HTML file merge back into the work without loss | 3 | 3 | UC17 |
| A19 | Assumption | The private check finds private content well enough that field reports and findings can be public | 3 | 4 | Story 7, UC9 |

**Scales**
Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.
Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.
The heat map shows every entry of the table by its probability and impact.
Guess: every probability and impact is mine; correct them.
