# Backlog
Ideas and open work for the next iteration. One line each, with a link to the notes. The ideas of the old board are in [board-export/ideas.md](board-export/ideas.md).

## Bridges as remotes
Notes: [ch8/bridges.md](ch8/bridges.md). Diagrams: [ch8/bridges.html](ch8/bridges.html). Prior art: [ch8/git-research.md](ch8/git-research.md).
- **First:** `html::` for review by email. We send one HTML file to five colleagues. Each sends back a copy with comments. We put the copies into the same folder, and a merge brings every comment to its place. Notes: [ch8/bridges.md](ch8/bridges.md), "The person's model".
- **Next:** `session::`: push a task branch to start a cloud worker; fetch its branch and report. GitHub carries the commits.
- obs's adapters (obs-html and others) as remotes, so SE and obs share one HTML bridge.
- `person::`: questions and decisions for the person go out as a branch; the answers come back as commits.
- `alm::`, `jira::`: requirements, designs, tests and trace links as work items; approvals and comments come back.
- `word::`: a `.docx` through pandoc; comments and tracked changes come back as comment files and a branch of edits.
- `os-windows::`, `os-macos::`: push a commit to a test machine; the results come back as notes by tree.
- `release::`: one push publishes the release, the Vale package and the marketplace entry.
- `se::`: a project pulls SE's newest process and templates and merges them with its own changes.
- `judge::`: a judged test's output goes out; the verdict comes back as a note.
- `harness::`: Claude Code and Copilot session records come in through one bridge per harness (E9).

## obs: one repository, many remotes (the person, an idea)
To discuss; it may not stay.
- If we rework obs, Git carries everything. One repository holds obs's JSON intermediate language.
- Each output format is a remote of that repository: Markdown, HTML and other tools.
- We pull and push between them. A push writes the format; a pull brings edits and comments back into the JSON.
- It fits "Bridges as remotes" above: SE's HTML bridge and obs's HTML remote can be one.

## Change ripple (the person, from IT2.2)
- A changed value makes the items that use it out of date, and that change ripples further down. The person does not yet know how to do this without toil. IT2.2 builds without the ripple.

## Flow cockpit (the person, an idea)
To discuss; not clear enough to build.
- The cockpit becomes an outside tool, the flow cockpit. It holds all logic of the order of work: a plan stage and an execution loop.
- It is one HTML file: a page for the person, and functions that an agent calls with Node (`node flow.html <function>`). A test showed that one file can do both.
- Node is an accepted dependency. Other tools can take the same shape.
- SE's process only says: plan with the flow cockpit's plan stage, and do the work with its loop. SE keeps the architecture, the contracts and the project's check command.
- A project adds its own rules to the flow cockpit: the label prefix, the check command and its limits. A limit is, for example, 4 agents at a time.
- SE computes the guidance in advance and writes its keywords into a guidance field of each ticket. The cockpit does not know how SE computed it.
- Pages: one for planning, and one for the loop (the dispatcher uses it). Maybe a third page helps a worker agent take and hand back its work. Open: does the worker agent use the cockpit?
- Calibration stays inside the cockpit, where no agent reads it.
- It would replace IS1.1, MSG1.6, parts of VC3.1, WQ2.x and PL1, CS1's card writer and the integrator's helper scripts.

## Marked values (parked)
Notes: [ch8/marked-values.md](ch8/marked-values.md).
- A value marked as config is projected into the config files. A value marked as persistent (a counter) gets a copy on disk or in the cloud. Unmarked values never touch the disk.

## Inner loop prototype (the person)
Discussion: [ch8/inner-loop-prototype.md](ch8/inner-loop-prototype.md).
- Build the inner loop Claude-first, in six tested stages: contracts, dry tick, one real worker, outer loop in the cloud, two fronts, GitHub transport.
- Copilot support for the inner loop: backlogged. The harness adapter keeps the door open.
- Open: a sandbox repository for stages 3 to 6.

## Overhaul: patterns to check
The overhaul (F25) checks the [pattern catalog](patterns.md).

## Git as a tool
Notes: [ch8/git-research.md](ch8/git-research.md), section "Proposal".
- A Git remote in memory (the faithful spike) as the fake for tests and outside services.
- Release source, installer lockfile and repair, worker claims, release records as tags and notes: one change request.
- Drop git-cliff; ship the prose rules as a Vale package.
- Measure a test-result cache keyed by tree before deciding.
- Spike: SE as a Claude Code plugin from a marketplace.

## Agents call SE through MCP (the person)
- Reverses CR-13 #814 in the next iteration. Agents use `se mcp` by default; people and scripts use `se`. Both are generated from the one registry, never written by hand.
- Tool names short and speaking; the descriptions load when the agent needs them.
- A flag per command (CLI, MCP) only once a command needs it.
- First a spike: an MCP server is not told which chat it serves. Find how `se mcp` learns it (for example from the session-start hook, which has the session id).

## Method: gate conditions (the person)
- A condition of a gate blocks: it is fixed before any further work. A non-blocking condition needs a stated, good reason. Write this into the gate step of every chapter's method.

## SE's agent: end each turn with the one thing (the person)
- In an interactive session, the SE agent always ends by saying whether it needs something from the person. If it does, it names exactly one thing: the decision with the most impact. A requirement for the agent file and a judged case.

## The start page's two missing pieces (the person)
- The full documentation hosted as pages: the latest release and the latest development version.

## Benchmark (the person)
- SE against a bare agent, a product built and then changed. Research: [ch8/benchmark-research.md](ch8/benchmark-research.md). Proposal: [ch8/benchmark-proposal.md](ch8/benchmark-proposal.md) (SlopCodeBench and ICAE-Bench first, Loop Tuner later; decisions E1 to E4).

- Bench manager (the person): one session owns the benchmark runs, checks them and lands them on the branch `bench-results`. Make it an SE agent if the pilot shows it is productive.
- Tags for benchmark runs: a cloud session cannot push tags (only its own branches). Without tags, each run names its SE commit.

- SE developer as a stakeholder (the person): story 9 on the board (e1054), the arc of a release with the benchmark. One benchmark mechanism: an agent in its own session, started by hand, asked for at releases and overhauls, with a skip check first. Its use cases and requirements come at the next walk.

## Verbosity (the person)
- Agents write too much, in prose and in code. SE must stop it from the start.
- SE has rules for prose: simple technical English (ASD-STE100) and each fact once. Its agent file has none for code.
- The SlopCodeBench pilot: SE's code was less verbose on one problem and more on three. The bench manager breaks it
  down per rule. Candidates: a code rule in the agent file, a verbosity check in the push checks, the trend in the
  benchmark history.

## Open work
- SE's code folders (12 plus 3 files) break the rule of 5 ([ch8/chapter8.md](ch8/chapter8.md)).
- Which repository decides the mode of a call ([ch8/review-cr9.md](ch8/review-cr9.md) finding 2; open point 5 of chapter 8).

## Benchmark design (for the requirements and design chapters)
From Story 9; chapter 2 keeps only the use (UC13). Details: [ch8/benchmark-proposal.md](ch8/benchmark-proposal.md), history on branch `bench-results`.
- One mechanism: a benchmark agent in its own session. Started by hand; a release and an overhaul ask for it.
- A skip check first: what changed since the last run, and at most two runs a week. A change too small to measure is a reason to skip.
- The same setup every time. A new model starts a new baseline.
- Trace: F15 and F25 ask instead of run; Q1 and Q2 read from the history; a new requirement for the agent; the trend watches R1.
- Arms: a plain agent, and SE as it is, started in an SE project. Opus now; a Sonnet axis later.
- Open benchmarks: SlopCodeBench (changes on the agent's own code; erosion, verbosity) and ICAE-Bench (a vague request, a simulated person, three sizes).
- SE's reference track: a fixed product, a complete brief, a fixed answer sheet. A build of about 20 minutes, a small change, an architectural change. Measures: time to landed, process share, refusals (false ones marked), hidden tests, regressions, tokens.
- The bench manager session is the agent's prototype. Loop Tuner: later.

## Templates: class design (for chapter 4 or 5)
Requirements: F44 to F50, C10, C11 in chapter 3. A template is a typed class: a generic base template, and templates that inherit from it. The base has a generic HTML representation. Agents later get a typed representation of their own, for example a tool with a schema. Then filling one needs no reasoning and cannot break its types.

## Work item page look (for chapter 3, an interface requirement)
From Story 10: a progress bar with the state and the review rounds; tabs for design input and output. Sections are collapsed. There is a switch per decision, set to its proposal.
