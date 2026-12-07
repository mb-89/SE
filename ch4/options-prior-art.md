---
title: "Step 4.3 option search: prior art per cluster"
step: "4.3"
input: "functions.json (35 functions, 8 clusters K1-K8)"
date: 2026-12-07
---

# Step 4.3 option search: prior art per cluster

Options are existing ways to realise one cluster's functions. Each has a source: an outside product, tool, paper or documented practice, or one of our old systems (quack v1–v5, kern, old SE). Nothing is scored or ranked here.

**How to read this**

- **In → out** uses the flow names from `functions.json` where they fit.
- **Evidence:**
  - **shipped:** released and in use.
  - **shown:** a demo, a paper result or a measured trial.
  - **described:** written down only.
  - **idea:** not written down anywhere we found.
- **Sources:**
  - Old SE references are in the form `SE@origin/main:<path>`.
  - quack references are in the form `Q vN:<path>` (quackitect@origin/vN).
  - The content-map files are in `content-map/`.
- **Pruned:** the option breaks a hard constraint.
  - Q12: runs on Windows 11 and Ubuntu LTS.
  - Q7: installs only from official sources.
  - C6: tests during work are deterministic, with no model, person or wall clock.
  - C7: every landing check runs locally, with no hosted CI.
  - IF1: works in both Claude Code and Copilot.
  - IF3: documents are Obsidian Markdown.
  - F12: SE never switches a rule off by itself.
- **Outside sources:** we checked these with web search on 2026-12-07. Vendor claims are marked as vendor claims.

## K1 Install and remove (f01–f04)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: RUNME and session bootstrap (baseline) | Installs Git with winget or apt by hand. RUNME then installs Claude Code, uv and SE's binary. Each session start fills in anything missing. A second run installs nothing. | `SE@origin/main:docs/install.md` (Getting it running; Everything else arrives by itself), `scripts/bootstrap.sh` | install-cmd, package, se-release → installation, install-report | shipped (own use; Windows and Linux) |
| Claude Code plugin marketplace | A plugin bundles agents, skills, hooks and MCP servers. It installs as one unit from a marketplace and uninstalls the same way. | code.claude.com/docs/en/plugins-reference | installation → harness-entry (f02); uninstall-cmd → harness-entry removed (f03) | shipped |
| Copilot agent plugins and repo files | VS Code installs a plugin from source and reads `.claude-plugin/plugin.json`. Copilot CLI has `copilot plugin install`. Copilot reads repo hooks from `.github/hooks/*.json`. | docs.github.com/en/copilot/concepts/agents/hooks; `SE@origin/main:docs/install.md` (Install table) | installation → harness-entry (Copilot) | shipped |
| `uv tool install` / `uvx` (Spec Kit's way) | Installs a Python CLI from a git tag or PyPI into an isolated environment. Spec Kit pins a release tag from its own GitHub repository. Its `specify init --integration <agent>` registers it with Claude, Copilot and others. | github.github.com/spec-kit/installation.html | install-cmd, se-release → installation; installation → harness-entry | shipped |
| BMAD installer (`npx bmad-method install`) | Interactive installer with a non-interactive `--yes` mode. Has `--action quick-update` and `uninstall`, which removes chosen modules, IDE integrations or everything. | docs.bmad-method.org/how-to/install-bmad/ | install-cmd, confirm → installation, install-report; uninstall-cmd → install-report | shipped (v6.12 moves to `npx skills add`) |
| OS package managers: winget manifest, apt/.deb | Publishes SE as a native package and lets the OS manager handle install, upgrade and remove. | learn.microsoft.com/windows/package-manager; Debian policy | install-cmd, package → installation, upgrade-list | shipped (as tools); idea for SE |
| Dev container | A `devcontainer.json` declares the tools. Claude Code and VS Code Copilot run inside the container. | containers.dev | package → installation (per project) | shipped. Needs a container engine on the host. |
| Machine factor: env multiplier or measured benchmark | Multiplies time budgets by a factor for the machine. The factor is either set by hand (SaunaFS `..._TIMEOUT_MULTIPLIER`, OpenJDK `TIMEOUT_FACTOR`) or measured with a CPU and I/O benchmark (stx builder). | sources.debian.org/src/saunafs/5.1.2-1/tests/tools/timeout.sh; mail.openjdk.org net-dev 2025-08; swing.fit.cvut.cz stx-goodies-builder README | installation → perf-factor (f04) | shipped (in those projects) |
| Old SE host and metrics records | `host_size.py` measures what each host caps (a report only). `~/.se/metrics.jsonl` records wall time per command for each machine. There is no performance factor. | `SE@origin/main:docs/start.md#Host sizes`, `docs/running.md#Metrics` | installation → host report, step-log (per machine) | shipped (own use); partial for f04 |

**Pruned (K1)**

- **`curl | sh` install scripts from project websites** (one of beads' install routes, for example): break Q7 when the script is not served from the project's official release. They also cover only Linux and macOS (Q12).
- **Manual first message "Act as the se agent defined in …"** (old SE fallback for the cloud and Copilot): this is not a registration. Nothing is written to the harness, so f02 is not met. Kept only as a last resort.

## K2 Session and project state (f05–f11, f18)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: start report and catch-up (baseline) | The SessionStart hook prints "SE <version> started", refreshes SE and starts the core. Catch-up reads `.se/handover.md`, `git log`/`status`/`worktree list`, open issues and recent sessions, then sorts every worktree as live, stale, finished or superseded. | `SE@origin/main:docs/start.md#Start and refresh`, `guidance/se/catch-up/02-procedure.md`, v18 "handover is local" (`content-map/se.md`) | session-start → identity, session; state, handover → state-report | shipped (own use) |
| Harness session hooks plus default agent | Claude Code's `SessionStart` hook and `"agent"` setting, and Copilot's `sessionStart` hook, inject the identity and context at the start and on resume. | code.claude.com/docs/en/plugins-reference; docs.github.com/en/copilot/concepts/agents/hooks | session-start → identity, session | shipped |
| beads (`bd`) | A git-backed graph of issues with dependencies, stored in the repo. Agents ask it for ready, unblocked work instead of reading Markdown plans. There is a Claude Code plugin. | github.com/steveyegge/beads | step-done → state; next-q, state → proposal (f11) | shipped. The storage backend changed (JSONL+SQLite, then Dolt). |
| OpenSpec changes folder | `openspec/changes/<change>/` holds the open work. `openspec list` and `show` report it. `archive` merges finished deltas into `openspec/specs/` with a date. | github.com/Fission-AI/OpenSpec | step-done → state; state → state-report | shipped |
| Copier (`copier copy` / `copier update`) | Creates a project from a versioned template. Later, `copier update` replays template changes into the project, with the answers kept in `.copier-answers.yml`. | copier.readthedocs.io | problem, mode → repo (f07); installation, state → state, repo (f08) | shipped |
| Old SE: no pin, per-major upgrade guide | Projects do not pin SE. A breaking change reaches every project the next time SE works on it. `docs/upgrading.md` lists what each major broke, and `se update` / `refresh` updates the SE checkout. | `SE@origin/main:docs/method.md#The pin`, `docs/upgrading.md` | installation, state → state (f08) | shipped (own use; 24 majors in 3 weeks) |
| House rules from code: Claude Code `/init`, Spec Kit constitution | `/init` reads the codebase and writes CLAUDE.md. `/speckit.constitution` writes `memory/constitution.md` with the project's rules. | code.claude.com/docs/en/memory; github.github.com/spec-kit | session, repo → house-rules (f06) | shipped |
| Feedback budgets plus background work | Every command shows its first line within 1 s, and long work announces its phases. Work runs in a subagent or worker so the main session stays free to answer. | `SE@origin/main:docs/running.md#Feedback budgets`; Q v2 `se-v2-design.md#11. The phone loop` | message, state → reply (f18) | shipped (own use) |

**Pruned (K2)**

- **Kiro steering files and specs** (`.kiro/steering/`, `requirements/design/tasks.md`): a pattern worth copying, but Kiro is its own IDE and agent. As a product it does not run inside Claude Code or Copilot (IF1).
- **Old SE Timeline page** (`src/skills/timeline/SKILL.md`): a GitHub-built page, published hourly by a workflow. It runs on hosted CI, and its state lives outside the repo. A state report that depends on it breaks C7 in spirit and adds a remote dependency. It fits only as an optional view.

## K3 Step guidance (f12–f15)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: guidance notes and templates (baseline) | Guidance lives in Markdown notes under `guidance/`. The template command prints the guidance first, once per session. Skills are generated from the notes. The decision deck brings decisions to the person through `templates/decision.md`. | `SE@origin/main:docs/guidance.md`, `guidance/decision/`, `docs/decision-deck.md` | go, installation → step-context; step-context, answer → question, decisions | shipped (own use) |
| Agent Skills (`SKILL.md`, loaded on demand) | The harness sees only each skill's name and description and loads the body when it is needed ("discover cheap, load late"). Claude Code and Copilot in VS Code both read skills, and plugins ship them. | code.claude.com/docs/en/plugins-reference; `SE@origin/main:docs/install.md` (Copilot reads `skills/`) | go, installation → step-context | shipped |
| Superpowers skill library | A skill set that covers the steps of a piece of work. `brainstorming` asks questions and saves a design doc. `writing-plans` turns the design into small tasks with checks. It is in the official Claude plugin marketplace. | github.com/obra/superpowers; skills.sh/obra/superpowers | go → step-context; answer → decisions (design doc) | shipped |
| Spec Kit `/speckit.clarify` and `/speckit.specify` | Fixed commands for each step. `clarify` asks targeted questions and writes the answers into the spec. Spec Kit works with 30+ agents, including Copilot and Claude. | github.github.com/spec-kit | step-context, answer → question, decisions | shipped |
| MADR / adr-tools | Markdown decision records: one file per decision, in a fixed template (context, options, outcome). | adr.github.io/madr; github.com/npryce/adr-tools | answer → decisions (Markdown) | shipped |
| Claude Code memory and auto memory; Copilot custom instructions | CLAUDE.md holds what the person writes. Auto memory keeps notes Claude takes from corrections in `~/.claude/projects/<p>/memory/`. Copilot reads `.github/copilot-instructions.md`. The docs say all of these are context, not enforcement. | code.claude.com/docs/en/memory | correction → corrections (f14) | shipped. Auto memory is Claude-only (IF1 gap). |
| Tessl tiles and registry | Installs packaged guidance ("tiles", such as a spec-driven methodology) per project, served to the agent over MCP (`tessl mcp`). | docs.tessl.io; tessl.io/registry | installation → step-context | shipped (the framework is in closed beta; vendor claims) |
| quack lazy guide catalog and guidance library | v1 has a catalog of guides loaded only when needed. v3 has a guidance library plus method cards (74). v5 has `spec/guidance/`. | Q v1 `spec/decisions/guidance.md`; Q v3 `guidance/`, `deliverable/machines/methods/`; Q v5 `spec/guidance/guidance.md` | go → step-context | shipped (own use) |

**Pruned (K3)**

- **Guidance as prose with no check behind it** (quack v4 rules): not a constraint break, but marked as a known failure. 59 rules met 4,627 counter-examples in the tree ("the tree teaches louder than the prompt"). See `content-map/lessons.md`, Q v4 `prose-under-control.md`. It stays usable only when it is paired with K5 checks.
- **quack v2 enforcement-first, guidance never shipped:** dropped by its own post-mortem ("enforcement without guidance regresses below convention", `e5bb0aaae:product/spec/v3-plan.md`).

## K4 Step work (f16, f17, f19)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: worker, integrator and reviewer agents, tickets and components (baseline) | SE briefs workers through `work_tickets.py` tickets. Each worker gets its own worktree and returns a field report. Frequent work runs as Go or Python components behind the MCP door. | `SE@origin/main:agents/worker.md`, `guidance/work/worker/`, `docs/components.md`, `docs/scripts-become-components.md` | work-order → work-result; tool-call → tool-result | shipped (own use) |
| Harness subagents and custom agents | Claude Code subagents run with their own context and tools. Copilot custom agents read the same `agents/<name>.md`. | code.claude.com/docs/en/plugins-reference; `SE@origin/main:docs/install.md` | work-order → work-result | shipped |
| Superpowers `subagent-driven-development` | Gives each task to a fresh subagent and reviews it in two stages (against the spec, then for code quality). An alternative mode runs batches with human checkpoints. | github.com/obra/superpowers | work-order → work-result | shipped |
| MCP server as the tool runner | Deterministic tools are served as MCP tools. One server works in Claude Code and Copilot. kern's MCP door and old SE `se/status` are examples. | `kern@main:docs/mcp.md`; `SE@origin/main:docs/doors/mcp.md` | tool-call, installation, repo → tool-result, repo | shipped (own use) |
| Container Use (Dagger) | Gives each agent task a container tracked by a git branch, served to any MCP agent. | github.com/dagger/container-use (via zazencodes.substack.com review) | work-order → work-result (isolated) | shipped (needs a container engine) |
| Task runner (`just`, go-task) | Named, deterministic project commands that both harnesses can call through the shell. Single binaries for Windows and Linux. | just.systems; taskfile.dev | tool-call → tool-result | shipped |
| quack v3 cage | Denies every native tool, so the agent reaches the project only through the `se` MCP server. | Q v3 `README.md`; `content-map/lessons.md` (29,300 tokens/turn) | tool-call → tool-result | shown (cost measured, then dropped in v4) |
| BMAD agent personas | Persona agents (PM, architect, dev) and workflows, installed per IDE or tool. | docs.bmad-method.org | go → step-output (per persona) | shipped |

**Pruned (K4)**

- **Claude Squad:** runs agents in tmux sessions, and tmux has no native Windows build (Q12).
- **Hosted cloud workers as the only path** (old SE Go-line fleet of cloud boxes on GitHub issues, Copilot cloud agent): these need GitHub-hosted runners. Their landing checks then run in hosted CI (C7). In old SE they were untested under Copilot. Fine as an extra, not as the path.

## K5 Checks (f20–f24, f27)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: hook gate, doors, rule book, switches (baseline) | The hook gate (`components/hook/gate.go`, `triggers.toml`) refuses direct `pytest` / `go test` and reaches outside the doors. The Stop hook runs `stop-check`. The rule book has rule IDs (`guidance/rules/*`). Switches live in `scripts/switches/*.toml` and `~/.se/local.toml`. | `SE@origin/main:docs/tests.md#The test door`, `docs/fleet.md#Stop hook`, `guidance/rules/`, `scripts/switches/` | agent-action, config → agent-notice, finding; switch-q → config | shipped (own use) |
| Harness PreToolUse/PostToolUse hooks | Claude Code `PreToolUse` and Copilot `preToolUse` approve or deny a tool call before it runs. Post hooks see the result. Copilot hook files carry both `bash` and `powershell` commands. | code.claude.com/docs/en/plugins-reference; docs.github.com/en/copilot/concepts/agents/hooks | agent-action → agent-notice, finding (f20, f21) | shipped |
| Vale, plus the Vale agent-tools plugin | Lints prose against style rules kept as YAML files in the repo, skipping code. The plugin's hook lints each prose file Claude writes and returns the alerts in the same turn. Rule levels are set in `.vale.ini`. | vale.sh; github.com/vale-cli/agent-tools; quack tag `kept/vale-styles-first-cut`, Q v5 level zero | step-output, installation → finding (f22) | shipped (the plugin is young; its hook needs Git Bash on Windows) |
| write-good, proselint, markdownlint-cli2 | Small rule-based linters for English prose and for Markdown form. | github.com/btford/write-good; github.com/amperser/proselint; github.com/DavidAnson/markdownlint-cli2 | step-output → finding | shipped |
| OpenFastTrace | Traces requirements written in "Requirement-Enhanced Markdown" (a Markdown superset) to coverage tags in code and tests. Reports what is uncovered. | github.com/itsallcode/openfasttrace (user guide) | repo → trace, finding (f23) | shipped (needs Java) |
| StrictDoc | Requirements tool with a trace matrix, links into source files, and ReqIF/HTML export. Its native format is SDoc, with newer Markdown input. | strictdoc.readthedocs.io | repo → trace, finding | shipped (Markdown support is partial; IF3 risk) |
| quack trace: suspect/bless and edges | v1: a change to an input marks what depends on it SUSPECT until re-attested, with edges in `spec/connections/*/edges.jsonl`. v3: a record of 363 requirements. v5: the editor draws the trace. | Q v1 `spec/decisions/suspect-bless.md`; Q v3 `deliverable/machines/trace-schema.md`; Q v5 `spec/design_input/the-editor-draws-the-trace.md` | repo → trace, finding | shipped (own use) |
| SARIF findings file | A standard JSON format for findings (rule, severity, location, fix). Many linters write it, so it can serve as the store for open findings. | docs.oasis-open.org/sarif | finding → findings | shipped (as a format) |
| Config-level severity, changed only by the person | Rules are set off, warn or error in a config file (`.vale.ini` levels, linter configs, old SE `[tests]` toml). A guard refuses agent edits to that file, so only the person changes it. | vale.sh docs; `SE@origin/main:docs/running.md#Machine-local ~/.se/local.toml` | switch-q → config (f27) | shipped (config); the guard is an idea |

**Pruned (K5)**

- **Inline suppression comments written by the agent** (`eslint-disable`, `# noqa`, `<!-- vale off -->`): the agent can switch a rule off by itself (F12). Usable only if a guard refuses suppressions the agent adds.
- **GitHub code scanning and Copilot code review as the findings store or gate:** they run on GitHub's hosted runners or service (C7).
- **sphinx-needs:** needs Sphinx directives (reStructuredText or MyST `{need}` fences), which Obsidian shows as code, not as notes (IF3).
- **quack v3 "waiver"** (agent-filed exceptions): already "NOT adopted" in Q v3 `spec/version-planning.md`. It would also break F12.

## K6 Tests (f25, f26)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: test door and impact selection (baseline) | `work_tickets.py suite` selects tests from Python imports, `go list -test -deps` and an `se.toml [tests.selection]` map. Runners refuse to start outside the door. The run records a test budget and its selection. | `SE@origin/main:docs/tests.md` (The test door, Selected runs, Test budget), `scripts/impact_selection.py` | test-q, repo → test-set; test-set, config → results, finding | shipped (own use; the 91-min battery is in `content-map/lessons.md`) |
| pytest-testmon | Builds a dependency database from coverage (`.testmondata`). `pytest --testmon` then runs only the tests affected by changed code. | pypi.org/project/pytest-testmon | test-q, repo, results → test-set | shipped |
| Go test cache plus `go list -deps` | `go test` caches each package's result by its inputs and reruns only what changed. | pkg.go.dev/cmd/go (Test packages, Build and test caching) | test-set → results (per input hash) | shipped |
| Bazel / Nx affected | Bazel reruns a test only when the test or its dependencies changed, and caches results by input. `nx affected -t test` runs changed projects and everything that depends on them. | bazel.build; nx.dev | repo → test-set; test-set → results | shipped |
| Jest `--onlyChanged` / `--changedSince` | Selects tests by import graph from uncommitted changes, or from changes since a branch. | jestjs.io/docs/cli | repo → test-set | shipped |
| kern and quack test rules | No test waits on wall-clock time; I/O modules are faked, with one contract suite per fake; hot tests. quack v4 gates on new failures against a baseline, not on absolute red. | `kern@main:docs/tests.md`, commit `6e247b5`; `SE@ff012043:spec/io.md`; Q v4 `spec/design_input/nothing-broken-lands.md` | test-set → results, finding | shipped (own use) |

**Pruned (K6)**

- **Launchable / CloudBees Smart Tests, and predictive test selection** (Facebook 2018): a machine-learning model picks the tests, and Launchable is a hosted service. This breaks C6 (the selection depends on a model, so it is not deterministic) and C7.
- **Old SE "one suite run per tree" via CI reuse** (`scripts/ci_reuse.py`): takes verdicts from GitHub Actions runs (C7). The idea of keying results by tree hash can be kept locally.
- **Timeout scaling inside unit tests** (multipliers from K1): a test during work that reads the wall clock breaks C6. A perf-factor may scale only the performance budgets that run outside the deterministic suite.

## K7 Land and release (f28–f30)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: integrator with a local verdict (baseline) | `work_tickets.py integrate` merges, runs the suite and checks, and pushes. With `ci = false` the integrator's complete local run is the verdict. A landing records its release kind. | `SE@origin/main:docs/tests.md#Landing without CI`, `agents/integrator.md`, `guidance/work/delivery/01-integration-branch.md` | land-q, findings, repo → landing, repo | shipped (own use; slow landings in retro #2326) |
| Old SE / kern release | `work_tickets.py release` raises the version by the highest release kind since the last release. kern refuses an unmarked break and runs its consumers' tests before the tag. | `SE@origin/main:guidance/work/integrator/03-release.md`; `kern@main:docs/release.md`, commit `95c78fa` | release-q, repo, results → release-report; release-ok → tag | shipped (own use) |
| Pre-push hook managers: lefthook, prek, pre-commit | Run the landing checks locally on `git push` and refuse the push if they fail. lefthook and prek ship as single binaries and are in winget. | lefthook.dev; github.com/j178/prek (docs.rs/prek) | land-q, repo → landing or refusal | shipped |
| "Not rocket science" rule, run locally | Merge into a temporary branch, run every check on the merged tree, and fast-forward main only if it passes. Main always passes. (bors made this rule famous on hosted CI; here it runs locally.) | graydon2.dreamwidth.org/1597.html; Q v4 `nothing-broken-lands.md` | land-q, findings, repo → landing | described (the local form); shipped (the hosted form) |
| cocogitto (`cog bump`) / git-cliff | Works out the version from Conventional Commits, writes the changelog and creates the tag. Hooks run before and after the bump. Runs locally. | github.com/cocogitto/cocogitto; git-cliff.org | release-ok, repo → tag, repo | shipped |
| changesets | Each change carries a changeset file that states its bump kind. `changeset version` bumps versions and changelogs, and `changeset tag` tags. Runs locally. | github.com/changesets/changesets | landing → (kind); release-ok → tag | shipped |
| release-please CLI | Works out the next version and changelog from Conventional Commits. It can run as a CLI instead of an Action, but it opens release PRs through the GitHub API. | github.com/googleapis/release-please (docs/cli.md) | release-q, repo → release-report, tag | shipped (needs the GitHub API) |
| Accepted deviations in the release record | The V&V record lists every deviation the person accepted. This maps to a tag message, or git notes on the tag, that lists the rules switched off. | Q v1 `spec/man-verification-validation.md`; git-scm.com/docs/git-notes | config, findings → tag (with switches) | described (quack); idea (in the tag) |

**Pruned (K7)**

- **GitHub merge queue, bors-ng, Mergify:** the landing check runs on hosted CI (C7).
- **Old SE landing on the CI verdict and the `release-tag.yml` workflow:** the default path takes the verdict from GitHub Actions `check`, and the release workflow tags in CI (C7). The `ci = false` path is kept above.
- **release-please as a GitHub Action:** hosted CI (C7). Only the CLI form is listed.

## K8 Learning (f31–f35)

| Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|
| Old SE: retro and overhaul with one trigger (baseline) | One trigger (`components/review-due`) makes a retro due after 20 weighted landings or 7 days, within a ~7% time budget, and an overhaul after 3 retros. `retro.py collect` reads `metrics.jsonl`, landings and issues. The retro agent fills the `templates/retro*.md` templates with standing questions. | `SE@origin/main:docs/fleet.md#Retro due`, `#Overhaul due`, `agents/retro.md`, `docs/running.md#Metrics` | landing, step-log, op-log, findings → retro, raid, overhaul-due; overhaul-due → overhaul | shipped (own use; retro findings often not filed, per `content-map/lessons.md`) |
| quack retro and overhaul methods | v3 retro ("fix what produced it, never only what it produced"; "Has the process gone stale?"). v3 overhaul (lints land frozen; a false-positive budget). v4: "every shell command is a tool that is missing". | Q v3 `guidance/method/retro.md`, `overhaul.md`; Q v4 `spec/guidance/methods/retro.md` | retro → tool-proposal (f33); overhaul-due → overhaul | shipped (own use) |
| ccusage | Reads Claude Code's local JSONL transcripts (`~/.claude/projects/...`) and reports tokens and cost per day, session or 5-hour block, with JSON output. | github.com/ryoppippi/ccusage; npmjs.com/package/ccusage | agent-log → step-log (tokens; f31) | shipped (Claude only) |
| Claude Code OpenTelemetry | Opt-in metrics and events (`claude_code.token.usage`, `cost.usage`, `active_time.total`). They can go to a local collector or a file. | code.claude.com/docs (monitoring); freecodecamp.org/news/claude-code-observability-with-opentelemetry | agent-log → step-log | shipped (Claude only; Copilot needs a separate parser) |
| Voyager skill library | The agent writes code skills, checks them by running them, keeps those that work in a library indexed by description, and reuses them later. | arxiv.org/abs/2305.16291 | retro → tool-proposal → installation | shown (paper; Minecraft) |
| LATM (LLMs as tool makers), CRAFT | A strong model writes a reusable Python tool once, and a cheaper model uses it afterwards. In the paper this matched a GPT-4-only setup at lower cost. A 2026 ACL paper warns that such libraries grow redundant. | arxiv.org/abs/2305.17126; aclanthology.org/2026.acl-long.87 | tool-proposal, accept → installation (f34) | shown (papers) |
| Anthropic skill-creator | A skill that drafts a new skill, runs evals on it and tunes its description. | github.com/anthropics/skills | tool-proposal, accept → installation | shipped |
| Retrospective practice; fitness functions | Agile retros (set the stage, gather data, decide what to do). Fitness functions are automated checks of architecture goals, re-run at an overhaul. | Derby & Larsen, *Agile Retrospectives* (2006); Ford et al., *Building Evolutionary Architectures*; Q v1 `product/quackitect/method/map/fitness-functions.md` | step-log, findings → retro; overhaul-due → overhaul | described (documented practice) |

**Pruned (K8)**

- **Self-tuning overhaul that switches off rules that never fire** (an auto-applied overhaul result): SE would switch a rule off by itself (F12). An overhaul may only propose; the person switches.
- **Voyager-style tools added without the person's yes:** breaks the `accept` gate of f34. Kept only in the form with a proposal and an accept (above).
- **Hosted usage dashboards** (vendor analytics consoles): not a constraint break as such. They depend on API-key telemetry and cannot see subscription sessions or other machines, so they do not meet f31 on their own. Listed for completeness, not as an option.

## Sources (outside prior art, checked 2026-12-07)

- Spec Kit: https://github.github.com/spec-kit/installation.html
- Claude Code plugins, hooks, memory: https://code.claude.com/docs/en/plugins-reference, https://code.claude.com/docs/en/memory
- Copilot hooks: https://docs.github.com/en/copilot/concepts/agents/hooks
- OpenSpec: https://github.com/Fission-AI/OpenSpec
- BMAD: https://docs.bmad-method.org/how-to/install-bmad/
- beads: https://github.com/steveyegge/beads
- Kiro: https://kiro.dev/docs/getting-started/first-project/index
- Tessl: https://docs.tessl.io/reference/mcp-wip, https://tessl.io/registry/tessl-labs/spec-driven-development
- Superpowers: https://skills.sh/obra/superpowers
- pytest-testmon: https://pypi.org/project/pytest-testmon
- Launchable / predictive selection: https://help.launchableinc.com/features/predictive-test-selection/, https://engineering.fb.com/2018/11/21/developer-tools/predictive-test-selection/
- Vale and agent-tools: https://vale.sh/, https://github.com/vale-cli/agent-tools
- OpenFastTrace: https://github.com/itsallcode/openfasttrace/blob/main/doc/user_guide.md
- StrictDoc: https://strictdoc.readthedocs.io/en/stable/strictdoc_01_user_guide.html
- release-please: https://github.com/googleapis/release-please; cocogitto: https://github.com/cocogitto/cocogitto
- lefthook: https://lefthook.dev/; prek: https://docs.rs/prek
- ccusage: https://www.npmjs.com/package/ccusage; Claude Code OTel: https://freecodecamp.org/news/claude-code-observability-with-opentelemetry
- Parallel agents (Claude Squad, Container Use): https://zazencodes.substack.com/p/parallel-coding-agents-with-container
- Machine factor: https://sources.debian.org/src/saunafs/5.1.2-1/tests/tools/timeout.sh, https://mail.openjdk.org/pipermail/net-dev/2025-August/027863.html, https://swing.fit.cvut.cz/hg/stx-goodies-builder/file/9ec2abb1218e/shellfiles/README
- Voyager: https://arxiv.org/abs/2305.16291; LATM: https://arxiv.org/abs/2305.17126
- Not searched, from standard references (check before quoting): Copier, MADR/adr-tools, Go test cache, Bazel, Nx, Jest CLI, just/go-task, write-good, proselint, markdownlint-cli2, SARIF, changesets, git-cliff, git notes, "not rocket science rule", skill-creator.
