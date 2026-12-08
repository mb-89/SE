---
title: "Step 4.3 option search: gap search (second searcher)"
step: "4.3"
input: "functions.json, options-prior-art.md, options_own.json"
date: 2026-12-07
---

# Step 4.3 option search: gap search

A second, independent search for options that `options-prior-art.md` and `options_own.json` do not list. The focus is on 2025 and 2026 changes. Nothing is scored here.

**How to read this**

- **Evidence:** shipped (released, in use), shown (demo or measured), described (written down only), idea (not found written down).
- **Constraint codes:** Q12 Windows 11 and Ubuntu LTS; Q7 official sources only; C6 deterministic tests during work; C7 landing checks run locally; IF1 Claude Code and Copilot; IF3 Obsidian Markdown; F12 SE never switches a rule off itself.
- **"Update"** marks a row that changes an option already listed (new facts, not a new option). Counts below are new options only.
- Web search on 2026-12-07 (20 searches, plus page fetches of the key sources). Sources marked "secondary" are third-party write-ups; vendor claims are marked.

## K1 Install and remove (f01–f04)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Agent Plugins 1.0 (open plugin standard) | Vendor-neutral package of skills (`skills/`) and MCP servers (`mcp.json`) with a root `plugin.json` that carries `$schema: https://agent-plugins.org/schemas/1.0.0/plugin.schema.json`. Published 2026-08-06 with AWS, Anysphere, Microsoft, OpenAI and Vercel; Google joined as maintainer. Copilot-only parts (agents, commands, rules, hooks) go in `com.github.copilot/`, which other clients ignore. Read by VS Code, Copilot CLI, Copilot SDK and the Copilot app. | https://github.blog/changelog/2026-08-12-agent-plugins-1-0-in-vs-code-copilot-cli-and-the-copilot-app ; https://code.visualstudio.com/docs/agents/reference/agent-plugin-reference ; https://vercel.com/blog/introducing-agent-plugins | f01, f02, f03 | shipped (GA in Copilot) | IF1 open: no source found that Claude Code reads the 1.0 manifest. Hooks and agents are not portable, so SE would still need `.claude-plugin/plugin.json` beside it. VS Code reads both formats. |
| Microsoft APM (Agent Package Manager) | `apm.yml` declares skills, instructions, prompts, agents, plugins and MCP servers with `targets: [copilot, claude, ...]`. `apm install` writes each item in each harness's format. `apm.lock.yaml` pins commit and SHA-256 per file; `--frozen` refuses drift; `apm audit` diffs lock vs tree; `apm approve` records which packages may deploy hooks or MCP servers. Lock exports to CycloneDX/SPDX. | https://github.com/microsoft/apm ; https://microsoft.github.io/apm/reference/lockfile-spec/ | f01, f02, f08 (per-project pin), f03 partly | shipped | Q7: only if installed by pip (PyPI), WinGet or Scoop; the `curl \| sh` and `irm \| iex` routes are scripts. Q12 ok (native Windows binary). Uninstall of packages not documented. |
| Enterprise-managed plugins in VS Code | An organisation pushes a fixed plugin set to its users' VS Code. | https://github.blog/changelog/2026-06-05-enterprise-managed-plugins-in-vs-code-in-public-preview/ | f01, f02 | shipped (public preview) | IF1: Copilot only; needs an enterprise plan. |
| Update: Copilot hook entries per OS | Hook entries carry `bash`, `powershell` and a cross-platform `command` fallback; the cloud agent honours only `bash`. | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference | f02 | shipped | none |

No new option found for f04 (Measure the machine).

**Pruned (K1)**

- APM's `curl | sh` and PowerShell `irm | iex` install routes (Q7). The PyPI/WinGet routes are fine.

## K2 Session and project state (f05–f11, f18)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| AGENTS.md as the one house-rules file | Copilot reads `AGENTS.md` anywhere in the repo, nearest file wins. Claude Code (2.1.277+, changelog 2026-09-18) reads `AGENTS.md` when no CLAUDE.md exists; a "Project instructions" mode in `/config` can load both. One file then serves both harnesses. | https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions ; https://claude.com/changelog/claude-code-reads-agents-md | f06, f12 | shipped | none found. Caveat (secondary, devops.com): AGENTS.md loaded this way does not show in `/memory` or `/context` and does not fire InstructionsLoaded. |
| Copilot reads a root CLAUDE.md | GitHub docs: "Alternatively, you can use a single `CLAUDE.md` or `GEMINI.md` file stored in the root of the repository." The reverse direction of the row above. | https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions | f06, f12 | shipped | none; which Copilot surfaces read it is not stated on that page. |
| GSD (get-shit-done) | Spec and context framework for Claude Code (now 14 runtimes, per secondary source). Six phases as commands (init, discuss, plan, execute, verify, ship); planning state kept in Markdown files in the repo; fresh contexts per plan to fight "context rot". `npx get-shit-done-cc@latest`. | https://github.com/gsd-build/get-shit-done ; https://www.mintlify.com/gsd-build/get-shit-done/introduction | f05, f09, f10, f11, f13, f16 | shipped (MIT) | none found; maintenance status unclear (one blog says abandoned, 2026 articles say active). |
| AWS AI-DLC Workflows 2.0 | Adaptive workflow rules (inception, construction, operation) that the agent follows; outputs and state go to `aidlc-docs/` Markdown in the repo. Open source, GA 2.0. | https://github.com/awslabs/aidlc-workflows ; https://aws.amazon.com/blogs/devops/open-sourcing-adaptive-workflows-for-ai-driven-development-life-cycle-ai-dlc | f09, f10, f11, f12, f13 | shipped | IF1: check that rule files exist for both Claude Code and Copilot (not confirmed here). |
| APM `apm install --frozen` / `apm audit` for version keeping | The project pins its agent setup (SE version included) in a lockfile; audit shows drift. | https://github.com/microsoft/apm | f08 | shipped | see K1 |

**Pruned (K2)**

- Copilot Memory as the project-state store: state lives in GitHub's service, not in the repo (IF3), and is Copilot only (IF1). See K3.

## K3 Step guidance (f12–f15)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Path-scoped guidance files | Copilot `*.instructions.md` with an `applyTo` glob; Claude Code `.claude/rules/*.md`, loaded lazily when matching files are touched. Guidance arrives per path instead of per session. | https://code.visualstudio.com/docs/agents/agent-troubleshooting/troubleshooting ; https://code.claude.com/docs/en/memory | f12 | shipped | none; two formats to generate. |
| Update: Agent Skills is now an AAIF standard | Anthropic donated Agent Skills (name, spec, `agentskills.io`) to the Agentic AI Foundation (Linux Foundation, home of MCP) on 2026-10-22. VS Code documents skills support. | https://claude.com/changelog/agent-skills-agentic-ai-foundation ; https://code.visualstudio.com/docs/agent-customization/agent-skills | f12 | shipped | none |
| Copilot Memory | Repo-scoped memories the agent learns, shared across Copilot CLI, cloud agent, code review; GA 2026-10; repo off switch; "dreaming" consolidation in preview. | https://docs.github.com/en/copilot/concepts/prompting-and-context/copilot-memory ; https://github.blog/changelog/2026-10-28-github-intelligence-puts-your-code-context-and-history-to-work | f14 | shipped | IF1 (Copilot only), IF3 (not in repo Markdown). Usable only as a side channel. |
| Claude Code `/insights` CLAUDE.md suggestions | Reads ~30 days of local transcripts; proposes rules for instructions the person keeps repeating. The person pastes them. | https://www.ssw.com.au/rules/use-claude-insights (secondary) | f14 (correction → proposal), see K8 | shipped (Claude only; community docs) | IF1 (Claude only); model-based, so only as a proposal. |
| GSD `discuss` phase | Asks the person questions before planning and writes the answers to a context file. | https://www.mintlify.com/gsd-build/get-shit-done/introduction | f13 | shipped | none |

f15 is handled in its own section below.

## K4 Step work (f16, f17, f19)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Claude Agent SDK | Library with the same agent loop, tools, hooks, skills and subagents as Claude Code. Skills come from `.claude/skills/`; `settingSources` must be set or CLAUDE.md, skills and project hooks are not found. SE could host its own step runner. | https://code.claude.com/docs/en/agent-sdk/agent-loop ; https://code.claude.com/docs/en/agent-sdk/claude-code-features | f16, f17, f19, f18 | shipped | IF1 alone (Claude only); pair with the Copilot SDK. |
| GitHub Copilot SDK | Public preview since 2026-04. Custom agents (name, prompt, tools) with runtime delegation to sub-agents by description; Fleet mode runs sub-agents in parallel; hooks incl. `onPreToolUse` (allow, deny, modify); built-in OpenTelemetry. Sub-agents do not inherit skills. | https://github.blog/changelog/2026-04-07-copilot-sdk-in-public-preview/ ; https://docs.github.com/en/copilot/how-tos/copilot-sdk/features/custom-agents ; https://docs.github.com/en/copilot/how-tos/copilot-sdk/use-copilot-sdk/working-with-hooks | f16, f17, f18, f19 | shipped (preview) | IF1 alone (Copilot only); preview API may change. |
| Copilot `subagentStart` / `subagentStop` hooks | Hook events around each worker; SE can brief a worker or collect its result in a fixed form. | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference | f17 | shipped | none (Claude has SubagentStop; SubagentStart not checked here). |
| GSD execute with fresh context per plan | Each planned task runs in a new subagent context, then a verify phase. | https://github.com/gsd-build/get-shit-done | f16, f17 | shipped | none |

## K5 Checks (f20–f24, f27)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Vectimus (Cedar policies) | Translates hook payloads from Claude Code, Copilot, Cursor, Gemini CLI and Codex CLI into one request; Cedar decides, no model in the loop. Policies are files. | https://pypi.org/project/vectimus/ | f20, f21, f27 (policy file only the person edits) | shipped (young) | none found; maturity unverified. |
| Cupcake (OPA/Rego) | Policy layer on agent hooks; each proposed action is checked against Rego rules before it runs. OSS release Dec 2025. | https://github.com/eqtylab/cupcake | f20, f21 | shipped | IF1: Claude Code and Cursor listed, Copilot not. |
| Chock | One policy enforced three ways: git hook, CI gate, or native pre-tool hook. Claude Code native; Copilot via its own agent-hooks file. | https://pypi.org/project/chock/ | f20, f28 | shipped (young) | none found. |
| combra-guard | `guard.toml` plus Claude PreToolUse; fails closed when a detector errors. | https://pypi.org/project/combra-guard/ | f20 | shipped (young) | IF1 (Claude only). |
| Update: Copilot `preToolUse` `modifiedArgs` and more events | Besides allow/deny/ask, a hook can replace the tool's arguments (e.g. rewrite a raw `pytest` call to SE's test door instead of refusing). New events: `permissionRequest`, `postToolUseFailure`, `userPromptTransformed`, `preCompact`. | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference | f20, f21 | shipped | none |
| contextgit | Requirements, specs, ADRs, code and tests as nodes with IDs and upstream/downstream links in Markdown YAML frontmatter. `contextgit scan` builds an index; stale links flagged by checksum of upstream text; JSON output; optional MCP server (v1.2). | https://pypi.org/project/contextgit/ | f23 | shipped (performance claims are the author's) | none (frontmatter is Obsidian-friendly; PyPI). |
| tracey (Softleif, Rust) | Requirements in Markdown specs, IDs annotated in code; coverage report, reverse matrix, stale-reference check when spec text changes; `_rules.json` export; mdbook plugin. | https://gh.r-mj.com/Softleif/tracey (mirror) ; https://docs.rs/crate/mdbook-tracey/0.1.2 | f23 | shipped | Q7: install via cargo-binstall / crates.io (official registry) is fine. |
| tracey-cli (npm "Project Tracey") | Requirement IDs in Markdown frontmatter, annotated in code; tool builds trace links. | https://www.npmjs.com/package/tracey-cli | f23 | shipped (thin docs) | none found. |
| specre, SpecTrace, specgraph, MarkSpec | Further spec-to-code trace tools found in the same search (Rust, .NET, Markdown spec). Not inspected. | https://docs.rs/crate/specre/0.2.6 ; https://www.nuget.org/packages/spectrace.tool ; https://github.com/nthh/specgraph ; https://driftsys.github.io/markspec/guide/print.html | f23 | shipped (not inspected) | not checked. |
| Harness OS sandbox (Copilot CLI local sandbox; Claude Code sandbox) | The operating system limits writes of the agent's shell commands to the working folder, the Git metadata, temp folders and added folders; network through a proxy with allowed hosts; `git push` works through a credential proxy (Copilot). Claude Code on native Windows runs commands without it. Added from the Gate 5 review. | https://docs.github.com/en/copilot/how-tos/cloud-and-local-sandboxes/using-local-sandboxing ; https://code.claude.com/docs/en/sandboxing | f20, f21 | shipped (Copilot page says public preview) | none: on native Windows with Claude Code the hook (K5.2) stays the guard. |

**Pruned (K5)**

- **aws-samples/sample-aidlc-traceability** (agent-built five-layer matrix: requirements → stories → units → components → code, over `aidlc-docs`): a model builds the trace, so as a landing or work-time check it breaks C6. Usable as a one-off report. https://github.com/aws-samples/sample-aidlc-traceability

## K6 Tests (f25, f26)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| pytest-impacted | Git diff + AST import parsing + dependency graph; a change to a dependency file (lock file) selects all tests. No coverage run needed. | https://pypi.org/project/pytest-impacted | f25 | shipped | none |
| pytest-git-selector / pytest-git-diff | Select test modules whose import tree contains a changed file in a given git range; standalone CLI too. | https://github.com/05798/pytest-git-selector ; https://pypi.org/project/pytest-git-diff/1.0.0/ | f25 | shipped (small) | none |
| pytest-picked | Runs tests from changed files only (no transitive deps). | https://pypi.org/project/pytest-impacted (comparison list) | f25 | shipped | none |
| Ekstazi (file-checksum RTS) | Records which files each test reads; reruns only tests whose recorded files changed. The model for a language-neutral selector. | https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf | f25 | shipped (Java) | none for the method; Java only as a tool. |

No new Go-specific selector found beyond `go list -deps` and the test cache.

**Pruned (K6)**

- Datadog Test Impact Analysis: hosted service (C7).

## K7 Land and release (f28–f30)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Agent CI (redwoodjs) | Rewrite of the GitHub Actions orchestration layer that runs the repo's workflow files on the local machine; built for agents (pause on failure, fix, retry) before any push. `npx @redwoodjs/agent-ci run --workflow ...`. | https://github.com/redwoodjs/agent-ci | f28, f29 | shipped (young) | Q12 unclear (Windows not confirmed); may need a container engine. |
| act (nektos) | Runs `.github/workflows` locally in Docker. One workflow file serves as local gate and, optionally, hosted CI. | https://nektosact.com ; https://www.thoughtworks.com/radar/tools/act | f28, f29 | shipped | Needs Docker (Q12 via Docker Desktop/WSL on Windows); not an exact runner copy. |
| Chock as a git-hook gate | Same policy as the work-time guard, enforced at push. | https://pypi.org/project/chock/ | f28 | shipped (young) | none found. |
| APM lock export (CycloneDX / SPDX) | Inventory of the agent setup for the release record. | https://github.com/microsoft/apm | f29, f30 | shipped | none |

## K8 Learning (f31–f35)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Copilot OpenTelemetry (CLI, VS Code, SDK, Copilot app) | Traces of a session (model calls, tool use), token metrics, accept/reject events. A `COPILOT_OTEL_*` setting writes all signals as JSON lines to a local file (per GitHub reference; full name truncated in our fetch). Prompts and tool arguments are off by default. Enterprise can mandate the export (2026-07). Closes the "Copilot needs its own parser" gap in the first list. | https://docs.github.com/en/copilot/reference/enterprise-administrators/opentelemetry-reference ; https://code.visualstudio.com/docs/agents/guides/monitoring-agents ; https://github.blog/changelog/2026-07-08-enterprise-managed-opentelemetry-export-for-vs-code-and-cli/ | f31 | shipped | none (local file export); one source disputes local mirroring for the gh-aw wrapper only. |
| Claude Code `/insights` | Reads local session transcripts; HTML report of stats, friction points (rejected actions, tool failures) with examples, and CLAUDE.md suggestions. | https://www.ssw.com.au/rules/use-claude-insights ; https://angelo-lima.fr/en/claude-code-insights-command/ (secondary) | f31, f32, f33 | shipped (Claude only) | IF1 (Claude only); model-based; HTML output (IF3 if kept as the record). Input to a retro, not the retro. |
| insights → skills CLI | Turns the `/insights` report into proposed skills, rules and workflows. | https://dev.to/yahav10/i-built-a-cli-that-turns-claude-codes-insights-report-into-actionable-skills-rules-and-workflows-377 | f33, f34 | described | IF1 (Claude only). |

**Pruned (K8)**

- GitHub Agentic Workflows (gh-aw) OpenTelemetry: runs on hosted Actions (C7).
- Copilot Memory "dreaming": the service rewrites memory by itself; not a person-approved change.

## f15 Explain the guidance

f15 takes `explain-q` and `step-context` and gives an `explanation`: which guidance is in use and why. Options found:

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Claude Code InstructionsLoaded hook | Fires when a CLAUDE.md or `.claude/rules/*.md` file is loaded (session start and lazy loads). A hook writes a load ledger SE can answer from. Added around v2.1.64–2.1.69. | https://code.claude.com/docs/en/hooks.md ; https://dev.to/gentic_news/stop-rewriting-claudemd-use-context-and-instructionsloaded-to-debug-why-5a71 | f15 | shipped | IF1 (Claude only); does not fire for AGENTS.md fallback loads (secondary). |
| Claude Code `/context` and `/memory` | Shows which memory files are loaded and what fills the context. | https://code.claude.com/docs/en/memory | f15 | shipped | IF1 (Claude only); shows "what", not "why". |
| VS Code chat customization Diagnostics and References | Diagnostics view: which instruction files, agents, hooks and skills were found and loaded, with errors. The "References" part of each chat answer lists the instruction files used. `#debugEventsSnapshot` attaches the load snapshot to a question ("which customization files were loaded?"). | https://code.visualstudio.com/docs/agents/agent-troubleshooting/troubleshooting ; https://code.visualstudio.com/docs/agents/agent-troubleshooting/chat-debug-view | f15 | shipped | IF1 (VS Code Copilot only; Copilot CLI not checked). |
| Transcript / OTel parse | Claude transcripts (`~/.claude/projects/`) record skill invocations; Copilot OTel traces record tool use. A deterministic tool lists which skills were invoked in this session. | https://docs.github.com/en/copilot/concepts/agents/opentelemetry ; ccusage (first list) | f15 | idea (parse); shipped (data) | none if both parsers exist. |
| Rule-explain command pattern | Linters print the text and rationale of a rule by id (`ruff rule F401`, `rustc --explain E0308`). SE: `se explain <rule-or-note>` prints the note, its source and its reason. | standard reference, not searched (docs.astral.sh/ruff, doc.rust-lang.org) | f15 | shipped (pattern) | none |
| Provenance frontmatter plus load ledger (own) | Each guidance note carries `why`, `source` (decision or retro id) and `applies-when` in frontmatter. SE's load step (SessionStart / sessionStart hook, or the step tool) appends what it loaded and the trigger (step, mode, path) to a session ledger in Markdown. `se explain` answers from ledger plus frontmatter, the same in both harnesses. | builds on the hooks above; MADR "context" field (first list) | f15 (also f12, f14) | idea | none |

## Claim checks

| Claim | Verdict | Source and note |
|---|---|---|
| (a) "Agent Plugins 1.0" is an open plugin standard (GitHub changelog, about Aug 2026) that Copilot CLI and VS Code read from a root plugin.json | **Confirmed** | Changelog dated 2026-08-12, standard published 2026-08-06, "governed independently of any single vendor"; VS Code reference: package has "a `plugin.json` file at its root" with the agent-plugins.org 1.0.0 `$schema`; GA in VS Code, Copilot CLI, SDK, app. Caveat: only skills and MCP are portable; Claude Code support not shown. https://github.blog/changelog/2026-08-12-agent-plugins-1-0-in-vs-code-copilot-cli-and-the-copilot-app ; https://code.visualstudio.com/docs/agents/reference/agent-plugin-reference |
| (b) AGENTS.md is read by Copilot, and by Claude Code as a fallback when no CLAUDE.md exists | **Confirmed** | Copilot docs list AGENTS.md as repository instructions (nearest wins). Claude changelog 2026-09-18: "In a project with no `CLAUDE.md`, Claude Code now reads `AGENTS.md` instead" (2.1.277+; 2.1.281+ for Bedrock / telemetry off). https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions ; https://claude.com/changelog/claude-code-reads-agents-md |
| (c) Agent Skills is an open standard under an "Agentic AI Foundation" and Copilot supports it | **Confirmed** | Donated to the Agentic AI Foundation (Linux Foundation) on 2026-10-22. The changelog does not list Copilot, but VS Code documents Agent Skills for Copilot, and Agent Plugins carries `skills/` into Copilot CLI. https://claude.com/changelog/agent-skills-agentic-ai-foundation ; https://code.visualstudio.com/docs/agent-customization/agent-skills |
| (d) GitHub Copilot SDK (public preview) offers custom agents, sub-agents and preToolUse hooks | **Confirmed** | Public preview changelog 2026-04-07; custom agents with sub-agent delegation and Fleet mode; hooks with `onPreToolUse` (allow, deny, modify). https://github.blog/changelog/2026-04-07-copilot-sdk-in-public-preview/ ; https://docs.github.com/en/copilot/how-tos/copilot-sdk/features/custom-agents ; https://docs.github.com/en/copilot/how-tos/copilot-sdk/use-hooks/pre-tool-use |
| (e) Claude Agent SDK gives Claude Code's loop, hooks, skills and subagents | **Confirmed** | "the SDK runs the same execution loop that powers Claude Code"; hooks, skills, subagents listed. Caveat: skills only from the filesystem and only with `settingSources` set. https://code.claude.com/docs/en/agent-sdk/agent-loop ; https://code.claude.com/docs/en/agent-sdk/claude-code-features |
| (f) contextgit, tracey-cli and an AWS "AIDLC" traceability sample trace requirements in Markdown | **Confirmed, with a caveat** | contextgit: Markdown frontmatter IDs and links (PyPI). tracey-cli: npm package, Markdown frontmatter IDs (thin docs; the Rust `tracey` is the fuller tool of that name). AWS: `aws-samples/sample-aidlc-traceability` builds a five-layer matrix over Markdown `aidlc-docs`, but an agent builds it, so it is not a deterministic check (C6). https://pypi.org/project/contextgit/ ; https://www.npmjs.com/package/tracey-cli ; https://github.com/aws-samples/sample-aidlc-traceability |
| (g) GSD is a lean spec framework for Claude Code | **Confirmed, with a caveat** | Self-described "lightweight" spec-driven system built for Claude Code; now multi-runtime (14, secondary). "Lean" is the authors' word. One blog reports the repo was abandoned; status unclear. https://github.com/gsd-build/get-shit-done ; https://www.augmentcode.com/learn/gsd-stars-spec-driven-dev-claude-code |
| (h) Copilot CLI preToolUse supports permissionDecision deny | **Confirmed** | `permissionDecision`: "allow", "deny" or "ask"; `permissionDecisionReason` required for deny; "ask" is treated as deny in the cloud agent. https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference |

## Search-method note

Why the first search could miss these:

- **Anchoring on the seed list.** A list of known names (Spec Kit, BMAD, beads, Vale) leads to searches for those names and their neighbours. Tools released after the searcher's knowledge (Agent Plugins 1.0, APM, Agent CI, the policy engines) never appear in such a query.
- **Product-first, not change-first.** Most finds here came from vendor changelogs and reference pages (github.blog/changelog, claude.com/changelog, the hooks reference event list). Reading "what changed in 2026" per extension point turns up new events (`modifiedArgs`, `subagentStart`, InstructionsLoaded) and new standards that a product search skips.
- **Function words, not category words.** Searching by the function's verb and data ("traceability Markdown frontmatter", "select tests git diff AST", "policy engine hooks Cedar") reaches package registries (PyPI, npm, crates.io), where small new tools live. Category words ("requirements tool") return the old leaders.
- **A function with no seed gets no search.** f15 had no example, so it got no query. One query per function, including the ones with empty rows, would have found the diagnostics views and the InstructionsLoaded hook.
- **Check the standards bodies.** Searching the governance side (Agentic AI Foundation, agent-plugins.org) shows which formats are now shared across both harnesses.

## K5 Checks: settings in layers (feed forward of story 3.1, 8 Dec 2026)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Settings scopes of Claude Code | Managed settings over command-line arguments (temporary session overrides) over local project settings (`.claude/settings.local.json`, not checked in) over shared project settings over user settings. Permission rules merge across scopes instead of override. | https://code.claude.com/docs/en/settings | f27 | shipped (read 8 Dec 2026) | IF1 as a product (Claude only); used here as a pattern for SE's own settings. |
| git config scopes with origin | Scopes system, global, local, worktree, command; the more specific scope wins; `git config --list --show-origin --show-scope` shows where each value comes from. | https://git-scm.com/docs/git-config | f27 | shipped (read 8 Dec 2026) | none (pattern). |
| koanf (Go) | Layered configuration: each `Load()` merges into the state, so defaults load first and a later source (file, then overrides) wins on the same key. | https://github.com/knadh/koanf | f27 | shipped (MIT; read 8 Dec 2026) | none found. |
| quack v3 config layers | Built-in default per key, a tracked file, a per-box file, the environment; `quack cfg set` holds an override in memory until restart; `quack cfg show` prints the stack. | https://github.com/mb-89/quackitect (main, `spec/rationales/config-comes-in-layers.md`, `spec/design_output/config.md`) | f27 | shipped in quack | none. |

## K2 Session and project state: feed a change forward (feed forward of story 3.2, 8 Dec 2026)

| Option | What it does | Source URL | Functions | Evidence | Breaks a constraint? |
|---|---|---|---|---|---|
| Suspect links (IBM ELM link validity, PTC Integrity, Jama) | A change to an item marks the linked downstream items suspect; a person reviews each and clears it. Research notes many false positives without semantic trace data. | https://www.ibm.com/docs/SSYMRC_7.2/com.ibm.jazz.vvc.doc/topics/c_linkval.html ; https://support.ptc.com/help/rvs/r13.5.0.0/en/IntegrityHelp/int-user/client_docs_managing_suspect_trace_relationships.html ; https://www.arxiv.org/pdf/1608.02757 | f37 | shipped (read 8 Dec 2026) | C7 as a product (hosted, commercial); used here as a pattern. |
| OpenFastTrace revisions | A specification item carries a revision; a higher revision makes the existing coverage "outdated", so only the items that cover it need a look. Raise the revision only when the meaning changes. | https://github.com/itsallcode/openfasttrace/blob/main/doc/user_guide.md | f37, f23 | shipped (read 8 Dec 2026) | none found; it is already the DEC6 fallback. |
| Change classes (EIA-649 major and minor; ITIL standard, normal, emergency) | A change is classed by what it touches. A minor or pre-approved standard change skips the change board; a major or normal change gets an assessment and an approval. | https://apps.dtic.mil/sti/pdfs/AD1014072.pdf ; https://www.servicenow.com/docs/r/xanadu/it-service-management/change-management/change-types.html | f37 | practice (read 8 Dec 2026) | none. |
| quack v3 tickets with routes | A note ticket records an idea in one line mid-work; the retro decides it. Other routes (trivial, standard, experiment) set the steps a ticket takes. | https://github.com/mb-89/quackitect (main, `spec/processes/`, `spec/rationales/tickets.md`) | f37 | shipped in quack | none. |
| Update: contextgit stale links | contextgit flags a link stale by a checksum of the upstream text: the suspect mark of f37 from the trace tool already chosen (K5). | https://pypi.org/project/contextgit/ | f37 | shipped | DEC6 tripwire already true (Gate 6 point 12). |
