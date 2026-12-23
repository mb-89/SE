# 5.5 Black boxes

The chosen structure: ten elements in four layers that change on their own. The layers are actors (an agent or a person), process (how we work), work (what we work on) and infrastructure (what everything runs on). Side tools stand beside the layers. All run on the hub, a fixed block (embedded NATS, reused). Each element talks through the design rules: the message types, each with a contract test (Q11.c). "Depends on" names the other elements a change can reach this one from (decision DSM, `decisions-dsm-agreed.yaml`). Nothing else crosses. The message types per element pair are in `interfaces.md` (5.5, an upper bound); 6.3 replaces it with the contracts in `ch6/i2/contracts.md`. Make = SE writes it; reuse = SE embeds a library; integrate = SE drives an outside tool.

Ports and adapters: an element reaches an outside tool or channel only through a port it owns. Adapters behind the port are tried best first, and the last one is always a person. Swapping the tool means swapping its adapter, never the element.

## Actors

### 1 Agent binding
- **Does:**
  - adapters for the "start a session" port, best first:
    - ACP, which drives the session and sets its mode (3c);
    - the harness's headless command line;
    - a ticket for a person;
  - offers SE's tools over MCP beside the native ones (3d);
  - generates the harness plugin from SE's registry (3a) and the thin hook client (3b);
  - the agent's doors to the guards: the pre-tool hook and the ACP permission requests ask for a verdict (7d);
  - re-states the session's state after a compaction (7b);
  - takes usage and notes out of the ACP stream into the log (3e, 10a);
  - keeps notes in the project's notes artifact through the agent's artifact tools, for Learn (DEC-U9, a spike in 6.4);
  - draws the status bar from the status summary (DEC-U17).
- **Design rules:** session, action, verdict, step, package, request, answer, settings, log; ACP.
- **Depends on:** Process steps (the guard verdicts, the generated plugin's steps), Settings. **Used by:** no element.
- **Make, integrate:** make (Go); integrate the ACP adapters (Claude Code) and Copilot CLI's native ACP.
- **Drivers:** the one element that goes away without an agent; exchangeable per harness (DEC19).

### 2 Pages
- **Does:** the person's door:
  - every page is one self-contained file that tries the server first and falls back to its own data (2a);
  - answers are saved in place or downloaded (2b);
  - forms are built from the template, one widget per field type (2c);
  - comments stay private in the file (2d);
  - a reserved act is confirmed on a page (7c).
- **Design rules:** page, item, request, answer.
- **Depends on:** Process steps (forms come from the templates), Settings (which acts are reserved). **Used by:** no element.
- **Make, reuse:** reuse obs, obs-html and obs-html-style-generic for the frame, the Markdown dialect and its queries. They are kept running behind the Pages door (CR-19 6.1, DEP6). Reuse the browser's File System Access.
- **Drivers:** the person works by hand through it; replaceable by another front end.

### 18 Command line (actor, from 6.3)
- **Does:** the person's door in the shell: the `se` commands, generated from the element manifests (RG1, DEC-U21). Its y/N prompt is one proof of a person (F64, DEC-U22).
- **Depends on:** Process steps (the manifests). **Used by:** no element.
- **Drivers:** the shell is a door of a person, like Pages; the process layer touches no terminal (DEC-U25).

## Process

### 3 Process steps
- **Does:** how we work:
  - the process and templates in CUE (6a, 8a);
  - each step's guidance from tags, pinned per use (6b, 6e);
  - the guard verdicts for any actor: the block list, one-action overrides (7f) and the tracked pre-push hook (7e, F26).
- **Design rules:** step, verdict, request, settings, result; CUE, Git.
- **Depends on:** no element. **Used by:** Agent binding, Pages, Work queue, Installation.
- **Make, reuse:** make (Go); reuse the CUE library.
- **Drivers:** the process can be exchanged without touching actors, work or infrastructure.

### 4 Checks
- **Does:** proves that a push may go: no error or critical finding for dev (F26.a), no warning either for release (F15.e). It has these parts:
  - monitors in the daemon against the warm model (8d);
  - prose by Vale (8c);
  - the trace derived from what exists (8e);
  - tests selected by Go's test cache with the contract layer (8f, 8g);
  - the same findings in the editor through SE's language server (8b);
  - release notes by git-cliff (9f);
  - the release: merge into the release branch, suite, the person's confirmation, push and tag (F15; 6.4 decides whether it is its own package);
  - the verdict for a tree (DEC-U24).

  Its language server is its one I/O module.
- **Design rules:** finding, item, result, trace; Git.
- **Depends on:** Items (the warm model), Settings (error levels), Version control. **Used by:** no element.
- **Make, reuse, integrate:** make (checks, language server); reuse Go's test cache; integrate Vale and git-cliff.
- **Drivers:** what "good enough to push" means changes on its own; tested alone on fixture projects.

### 5 Learn
- **Does:**
  - keeps notes private in the project's notes artifact, else in the local log;
  - gives each note a disposition when a worker's work is done, at a gate or at a retro (DEC-U9);
  - digests a worker's notes into its field report, or leaves no report (10b);
  - scrubs private details by pattern (10c);
  - mines the log at a retro for costly and frequent steps (10e);
  - turns retro and overhaul findings into ordinary work items (10f).
- **Design rules:** log, finding, item, note; the host's issues through Version control (DEC-U18).
- **Depends on:** Log. **Used by:** no element.
- **Make.**
- **Drivers:** changes at its own rate; tested alone on recorded logs; works the same for notes from an agent or a person.

## Work

### 6 Work queue
- **Does:** what we work on:
  - the dispatcher reads the plan from GitHub issues with conditional requests. It sends "start a session for package X" per ready package up to the cap, through the start port. It needs no agent and stays deterministic, with the person as the drum (9d, 9e);
  - a worker claims by pushing its branch (9c);
  - the worklist per role toward a goal (6d) and the ticket rail (2e);
  - out-of-date steps from input hashes at checkpoints (6c);
  - a bless binds to the output's content hash (9b);
  - each worker's SE program merges its package into main: merge onto main, the checks' verdict for the merged tree, push (9a, DEC26);
  - it answers the agent's `se push` (DEC-U10);
  - it produces the status summary that the status bar, `se status` and the cockpit render (6.3).
- **Design rules:** package, state, result, verdict, settings, item; Git and the host's issues through Version control (DEC-U18).
- **Depends on:** Process steps (the guard, the steps), Checks (the verdict for a tree), Items, Settings, Version control (Git and the host). **Used by:** no element.
- **Make:** dispatcher, push, the plan schedule (PL1), the status summary.
- **Drivers:** the batch of work can be exchanged without touching the process; runs without an agent.

## Infrastructure

### 7 Version control
- **Does:** the one Git port and the one port to the Git host (GitHub issues and pull requests, IF6). No other element calls Git or the host itself. Checkpoints are commits on the work branch carrying the handover (4b, 4c).
- **Design rules:** Git (owns the port).
- **Depends on:** no element. **Used by:** Process steps, Work queue, Checks, Items, Installation, Undo.
- **Make, integrate:** make the port; integrate Git.
- **Drivers:** the version control system can be exchanged behind its port.
- **Q21 (round 2 walk):** Git runs inside SE's process where it can. It is a Go implementation of Git behind the port, or else one Git process that SE keeps running. Chapter 6 chooses by a probe.

### 8 Items
- **Q21 (round 2 walk):** the warm index includes a link index for link queries. It stays on disk across restarts, so a restart reconciles instead of rebuilding.
- **Does:** reads and writes the project's items (Markdown with YAML) through a warm index of the project files (4a).
- **Design rules:** item (owns it); the hub.
- **Depends on:** Version control. **Used by:** Pages, Learn, Work queue, Checks, Process steps, Help, Benchmark.
- **Make.**
- **Drivers:** the shared store almost every element reads and writes.

### 9 Settings
- **Does:** one store for every setting: key-value pairs in `se.yaml`, which Settings reads itself (DEC-U13). Each element declares the parameters it needs in its manifest. Every actor reads them, but only those on the write list write them (7a).
- **Design rules:** settings, item.
- **Depends on:** Process steps (the manifests). **Used by:** Agent binding, Pages, Process steps, Work queue, Checks, Learn, Help.
- **Make.**
- **Drivers:** the config system is its own module that the others use, through a lean interface (register a parameter, read, write). None of them sees how it stores.

### 10 Log
- **Does:** one log for every element: each writes log messages on the hub. Old logs and local notes are kept in the user's state folder, never in the repository (10d, DEC-U9).
- **Design rules:** log; the hub.
- **Depends on:** no element. **Used by:** Agent binding, Process steps, Learn, Benchmark.
- **Make.**
- **Drivers:** every element logs through a lean interface (write a log message, read a session's log); none of them sees how it stores.

## Side tools
A side tool does one thing (the call listener is the purest case: it tees audio, nothing else). A person or an agent uses it directly. No element depends on it, and it depends only on infrastructure, through lean ports. Infrastructure is the opposite: used by many (fan-in of two or more), small elements welcome. A tool may need a particular actor (the benchmark needs an agent).

### 11 Installation
- **Does:** the RUNME script installs and updates SE. The project names the SE version it needs and an update replays template changes from the answers file, on the person's yes (4e).
- **Depends on:** Process steps (the templates it replays). **Make.**
- **Drivers:** runs before anything else exists.

### 12 Undo
- **Does:** one step back through jj's operation log. It works locally and never pushes. Uses are counted and it is removed at a sunset review if unused (4d).
- **Depends on:** Version control. **Make, integrate:** integrate jj.
- **Drivers:** a person's or agent's act; nothing depends on it.

### 13 Benchmark
- **Does:** runs every task with and without SE on the person's yes, through session messages. It also replays recorded sessions through SE's hooks and checks to measure SE's overhead at no model cost (10g).
- **Depends on:** Log. **Make.**
- **Drivers:** measures the others; shares none of their code paths.

### 14 Help (formerly Explain)
- **Does:** answers every question about SE from the help entries each element declares in its manifest. It names the command that does what is asked and runs nothing (DEC-U1). Every resolved value carries its source.
- **Depends on:** Process steps (the manifests), Items, Settings. **Make.**
- **Drivers:** one place for what, why and terms (F8.g).

### 15 Call listener
- **Does:** an audio tee: bridges the call's sound to the dictation app, which transcribes (F60).
- **Depends on:** no element. **Make** (Go, Windows, no admin rights).
- **Drivers:** outside the decision DSM; a side tool from the start.

### 16 Clock (I/O module, from 6.3)
- **Does:** publishes the time cut to the minute (quackitect's clock); the pure core reads time only from it.

### 17 Programs (I/O module, from 6.3)
- **Does:** runs outside programs (go, vale, git-cliff, jj) for the elements that need them; the one module that starts a process.

## Rules for every element
- **Pure core (CR-18):** only I/O modules touch the outside world: files, network, processes, clock and environment. Every other module is pure and reaches the world through the hub; a check refuses a non-I/O package that imports such a library. Everything that can be pure is pure.
- **Test selection (CR-18, DEC25):** Checks selects tests in two layers. The first is SE's impact layer over message types and contracts, independent of the language. Then comes the language's selector through a port (Go's test cache first).
- **Stop message (Q5):** the finding and verdict types carry four parts: the cause, the expectation, the remedy and the reason.
- **Progress (Q15):** the registry of Process steps reports progress for every operation that takes more than 1 s.
- **Component (Q17):** a component is a part the setup command installs on its own. Components are the SE binary, each side tool, and each outside tool SE uses. Elements inside the binary are not components.

## Open points for a later stage
- The name and grouping of the Work queue (formerly "Packages") are to be looked at again.
