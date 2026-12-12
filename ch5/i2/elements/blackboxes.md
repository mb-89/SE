# 5.5 Black boxes

The chosen structure: nine elements on the hub (a fixed block: embedded NATS, reused). Interfaces are the narrow typed flows that cross an element's edge; every element also reads and writes the bus types (request, answer, item, settings, finding, log), which are design rules with contract tests (Q11.c). Make = SE writes it; reuse = SE embeds a library or keeps what exists; integrate = SE drives an outside tool.

## 1 Agent binding
- **Does:** only what drops away without an agent. Starts and drives every agent session SE runs over ACP and sets its mode (3c); offers SE's tools over MCP beside the native ones (3d); generates the harness plugin from SE's registry (3a); the thin hook client (3b); the agent's doors to the guards: the pre-tool hook and the ACP permission requests ask Process for a verdict (7d); re-states the session's non-default state after a compaction (7b); takes usage and notes out of the ACP stream (3e, 10a).
- **Out:** action (what the agent is about to do) to Process; session events to Cockpit and, over the log, to Learn; finished work back to Packages.
- **In:** a package an agent takes from Packages; verdicts from Process; the step's guidance from Process.
- **Make, reuse, integrate:** make (Go); integrate the ACP adapters (Claude Code) and Copilot CLI's native ACP.
- **Drivers:** without an agent (it is the one element that goes away); hides how an agent is driven (DEC19); exchangeable per harness.

## 1b Process
- **Does:** the work process, usable by hand: resolves each step's guidance from tags, pinned per use, from the CUE process data (6a, 6b, 6e; a person gets the printed notes on the page); keeps settings as Markdown items with the write list (7a); decides every guard verdict, for an agent's action or a person's push alike: block list, one-action overrides (7f), the tracked pre-push hook (7e, F26.d); asks for a reserved act on an SE page or the CLI (7c, F64).
- **Out:** verdict to the Agent binding and Packages; step (guidance) to the Agent binding and Cockpit; page (a reserved act to confirm) to Cockpit.
- **In:** action from the Agent binding; state from Cockpit.
- **Make, reuse, integrate:** make (Go); reuse the CUE library.
- **Drivers:** without an agent (works by hand); hides the process and its rules.

## 2 Learn
- **Does:** writes the log through its module (10d); at a session's close digests notes into findings, or leaves no report (10b); scrubs private details by pattern (10c); keeps old logs as private per-session artifacts, never in the repository; mines the logs at a retro for costly and frequent steps (10e); turns retro and overhaul findings into ordinary work items (10f).
- **Out:** none narrow; findings and items over the bus.
- **In:** session events and the log from the Agent binding.
- **Make, reuse, integrate:** make.
- **Drivers:** changes at its own rate; tested alone on recorded logs.

## 3 Cockpit
- **Does:** shows the person every page as one self-contained file that tries the server first and falls back to its own data (2a); takes answers back by saving in place or by download (2b); builds forms from the template, one widget per field type (2c); keeps comments private in the file (2d); shows the ticket rail with a "waiting for you" filter (2e); derives state from the warm index with input hashes at checkpoints (4a, 6c); proposes what is next per role toward a goal (6d).
- **Out:** state to the Agent binding and Packages.
- **In:** package from the Agent binding and Packages; session events from the Agent binding; trace from Checks.
- **Make, reuse, integrate:** make (Go templates, own widgets); reuse the browser's File System Access.
- **Drivers:** hides how the person sees and answers; tested alone with fixture items.

## 4 Checks
- **Does:** proves that a push may go: no error or critical finding for dev (F26.a), no warning either for release (F15.e). Monitors run in the daemon against the warm model (8d); templates are checked in CUE (8a); prose by Vale with SE's style (8c); the trace is derived from what exists (8e); tests are selected by Go's test cache with the contract layer (8f, 8g); the editor gets the same findings through SE's language server (8b); release notes come from git-cliff (9f).
- **Out:** result to Packages; trace to Cockpit.
- **In:** package from the Agent binding and Packages.
- **Make, reuse, integrate:** make (checks, language server); reuse the CUE library and Go's test cache; integrate Vale and git-cliff.
- **Drivers:** hides what "good enough to push" means; tested alone on fixture projects.

## 5 Packages (name open)
- **Does:** the dispatcher reads the plan from GitHub issues with conditional requests and starts a fresh worker per ready package up to the cap, with the person as the drum (9d, 9e); a worker claims by pushing its branch (9c); a bless binds to the output's content hash (9b); checkpoints are commits on the work branch and carry the handover (4b, 4c); undo uses jj's operation log (4d); each worker's SE program pushes its package to dev: merge, checks, push with a lease (9a).
- **Out:** package (assigned work) to the Agent binding.
- **In:** package (finished work) from the Agent binding; result from Checks; state from Cockpit; verdict from the Agent binding.
- **Make, reuse, integrate:** make (dispatcher, push to dev); integrate Git, the GitHub issues API and jj.
- **Drivers:** hides who works on what and how work reaches dev; runs without an agent.

## 6 Installation
- **Does:** the RUNME script installs and updates SE; the project names the SE version it needs and an update replays template changes from the answers file, on the person's yes (4e).
- **Interfaces:** bus only. **Make.** **Drivers:** runs before anything else exists.

## 7 Benchmark
- **Does:** runs every task with and without SE on the person's yes, and replays recorded sessions through SE's hooks and checks to measure SE's overhead at no model cost (10g).
- **Interfaces:** bus only (reads the log). **Make.** **Drivers:** measures the others; must not share their code paths.

## 8 Explain
- **Does:** an explain method on each kind of thing; every resolved value carries its source; a kind without its own falls back to asking the agent (6f).
- **Interfaces:** bus only. **Make.** **Drivers:** one place for what, why and terms (F8.g).

## Observations for 5.6
- "Keep the repository" (d3) is spread over Cockpit (warm index), Checks (watcher) and Packages (commits, jj): the warm model is one thing three elements read. A separate element scored worse (more links and loops), so it stays spread; 5.6 checks that the warm model's contract holds for all three.
- Work packages do not go through the Agent binding: Packages hands a package to whoever takes it, an agent through the Agent binding or a person through the Cockpit's page.
- Split rule (the person): the agent element holds only what drops away without an agent. It costs modularity on the function DSM (Q 0.25 to 0.14, six functions cut: guard actions and settings now sit on both sides of the agent's door) and gains one loop fewer and smaller elements (largest 15 to 8 options). The DSM sees flows, not the driver: the whole system stays usable by hand.
