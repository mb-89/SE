# Input for the 5.6 quality walk

SE is an engineering method and toolset that runs as an agent in Claude Code and GitHub Copilot. Below: the chosen architecture as elements, the allocation of qualities, and the quality requirements. Judge each quality requirement.

## Elements
### E1 Installer
Options: K1.1 Old SE: RUNME and session bootstrap (baseline); K1.2 Claude Code plugin marketplace; K1.3 Copilot agent plugins and repo files; K1.12 No machine factor: budgets relative to a reference task in the same run; K1.14 Microsoft APM (Agent Package Manager)
Functions: f01 Install SE, f02 Register SE as an agent, f03 Remove SE, f04 Measure the machine, f08 Keep projects on SE's version
Crossing flows: installation, perf-factor, repo, state. Boundary flows: confirm, harness-entry, install-cmd, install-report, package, se-release, uninstall-cmd, upgrade-list
Why it is one element: change rate: install changes with harness releases, not with the method

### E2 Session and state
Options: K2.2 Harness session hooks plus default agent; K2.9 No state file: the state is read from the repository; K2.10 Checkpoint commit per step (HPC checkpoint and restart); K2.11 Dispatcher session; K2.5 Copier (`copier copy` / `copier update`); K2.12 Next step from the process model, not from the agent
Functions: f05 Start a session, f07 Create the project repository, f09 Record the project state, f10 Restore the project state, f11 Propose the next step, f18 Answer during long work
Crossing flows: installation, mode, repo, session, state, step-done. Boundary flows: identity, message, next-q, problem, proposal, remote-repo, reply, session-start, state-report
Why it is one element: hides one decision: where state lives (repository, checkpoint commits)

### E3 Guidance
Options: K3.12 Path-scoped guidance files; K3.16 Claude Code InstructionsLoaded hook; K3.18 VS Code chat customization Diagnostics and References; K3.21 Provenance frontmatter plus load ledger (own); K3.2 Agent Skills (`SKILL.md`, loaded on demand); K3.5 MADR / adr-tools; K3.11 A correction becomes a check; K2.7 House rules from code: Claude Code `/init`, Spec Kit constitution; K2.13 AGENTS.md as the one house-rules file
Functions: f06 Tell the project mode, f12 Load a step's guidance, f13 Ask and record decisions, f14 Keep corrections, f15 Explain the guidance
Crossing flows: config, decisions, installation, mode, repo, session, step-context. Boundary flows: answer, correction, explain-q, explanation, go, question
Why it is one element: hides one decision: the guidance format (skills, rules, AGENTS.md); moved K2.7 and K2.13 here because both write house rules, which are guidance

### E4 Registry and CLI
Options: K4.12 CLI generated from the component registry; K4.6 Task runner (`just`, go-task); K4.11 Steps as build targets; K4.10 Scaffold first: a tool writes the frame, the agent fills it
Functions: f16 Work through a step, f19 Run a tool, f36 Run a step without an agent
Crossing flows: decisions, installation, land-q, repo, step-context, step-done, step-output, test-q, work-order, work-result. Boundary flows: cli-cmd, cli-report
Why it is one element: exchangeable: the component registry generates the CLI and task targets (Q17, F34)

### E5 Delegation
Options: K4.2 Harness subagents and custom agents
Functions: f17 Hand work to workers
Crossing flows: work-order, work-result. Boundary flows: 
Why it is one element: split from step work: depends on the harness subagent feature and its depth setting, which change at the harness pace

### E6 Checks
Options: K5.17 contextgit; K5.2 Harness PreToolUse/PostToolUse hooks; K5.3 Vale, plus the Vale agent-tools plugin; K5.9 Config-level severity, changed only by the person; K5.11 Ratchet baseline: findings may only shrink
Functions: f20 Guard manual steps, f21 Watch the work, f22 Review prose, f23 Trace requirements, f24 Keep findings, f27 Switch a rule off
Crossing flows: config, finding, findings, installation, mode, op-log, repo, step-output. Boundary flows: agent-action, agent-notice, switch-q, trace
Why it is one element: tested alone: each check has a deterministic input and finding

### E7 Test selection
Options: K6.2 pytest-testmon; K6.3 Go test cache plus `go list -deps`; K6.5 Jest `--onlyChanged` / `--changedSince`; K6.8 Background runner on change; K6.6 kern and quack test rules
Functions: f25 Select affected tests, f26 Run tests
Crossing flows: config, finding, perf-factor, repo, results, test-q, test-set. Boundary flows: 
Why it is one element: tested alone; one adapter per language

### E8 Land and release
Options: K7.3 Pre-push hook managers: lefthook, prek, pre-commit; K7.4 "Not rocket science" rule, run locally; K7.5 cocogitto (`cog bump`) / git-cliff; K7.8 Accepted deviations in the release record; K7.10 One release command: check, confirm, tag
Functions: f28 Land a change, f29 Check a release, f30 Tag a release
Crossing flows: config, finding, findings, installation, land-q, landing, overhaul-due, repo, results, test-set. Boundary flows: release-ok, release-q, release-report, tag
Why it is one element: hides one decision: what lands on main

### E9 Learning
Options: K8.13 Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app); K8.3 ccusage; K8.9 Repeated-sequence miner; K8.11 Overhaul inside every retro; K8.7 Anthropic skill-creator
Functions: f31 Extract step costs, f32 Run a retro, f33 Propose a tool, f34 Build a tool, f35 Run an overhaul
Crossing flows: config, findings, installation, landing, op-log, overhaul-due, repo. Boundary flows: accept, agent-log, overhaul, retro, tool-proposal
Why it is one element: change rate: retro methods change after each retro

Flow loops between elements (a pair that sends flows both ways): E1 Installer and E2 Session and state; E2 Session and state and E3 Guidance; E3 Guidance and E6 Checks; E4 Registry and CLI and E5 Delegation; E6 Checks and E7 Test selection; E6 Checks and E8 Land and release; E7 Test selection and E8 Land and release

## Assumptions already in the RAID register
- A7: One package with two manifests (Agent Plugins 1.0, Claude plugin.json) registers SE in both harnesses (now: APM writes each harness format).
- A8: A hook can refuse `git push --no-verify` in both harnesses.
- A9: Language-native test selection gives one deterministic interface for Python, Go and TypeScript.
- New: nested subagents need a spawn depth of at least 3 in each harness (Claude Code CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH; Copilot CLI default 4; VS Code off by default).

## Allocation of qualities that no function carries
- Q1 on E3 Guidance, E4 Registry and CLI, E7 Test selection: guidance loads on demand; frequent work runs as tools; tests run only where affected. Budget: "ratio, not split: at most 80% of a plain agent's time on the benchmark"
- Q2 on E1 Installer, E2 Session and state, E3 Guidance, E6 Checks, E7 Test selection, E8 Land and release: the three timed paths cross these elements. Budget: {"install 5 min": {"E1 Installer: dependencies by winget or apt": "3 min", "E1 Installer: APM install and plugin register": "1 min", "reserve": "1 min"}, "next step 30 s": {"E2 Session and state: read state and the process model": "5 s", "E3 Guidance: load the step guidance": "5 s", "the agent's answer": "20 s"}, "land 5 min": {"E6 Checks: checks on the change": "1 min", "E7 Test selection: selected tests": "2 min", "E8 Land and release: merge, gate, push": "1 min", "the agent's request and reply": "1 min"}}
- Q11 on E7 Test selection: E7 runs SE's own suite. Budget: {"each of the 9 elements' tests": "13 s", "reserve": "3 s"}
- Q10 on E6 Checks, E9 Learning: severity per rule in one config (K5.9); a retro proposes removals (K8.11). Budget: none
- Q13 on E3 Guidance, E1 Installer: guidance in Agent Skills and AGENTS.md, read by both harnesses; APM writes each harness's format. Budget: none
- Q15 on E4 Registry and CLI, E5 Delegation: the task runner and the worker report progress; the dispatcher session answers meanwhile. Budget: "not split: progress at least once a minute from each long operation"
- Q17 on E4 Registry and CLI: a component registers itself; the CLI and task targets are generated from the registry (K4.12). Budget: none
- Q3 on E2 Session and state, E6 Checks: E2 knows the project mode; E6's tool hooks refuse writes in a foreign project. Budget: none
- Q4 on E1 Installer: the README holds the one install line. Budget: none
- Q5 on E4 Registry and CLI, E6 Checks: cli-report carries the cause and the remedy; each finding names its fix. Budget: none
- Q8 on E9 Learning, E1 Installer: usage data stays in local files (ccusage, Copilot OpenTelemetry file export); the installer sends nothing. Budget: none

## Quality requirements (judge each one)
- Q1 (Performance: time behaviour, 5a): SE should let an agent finish the benchmark problem in at most 80%* of the time a plain agent needs, at equal quality.
- Q2 (Performance: time behaviour, 4 and 5a): On the reference machine, SE shall:
- finish the install line on a clean machine within 5 minutes*
- answer "what do we do next?" within 30 seconds*
- land a one-file change whose tests pass within 5 minutes* of the agent's request
- Q3 (Compatibility: co-existence, 5a): SE shall change no file in a foreign project unless a person asks for the change.
- Q4 (Interaction: learnability, 4): SE shall provide a person who has never used SE with the ability to reach a running session using only the README.
- Q5 (Interaction: user error protection, 5a): When SE refuses or fails, SE shall name the cause and one action that resolves it.
- Q6 (Reliability: faultlessness, 6): When SE moves to another version, SE shall bring every SE project to that version without manual migration.
- Q7 (Security: integrity, 3): SE shall install only from its own repository and from official package sources.
- Q8 (Security: confidentiality, 4 and 5a): SE shall send project content only to the person's agent and to the project's own repository.
- Q9 (Security: accountability, 5b): When SE tags a release, SE shall list in it every rule that is switched off.
- Q10 (Maintainability: modifiability, 1 and 6): SE shall let a person remove a guardrail without changing any other guardrail or tool.
- Q11 (Maintainability: testability, 1): On the reference machine, SE's full test suite should finish within 2 minutes*.
- Q12 (Flexibility: installability, 4): SE shall install on Windows 11 and on the current Ubuntu LTS*.
- Q13 (Flexibility: adaptability, 6): SE shall be able to support another harness without a change to its guidance.
- Q14 (Maintainability: analysability, 1 and 5a): SE shall log every operation and every finding with a timestamp on the same clock as the agent's transcript.
- Q15 (Interaction: self-descriptiveness, 5a): If an operation takes longer than 1 second*, then SE shall report its progress at least once a minute*.
- Q16 (Safety: operational constraint, 5a and 8): SE shall change nothing outside its own installation and the project's repository unless a person asks for it.
- Q17 (Maintainability: modularity, 5a): SE shall consist of components that a person can add, remove or reorder without a change to any other component.