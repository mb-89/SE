# 5.4 Decision records

One record per facet of the chosen line W that had more than one option. Points are weighted marks against what exists today (`facets/`); the person's reason is from the walk (`walk.json`).

## Ratings

P = how likely the choice proves wrong, I = impact if it does (1 to 5). A tripwire and fallback where I is 4 or more, or P times I is 9 or more (dec-007). A tripwire that only watches (a double-check) states its purpose like any rule; if it has not fired for a while, the next sunset review removes it.

| Record | Choice | P | I | Tripwire |
|---|---|---|---|---|
| DEC-3c | R3.13 SE drives the agent (ACP) | 2 | 5 | An agent we need drops ACP, the adapter breaks on an update, or the terms forbid driving a subscription (R19). |
| DEC-3e | ACP session stream (new, from 3c) | 3 | 3 | An agent reports no usage, or wrong usage, over ACP, so a step's cost is unknown. |
| DEC-10c | R5 Pattern scrub | 2 | 4 | A private detail is found in a public finding. |
| DEC-9b | L9 Output content hash | 2 | 4 | A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output). |
| DEC-9d | Separate dispatcher | 2 | 4 | GitHub's API limits or outages stop dispatch for a working day, or the issue bodies cannot hold the design input and output. |
| DEC-3a | R3.22 Generated from SE's registry | 3 | 2 |  |
| DEC-3d | MCP beside native tools | 2 | 3 |  |
| DEC-6a | R6.18 CUE | 2 | 3 |  |
| DEC-7a | A8 Settings as items | 2 | 3 |  |
| DEC-7d | D1 Pre-tool hook to the hub | 2 | 3 |  |
| DEC-7e | E1 Tracked pre-push hook | 2 | 3 |  |
| DEC-10a | N7 Marker in the transcript | 3 | 2 | The close step finds note-like lines SE did not catch. |
| DEC-2a | O1 Go template, one self-contained file | 2 | 3 |  |
| DEC-2b | O3 Save in place (File System Access) | 3 | 2 |  |
| DEC-4a | R4.3 Warm index, derived on read | 2 | 3 |  |
| DEC-6c | R6.19 Input hashes at checkpoints | 2 | 3 |  |
| DEC-8a | 8.4 CUE | 2 | 3 |  |
| DEC-8f | 8.40 Go test cache | 2 | 3 | A test the ripple skipped fails later on the merged result. |
| DEC-8g | 8.45 Contract layer on the cache | 2 | 3 |  |
| DEC-6e | R6.32 Tagged guidance on steps | 2 | 2 |  |
| DEC-7b | B2 Re-stated at compaction | 2 | 2 |  |
| DEC-7c | C4 Act on an SE page | 1 | 4 | A reserved act is done without a person, for example an agent pressing the page's button through a browser tool. |
| DEC-10d | M5 Hub log | 2 | 2 |  |
| DEC-10e | A6 Exceedance per step | 2 | 2 |  |
| DEC-8b | 8.7 Own language server | 2 | 2 |  |
| DEC-8d | 8.14 Daemon with watcher | 2 | 2 |  |
| DEC-9a | L2 Serial on the merged result | 2 | 2 | Workers often retry landing because another landed first, or escalations pile up in the SE agent's context. |
| DEC-9e | S2 Person as the drum | 2 | 2 |  |
| DEC-4e | R4.22 Answers file | 2 | 2 |  |
| DEC-8c | 8.8 Vale with SE style | 3 | 1 |  |
| DEC-8e | 8.26 Derived from what exists | 1 | 3 |  |
| DEC-3b | R3.11 Thin hub client | 1 | 2 |  |
| DEC-6b | R6.33 Pinned resolution per use | 1 | 2 |  |
| DEC-7f | F3 One action | 2 | 1 |  |
| DEC-2c | O26 Own widget per field type, from the template | 1 | 2 |  |
| DEC-2e | O29 Ticket rail | 1 | 2 |  |
| DEC-6d | R6.16 Worklist per role | 1 | 2 |  |
| DEC-4c | R4.31 The checkpoint commit | 1 | 2 |  |
| DEC-4d | R4.18 Operation log (jj) | 2 | 1 |  |
| DEC-9c | T1 Branch push | 1 | 2 |  |
| DEC-10g | X3 Every task with and without | 1 | 2 |  |
| DEC-6f | R6.31 Source on every value | 1 | 2 |  |
| DEC-10b | R8 Empty session, no report | 1 | 1 |  |
| DEC-10f | B2 Ordinary work item | 1 | 1 |  |
| DEC-2d | O8 Annotation island in the file | 1 | 1 |  |
| DEC-9f | R6 git-cliff | 1 | 1 |  |
| DEC-4b | R4.1 Commit on the work branch | 1 | 1 |  |

## Agent runtime (D2, C3, C4, C7, C13)

### DEC-3a 3a Package: R3.22 Generated from SE's registry

- **Element:** Agent binding
- **Choice:** R3.22 Generated from SE's registry (5 points)
- **Why:** SE generates its own plugin for now. Tripwire: APM becomes the standard packager; then scrutinize it again and latch onto it.
- **Forced by:** Guidance +1: Skills are written from the same registry that resolves a step's guidance, so SE can name which guidance file a harness was given.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R3.4 One manifest, packager per harness (APM) (-3 points): Guardrails -1: Probe P3: APM kept the Copilot matcher as `Bash` (Copilot names it `bash`) and Copilot also reads .claude/settings.json, so the guard hook can miss a tool or fire twice.
  - R3.2 Harness plugin (0 points): no mark below what exists; lost on points
  - R3.5 Generator from one folder (0 points): Version moves -1: Adds an outside generator whose version and folder format SE updates must track.
  - R3.25 Install script registers (-3 points): Stays in bounds -1: The script writes and removes entries in harness settings files itself instead of installing one unit the harness can uninstall as a whole, so a leftover or a clobbered hand edit is possible.
- **Binds:** SE keeps a generator per harness it supports; each harness's file formats are SE's to follow.
- **Back-check:** APM (Microsoft) packages for many harnesses with a lockfile and hashes, and its community tracks format changes for free; we pay that tracking ourselves. Quackitect v5 generated its commands the same way and kept them in step.
- **Probability wrong:** 3
- **Impact if wrong:** 2

### DEC-3b 3b Hook to SE: R3.11 Thin hub client

- **Element:** Agent binding
- **Choice:** R3.11 Thin hub client (7 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: P1 measured 7 to 10 ms per hook call for the whole process; bash plus a uv-started Python script costs more per call (not measured).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R3.10 HTTP hook to SE (1 points): Guardrails -1: When SE is not listening the hook's error path decides; Copilot allows on a timeout, so a guard may pass silently unless the harness treats a refused connection as deny.
  - R3.1 Shell scripts (old SE) (0 points): no mark below what exists; lost on points
- **Binds:** Every hook is one small program that talks to the hub; the hub must be up for hooks to reach SE.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-3c 3c Who drives: R3.13 SE drives the agent (ACP)

- **Element:** Agent binding
- **Choice:** R3.13 SE drives the agent (ACP) (10 points)
- **Why:** Accepted after spike 1; SE sets the session mode; R19 terms risk.
- **Forced by:** Two fronts +1: SE opens build sessions itself (a child session is one more ACP session), so building runs while the person designs without the person starting it.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - Agent calls SE (MCP, hooks) (0 points): no mark below what exists; lost on points
  - R3.14 SE drives the SDK (7 points): Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.
  - R3.15 SE launches the harness (2 points): Version moves -1: SE must track each harness's command-line arguments across harness versions.
- **Binds:** SE starts every agent session it runs and speaks ACP to it; a harness without ACP needs an adapter. The person's own chat sessions stay outside and report through hooks. It is also the largest enabler: SE sees and steers every session it runs.
- **Back-check:** Zed and the ACP adapters drive Claude Code and Copilot CLI this way; they learned that the session mode must be set and permissions answered, which spike 1 confirmed.
- **Probability wrong:** 2
- **Impact if wrong:** 5
- **Tripwire:** An agent we need drops ACP, the adapter breaks on an update, or the terms forbid driving a subscription (R19).
- **Fallback:** SE drives the agent through its SDK (runner-up of 3c).
- **Watch:** Cost and timing with ACP are measured in each of the first iterations (benchmark replay, 10g) and compared with the agent run alone; the spike measured the adapter at under 1% and about 1 s per turn from the cloud's post-turn summary.
- **RAID entry:** DEC19

### DEC-3d 3d Tool reach: MCP beside native tools

- **Element:** Agent binding
- **Choice:** MCP beside native tools (0 points)
- **Why:** SE's tools via MCP, chosen for discovery: the agent finds them in its tool list on both paths. No gateway: the ACP stream and the pre-tool hook see every call. No cage: SE warns and does not interrupt, except for the block list. The doors stay: a block list of shell commands (Git, for example), enforced through the ACP permission requests and the pre-tool hook.
- **Forced by:** the person's call in the walk, over the best-marked option
- **Evidence:** marks the walk
- **Rejected:**
  - R3.9 Cage: SE tools only (3 points): excluded: with a cage the guard sits in the MCP tools; D1 then guards nothing
  - R3.16 MCP gateway (4 points): Version moves -1: Adds a third-party gateway (OpenGate, AgentGate) an update must keep in step.
- **Binds:** SE's tools reach the agent as MCP beside its native tools; the guard sees native calls only through the pre-tool hook and the ACP permission requests.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-3e 3e Observe: ACP session stream (new, from 3c)

- **Element:** Agent binding
- **Choice:** ACP session stream (new, from 3c) (found in the walk, not in the box)
- **Why:** Every agent is started by SE, so the ACP stream (tool calls, usage) is the one source; no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream; their hooks feed the same log module (5.3 finding).
- **Forced by:** the person's call in the walk, over the best-marked option
- **Evidence:** marks the walk
- **Rejected:**
  - R3.18 Transcript reader (0 points): no mark below what exists; lost on points
  - R3.19 OpenTelemetry receiver (3 points): no mark below what exists; lost on points
  - R3.17 Model API proxy (4 points): Version moves -1: Must follow each provider's API format and a third-party proxy; for Copilot with GitHub's own models no hook point was found.
- **Binds:** The ACP stream is the only observation source for SE-run sessions; platform-started sessions feed the same log through hooks. Usage numbers are as good as what the agent reports over ACP.
- **Probability wrong:** 3
- **Impact if wrong:** 3
- **Tripwire:** An agent reports no usage, or wrong usage, over ACP, so a step's cost is unknown.
- **Fallback:** OpenTelemetry receiver (runner-up of 3e) for that agent.
- **RAID entry:** DEC23

### DEC-6a 6a Process data: R6.18 CUE

- **Element:** Process steps
- **Choice:** R6.18 CUE (2 points)
- **Why:** Accepted: CUE for process and template schemas. Conditions: agents understand it well, it renders well as HTML and as Markdown; the items themselves stay Markdown with YAML front matter (CUE checks YAML too), so most ground truth stays Markdown.
- **Forced by:** Tools +1: Schema and data unify and are checked by a Go library, so a wrong process file is refused deterministically.
- **Evidence:** marks sourced
- **Rejected:**
  - R6.5 Nested steps with evidence (v5) (0 points): no mark below what exists; lost on points
  - R6.4 SIPOC activities (v4) (-3 points): Guidance -1: Flat activities: guidance cannot attach to a nested part of a step.
  - R6.30 Linear step list (-8 points): Two fronts -1: Streams and a DAG are deferred until a test needs them, so build and design cannot run as parallel branches of the process.
- **Binds:** Process and template schemas are written in CUE; contributors read and write CUE; items stay Markdown with YAML front matter.
- **Back-check:** CUE (Google lineage, used by Dagger and KubeVela) unifies schema and data; adopters report a steep start, which our agents take instead of people.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-6b 6b Reuse: R6.33 Pinned resolution per use

- **Element:** Process steps
- **Choice:** R6.33 Pinned resolution per use (6 points)
- **Why:** Accepted: versions are pinned per use.
- **Forced by:** Guidance +1: Each use's resolved guidance and tools are pinned, so SE can say exactly which guidance a step use got.
- **Evidence:** marks sourced
- **Rejected:**
  - R6.17 Typed parameters, set at each use (0 points): no mark below what exists; lost on points
  - R6.18 CUE unification (-3 points): Guidance -1: Unification merges values order-free, so saying where one resolved value came from is harder than with explicit `with`.
- **Binds:** Each use records the exact version of the guidance and tools it resolved; an update changes nothing until a use is re-resolved.
- **Back-check:** Lockfiles (npm, Cargo, Nix) do the same; they learned that lockfiles drift without a routine to refresh them.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-6e 6e Guidance: R6.32 Tagged guidance on steps

- **Element:** Process steps
- **Choice:** R6.32 Tagged guidance on steps (3 points)
- **Why:** Tags pick the step's guidance; SE opens the step with it, and a person gets the printed notes on the page. The agent's own skill discovery stays on: every skill stays listed by name, the agent may load any it finds useful, and SE logs which it loaded.
- **Forced by:** Guidance +1: A nested step inherits its parent's tags and adds its own, so guidance narrows to the step instead of a whole template.
- **Evidence:** marks guessed
- **Rejected:**
  - R6.26 Skill names only (2 points): Without an agent -1: The step yields skill names that a harness loads; a person by hand gets names, not the printed notes.
  - R6.1 Tags (old SE) (0 points): no mark below what exists; lost on points
- **Binds:** Steps carry tags that pick their guidance; the agent's own skill discovery stays on and SE logs what it loaded.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-7a 7a Settings store: A8 Settings as items

- **Element:** Settings
- **Choice:** A8 Settings as items (2 points)
- **Why:** A setting is a Markdown item from a setting template: the description in the body, the value (at least the default) in the front matter; table views edit them later. A change ripples like any item change; the usual change is a session override. Agents read and write only through the warm model, whose generic write-protect list holds the settings files, so an agent cannot change a setting; a person can. This keeps F64 (settings are a person's act). Native tools bypass the warm model, so the settings paths are also on the doors' block list (pre-tool hook and ACP permission), and the watcher flags a settings change that did not come through the page (5.3 finding).
- **Forced by:** Project state and recovery +1: A project setting is shown and recovered like any other item, with its history in the repository, so the same state view covers it (row 7 A8).
- **Evidence:** marks guessed
- **Rejected:**
  - A3 Scoped YAML files (0 points): no mark below what exists; lost on points
  - A5 Files true, hub KV a projection (1 points): no mark below what exists; lost on points
  - A4 Hub KV only (-1 points): Project state and recovery -1: Project settings live only in one machine's KV bucket, not in the repository, so a colleague's clone or a fresh machine does not see them and F11.c's repository record is missing (row 7 A4, F11.c).
  - A7 Event-sourced (1 points): Version moves -1: Old events must stay replayable after every format change, a known cost of event sourcing (Fowler, cited in row 7).
- **Binds:** Settings are Markdown items guarded by the warm model's write list, the doors' block list and the watcher; a person changes them on the page or the CLI.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7b 7b Chat holds: B2 Re-stated at compaction

- **Element:** Agent binding
- **Choice:** B2 Re-stated at compaction (6 points)
- **Why:** Accepted.
- **Forced by:** Guidance +1: After a compaction or resume the agent gets its non-default settings back in context, so it follows them and SE can point to what it was told (row 7 B2; PreCompact and SessionStart compact in both harnesses' hook docs).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - B1 File keyed by session (0 points): no mark below what exists; lost on points
  - B3 Rebuilt from the transcript (-2 points): Guardrails -1: A replay that does not tell a person's line from an agent's line applies a settings command the agent wrote, getting around the reserved-act check (F64).
- **Binds:** SE re-states the session's non-default state after every compaction or resume; it must know when one happened.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-7c 7c Proof of a person: C4 Act on an SE page

- **Element:** Pages
- **Choice:** C4 Act on an SE page (9 points)
- **Why:** Accepted (a bless button on the page). Session overrides are free (chat, logged); a project setting is a reserved act on the page or the CLI (F11.a, F11.d, F64 reworded; 5.3 finding).
- **Forced by:** Efficiency +1: Settings, overrides and blesses happen on the same SE page the person already uses as the primary interface, so no switch to a terminal per act (row 7 C4, cockpit decision).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - C1 Typed command caught before the model (2 points): Without an agent -1: The act exists only inside an agent chat; a person working by hand with the CLI has no route through it, where C3 is a plain command.
  - C3 Terminal command (0 points): no mark below what exists; lost on points
  - C7 Harness ask (-1 points): Two fronts -1: The yes needs the person at that agent's chat, so a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot CLI hooks reference, row 7 C7).
  - C5 OS user (2 points): Efficiency -1: Each reserved act adds an OS check (sudo or UAC) the person must pass.
  - C6 Signed act (0 points): Efficiency -1: Each reserved act costs the person a passphrase or a key touch on top of the act.
- **Binds:** A reserved act (bless, project setting) needs the SE page or CLI; a chat message never counts as a person.
- **Probability wrong:** 1
- **Impact if wrong:** 4
- **Tripwire:** A reserved act is done without a person, for example an agent pressing the page's button through a browser tool.
- **Fallback:** Typed command caught before the model (runner-up of 7c) as a second proof.
- **RAID entry:** DEC22

### DEC-7d 7d Guard stands: D1 Pre-tool hook to the hub

- **Element:** Agent binding
- **Choice:** D1 Pre-tool hook to the hub (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - D3 MCP cage (-5 points): Efficiency -2: The cage cost 29,300 tokens per turn in quackitect v3 and was dropped in v4, far beyond twice the overhead of a hook call (row 7 D3).
  - D2 OS sandbox (-5 points): Guardrails -2: A sandbox only fences files; it gives no verdict per action, so a refused --no-verify, a reserved-act command from the agent (C3) and guard levels are no longer enforced (row 7 D2, pruned: OS sandbox as the only wall).
- **Binds:** Every guard stands in the pre-tool hook, which asks the hub; without the hub the hook must fail closed for the block list.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7e 7e Push guard: E1 Tracked pre-push hook

- **Element:** Process steps
- **Choice:** E1 Tracked pre-push hook (1 points)
- **Why:** Accepted.
- **Forced by:** Version moves +1: The hook is tracked in the repository, so a new hook version reaches every clone with a pull instead of a reinstall per clone (row 7 E1, core.hooksPath).
- **Evidence:** marks guessed
- **Rejected:**
  - E2 Local gate remote (0 points): Project state and recovery -1: Work sits in a local bare repository before it is forwarded, so a crash between gate and forward leaves the state split across two remotes.
  - E3 Hook by RUNME (0 points): no mark below what exists; lost on points
- **Binds:** The push guard is a hook tracked in the repository; it works only where SE is installed (no CI, DEC15).
- **Back-check:** pre-commit and husky ship hooks the same way and learned they are skipped with --no-verify; our block list covers that flag.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7f 7f Override: F3 One action

- **Element:** Process steps
- **Choice:** F3 One action (0 points)
- **Why:** Not time-boxed: a wall that comes back by itself changes behaviour nobody understands. One action, at most per session.
- **Forced by:** Guardrails +1: The wall stands again after one let-through action, so a forgotten override cannot leave a guard down (row 7 F3, Codex per-request approval).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - F2 Time-boxed (3 points): no mark below what exists; lost on points
  - F4 Lowered level (0 points): no mark below what exists; lost on points
  - F1 Tag (-1 points): Modularity -1: A separate override object beside guard levels is a second mechanism where F4 uses the settings change alone (row 7 F4 trimming).
- **Binds:** An override lets one action through and the wall stands again; a person who needs more repeats it, each logged.
- **Probability wrong:** 2
- **Impact if wrong:** 1

### DEC-10a 10a Notes: N7 Marker in the transcript

- **Element:** Agent binding
- **Choice:** N7 Marker in the transcript (1 points)
- **Why:** A note is a tagged line in the agent's output; SE takes it out of the ACP stream as it passes and keeps it in memory and the local log (private). A person uses `se note` or the /se-note command. The close step collects them. Risk: a forgotten or garbled tag loses the note.
- **Forced by:** Efficiency +1: A note is one tagged line in the agent's output; no tool call and no store.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - N3 One file per note, outside the repo (0 points): no mark below what exists; lost on points
  - N4 Session artifact (-1 points): Version moves -1: The store depends on each harness's artifact interface, an outside tool that moves with the harness (row 10 N4).
  - N5 Hub note (4 points): no mark below what exists; lost on points
- **Binds:** Notes depend on the agent writing a tag SE recognises in its output; a garbled tag loses the note.
- **Probability wrong:** 3
- **Impact if wrong:** 2
- **Tripwire:** The close step finds note-like lines SE did not catch.
- **Fallback:** Hub note (runner-up of 10a): the agent calls an SE tool.
- **RAID entry:** DEC24

### DEC-10b 10b Close: R8 Empty session, no report

- **Element:** Learn
- **Choice:** R8 Empty session, no report (6 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: A session with no notes and no findings closes with no agent turn (row 10 R8).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R2 Session-end hook (0 points): no mark below what exists; lost on points
  - N8 Digest at checkpoints (-1 points): Efficiency -1: Mapping notes to findings at every compaction is a model turn per checkpoint, not once per session.
- **Binds:** A session with nothing to say leaves no report; the retro reads absence as nothing found.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-10c 10c Private check: R5 Pattern scrub

- **Element:** Learn
- **Choice:** R5 Pattern scrub (0 points)
- **Why:** The person does not read drafts.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - R7 Pattern scrub plus the person reads (0 points): Efficiency -1: The person is asked once more per closed session.
  - R6 gitleaks (-1 points): Version moves -1: An outside binary and its rule set that RUNME installs and every update must keep in step (row 10 R6).
- **Binds:** Findings go public after a pattern scrub alone; what the patterns miss can leak.
- **Back-check:** Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy checks.
- **Probability wrong:** 2
- **Impact if wrong:** 4
- **Tripwire:** A private detail is found in a public finding.
- **Fallback:** Pattern scrub plus the person reads (runner-up of 10c).
- **RAID entry:** DEC20

### DEC-10d 10d Measure: M5 Hub log

- **Element:** Log
- **Choice:** M5 Hub log (3 points)
- **Why:** Through a log module: the hub stays plain and empty; everything it does comes in through a module. Long-term store for replay and the retro: a private per-session artifact in Claude (as for notes). Logs never go into the repository; without artifacts, old logs stay local only.
- **Forced by:** Project state and recovery +1: Step times and SE tool calls come from the hub's own log, which exists even when a transcript is missing or unreadable (row 10 M5, F22.h).
- **Evidence:** marks guessed
- **Rejected:**
  - M1 Transcript adapters (0 points): no mark below what exists; lost on points
  - M3 OpenTelemetry (-1 points): Version moves -1: The GenAI semantic conventions are still marked development, and a local collector is one more outside tool to keep (row 10 M3).
  - M4 ccusage (-1 points): Version moves -1: An npm tool that reads Claude Code's transcript layout, so it moves with both (row 10 M4).
- **Binds:** The log is a module on the hub in a format outside tools read; old logs live as private per-session artifacts, never in the repository; without artifacts they stay local.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-10e 10e Retro finds: A6 Exceedance per step

- **Element:** Learn
- **Choice:** A6 Exceedance per step (6 points)
- **Why:** Both: exceedance per step and the repeated-sequence miner (retries filtered). The retro ranks findings by total time, cost per run times how often it runs: an expensive step and a cheap one done often are both worth a look.
- **Forced by:** Efficiency +1: The retro finds the costly steps without a model reading transcripts.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - A3 Repeated sequences (6 points): no mark below what exists; lost on points
  - A4 Model induction (-1 points): Efficiency -1: Each retro adds a model reading past trajectories.
  - A8 Micro-retro at close (0 points): no mark below what exists; lost on points
- **Binds:** The retro runs both miners and ranks by total time; both need the log of every step.
- **Back-check:** Process mining (Celonis, PM4Py) finds both costly steps and frequent loops; it learned that the event log's quality decides the result.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-10f 10f Accepted tool: B2 Ordinary work item

- **Element:** Learn
- **Choice:** B2 Ordinary work item (0 points)
- **Why:** Findings from the retro and from overhauls become ordinary work items; the next retro evaluates them.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - B3 Made once by a strong model (-2 points): Guardrails -1: The tool goes from proposal to tool without the inner loop's two blesses, so unreviewed work lands (row 10 B3 against B2).
  - B4 Skill evaluated with and without (-1 points): Efficiency -1: Each accepted proposal adds eval runs with and without the skill.
- **Binds:** Retro and overhaul findings enter the plan as ordinary work items and wait their turn.
- **Probability wrong:** 1
- **Impact if wrong:** 1

## Cockpit (D1, D5, C14, C1, C2)

### DEC-2a 2a Page: O1 Go template, one self-contained file

- **Element:** Pages
- **Choice:** O1 Go template, one self-contained file (1 points)
- **Why:** Always a self-contained file; it tries the server first and falls back to the data island in the file (pages must go by email). A reserved act in a returned file carries no proof of a person; accepted: the person who collects the file is responsible for it (5.3 finding).
- **Forced by:** Two fronts +1: A colleague or a hand taker fills the page offline with nothing behind it and returns the file (probe P1: saved copy reopened with the network off, Go reads the answers back), so a hand-taken package does not wait for SE to be running.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - O12 Local page served by SE (htmx) (0 points): no mark below what exists; lost on points
  - O14 Page inside the harness (MCP Apps) (-6 points): Two fronts -1: The page exists only while a harness session is open, and a colleague without SE and an agent cannot use it, so hand takers and offline review drop out.
  - O17 PDF form (-4 points): Project state and recovery -1: A PDF form is a static snapshot; it cannot show the current state of an item.
  - O16 Word round trip (-7 points): Efficiency -1: Comments on unaccepted insertions are lost and some round trips break the file (pandoc issue 9833), which costs the person extra correction rounds.
- **Binds:** Every page is one self-contained file that works by email; it tries the server first, then its own data island.
- **Back-check:** TiddlyWiki has lived as one self-saving HTML file for twenty years; it paid with browser save quirks and large files.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-2b 2b Answers back: O3 Save in place (File System Access)

- **Element:** Pages
- **Choice:** O3 Save in place (File System Access) (2 points)
- **Why:** With the download as the fallback that always works; a server is used when it is there, which is rare (online sessions).
- **Forced by:** Project state and recovery +1: The answers land in the very file SE reads, so the item's state is current without the person moving a download back; works only in Chromium (web.dev table), elsewhere it is the datum.
- **Evidence:** marks sourced
- **Rejected:**
  - O2 Save as download (0 points): no mark below what exists; lost on points
  - O4 Feedback server named in the page (1 points): Guardrails -1: The probe server accepts posts with Access-Control-Allow-Origin * from any page; without proof of who answered (open question 2), an answer or bless can be posted by anyone who reaches the port.
  - O34 File only (0 points): no mark below what exists; lost on points
  - O28 Mail link (-6 points): Efficiency -1: The answers arrive as mail text that the person or an agent must read and enter into SE, an extra model call or manual step per answer.
  - O21 Phone lane (0 points): Stays in bounds -1: Decisions go out through a push relay (ntfy) outside the machine and the project.
- **Binds:** Answers are saved into the same file where the browser allows it, else downloaded; SE reads them back from the file.
- **Back-check:** TiddlyWiki learned that saving in place breaks across browsers; the File System Access API is Chromium-only, so the download fallback stays.
- **Probability wrong:** 3
- **Impact if wrong:** 2

### DEC-2c 2c Form built by: O26 Own widget per field type, from the template

- **Element:** Pages
- **Choice:** O26 Own widget per field type, from the template (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - O10 JSON Schema form library (-3 points): Lean output -1: Every page carries a whole form library, most of it for schema features no template uses (rule of least power, row 2 heuristics).
  - O13 MCP elicitation (-9 points): Efficiency -1: Form mode takes flat schemas only (MCP spec 2025-11-25), so a nested template needs several elicitations, more times the person is asked.
- **Binds:** SE writes one widget per field type; a new field type needs a new widget.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-2d 2d Comments: O8 Annotation island in the file

- **Element:** Pages
- **Choice:** O8 Annotation island in the file (0 points)
- **Why:** No Git in comments: comments are private like notes; findings are public.
- **Forced by:** the person's call in the walk, over the best-marked option
- **Evidence:** marks the walk
- **Rejected:**
  - O9 Anchoring library inlined (-1 points): Version moves -1: An outside library (Apache Annotator, incubator) is inlined into each review copy and must be tracked across updates.
  - O22 Git notes (1 points): Version moves -1: Notes need their own refspec and git-appraise's format; a move of that tool's format must be migrated.
  - O16 Word comments (-5 points): Efficiency -1: Comments on unaccepted insertions are dropped (pandoc 9833); the person must find and redo them.
- **Binds:** Comments live in the page file and stay private; findings are the public channel.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-2e 2e Overview: O29 Ticket rail

- **Element:** Work queue
- **Choice:** O29 Ticket rail (5 points)
- **Why:** Accepted in principle, like the corporate cockpit; tickets link to their pages; a 'waiting for you' filter. The concrete form is researched in chapter 6 (prior art to orient on).
- **Forced by:** Two fronts +1: The rail is the one queue in plan order (F56.a) with ages, so a waiting item is seen before a worker starves.
- **Evidence:** marks guessed
- **Rejected:**
  - O7 Decision deck (0 points): Two fronts -1: Batching decisions into one pass holds back items until the pass, so the build front waits on the person longer.
  - O5 Local review server (0 points): no mark below what exists; lost on points
  - O15 Agent platform page store (-2 points): Stays in bounds -1: Project state is written to a hosted store outside the machine and the project.
- **Binds:** The overview is a ticket rail in plan order; its concrete form is researched in chapter 6.
- **Back-check:** Kitchen ticket rails and kanban boards show one queue to the one who acts; the corporate cockpit's 'ready for you' queue worked the same way.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-4a 4a State from: R4.3 Warm index, derived on read

- **Element:** Items
- **Choice:** R4.3 Warm index, derived on read (2 points)
- **Why:** The file index is a module like any other; its changes ripple through the system's normal change propagation (whoever consumes a value is informed), so no separate state publishing.
- **Forced by:** Project state and recovery +1: The index is in memory and kept in step by a watcher and hash check (old SE go-core.md), so a read is instant and a hand edit is seen at once; after a crash it is rebuilt from disk like the datum. The datum already reads 1,000 steps in 31 ms (row 4 probe 1), so the gain is small.
- **Evidence:** marks sourced
- **Rejected:**
  - R4.24 Input hashes in checkpoint trailers (0 points): no mark below what exists; lost on points
  - R4.9 Lock file of hashes (-6 points): Two fronts -1: One committed lock file of every stage's hashes conflicts when parallel branches check in (row 6 pruned list, F57).
  - R4.40 Published on change (6 points): no mark below what exists; lost on points
- **Binds:** SE keeps a warm in-memory index of the project files; its changes ripple like any module's, and nothing is published separately.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-6c 6c Out of date: R6.19 Input hashes at checkpoints

- **Element:** Work queue
- **Choice:** R6.19 Input hashes at checkpoints (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - R6.7 Task checksums (-3 points): Project state and recovery -1: Task keeps its checksums in a local folder outside Git, so a clone on another machine sees every step out of date; the datum's trailers travel with the history (probe P1).
  - R6.8 Lock file (DVC) (-4 points): Two fronts -1: A committed dvc.lock conflicts when parallel branches each record stages (row 6 pruned list).
  - R6.10 Red-green, early cutoff (-2 points): Project state and recovery -1: rustc keeps the dependency graph of its last run on disk; that stored graph can go stale after a crash or branch switch, while the datum derives everything at each read. The early cutoff itself the datum already shows (probe P1: unknown turns green without rework).
- **Binds:** Each checkpoint stores the hashes of its inputs; a changed hash marks the step out of date.
- **Back-check:** Build tools (Bazel, Nix) key results by input hashes; they learned that a missed input gives a silent stale result.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-6d 6d Next: R6.16 Worklist per role

- **Element:** Work queue
- **Choice:** R6.16 Worklist per role (9 points)
- **Why:** With 'toward a goal': the out-of-date steps on the path to the caller's goal (default: the next gate), cut to the caller's role; computed at each ask, cached where it is expensive and its inputs did not change (C11).
- **Forced by:** Two fronts +1: Each role sees only what waits for it (Camunda candidate groups, quack v4 pulled), so the person's reviews and the build pool's work run side by side (F7.c).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R6.22 From position, never stored (0 points): no mark below what exists; lost on points
  - R6.35 Toward a goal (3 points): no mark below what exists; lost on points
- **Binds:** 'What next' is computed per caller from role and goal at each ask, cached only where expensive.
- **Back-check:** Camunda's candidate groups give each role its own task list; it learned that lists need a clear owner per task.
- **Probability wrong:** 1
- **Impact if wrong:** 2

## Quality gate (C6, C8, C9, C12)

### DEC-8a 8a Templates: 8.4 CUE

- **Element:** Process steps
- **Choice:** 8.4 CUE (1 points)
- **Why:** Same language as the process data (6a).
- **Forced by:** Tools +1: CUE derives a template by unification and points to file and line; probe P2 showed JSON Schema's allOf derivation adds spurious unknown-field errors once the parent part fails, which CUE's closed definitions should not repeat. Embedded as a Go library, so no extra process.
- **Evidence:** marks guessed
- **Rejected:**
  - 8.3 JSON Schema in Go (0 points): no mark below what exists; lost on points
  - 8.5 Typed records (TRLC) (-3 points): Tools -1: TRLC ships only in Python (row 8: 'shipped (Python); idea for Go'), so each check starts an outside process, and its own record language gives no direct tool schema or HTML form for F44.c.
- **Binds:** Templates are CUE, the same language as the process data.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-8b 8b Editor: 8.7 Own language server

- **Element:** Checks
- **Choice:** 8.7 Own language server (4 points)
- **Why:** Accepted: the same checks as the gate, for Markdown front matter and CUE alike; other editors need configuration only.
- **Forced by:** Tools +1: The editor shows exactly the findings of the C6 checks (row 8: 'No second checker'), including checks a schema cannot express such as broken references (probe P3), so editor and gate never disagree.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.6 YAML language server (0 points): no mark below what exists; lost on points
- **Binds:** SE ships its own language server; editors other than the reference one need configuration.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-8c 8c Prose: 8.8 Vale with SE style

- **Element:** Checks
- **Choice:** 8.8 Vale with SE style (0 points)
- **Why:** Fine if its install problems are solved.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - 8.10 STE linter (-5 points): Lean output -1: stelint checks only against ASD-STE100 (F32.c); the foreshadowing and terms rules that the Vale style decides (probe P4) fall away.
  - 8.11 Review agent per rule (-13 points): Efficiency -2: Each prose check costs model calls, one criterion per rule, where Vale costs none.
- **Binds:** Prose checks use Vale with SE's style; Vale must install cleanly on Windows and Linux.
- **Back-check:** Vale is used by GitLab and Datadog docs; its rule packages need upkeep as the style grows.
- **Probability wrong:** 3
- **Impact if wrong:** 1

### DEC-8d 8d Monitors: 8.14 Daemon with watcher

- **Element:** Checks
- **Choice:** 8.14 Daemon with watcher (4 points)
- **Why:** The monitors check the warm in-memory model, which covers every file of interest.
- **Forced by:** Guardrails +1: The watcher sees every file change in the project, also those made by a shell command, another tool or the person's editor, which a post-tool hook only sees as a tool call.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.13 Post-tool hooks (0 points): no mark below what exists; lost on points
- **Binds:** Monitors run in the daemon against the warm model and see every file change, also hand edits.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-8e 8e Trace: 8.26 Derived from what exists

- **Element:** Checks
- **Choice:** 8.26 Derived from what exists (10 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: No link tables or edges for the agent or person to write and keep; trace comes from a map file, test doc comments and the import graph.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.28 Git trailers (-7 points): Lean output -1: Trace of a code region from blame degrades when code is moved or reformatted, and a commit touching several requirements blurs which region serves which, so orphans are found less reliably.
  - 8.20 Suspect fields (quack) (0 points): no mark below what exists; lost on points
  - 8.21 Doorstop (-4 points): Tools -1: A Python process per trace or integrity check instead of an in-process Go read.
  - 8.22 OpenFastTrace (-1 points): Tools -1: A JVM start per trace run is a large per-call overhead.
- **Binds:** Trace links are derived from what exists; nobody writes link tables.
- **Probability wrong:** 1
- **Impact if wrong:** 3

### DEC-8f 8f Test selection: 8.40 Go test cache

- **Element:** Checks
- **Choice:** 8.40 Go test cache (6 points)
- **Why:** With the contract layer; the ripple algorithm must be tested (old SE retested too much).
- **Forced by:** Efficiency +1: Probe P1: body, comment and dead-branch edits that compile to the same binary stayed cached; an import-based door reruns those packages.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.41 Affected packages (3 points): no mark below what exists; lost on points
  - 8.43 File deps per test (-2 points): Guardrails -1: Files read by child processes are missed (row 8, safety study), so an affected test can be skipped and the push guard passes unproven work.
  - 8.42 Old test door (0 points): no mark below what exists; lost on points
- **Binds:** Test selection relies on Go's test cache; non-Go modules need their own selection.
- **Back-check:** Go's cache reruns only tests whose inputs changed; it does not see files read at run time unless declared, the case old SE retested around.
- **Probability wrong:** 2
- **Impact if wrong:** 3
- **Tripwire:** A test the ripple skipped fails later on the merged result.
- **Fallback:** Affected packages (runner-up of 8f).
- **RAID entry:** DEC25

### DEC-8g 8g Contracts: 8.45 Contract layer on the cache

- **Element:** Checks
- **Choice:** 8.45 Contract layer on the cache (2 points)
- **Why:** Accepted, with 8f: the contract layer stops the ripple where a tested contract holds.
- **Forced by:** Efficiency +1: Probe P1: a helper change reran its users' tests; the contract layer keeps them closed while the contract results stay the same.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - Whole suite on change (0 points): no mark below what exists; lost on points
- **Binds:** Each module's contract tests stop the ripple where the contract holds; contracts must be kept current.
- **Back-check:** Pact's consumer-driven contracts learned that contracts rot unless consumers own them; Q11.c makes users' expectations the contract tests.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-9f 9f Release: R6 git-cliff

- **Element:** Checks
- **Choice:** R6 git-cliff (4 points)
- **Why:** Accepted.
- **Forced by:** Guardrails +1: cocogitto checks commits and can refuse malformed ones, so a missing or wrong kind is caught before release.
- **Evidence:** marks sourced
- **Rejected:**
  - R2 Kind from trailers (0 points): no mark below what exists; lost on points
  - R9 Process content (-1 points): Guardrails -1: Without a function folding the kind, the bump rests on a checklist being followed; nothing computes and checks the highest kind.
  - R5 Change files (1 points): Version moves -1: Change files are a stored format, and changesets or knope are outside tools (Node or Rust) to pin.
  - R4 GoReleaser locally (-2 points): Guardrails -1: GoReleaser takes the tag as given; nothing folds or checks the release kind, so a wrong bump is not stopped.
- **Binds:** Release notes come from commit messages; commits must follow the convention.
- **Back-check:** git-cliff with conventional commits is widely used; it learned that the notes are only as good as the messages.
- **Probability wrong:** 1
- **Impact if wrong:** 1

## Merge queue (D3, C10, C11)

### DEC-4b 4b Checkpoint: R4.1 Commit on the work branch

- **Element:** Version control
- **Choice:** R4.1 Commit on the work branch (0 points)
- **Why:** Keep what exists.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - R4.25 Side ref, gates on the line (-5 points): Two fronts -1: Steps between gates live on a local ref. Row 9 (T2) measured that a cloud box's Git proxy refuses pushes outside refs/heads/, so a cloud worker that crashes mid-package loses every step since its last gate; the datum pushes each step's commit on the work branch.
  - R4.15 Event log in refs (-6 points): Two fronts -1: The log lives in refs/grite/wal; cloud workers cannot push refs outside refs/heads/ (row 9 T2, measured), so a cloud worker's events are lost on a crash.
  - R4.17 Event file, union merge (-2 points): Project state and recovery -1: Probe 2: concurrent appends merge cleanly, but two equal events fold into one unless each carries an id, and hosted merges do not run merge drivers. The datum's commit trailers have neither weakness.
- **Binds:** A checkpoint is a commit on the work branch, as today.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-4c 4c Handover: R4.31 The checkpoint commit

- **Element:** Version control
- **Choice:** R4.31 The checkpoint commit (7 points)
- **Why:** Accepted.
- **Forced by:** Project state and recovery +2: The handover reaches every machine with the next push (row 4 R4.31). The datum's local file is read only on the same machine, and a cloud session writes none, which row 4 prunes as breaking F4.c when it stands alone.
- **Evidence:** marks sourced
- **Rejected:**
  - R4.2 Local file (0 points): no mark below what exists; lost on points
  - R4.37 Git note (2 points): no mark below what exists; lost on points
- **Binds:** The handover travels in the checkpoint commit and reaches every machine with the branch.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-4d 4d Undo: R4.18 Operation log (jj)

- **Element:** Undo
- **Choice:** R4.18 Operation log (jj) (1 points)
- **Why:** jj for undo only, so the push guard is not bypassed. It must state its purpose: SE counts its uses, and the next sunset review removes it if it is never used. Commits stay as they are (no micro-commits for undo's sake).
- **Forced by:** Project state and recovery +1: Every operation is logged with a snapshot; jj op revert undoes one operation and keeps the later ones (jj operation log docs, row 4 R4.18). Finer than the datum's return to the last good tag.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R4.26 Forward commit (revert) (0 points): no mark below what exists; lost on points
  - R4.21 Shadow repository (0 points): Stays in bounds -1: A second repository is written outside the project's history; Cline keeps it in the editor's storage. It must be placed inside SE's installation to meet Q3, and it copies the project's files there.
- **Binds:** jj is installed for undo only, as a side tool over version control: it works locally and never pushes, so it needs no pre-push hook; SE counts its uses and the next sunset review removes it if unused.
- **Back-check:** jj's operation log undoes any repository operation; it learned to coexist with Git by writing Git commits, so the push guard still sees them.
- **Probability wrong:** 2
- **Impact if wrong:** 1

### DEC-9a 9a Landing: L2 Serial on the merged result

- **Element:** Work queue
- **Choice:** L2 Serial on the merged result (9 points)
- **Why:** Each worker pushes its own package to dev: its se binary fetches the dev branch, merges, runs the checks on the merged result and pushes with a lease; if the dev branch moved, it fetches, merges and retests (only affected tests, 8f; the bless holds, 9b). Git's push is the lock, so pushing to dev works with no central SE running and needs no train process and no integrator. The tracked pre-push hook (7e) runs the same checks. Changed from the merge train in 5.4: its gain is parallel pushes, which the worker caps hardly use.
- **Forced by:** Efficiency +1: When dev moved, the datum sends the package back to its taker to rebase and rerun (row 9 L11, part of L1), costing an agent round; L2 merges and checks the merged tree mechanically (probe: 91 ms plus the suite, no worktree switch).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - L3 Merge train (12 points): no mark below what exists; lost on points
  - L4 Batch with bisection (9 points): no mark below what exists; lost on points
  - L12 Land then test, auto undo (1 points): Guardrails -2: Untested combinations reach dev and are only reverted afterwards. That contradicts F26.a and F26.b (no push to dev while an affected test has not passed); the datum requires suite evidence for the exact tree first (row 9 L1, L11).
  - L1 Integrator verdict (old SE) (0 points): no mark below what exists; lost on points
- **Binds:** No merge train and no standing integrator: each worker lands itself with its own se binary, on its own machine or box, never in CI (C13, DEC15). Two workers landing at once cost one of them a refetch and a retest. A fix a worker cannot make escalates to the SE agent (field report or message); where it needs one repository's whole context, SE starts a fresh session scoped to that repository.
- **Back-check:** Optimistic landing with a compare-and-swap on the branch is how most small teams merge without a queue; GitLab and Zuul added merge trains only when many changes landed at once and serial retests became the bottleneck.
- **Probability wrong:** 2
- **Impact if wrong:** 2
- **Tripwire:** Workers often retry landing because another landed first, or escalations pile up in the SE agent's context.
- **Fallback:** The central merge train (L3) run by the SE program; a standing repo-scoped integrator for escalations.
- **RAID entry:** DEC26

### DEC-9b 9b Bless bound to: L9 Output content hash

- **Element:** Work queue
- **Choice:** L9 Output content hash (6 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: Probe: an unrelated landing ahead left the blessed subtree hash unchanged, so the bless stands. With the datum's exact tree and fast-forward, any move of dev forces a rebase and a new run, and a changed tree needs a new bless (row 9 L11), which costs the person extra blessings.
- **Evidence:** marks sourced
- **Rejected:**
  - L11 Exact tree, fast-forward (0 points): no mark below what exists; lost on points
- **Binds:** A bless binds to the hash of the package's output, so an unrelated landing ahead keeps it valid.
- **Probability wrong:** 2
- **Impact if wrong:** 4
- **Tripwire:** A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output).
- **Fallback:** Exact tree, fast-forward (runner-up of 9b).
- **RAID entry:** DEC21

### DEC-9c 9c Claim: T1 Branch push

- **Element:** Work queue
- **Choice:** T1 Branch push (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - T3 Hub key-value (-5 points): Two fronts -1: Probe: one of 20 takers wins in about 1.3 ms, but a hub claim is seen only on the same hub, so a colleague's machine or a cloud worker (F57.d) cannot take or see it (row 9 seams). The datum's branch claim reaches every taker.
  - T4 Hub work queue (-5 points): Two fronts -1: Probe: 10 packages, 3 pulling takers, each taken once; but only takers on this hub can pull, so off-hub takers of F57.d are left out (row 9 seams).
  - T5 Ready list (beads) (-2 points): Two fronts -1: The claim is atomic only inside beads's own database; two machines can both claim before they sync. The datum's push is decided by the host (row 9 probe: exactly one of 20 pushes won).
  - T7 Local ref (-5 points): Two fronts -1: Probe: update-ref with an empty old value refuses the second take, but only on one machine; cloud workers and colleagues cannot claim this way (F57.d).
- **Binds:** A worker claims a package by pushing its branch; two pushes of the same branch conflict on the host.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-9d 9d Dispatch: Separate dispatcher

- **Element:** Work queue
- **Choice:** Separate dispatcher (1 points)
- **Why:** A deterministic SE component, no agent. GitHub issues hold the plan and its progress: one issue per package, blocked-by links, the assignee for whose turn it is; each package's design input and output, with their blesses, are written into its issue body (agent-readable, rendered as HTML by the cockpit). The repository holds results and lasting documentation and stands on its own: issues may refer to it, it refers to issues only with good reason, and a decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, no other host (IF6, F4, F44.c, DEC14 reworded). The dispatcher replaces the integrator's dispatch act; with 9a there is no standing integrator (C1 reworded in 5.4).
- **Forced by:** Two fronts +1: Dispatch goes on while the integrator is busy landing or fixing a red dev, so takers are not idle behind landings.
- **Evidence:** marks guessed
- **Rejected:**
  - T10 Integrator dispatches (0 points): no mark below what exists; lost on points
  - T8 Issues as a projection (1 points): Project state and recovery -1: The cockpit reads the issues back. Row 4 prunes open host issues as a source of the state because issues are a view never read back (IF6.b) and the state must work without a remote (IF6.c).
- **Binds:** A deterministic dispatcher reads the plan from GitHub issues and sends "start a session for package X" up to the cap to a start port, whose adapters are tried best first (ACP, the harness's headless command line, a ticket for a person), so the dispatcher stays deterministic and runs without an agent; Git and GitHub are required, no offline work; Each issue carries the label of its iteration, so the plan filters by iteration; the blocked-by links are the dependencies, and no plan file exists beside the issues. Issue traffic stays low: a worker reads its issue once when it starts and works locally (template edits never go to GitHub as they happen). After each larger piece of work it checks the issue with a conditional request (ETag); if the issue changed, it merges the change and goes on. It writes no progress updates: before it writes back it checks again and writes once; a changed issue is merged first. The dispatcher polls with conditional requests, which GitHub does not count against the limit when nothing changed.
- **Probability wrong:** 2
- **Impact if wrong:** 4
- **Tripwire:** GitHub's API limits or outages stop dispatch for a working day, or the issue bodies cannot hold the design input and output.
- **Fallback:** The plan in the repository with issues as a projection (runner-up of 9d).
- **RAID entry:** DEC18

### DEC-9e 9e Buffer: S2 Person as the drum

- **Element:** Work queue
- **Choice:** S2 Person as the drum (6 points)
- **Why:** Accepted.
- **Forced by:** Two fronts +1: New work starts only when the person consumes from the buffer, so the queue neither runs dry nor floods (drum-buffer-rope, row 9 S2).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - S1 WIP cap (3 points): no mark below what exists; lost on points
  - S7 One stream until needed (0 points): no mark below what exists; lost on points
- **Binds:** New work starts only when the person consumes from the buffer; the person's pace sets the system's.
- **Back-check:** Drum-buffer-rope (Goldratt) paces a line by its bottleneck; it learned that the buffer size must be watched or the drum starves.
- **Probability wrong:** 2
- **Impact if wrong:** 2

## Small tools on the bus (D4, D6, C5)

### DEC-4e 4e SE version: R4.22 Answers file

- **Element:** Installation
- **Choice:** R4.22 Answers file (1 points)
- **Why:** Both: the project names the SE version it needs (version line, an older install switches on the person's yes, F1.e), and an update replays the template changes into the project's files (answers file).
- **Forced by:** Version moves +1: The project records its template source and version; an update moves it and replays the template's changes into the project's files, which is the migration Q6 asks for (Copier, row 4 R4.22). The datum only names the version.
- **Evidence:** marks sourced
- **Rejected:**
  - R4.32 Installation lockfile (0 points): no mark below what exists; lost on points
  - R4.23 Version line, auto switch (1 points): no mark below what exists; lost on points
- **Binds:** A project names the SE version it needs and keeps an answers file; an update switches only on the person's yes and replays template changes.
- **Back-check:** Copier and cruft replay template updates from an answers file; they learned that hand edits conflict with the replay and need a merge.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-10g 10g Benchmark: X3 Every task with and without

- **Element:** Benchmark
- **Choice:** X3 Every task with and without (3 points)
- **Why:** Every task with and without (quality, on the person's yes), plus replay of recorded sessions through SE's hooks and checks to measure SE's overhead on every version at no model cost (5.3 finding).
- **Forced by:** Efficiency +1: Each task runs with and without SE, with a deterministic verifier, so the plain-agent comparison of Q1 comes from paired runs (SkillsBench, row 10 X3). The datum re-walks archived iterations, which have no plain-agent twin. A cited critique warns that hand-made tasks can overfit.
- **Evidence:** marks sourced
- **Rejected:**
  - X6 Replay for overhead (0 points): Efficiency -1: Measures only SE's own overhead; row 10 says quality still needs X1 to X5, so it alone cannot show same or better quality than a plain agent (Q1).
  - X2 Harbor dataset (0 points): Stays in bounds -1: Needs a container engine installed on the machine, outside SE's installation and the project (row 10 X2, open question 1).
  - X1 Rewind (old SE) (0 points): no mark below what exists; lost on points
- **Binds:** The benchmark runs every task with and without SE on the person's yes, and replays recorded sessions for overhead at no model cost.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-6f 6f Explain: R6.31 Source on every value

- **Element:** Explain
- **Choice:** R6.31 Source on every value (3 points)
- **Why:** Explain is a method on each kind of thing (like Python's __str__); a kind without its own falls back to a generic answer, by default asking the agent.
- **Forced by:** Guidance +1: Every resolved value carries its origin (template, parent, step, use, override), so Explain prints where a value comes from without searching, as git config --show-origin does (row 6 R6.13, R6.31).
- **Evidence:** marks sourced
- **Rejected:**
  - R6.25 Link resolver (-2 points): Guidance -1: Explain does no reasoning of its own and only resolves the link a stop already carries (row 6 R6.25), so it cannot answer "what SE does now" beyond a link. The datum runs a query over the process, log, glossary and settings for each of the four F8.g questions.
  - R6.34 Fixed read-only queries (0 points): no mark below what exists; lost on points
- **Binds:** Every kind of thing has an explain method; the default asks the agent; every resolved value carries its source.
- **Probability wrong:** 1
- **Impact if wrong:** 2
