# Input for the 5.1 scoring agent

You mark candidates for the architecture of SE (an engineering method and toolset that runs as an agent in Claude Code and GitHub Copilot). The datum is L0, what exists today. Mark each other candidate against L0 on each criterion.

## Criteria (weights are fixed; do not weigh, only mark)

1. **Speed**: The agent finishes good work faster than without SE; SE's own checks, tests and logs cost little time. Judged by: Benchmark time at equal quality; time SE's checks take per landing.
   - F33: When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer.
   - Q1: SE should let an agent finish the benchmark problem in at most 80%* of the time a plain agent needs, at equal quality.
   - Q2: On the reference machine, SE shall:
- finish the install line on a clean machine within 5 minutes*
- answer "what do we do next?" within 30 seconds*
- land a one-file change whose tests pass within 5 minutes* of the agent's request
   - F27: SE shall report an error finding for:
- each test that a change is proven to affect and that has not passed since the change
- each test that gives different results on unchanged inputs
   - F29: In an SE project, SE shall run tests only through its test tool, which:
- runs only the affected tests among those an agent asks for
- treats a test as affected only when a change is proven to reach it; in doubt, it is not
- treats the users of a part as not affected while that part's contract tests keep their results
   - F30: SE shall run open tests in the background only where the project's configuration allows it.
   - C6: Every test that SE runs during work shall be code that needs neither a person nor a model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or one with a model, shall be marked suite-only.
   - Q11: On the reference machine, SE's full test suite should finish within 2 minutes*.
   - Q14: SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript.
   - Q15: If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*.
2. **Guidance**: The method loads with the agent; a correction sticks. Judged by: Corrections made twice; guidance a step loads but does not use.
   - F8: While working on a step, SE shall:
- load only the guidance and tools that step needs
- run the tool for each part of the step that a tool exists for
- ask the person for information it lacks, instead of assuming it
- record each decision the person makes in the project's repository
- apply each correction the person makes in every later session
- in an SE project, report each gap between the step's outputs and the step's template as a finding
3. **Guardrails**: Output keeps its shape: warnings while working, strict at release. Judged by: Improper work that lands or reaches a release.
   - F10: While work goes on in an SE project, SE shall run its monitors in the background, without agent turns of their own, and report each finding to the agent within 1 minute*, with:
- its severity: info, warning, error, or critical when SE itself failed
- the action it belongs to
- a remedy
4. **Lean output**: Output carries only what a requirement needs. Judged by: Code and prose that no requirement needs.
   - F31: SE shall trace each requirement in two branches:
- design: each design element to the requirements it serves, and each region of code, build scripts included, to the design element it implements
- tests: each test to the requirement it verifies
It shall report as a warning each region, design element or test that traces to nothing, and list for each requirement what serves only it.
   - F32: SE shall have each prose output reviewed in the background against these rules, and report each break as a warning:
- bottom line up front: the most important first, details after
- each fact is written once; what SE does not own is referenced, not restated
- simple technical English after ASD-STE100: short sentences, short paragraphs, common words, for engineers whose first language is not English
- lists, tables and diagrams wherever they fit
- written for a named reader, with only what that reader can act on or use
- no inside baseball
- a reference says only "For details, see X", without foreshadowing
5. **Tools**: Frequent work runs as fast, deterministic tools. Judged by: Time and tokens on boilerplate.
   - C5: SE shall keep each of its tools deterministic, and state for each what it is for and which manual steps it replaces.
   - F8: While working on a step, SE shall:
- load only the guidance and tools that step needs
- run the tool for each part of the step that a tool exists for
- ask the person for information it lacks, instead of assuming it
- record each decision the person makes in the project's repository
- apply each correction the person makes in every later session
- in an SE project, report each gap between the step's outputs and the step's template as a finding
   - F23: When a retro finds a costly or repeated step, SE shall propose a tool for it.
   - F33: When a tool of SE gets input that it can correct without doubt, SE shall correct it, go on, and report the correction with its next answer.
6. **Removable rules**: A rule or guardrail can go without touching others. Judged by: Changes that a removal spans.
   - F25: After every third* retro, SE shall run an overhaul that proposes guidance, tools or guardrails to switch off.
   - Q10: SE shall let a person remove a guardrail without changing any other guardrail or tool.
7. **Harness portability**: SE works in Claude Code and Copilot, and a new harness needs no change to the guidance. Judged by: Harness-specific parts.
   - IF1: SE shall be able to run as an agent in Claude Code and in GitHub Copilot.
   - Q13: SE shall be able to support another harness without a change to its guidance.
8. **Modularity**: Components you choose, order and add without touching others'. Judged by: Changes that span components; loaded parts not used.
   - Q17: SE shall consist of components that a person can add, remove or reorder without a change to any other component.
9. **Delegation**: Long work runs in workers while the person can talk to SE. Judged by: Reply time during long work; context carried across workers.
   - F19: While delegated agents work, SE shall answer the person within 1 minute*.
   - C1: SE shall run as three tiers of agents: the SE agent the person talks to, one integrator per repository, and the workers, reviewers and researchers below them.
   - C2: An integrator shall either do a step's work itself or start workers for it.
   - C3: SE shall run at most one integrator, and under it at most one worker, at a time.
   - C4: When the next piece of work lies in another part of the project, the integrator shall start a fresh worker for it.
10. **State and recovery**: Stop at any point, go on anywhere, nothing done twice. Judged by: Work lost after a killed session; time to resume.
   - F4: When a person describes a new problem, SE shall create a Git repository for the project.
   - F5: SE shall keep the project's state in the project's repository:
- recorded at the end of every step
- with a handover written before every compaction or clear
- pushed at every gate
   - F6: When a session starts, or resumes after a compaction or a clear, SE shall read the project's state and its last handover from the repository, and report what is done and where the work goes on.
   - F18: SE shall record in each project the SE version the project runs on.
   - F26: While an error or critical finding is open, SE shall refuse to land work on the project's default branch.
   - C7: SE shall run every check that gates a landing on the local machine, before the push, and depend on no hosted CI.
   - Q8: SE shall send project content only to the person's agent and to the project's own repository.
11. **Without an agent**: A person can do every step without an agent, from a CLI and HTML forms. Judged by: Steps a person cannot do without an agent.
   - F34: SE shall provide a person with the ability to run every step and every tool from a command line, without an agent.

## Candidates

A candidate is one full design: for each cluster row (K1 to K8) it takes one choice of options. The card says how it works; the option list says what each part is.

### L0 Baseline: old SE, local path

**L0 Baseline: old SE, local path** (the datum for 5.1)
- How: RUNME installs; the session hook bootstraps; the template command prints guidance; nothing explains which guidance is in use; workers get tickets in worktrees; a hook gate and doors guard; the test door selects by impact; the integrator lands with a local verdict; one trigger makes retros and overhauls due.
- Seams: MCP door to Go and Python components; tickets to workers; switches in TOML.
- Leans on: GitHub, Claude Code first.
- Doubts: its default path breaks C7; 24 majors in 3 weeks without a pin; slow landings (retro #2326); the Copilot path is not tried.

Options:
- K1.1 Old SE: RUNME and session bootstrap (baseline): Installs Git with winget or apt by hand. (evidence: shipped (own use; Windows and Linux))
- K1.9 Old SE host and metrics records: `host_size.py` measures what each host caps (a report only). (evidence: shipped (own use); partial for f04)
- K2.1 Old SE: start report and catch-up (baseline): The SessionStart hook prints "SE <version> started", refreshes SE and starts the core. (evidence: shipped (own use))
- K2.6 Old SE: no pin, per-major upgrade guide: Projects do not pin SE. (evidence: shipped (own use; 24 majors in 3 weeks))
- K2.8 Feedback budgets plus background work: Every command shows its first line within 1 s, and long work announces its phases. (evidence: shipped (own use))
- K3.1 Old SE: guidance notes and templates (baseline): Guidance lives in Markdown notes under `guidance/`. (evidence: shipped (own use))
- K4.1 Old SE: worker, integrator and reviewer agents, tickets and components (baseline): SE briefs workers through `work_tickets.py` tickets. (evidence: shipped (own use))
- K5.1 Old SE: hook gate, doors, rule book, switches (baseline): The hook gate (`components/hook/gate.go`, `triggers.toml`) refuses direct `pytest` / `go test` and reaches outside the doors. (evidence: shipped (own use))
- K6.1 Old SE: test door and impact selection (baseline): `work_tickets.py suite` selects tests from Python imports, `go list -test -deps` and an `se.toml [tests.selection]` map. (evidence: shipped (own use; the 91-min battery is in `content-map/lessons.md`))
- K7.1 Old SE: integrator with a local verdict (baseline): `work_tickets.py integrate` merges, runs the suite and checks, and pushes. (evidence: shipped (own use; slow landings in retro #2326))
- K7.2 Old SE / kern release: `work_tickets.py release` raises the version by the highest release kind since the last release. (evidence: shipped (own use))
- K8.1 Old SE: retro and overhaul with one trigger (baseline): One trigger (`components/review-due`) makes a retro due after 20 weighted landings or 7 days, within a ~7% time budget, and an overhaul after 3 retros. (evidence: shipped (own use; retro findings often not filed, per `content-map/lessons.md`))
Absent by decision: f06 (old SE has no foreign-project mode); f14 (old SE keeps no corrections; its retro mines them from transcripts); f15 (old SE has no explain step; the agent reads the skill text when asked)

### L1 Harness-native

**L1 Harness-native**
- How: The old bootstrap line installs the dependencies; SE is one plugin package with two manifests: Agent Plugins 1.0 for Copilot and VS Code, and Claude's own. AGENTS.md holds the house rules for both harnesses. Session hooks start it. The state is read from the repository, with a checkpoint commit per step. The main session only talks and dispatches; harness subagents work. Guidance is Agent Skills (an open standard since October 2026), loaded on demand, plus path-scoped rule files; a correction becomes a check. `se explain` answers which guidance is in use and why, from each note's frontmatter and a load ledger; the InstructionsLoaded hook and the VS Code Diagnostics view show what loaded. Tool hooks, Vale and a findings ratchet guard; the person sets severity in a guarded config. Language-native test selection and caches, in the background. A pre-push gate lands on a locally merged tree; cocogitto tags, with the switched-off rules in the tag. contextgit traces requirements in frontmatter. ccusage, Copilot's OpenTelemetry file and a sequence miner feed a retro that also proposes removals.
- Seams: two hook dialects; the plugin manifest; the skill format; the findings file.
- Leans on: harness plugin and hook features (DEP1, DEP4).
- Doubts: both harnesses can refuse a tool call, but the hook payloads differ (camelCase against snake_case); Vale's hook needs Git Bash on Windows; the Copilot OpenTelemetry file needs its own parser; `--no-verify` skips the gate unless a hook refuses it.

Options:
- K1.13 Agent Plugins 1.0 (open plugin standard): Vendor-neutral package of skills (`skills/`) and MCP servers (`mcp.json`) with a root `plugin.json` that carries `$schema: https://agent-plugins.org/schemas/1.0.0/plugin.schema.json`. (evidence: shipped (GA in Copilot); IF1 open: no source found that Claude Code reads the 1.)
- K2.13 AGENTS.md as the one house-rules file: Copilot reads `AGENTS.md` anywhere in the repo, nearest file wins. (evidence: shipped; none found. Caveat (secondary, devops.com): AGENTS.md loaded this way d)
- K3.12 Path-scoped guidance files: Copilot `*.instructions.md` with an `applyTo` glob; Claude Code `.claude/rules/*.md`, loaded lazily when matching files are touched. (evidence: shipped; none; two formats to generate.)
- K3.16 Claude Code InstructionsLoaded hook: Fires when a CLAUDE.md or `.claude/rules/*.md` file is loaded (session start and lazy loads). (evidence: shipped; IF1 (Claude only); does not fire for AGENTS.md fallback loads (secondar)
- K3.18 VS Code chat customization Diagnostics and References: Diagnostics view: which instruction files, agents, hooks and skills were found and loaded, with errors. (evidence: shipped; IF1 (VS Code Copilot only; Copilot CLI not checked).)
- K3.21 Provenance frontmatter plus load ledger (own): Each guidance note carries `why`, `source` (decision or retro id) and `applies-when` in frontmatter. (evidence: idea)
- K5.17 contextgit: Requirements, specs, ADRs, code and tests as nodes with IDs and upstream/downstream links in Markdown YAML frontmatter. (evidence: shipped (performance claims are the author's); none (frontmatter is Obsidian-fri)
- K8.13 Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app): Traces of a session (model calls, tool use), token metrics, accept/reject events. (evidence: shipped; none (local file export); one source disputes local mirroring for the g)
- K1.1 Old SE: RUNME and session bootstrap (baseline): Installs Git with winget or apt by hand. (evidence: shipped (own use; Windows and Linux))
- K1.2 Claude Code plugin marketplace: A plugin bundles agents, skills, hooks and MCP servers. (evidence: shipped)
- K1.3 Copilot agent plugins and repo files: VS Code installs a plugin from source and reads `.claude-plugin/plugin.json`. (evidence: shipped)
- K1.12 No machine factor: budgets relative to a reference task in the same run: f04 goes; a timing check compares a task with a fixed reference task run just before, on the same machine (evidence: described)
- K2.2 Harness session hooks plus default agent: Claude Code's `SessionStart` hook and `"agent"` setting, and Copilot's `sessionStart` hook, inject the identity and context at the start and on resume. (evidence: shipped)
- K2.9 No state file: the state is read from the repository: f09 writes nothing extra: the state is which step outputs exist and the git log; the handover note stays only for what the files cannot say (evidence: idea)
- K2.10 Checkpoint commit per step (HPC checkpoint and restart): Each finished step ends in a commit with a fixed message form; restore reads the last checkpoint (evidence: described)
- K2.11 Dispatcher session: Separation in time: the main session only talks and dispatches; every long task runs in a worker, so a reply never waits (f18) (evidence: shown (this session works so))
- K3.2 Agent Skills (`SKILL.md`, loaded on demand): The harness sees only each skill's name and description and loads the body when it is needed ("discover cheap, load late"). (evidence: shipped)
- K3.5 MADR / adr-tools: Markdown decision records: one file per decision, in a fixed template (context, options, outcome). (evidence: shipped)
- K3.11 A correction becomes a check: Each kept correction is turned into a guardrail or a test case, not a memory note (evidence: idea)
- K4.2 Harness subagents and custom agents: Claude Code subagents run with their own context and tools. (evidence: shipped)
- K4.6 Task runner (`just`, go-task): Named, deterministic project commands that both harnesses can call through the shell. (evidence: shipped)
- K5.2 Harness PreToolUse/PostToolUse hooks: Claude Code `PreToolUse` and Copilot `preToolUse` approve or deny a tool call before it runs. (evidence: shipped)
- K5.3 Vale, plus the Vale agent-tools plugin: Lints prose against style rules kept as YAML files in the repo, skipping code. (evidence: shipped (the plugin is young; its hook needs Git Bash on Windows))
- K5.9 Config-level severity, changed only by the person: Rules are set off, warn or error in a config file (`.vale.ini` levels, linter configs, old SE `[tests]` toml). (evidence: shipped (config); the guard is an idea)
- K5.11 Ratchet baseline: findings may only shrink: Known findings are stored; a check fails only on new ones, so rules can be added to old projects (evidence: shipped)
- K6.2 pytest-testmon: Builds a dependency database from coverage (`.testmondata`). (evidence: shipped)
- K6.3 Go test cache plus `go list -deps`: `go test` caches each package's result by its inputs and reruns only what changed. (evidence: shipped)
- K6.5 Jest `--onlyChanged` / `--changedSince`: Selects tests by import graph from uncommitted changes, or from changes since a branch. (evidence: shipped)
- K6.8 Background runner on change: Prior action: tests run on file save in the background, so the results exist when the agent asks (evidence: shipped (pattern))
- K6.6 kern and quack test rules: No test waits on wall-clock time; I/O modules are faked, with one contract suite per fake; hot tests. (evidence: shipped (own use))
- K7.3 Pre-push hook managers: lefthook, prek, pre-commit: Run the landing checks locally on `git push` and refuse the push if they fail. (evidence: shipped)
- K7.4 "Not rocket science" rule, run locally: Merge into a temporary branch, run every check on the merged tree, and fast-forward main only if it passes. (evidence: described (the local form); shipped (the hosted form))
- K7.5 cocogitto (`cog bump`) / git-cliff: Works out the version from Conventional Commits, writes the changelog and creates the tag. (evidence: shipped)
- K7.8 Accepted deviations in the release record: The V&V record lists every deviation the person accepted. (evidence: described (quack); idea (in the tag))
- K8.3 ccusage: Reads Claude Code's local JSONL transcripts (`~/.claude/projects/...`) and reports tokens and cost per day, session or 5-hour block, with JSON output. (evidence: shipped (Claude only))
- K8.9 Repeated-sequence miner: A tool counts repeated tool-call sequences in the agent log and proposes the top ones as tool candidates (f33) (evidence: shown (probe, 20 lines))
- K8.11 Overhaul inside every retro: No separate overhaul: each retro also proposes one rule to switch off (evidence: described)
- K2.7 House rules from code: Claude Code `/init`, Spec Kit constitution: `/init` reads the codebase and writes CLAUDE.md. (evidence: shipped)
- K2.5 Copier (`copier copy` / `copier update`): Creates a project from a versioned template. (evidence: shipped)
- K2.12 Next step from the process model, not from the agent: f11 as a tool: the next step is the first step whose inputs exist and outputs do not (evidence: idea)
- K7.10 One release command: check, confirm, tag: f29 and f30 in one command with the person's yes in the middle (evidence: shipped (pattern))
- K8.7 Anthropic skill-creator: A skill that drafts a new skill, runs evals on it and tunes its description. (evidence: shipped)
- K4.12 CLI generated from the component registry: Each component registers its steps and tools; the command line is generated from the registry, so every step and tool has a command (F34) and a new component needs no change elsewhere (Q17) (evidence: described)

### L2 SE as one tool

**L2 SE as one tool**
- How: uv installs one SE program from a tag; it serves MCP tools to both harnesses. A process model names the next step: the first whose inputs exist and outputs do not. Each step is a build target. The step tool asks the questions and writes the template; a checklist closes the step. `se explain` prints a guidance note, its source and its reason, from frontmatter and a load ledger. Checks run as rules first, a model second; findings go to a SARIF file with a ratchet; the trace reads ids. The old test door becomes a tool with results by input hash. One release command checks, asks and tags. Copilot's OpenTelemetry file and Claude's transcripts feed the retro. The machine factor is measured at install, for performance budgets only.
- Seams: one MCP tool schema; the process model file; SARIF.
- Leans on: MCP in both harnesses; uv.
- Doubts: most code to make; guidance inside tools is only an idea; quack v3 showed MCP-only work costs tokens (29,300 a turn), though there the native tools were denied.

Options:
- K3.20 Rule-explain command pattern: Linters print the text and rationale of a rule by id (`ruff rule F401`, `rustc --explain E0308`). (evidence: shipped (pattern))
- K3.21 Provenance frontmatter plus load ledger (own): Each guidance note carries `why`, `source` (decision or retro id) and `applies-when` in frontmatter. (evidence: idea)
- K8.13 Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app): Traces of a session (model calls, tool use), token metrics, accept/reject events. (evidence: shipped; none (local file export); one source disputes local mirroring for the g)
- K1.4 `uv tool install` / `uvx` (Spec Kit's way): Installs a Python CLI from a git tag or PyPI into an isolated environment. (evidence: shipped)
- K1.2 Claude Code plugin marketplace: A plugin bundles agents, skills, hooks and MCP servers. (evidence: shipped)
- K1.3 Copilot agent plugins and repo files: VS Code installs a plugin from source and reads `.claude-plugin/plugin.json`. (evidence: shipped)
- K1.8 Machine factor: env multiplier or measured benchmark: Multiplies time budgets by a factor for the machine. (evidence: shipped (in those projects))
- K2.4 OpenSpec changes folder: `openspec/changes/<change>/` holds the open work. (evidence: shipped)
- K2.10 Checkpoint commit per step (HPC checkpoint and restart): Each finished step ends in a commit with a fixed message form; restore reads the last checkpoint (evidence: described)
- K2.12 Next step from the process model, not from the agent: f11 as a tool: the next step is the first step whose inputs exist and outputs do not (evidence: idea)
- K3.9 Guidance inside the tools: The step tool asks the questions and writes the template; no prose guidance to load (evidence: idea)
- K3.10 Checklist per step (do-confirm): A short checklist the agent confirms at the step's end, in place of long prose (evidence: described)
- K3.5 MADR / adr-tools: Markdown decision records: one file per decision, in a fixed template (context, options, outcome). (evidence: shipped)
- K4.4 MCP server as the tool runner: Deterministic tools are served as MCP tools. (evidence: shipped (own use))
- K4.10 Scaffold first: a tool writes the frame, the agent fills it: Frequent outputs start as a generated skeleton (template plus ids), so the agent writes only content (evidence: shipped (pattern))
- K4.11 Steps as build targets: Each step declares inputs and outputs; a runner reruns a step only when its inputs changed (evidence: shipped (in those tools))
- K4.2 Harness subagents and custom agents: Claude Code subagents run with their own context and tools. (evidence: shipped)
- K5.12 Deterministic first, model second: Prose and trace checks run as rules (word lists, sentence length, ids); a model reviews only what rules cannot judge (evidence: shipped (pattern))
- K5.5 OpenFastTrace: Traces requirements written in "Requirement-Enhanced Markdown" (a Markdown superset) to coverage tags in code and tests. (evidence: shipped (needs Java))
- K5.8 SARIF findings file: A standard JSON format for findings (rule, severity, location, fix). (evidence: shipped (as a format))
- K5.9 Config-level severity, changed only by the person: Rules are set off, warn or error in a config file (`.vale.ini` levels, linter configs, old SE `[tests]` toml). (evidence: shipped (config); the guard is an idea)
- K5.11 Ratchet baseline: findings may only shrink: Known findings are stored; a check fails only on new ones, so rules can be added to old projects (evidence: shipped)
- K6.1 Old SE: test door and impact selection (baseline): `work_tickets.py suite` selects tests from Python imports, `go list -test -deps` and an `se.toml [tests.selection]` map. (evidence: shipped (own use; the 91-min battery is in `content-map/lessons.md`))
- K6.3 Go test cache plus `go list -deps`: `go test` caches each package's result by its inputs and reruns only what changed. (evidence: shipped)
- K6.6 kern and quack test rules: No test waits on wall-clock time; I/O modules are faked, with one contract suite per fake; hot tests. (evidence: shipped (own use))
- K7.4 "Not rocket science" rule, run locally: Merge into a temporary branch, run every check on the merged tree, and fast-forward main only if it passes. (evidence: described (the local form); shipped (the hosted form))
- K7.10 One release command: check, confirm, tag: f29 and f30 in one command with the person's yes in the middle (evidence: shipped (pattern))
- K7.8 Accepted deviations in the release record: The V&V record lists every deviation the person accepted. (evidence: described (quack); idea (in the tag))
- K8.9 Repeated-sequence miner: A tool counts repeated tool-call sequences in the agent log and proposes the top ones as tool candidates (f33) (evidence: shown (probe, 20 lines))
- K8.2 quack retro and overhaul methods: v3 retro ("fix what produced it, never only what it produced"; "Has the process gone stale?"). (evidence: shipped (own use))
- K8.7 Anthropic skill-creator: A skill that drafts a new skill, runs evals on it and tunes its description. (evidence: shipped)
- K8.10 Rule ablation trial: To test if a rule still pays, the person switches it off in a trial branch and the benchmark compares (evidence: described)
- K2.2 Harness session hooks plus default agent: Claude Code's `SessionStart` hook and `"agent"` setting, and Copilot's `sessionStart` hook, inject the identity and context at the start and on resume. (evidence: shipped)
- K2.7 House rules from code: Claude Code `/init`, Spec Kit constitution: `/init` reads the codebase and writes CLAUDE.md. (evidence: shipped)
- K3.11 A correction becomes a check: Each kept correction is turned into a guardrail or a test case, not a memory note (evidence: idea)
- K2.11 Dispatcher session: Separation in time: the main session only talks and dispatches; every long task runs in a worker, so a reply never waits (f18) (evidence: shown (this session works so))

### L3 Lean (reference only)

**L3 Lean** (reference only, not for approval: it breaks requirements by design)
- How: the old bootstrap line installs, plugins register; Copier creates projects and replays SE's updates; a checkpoint commit per step is the state; a checklist per step plus the house instruction files; one agent, no workers; prose linters and a ratchet at landing only; the whole suite under a budget; a pre-push hook; cocogitto tags; no learning loop.
- Seams: the Copier template; the hook config.
- Leans on: Copier, lefthook.
- Doubts: it breaks Delegation (F19, C1 to C4) and the learning requirements (F21 to F25) by design. Kept to show what the process costs, for the benchmark. Old SE's 91-minute battery shows that 'run all' fails as projects grow. Auto memory is Claude-only (IF1).

Options:
- K2.13 AGENTS.md as the one house-rules file: Copilot reads `AGENTS.md` anywhere in the repo, nearest file wins. (evidence: shipped; none found. Caveat (secondary, devops.com): AGENTS.md loaded this way d)
- K1.1 Old SE: RUNME and session bootstrap (baseline): Installs Git with winget or apt by hand. (evidence: shipped (own use; Windows and Linux))
- K1.2 Claude Code plugin marketplace: A plugin bundles agents, skills, hooks and MCP servers. (evidence: shipped)
- K1.3 Copilot agent plugins and repo files: VS Code installs a plugin from source and reads `.claude-plugin/plugin.json`. (evidence: shipped)
- K1.12 No machine factor: budgets relative to a reference task in the same run: f04 goes; a timing check compares a task with a fixed reference task run just before, on the same machine (evidence: described)
- K2.5 Copier (`copier copy` / `copier update`): Creates a project from a versioned template. (evidence: shipped)
- K2.10 Checkpoint commit per step (HPC checkpoint and restart): Each finished step ends in a commit with a fixed message form; restore reads the last checkpoint (evidence: described)
- K3.10 Checklist per step (do-confirm): A short checklist the agent confirms at the step's end, in place of long prose (evidence: described)
- K3.6 Claude Code memory and auto memory; Copilot custom instructions: CLAUDE.md holds what the person writes. (evidence: shipped. Auto memory is Claude-only (IF1 gap).)
- K4.9 No workers: one agent does all: f17 goes; the main agent works the step itself (evidence: shipped)
- K5.10 No live watching: checks at landing only: f20, f21 go; all checks run once when the change lands (evidence: shipped (pattern))
- K5.4 write-good, proselint, markdownlint-cli2: Small rule-based linters for English prose and for Markdown form. (evidence: shipped)
- K5.11 Ratchet baseline: findings may only shrink: Known findings are stored; a check fails only on new ones, so rules can be added to old projects (evidence: shipped)
- K6.7 Run all tests, keep the suite under budget: f25 goes; a fast suite runs whole every time (evidence: shown against (old SE))
- K7.3 Pre-push hook managers: lefthook, prek, pre-commit: Run the landing checks locally on `git push` and refuse the push if they fail. (evidence: shipped)
- K7.5 cocogitto (`cog bump`) / git-cliff: Works out the version from Conventional Commits, writes the changelog and creates the tag. (evidence: shipped)
- K8.12 No learning loop: SE changes only when the person changes it: f31 to f35 go; the person reads logs when they choose (evidence: shipped (pattern))
Absent by decision: f05 (reference candidate: lean output only, not a full SE); f11 (reference candidate: lean output only, not a full SE); f13 (reference candidate: lean output only, not a full SE); f15 (reference candidate: lean output only, not a full SE); f18 (reference candidate: lean output only, not a full SE); f19 (reference candidate: lean output only, not a full SE); f27 (reference candidate: lean output only, not a full SE); f29 (reference candidate: lean output only, not a full SE); f36 (reference candidate: lean output only, not a full SE)

### L4 Buy and integrate

**L4 Buy and integrate**
- How: APM installs and pins the agent setup for both harnesses; Spec Kit, installed with uv, writes the constitution (house rules); OpenSpec's changes folder holds the state; Spec Kit commands and Superpowers skills guide the steps; MADR records decisions; the vendor views (Claude's /context, the VS Code Diagnostics view) show which guidance is loaded; Superpowers' subagent-driven development does the work. Tool hooks, the Vale plugin and OpenFastTrace check; testmon, the Go cache and Jest select tests; lefthook and cocogitto land and tag; ccusage, skill-creator and retro practice learn. SE is the glue: a method layer and a config.
- Seams: three outside frameworks that nobody has joined; SE's chapters mapped onto their commands.
- Leans on: the pace and interfaces of outside projects; Java for OpenFastTrace.
- Doubts: their step models differ from SE's; Superpowers is Claude-first; the vendor views show what loaded, not why; three state stores.

Options:
- K1.14 Microsoft APM (Agent Package Manager): `apm.yml` declares skills, instructions, prompts, agents, plugins and MCP servers with `targets: [copilot, claude, ...]`. (evidence: shipped; Q7: only if installed by pip (PyPI), WinGet or Scoop; the `curl \| sh` )
- K3.17 Claude Code `/context` and `/memory`: Shows which memory files are loaded and what fills the context. (evidence: shipped; IF1 (Claude only); shows "what", not "why".)
- K3.18 VS Code chat customization Diagnostics and References: Diagnostics view: which instruction files, agents, hooks and skills were found and loaded, with errors. (evidence: shipped; IF1 (VS Code Copilot only; Copilot CLI not checked).)
- K1.4 `uv tool install` / `uvx` (Spec Kit's way): Installs a Python CLI from a git tag or PyPI into an isolated environment. (evidence: shipped)
- K1.8 Machine factor: env multiplier or measured benchmark: Multiplies time budgets by a factor for the machine. (evidence: shipped (in those projects))
- K2.4 OpenSpec changes folder: `openspec/changes/<change>/` holds the open work. (evidence: shipped)
- K2.7 House rules from code: Claude Code `/init`, Spec Kit constitution: `/init` reads the codebase and writes CLAUDE.md. (evidence: shipped)
- K3.4 Spec Kit `/speckit.clarify` and `/speckit.specify`: Fixed commands for each step. (evidence: shipped)
- K3.3 Superpowers skill library: A skill set that covers the steps of a piece of work. (evidence: shipped)
- K3.5 MADR / adr-tools: Markdown decision records: one file per decision, in a fixed template (context, options, outcome). (evidence: shipped)
- K4.3 Superpowers `subagent-driven-development`: Gives each task to a fresh subagent and reviews it in two stages (against the spec, then for code quality). (evidence: shipped)
- K4.2 Harness subagents and custom agents: Claude Code subagents run with their own context and tools. (evidence: shipped)
- K5.2 Harness PreToolUse/PostToolUse hooks: Claude Code `PreToolUse` and Copilot `preToolUse` approve or deny a tool call before it runs. (evidence: shipped)
- K5.3 Vale, plus the Vale agent-tools plugin: Lints prose against style rules kept as YAML files in the repo, skipping code. (evidence: shipped (the plugin is young; its hook needs Git Bash on Windows))
- K5.5 OpenFastTrace: Traces requirements written in "Requirement-Enhanced Markdown" (a Markdown superset) to coverage tags in code and tests. (evidence: shipped (needs Java))
- K6.2 pytest-testmon: Builds a dependency database from coverage (`.testmondata`). (evidence: shipped)
- K6.3 Go test cache plus `go list -deps`: `go test` caches each package's result by its inputs and reruns only what changed. (evidence: shipped)
- K6.5 Jest `--onlyChanged` / `--changedSince`: Selects tests by import graph from uncommitted changes, or from changes since a branch. (evidence: shipped)
- K7.3 Pre-push hook managers: lefthook, prek, pre-commit: Run the landing checks locally on `git push` and refuse the push if they fail. (evidence: shipped)
- K7.5 cocogitto (`cog bump`) / git-cliff: Works out the version from Conventional Commits, writes the changelog and creates the tag. (evidence: shipped)
- K8.3 ccusage: Reads Claude Code's local JSONL transcripts (`~/.claude/projects/...`) and reports tokens and cost per day, session or 5-hour block, with JSON output. (evidence: shipped (Claude only))
- K8.7 Anthropic skill-creator: A skill that drafts a new skill, runs evals on it and tunes its description. (evidence: shipped)
- K8.8 Retrospective practice; fitness functions: Agile retros (set the stage, gather data, decide what to do). (evidence: described (documented practice))
- K2.2 Harness session hooks plus default agent: Claude Code's `SessionStart` hook and `"agent"` setting, and Copilot's `sessionStart` hook, inject the identity and context at the start and on resume. (evidence: shipped)
- K2.12 Next step from the process model, not from the agent: f11 as a tool: the next step is the first step whose inputs exist and outputs do not (evidence: idea)
- K3.6 Claude Code memory and auto memory; Copilot custom instructions: CLAUDE.md holds what the person writes. (evidence: shipped. Auto memory is Claude-only (IF1 gap).)
- K2.11 Dispatcher session: Separation in time: the main session only talks and dispatches; every long task runs in a worker, so a reply never waits (f18) (evidence: shown (this session works so))
- K4.6 Task runner (`just`, go-task): Named, deterministic project commands that both harnesses can call through the shell. (evidence: shipped)
- K5.9 Config-level severity, changed only by the person: Rules are set off, warn or error in a config file (`.vale.ini` levels, linter configs, old SE `[tests]` toml). (evidence: shipped (config); the guard is an idea)
- K7.10 One release command: check, confirm, tag: f29 and f30 in one command with the person's yes in the middle (evidence: shipped (pattern))
- K8.9 Repeated-sequence miner: A tool counts repeated tool-call sequences in the agent log and proposes the top ones as tool candidates (f33) (evidence: shown (probe, 20 lines))
- K4.12 CLI generated from the component registry: Each component registers its steps and tools; the command line is generated from the registry, so every step and tool has a command (F34) and a new component needs no change elsewhere (Q17) (evidence: described)
