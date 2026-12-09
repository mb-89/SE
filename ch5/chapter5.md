---
title: "Chapter 5 outputs: first pass on SE itself"
date: 2026-12-07
---

# Chapter 5 outputs: first pass on SE itself

Files: the 5.1 note with the pugh fence is [[5.1-pugh]]; the spike is [[spikes]]; the decision records are [[5.4-records]]. Data: `marks.json`, `marks-grafts.json`, `winner.json`, `elements.json`, `measure.json`, `allocation.json`, `walk.json`. Tools: `tools/pugh.py`, `ch5/arch.py`, `ch5/step55.ts`.

## 5.1 Pugh matrix

Marks against L0 by a fresh agent; W is the declared winner after 5.3.

| Criterion | Weight | L0 | L1 | L2 | L3 | L4 | W |
|---|---|---|---|---|---|---|---|
| Speed | 3 | 0 | +1 | +1 | -1 | +0 | +1 |
| Guidance | 3 | 0 | +2 | +1 | +0 | +0 | +2 |
| Guardrails | 3 | 0 | +1 | +0 | -1 | +1 | +2 |
| Lean output | 3 | 0 | +1 | +1 | +0 | +0 | +1 |
| Tools | 2 | 0 | +1 | +2 | -1 | +0 | +2 |
| Removable rules | 2 | 0 | +1 | +0 | -1 | +0 | +1 |
| Harness portability | 2 | 0 | +1 | +2 | +1 | +1 | +2 |
| Modularity | 2 | 0 | +1 | +0 | +0 | -1 | +1 |
| Delegation | 1 | 0 | +1 | +1 | -2 | +1 | +1 |
| State and recovery | 1 | 0 | +1 | +1 | +1 | +0 | +2 |
| Without an agent | 1 | 0 | +1 | +2 | +0 | -1 | +2 |
| **Total** | | 0 | 26 | 21 | -9 (veto) | 3 | 35 |

Suggestion: **W**
Pareto front: W
Weak spots of the suggestion: none
Smallest weight change that flips or ties: none
One-step marks that flip or tie: none
No candidate differs on: none

Vetoes: L3: Breaks hard requirements by design: K4.9 one agent breaks C1 to C4 and F19; K8.12 no learning loop breaks F23 and F25; K6.7 run-all breaks F29; K5.10 landing-only checks break F10.

## 5.2 Spikes

## Spike 1: nested subagents (C1 three tiers on harness subagents)
- Claim: in Claude Code, a subagent can start its own subagent, so the SE agent → integrator → worker tiers of C1 run on harness subagents (K4.2), as L1, L2 and L4 assume.
- Why it can change the decision: if false, every candidate built on K4.2 breaks C1 (a veto), and only L0 (own worker sessions) is left.
- Prediction: a subagent with the full tool set starts one subagent; that subagent writes `ch5/spike1/worker.txt`.
- Refuted when: the subagent has no agent tool, or the call fails, or the file does not appear.
- Budget: 2 minutes, about 30k tokens. Copilot: a web check of its docs, no run.
- Run 1 (this cloud session, general-purpose subagent): no agent tool. Cause: the environment sets `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH=1`.
- Run 2 (`claude -p`, Claude Code 2.1.337, depth set to 3): main → subagent → subagent → worker; levels 0 to 2 had the Agent tool; the worker wrote `spike1/worker.txt`. About 2 minutes.
- Copilot, by its docs (not run): the CLI allows nesting, `COPILOT_SUBAGENT_MAX_DEPTH` default 4 (docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference); VS Code has it off by default (`chat.subagents.allowInvocationsFromSubagents`).
- Result: **survived**, with a condition. The three tiers need a spawn depth of at least 2 below the SE agent; a harness or environment can set it lower (this cloud environment sets 1). New assumption for the RAID register: SE's install sets or checks the depth setting in both harnesses. Delegation marks stay; no veto.


## 5.3 Selection

- Kept G1: K4.11 steps as build targets and K4.10 scaffold first: Tools and Without an agent +1 each; shipped patterns
- Kept G4: K1.14 Microsoft APM in place of K1.13: Harness portability and State and recovery +1 each; APM writes hooks, rules, agents, skills and MCP for both harnesses, installs by pip, WinGet or Scoop, release 0.39.4 of 2 Dec 2026
- Kept G5: K5.21 harness OS sandbox (added at Gate 5): Guardrails +1; the operating system refuses writes outside the working folder, so the guard does not depend on parsing shell; the K5.2 hook stays the guard where no sandbox exists (Claude Code on native Windows)
- Dropped G2: K4.4 MCP tool runner: no mark changes; MCP schemas may load into every session
- Dropped G3: K5.13 Vectimus: beta, last release July 2026, Copilot surface unclear; with G4 in, Harness portability is already +2
- Declared winner W: L1 with G1, G4, G5 (35 against L1's 26). Line: K2.13, K3.12, K3.16, K3.18, K3.21, K5.17, K8.13, K1.1, K1.2, K1.3, K1.12, K2.2, K2.9, K2.10, K2.11, K3.2, K3.5, K3.11, K4.2, K4.6, K5.2, K5.3, K5.9, K5.11, K6.2, K6.3, K6.5, K6.8, K6.6, K7.3, K7.4, K7.5, K7.8, K8.3, K8.9, K8.11, K2.7, K2.5, K2.12, K7.10, K8.7, K4.12, K1.14, K4.10, K4.11, K5.21.

## 5.4 Decision records

In [[5.4-records]]; DEC2 to DEC9 go to the RAID register.

## 5.5 Element structure

| Element | Options | Functions | Crossing flows | Depth | Driver |
|---|---|---|---|---|---|
| E1 Installer | K1.1, K1.2, K1.3, K1.12, K1.14 | f01, f02, f03, f04, f08 | installation, perf-factor, repo, state | 0.42 | change rate: install changes with harness releases, not with the method |
| E2 Session and state | K2.2, K2.9, K2.10, K2.11, K2.5, K2.12, K5.23, K5.24, K2.20, K2.21, K5.9 | f05, f06, f07, f09, f10, f11, f18, f27, f37 | config, house-rules, installation, mode, op-log, repo, state, step-done | 0.43 | hides one decision: where state lives (repository, checkpoint commits). Moves: f08 to E1 (the APM lock pins the version), f16 to E4 (the step runner); f11 stays here (next step from the process model); f06 Tell the project mode from E3 (5.6 walk: one owner of the mode); feed forward of stories 3.1 and 3.2 (8 Dec): f27 Change a setting from E6 (the project settings live in the marker file, so the settings and the mode have one owner), f37 Feed a change forward new |
| E3 Guidance | K3.12, K3.16, K3.18, K3.21, K3.2, K3.5, K3.11, K2.7, K2.13 | f12, f13, f14, f15 | config, decisions, house-rules, installation, mode, step-context | 0.33 | hides one decision: the guidance format (skills, rules, AGENTS.md); moved K2.7 and K2.13 here because both write house rules, which are guidance |
| E4 Registry and CLI | K4.12, K4.6, K4.11, K4.10 | f16, f19, f36 | decisions, installation, land-q, repo, step-context, step-done, step-output, test-q, work-order, work-result | 0.25 | exchangeable: the component registry generates the CLI and task targets (Q17, F34) |
| E5 Delegation | K4.2 | f17 | config, work-order, work-result | 0.33 | split from step work: depends on the harness subagent feature and its depth setting, which change at the harness pace |
| E6 Checks | K5.17, K5.2, K5.3, K5.11, K5.21 | f20, f21, f22, f23, f24, f38 | config, finding, findings, installation, mode, op-log, repo, step-output | 0.45 | tested alone: each check has a deterministic input and finding. Moves: feed forward of story 3.1 (8 Dec): f27 Change a setting to E2 |
| E7 Test selection | K6.2, K6.3, K6.5, K6.8, K6.6 | f25, f26, f39 | config, finding, perf-factor, repo, results, test-q, test-set | 0.29 | tested alone; one adapter per language |
| E8 Push and release | K7.3, K7.4, K7.5, K7.8, K7.10 | f28, f29, f30 | config, finding, findings, installation, land-q, landing, overhaul-due, repo, results, test-set | 0.21 | hides one decision: what lands on main |
| E9 Learning | K8.13, K8.3, K8.9, K8.11, K8.7 | f31, f32, f33, f34, f35 | config, findings, installation, landing, op-log, overhaul-due, repo | 0.42 | change rate: retro methods change after each retro |

Loops left: E4 Registry and CLI and E5 Delegation; E7 Test selection and E8 Push and release, each a call and its result. State, config and findings are repository files.

## 5.6 Allocation and fit

Trace: 39 of 39 functional requirements reach an element through their functions; 18 other requirements also reach through functions; 16 qualities are named on elements:

| Req | On | How | Budget |
|---|---|---|---|
| Q1 | E3 Guidance, E4 Registry and CLI, E7 Test selection, E2 Session and state, E6 Checks | guidance loads on demand; frequent work runs as tools; tests run only where affected; SE's own overhead per use has a limit per element | ratio: at most 80% of a plain agent's time on the end-to-end benchmark (reference task, with and without SE; at gates and releases); overhead per use, measured without an agent on each change: E6 Checks: hook per tool call 0.2 s, E2 Session and state: checkpoint commit per step 1 s, E6 Checks: Vale on a changed file 1 s, E6 Checks: trace check 2 s, E3 Guidance: load step guidance 5 s (see Q2) |
| Q2 | E1 Installer, E2 Session and state, E3 Guidance, E6 Checks, E7 Test selection, E8 Push and release | the three timed paths cross these elements | install 5 min: E1 Installer: dependencies by winget or apt 3 min, E1 Installer: APM install and plugin register 1 min, reserve 1 min; next step 30 s: E2 Session and state: read state and the process model 5 s, E3 Guidance: load the step guidance 5 s, the agent's answer 20 s; push to dev 5 min: E6 Checks: checks on the change 1 min, E7 Test selection: selected tests 2 min, E8 Push and release: merge, gate, push 1 min, the agent's request and reply 1 min |
| Q11 | E7 Test selection | E7 runs SE's own suite | each element's tests (10 elements): 11 s; reserve: 10 s |
| Q10 | E2 Session and state, E6 Checks, E9 Learning | severity per rule in the settings (K5.9, E2); the rules declare their levels (E6); a retro proposes removals (K8.11) |  |
| Q13 | E3 Guidance, E1 Installer | guidance in Agent Skills and AGENTS.md, read by both harnesses; APM writes each harness's format |  |
| Q15 | E4 Registry and CLI, E5 Delegation | the task runner and the worker report progress; the dispatcher session answers meanwhile | not split: progress at least once a minute from each long operation |
| Q17 | E4 Registry and CLI | a component registers itself; the CLI and task targets are generated from the registry (K4.12) |  |
| Q3 | E2 Session and state, E6 Checks | E2 knows the project mode; in a foreign project SE's own writers (checkpoints, house rules, findings, logs) ask it and write nothing, and E6's guard does not fire, so the agent works as the project's house rules say (UC6) (CR-9) |  |
| Q4 | E1 Installer | the README holds the one install line |  |
| Q5 | E4 Registry and CLI, E6 Checks | cli-report carries the cause and the remedy; each finding names its fix |  |
| Q8 | E9 Learning, E1 Installer | usage data stays in local files (ccusage, Copilot OpenTelemetry file export); the installer sends nothing |  |
| Q7 | E1 Installer | the installer takes only SE's own repository and official sources (winget, apt, PyPI, Scoop, npm, crates.io) and refuses any other; the APM lockfile pins commit and SHA-256 per file and `apm install --frozen` refuses drift; the curl | sh routes are pruned |  |
| Q16 | E6 Checks, E1 Installer | the harness sandbox (K5.21) refuses writes outside the working folder at the operating-system level; where no sandbox exists (Claude Code on native Windows), the path guard in the tool hooks (K5.2) refuses them; the installer writes harness settings only after the person confirms (f01 confirm); in a foreign project the path guard does not fire (UC6, CR-9), so there only the sandbox refuses them |  |
| Q14 | E9 Learning, E4 Registry and CLI, E6 Checks | E9 owns one operation log in the project (`.se/op.log`, C06); the CLI logs each command and the hooks log each tool call and finding, each line with an ISO 8601 UTC timestamp from the system clock, the clock the harness transcript uses |  |
| C8 | E1 Installer, E2 Session and state, E3 Guidance, E4 Registry and CLI, E5 Delegation, E6 Checks, E7 Test selection, E8 Push and release, E9 Learning, E10 Outside | every element keeps the border: only E10 reaches the outside (CR-3) |  |
| C9 | E10 Outside, E7 Test selection | E10 holds the I/O modules' suites; E7 runs every contract suite (CR-3) |  |
| F40 | E2 Session and state, E7 Test selection, E10 Outside | E2 compares the operating system (C44) with the systems the installed release was tested on (C01) at session start; E7 runs the OS door's suite in the background; E10 holds the OS door and its suite (CR-12) |  |

Quality walk by a fresh agent (run twice: the first walk found Q7, Q14, Q16 unaddressed and 5 cycles; sent back to 5.5 and fixed):

| Req | Damage | Verdict | Carried by, or hinge | Fitness test |
|---|---|---|---|---|
| Q3 | H | at risk | E2 Session and state f06 Tell the project mode (single owner) + E6 Checks K5.2 tool hooks refuse writes in a foreign project Hinge: The new path guard does not help here: a foreign project is inside 'the repository', so only the mode check protects it. The hooks must find the target of every shell command, and SE's own writers outside the hooks (E2 K2.10 checkpoint commits, E3 K2.7 /init, K2.13 AGENTS.md) must also read the mode | Run a scripted SE session in a fixture foreign repo and assert git status is clean and no new commit exists |
| Q6 | H | at risk | E1 Installer f08 Keep projects on SE's version (upgrade-list) + E2 K2.5 Copier update + E2 K2.9 no state file Hinge: copier update merges the template into every project without conflicts; a project that edited a template file gets a merge conflict, which is manual migration | For each released SE version, create a fixture project, run the upgrade to the new version, assert no conflict markers and the project's checks pass |
| Q7 | H | addressed | E1 Installer: allowlist of SE's own repository plus winget, apt, PyPI, Scoop, npm and crates.io, everything else refused; K1.14 APM lockfile pins commit and SHA-256 per file and `apm install --frozen` refuses drift; curl | sh routes removed | Parse the install manifest and lockfiles and assert every source URL is in the allowlist (SE repo, winget, apt, the official registries) and every package has a pinned hash |
| Q8 | H | at risk | E9 Learning K8.3 ccusage and K8.13 Copilot OpenTelemetry file export (local files) + E1 Installer sends nothing Hinge: The Copilot OpenTelemetry exporter stays set to a local file, not an OTLP endpoint, and no tool (Vale plugin, contextgit, APM) sends project content to a third party | Run a scripted session in a network sandbox and assert outbound connections go only to the agent API host and the project's git remote |
| Q16 | H | at risk | E6 Checks K5.2 path guard in the tool hooks refuses writes and shell commands that target a path outside the installation and the repository, in every project; E1 Installer writes harness settings only after the person confirms Hinge: The guard can find the target path of every shell command (redirects, scripts, `python -c`, variables make this hard), and SE's own tools stay inside the two areas: the E7 K6.3 Go build cache, npm/pip caches and Vale styles write under the user's home by default | In a container, snapshot the file system outside the repo and the SE install folder, run install plus a session, assert no other file changed |
| Q1 | M | at risk | E3 Guidance K3.2 Agent Skills on demand + E4 K4.12/K4.6 frequent work as tools + E7 K6.2/K6.3/K6.5 affected tests only Hinge: SE's own overhead (hooks on every tool call, checks, checkpoint commits, guidance loading) is smaller than what on-demand guidance, tools and test selection save | Run the benchmark problem with and without SE N times each and assert median time ratio <= 0.8 at equal quality score |
| Q2 | M | at risk | E1 K1.14 APM install (3+1 min), E2 K2.9/K2.12 state and next step from the repo and process model (5 s), E3 K3.2 step guidance (5 s), E6+E7+E8 K7.4 local land (1+2+1 min) Hinge: The parts SE does not control fit their share: winget/apt download time (3 min) and the agent's answer (20 s, 1 min); also K1.12 (budgets relative to a reference task) must agree with 'on the reference machine' | On the reference machine, time the three paths (clean-VM install, 'what next?' query, one-file land) and assert 5 min, 30 s, 5 min |
| Q5 | M | at risk | E4 Registry and CLI cli-report (cause and remedy) + E6 Checks (each finding names its fix) Hinge: Every refusal and failure goes through one of these two formats; refusals and failures in E1 (install), E2 (session start, restore), E8 (release refused) and harness hook refusals (agent-notice) are not allocated | Inject a failure in each registered operation and assert the output holds a cause and a remedy field that is not empty |
| Q9 | M | addressed | E8 Push and release K7.8 accepted deviations in the release record + K7.10 one release command, reading E2 K5.9 config-level severity (project layer only) | Switch off a rule in a fixture project and in a chat switch off a second and land a violation of it, run the release command, assert the release record lists the first rule and the release refuses the tag for the violation of the second |
| Q10 | M | addressed | E2 Session and state K5.9 severity per rule in the settings, changed only by the person + E9 K8.11 retro proposes removals | For each rule, switch it off in the config only and assert all other guardrail tests still pass and no other file changed |
| Q12 | M | at risk | E1 Installer: dependencies by winget or apt + K1.14 APM Hinge: Every tool and every hook script runs on Windows 11 as well as Ubuntu (Vale, lefthook/prek, cocogitto, contextgit, ccusage, pytest-testmon, hook shell scripts) | CI matrix on Windows 11 and current Ubuntu LTS runs the README install line and a smoke session |
| Q13 | M | at risk | E3 Guidance K3.2 Agent Skills + K2.13 AGENTS.md read by both harnesses; E1 K1.14 APM writes each harness format Hinge: A new harness reads Agent Skills and AGENTS.md; E3 also uses harness-only options (K3.16 Claude Code InstructionsLoaded hook, K3.18 VS Code diagnostics) and E5/E6 depend on harness subagents and hooks | Lint all guidance files and assert they name no harness-specific tool, hook or setting |
| Q14 | M | addressed | E9 Learning owns one operation log in the project (`.se/op.log`, C06); E4 K4.12 CLI logs each command; E6 K5.2 hooks log each tool call and finding; ISO 8601 UTC timestamps from the system clock | Run a scripted session and assert every operation and finding has a log line whose timestamp is within 1 s of the matching transcript entry |
| Q15 | M | at risk | E4 K4.6 task runner and E5 K4.2 worker report progress; E2 K2.11 dispatcher session answers meanwhile Hinge: Task runners (just, go-task) and harness subagents emit progress during work; subagents usually return only at the end. Long operations in E1 (install 5 min), E7 (tests) and E8 (land) are not allocated | Wrap each operation over 1 s with a slow fake and assert the gap between progress lines is at most 60 s |
| Q17 | M | at risk | E4 Registry and CLI K4.12 (components register themselves; CLI and task targets generated) + state, config and findings as repository files that elements read directly Hinge: With the cycles gone, components are coupled by shared file formats (K5.9 config, K5.11 findings, the E9 log) and by direct calls: E8 calls E6 and E7, so E8 must still work when E6 or E7 is removed; reordering still means editing the K2.12 process model | For each component, remove it from the registry, regenerate, and assert the other components' tests pass with no change to their files |
| Q4 | L | at risk | E1 Installer: README holds the one install line (K1.14 APM, K1.2 marketplace) Hinge: One line works on both Windows (winget) and Ubuntu (apt) and in both harnesses, and the harness is already installed and signed in | On a clean VM per OS, run the README install line and assert a session starts and answers 'what next?' |
| Q11 | L | at risk | E7 Test selection runs SE's own suite: 10 elements x 11 s + 10 s reserve; the fakes of E10 keep each element in memory (CR-3) Hinge: Each element's tests finish in 11 s (10 elements, 10 s reserve), which needs fakes for slow parts (E1 real install takes minutes, E8 git push and tag, E5 real subagents) | CI job times the full suite on the reference machine and fails above 120 s |

Biggest risks: (1) Harness tool hooks are now the single guard for Q3, Q16 and Q14 (A8): a hook that does not fire in one harness, or a shell command whose target it cannot parse, lets SE write where it must not. (2) Platform and tool spread: many tools from several ecosystems put Q12 and the 5-minute install at risk, and their default caches under the user's home conflict with the Q16 path guard. (3) Harness-feature dependence: nested subagents (depth >= 3, off by default in VS Code), subagent progress and harness-only guidance hooks may not exist equally in both harnesses, so Q13, Q15 and delegation can fail.

## RAID additions

| ID | Type | Entry | P | I | From |
|---|---|---|---|---|---|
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
| R10 | Risk | Q2 at risk: The parts SE does not control fit their share: winget/apt download time (3 min) and the agent's answer (20 s, 1 min); also K1.12 (budgets relative to a reference task) must agree with 'on the reference machine' | 3 | 3 | 5.6 walk |
| R11 | Risk | Q5 at risk: Every refusal and failure goes through one of these two formats; refusals and failures in E1 (install), E2 (session start, restore), E8 (release refused) and harness hook refusals (agent-notice) are not allocated | 3 | 3 | 5.6 walk |
| R12 | Risk | Q12 at risk: Every tool and every hook script runs on Windows 11 as well as Ubuntu (Vale, lefthook/prek, cocogitto, contextgit, ccusage, pytest-testmon, hook shell scripts) | 3 | 3 | 5.6 walk |
| R13 | Risk | Q13 at risk: A new harness reads Agent Skills and AGENTS.md; E3 also uses harness-only options (K3.16 Claude Code InstructionsLoaded hook, K3.18 VS Code diagnostics) and E5/E6 depend on harness subagents and hooks | 3 | 3 | 5.6 walk |
| R14 | Risk | Q15 at risk: Task runners (just, go-task) and harness subagents emit progress during work; subagents usually return only at the end. Long operations in E1 (install 5 min), E7 (tests) and E8 (land) are not allocated | 3 | 3 | 5.6 walk |
| R15 | Risk | Q17 at risk: With the cycles gone, components are coupled by shared file formats (K5.9 config, K5.11 findings, the E9 log) and by direct calls: E8 calls E6 and E7, so E8 must still work when E6 or E7 is removed; reordering still means editing the K2.12 process model | 3 | 3 | 5.6 walk |
| R16 | Risk | Q4 at risk: One line works on both Windows (winget) and Ubuntu (apt) and in both harnesses, and the harness is already installed and signed in | 3 | 2 | 5.6 walk |
| R17 | Risk | Q11 at risk: Each element's tests finish in 11 s (10 elements, 10 s reserve), which needs fakes for slow parts (E1 real install takes minutes, E8 git push and tag, E5 real subagents) | 3 | 2 | 5.6 walk |

## 5.7 Gate preparation (the author's pass)

- Every step has its outputs. Ok.
- The one doubt that could veto the winner (nested subagents, C1) was spiked; no guessed mark flips the winner (tool). Ok.
- The matrix computes the winner against what exists today (L0). Ok.
- Graft check: 4 grafts, 2 kept, 2 dropped, each with its reason. Ok.
- Each architectural decision has a record: DEC2 to DEC9. Ok.
- Each function on one element; each crossing flow typed; each element names its driver. Ok.
- Every requirement reaches the structure; the budgets add up (install 5 min, next step 30 s, landing 5 min, suite 2 min). Ok.
- Each quality has a fresh agent's verdict: 4 addressed, 13 at risk (R5 to R17), 0 unaddressed. Ok.
- Effort: about 12 minutes wall clock; workers about 540k tokens (scoring 214k, walk 154k, docs check 109k, spike 62k) plus one `claude -p` run.