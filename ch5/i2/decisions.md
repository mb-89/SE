# 5.1 decisions per facet

Engine = best weighted marks against what exists today (old SE's option); a tie keeps what exists.
Decision = the person's call in the walk; open = still to discuss. Facet marks with reasons: `facets/`.
Grouped by the Gate 4 box rows, which ordered the walk; the elements are in `elements/blackboxes.md`.
Decided 47 of 47; open 0.


## Agent runtime (D2, C3, C4, C7, C13)

| Facet | Engine pick (pts) | Runner-up (pts) | Decision |
|---|---|---|---|
| 3a Package | R3.22 Generated from SE's registry (5) | R3.2 Harness plugin (0) | R3.22 Generated from SE's registry: SE generates its own plugin for now. Tripwire: APM becomes the standard packager; then scrutinize it again and latch onto it. |
| 3b Hook to SE | R3.11 Thin hub client (7) | R3.10 HTTP hook to SE (1) | R3.11 Thin hub client: Accepted. |
| 3c Who drives | R3.13 SE drives the agent (ACP) (10) | R3.14 SE drives the SDK (7) | R3.13 SE drives the agent (ACP): Accepted after spike 1; SE sets the session mode; R19 terms risk. |
| 3d Tool reach | R3.16 MCP gateway (4) | R3.9 Cage: SE tools only (3) | MCP beside native tools (changed): SE's tools via MCP, chosen for discovery: the agent finds them in its tool list on both paths. No gateway: the ACP stream and the pre-tool hook see every call. No cage: SE warns and does not interrupt, except for the block list. The doors stay: a block list of shell commands (Git, for example), enforced through the ACP permission requests and the pre-tool hook. |
| 3e Observe | R3.17 Model API proxy (4) | R3.19 OpenTelemetry receiver (3) | ACP session stream (new, from 3c) (changed): Every agent is started by SE, so the ACP stream (tool calls, usage) is the one source. There is no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream. Their hooks feed the same log module (5.3 finding). |
| 6a Process data | R6.18 CUE (2) | R6.5 Nested steps with evidence (v5) (0) | R6.18 CUE: Accepted: CUE for process and template schemas. Conditions: agents understand it well, it renders well as HTML and as Markdown. The items themselves stay Markdown with YAML front matter (CUE checks YAML too), so most ground truth stays Markdown. |
| 6b Reuse | R6.33 Pinned resolution per use (6) | R6.17 Typed parameters, set at each use (0) | R6.33 Pinned resolution per use: Accepted: versions are pinned per use. |
| 6e Guidance | R6.32 Tagged guidance on steps (3) | R6.26 Skill names only (2) | R6.32 Tagged guidance on steps: Tags pick the step's guidance. SE opens the step with it, and a person gets the printed notes on the page. The agent's own skill discovery stays on. Every skill stays listed by name, the agent may load any it finds useful, and SE logs which it loaded. |
| 7a Settings store | A8 Settings as items (2) | A5 Files true, hub KV a projection (1) | A8 Settings as items: A setting is a Markdown item from a setting template. It holds the description in the body, the value (at least the default) in the front matter. Table views edit them later. A change ripples like any item change; the usual change is a session override. Agents read and write only through the warm model. Its generic write-protect list holds the settings files, so an agent cannot change a setting; a person can. This keeps F64 (settings are a person's act). Native tools bypass the warm model, so the settings paths are also on the doors' block list (pre-tool hook and ACP permission). The watcher also flags a settings change that did not come through the page (5.3 finding). |
| 7b Chat holds | B2 Re-stated at compaction (6) | B1 File keyed by session (0) | B2 Re-stated at compaction: Accepted. |
| 7c Proof of a person | C4 Act on an SE page (9) | C1 Typed command caught before the model (2) | C4 Act on an SE page: Accepted (a bless button on the page). Session overrides are free (chat, logged); a project setting is a reserved act on the page or the CLI (F11.a, F11.d, F64 reworded; 5.3 finding). |
| 7d Guard stands | D1 Pre-tool hook to the hub (0) | D3 MCP cage (-5) | D1 Pre-tool hook to the hub: Accepted. |
| 7e Push guard | E1 Tracked pre-push hook (1) | E2 Local gate remote (0) | E1 Tracked pre-push hook: Accepted. |
| 7f Override | F2 Time-boxed (3) | F3 One action (0) | F3 One action (changed): Not time-boxed: a wall that comes back by itself changes behaviour nobody understands. One action, at most per session. |
| 10a Notes | N5 Hub note (4) | N7 Marker in the transcript (1) | N7 Marker in the transcript (changed): A note is a tagged line in the agent's output. SE takes it out of the ACP stream as it passes and keeps it in memory and the local log (private). A person uses `se note` or the /se-note command. The close step collects them. Risk: a forgotten or garbled tag loses the note. |
| 10b Close | R8 Empty session, no report (6) | R2 Session-end hook (0) | R8 Empty session, no report: Accepted. |
| 10c Private check | R5 Pattern scrub (0) | R7 Pattern scrub plus the person reads (0) | R5 Pattern scrub: The person does not read drafts. |
| 10d Measure | M5 Hub log (3) | M1 Transcript adapters (0) | M5 Hub log: Through a log module: the hub stays plain and empty; everything it does comes in through a module. Long-term store for replay and the retro: a private per-session artifact in Claude (as for notes). Logs never go into the repository; without artifacts, old logs stay local only. |
| 10e Retro finds | A6 Exceedance per step (6) | A3 Repeated sequences (6) | A6 Exceedance per step + A3 Repeated sequences (changed): Both: exceedance per step and the repeated-sequence miner (retries filtered). The retro ranks findings by total time, cost per run times how often it runs. An expensive step and a cheap one done often are both worth a look. |
| 10f Accepted tool | B2 Ordinary work item (0) | B4 Skill evaluated with and without (-1) | B2 Ordinary work item: Findings from the retro and from overhauls become ordinary work items; the next retro evaluates them. |

## Cockpit (D1, D5, C14, C1, C2)

| Facet | Engine pick (pts) | Runner-up (pts) | Decision |
|---|---|---|---|
| 2a Page | O1 Go template, one self-contained file (1) | O12 Local page served by SE (htmx) (0) | O1 Go template, one self-contained file: Always a self-contained file. It tries the server first and falls back to the data island in the file (pages must go by email). A reserved act in a returned file carries no proof of a person. Accepted: the person who collects the file is responsible for it (5.3 finding). |
| 2b Answers back | O3 Save in place (File System Access) (2) | O4 Feedback server named in the page (1) | O3 Save in place (File System Access): With the download as the fallback that always works. A server is used when it is there, which is rare (online sessions). |
| 2c Form built by | O26 Own widget per field type, from the template (0) | O10 JSON Schema form library (-3) | O26 Own widget per field type, from the template: Accepted. |
| 2d Comments | O22 Git notes (1) | O8 Annotation island in the file (0) | O8 Annotation island in the file (changed): No Git in comments: comments are private like notes; findings are public. |
| 2e Overview | O29 Ticket rail (5) | O7 Decision deck (0) | O29 Ticket rail: Accepted in principle, like the corporate cockpit; tickets link to their pages; a 'waiting for you' filter. The concrete form is researched in chapter 6 (prior art to orient on). |
| 4a State from | R4.40 Published on change (6) | R4.3 Warm index, derived on read (2) | R4.3 Warm index, derived on read (changed): The file index is a module like any other. Its changes ripple through the system's normal change propagation (whoever consumes a value is informed), so no separate state publishing. It gives the database queries of Q21 the way Obsidian does; SE builds its own only because Obsidian has no headless, fast interface. |
| 6c Out of date | R6.19 Input hashes at checkpoints (0) | R6.10 Red-green, early cutoff (-2) | R6.19 Input hashes at checkpoints: Accepted. |
| 6d Next | R6.16 Worklist per role (9) | R6.35 Toward a goal (3) | R6.16 Worklist per role + R6.35 Toward a goal (changed): With 'toward a goal', it gives the out-of-date steps on the path to the caller's goal. The default goal is the next gate. The steps are cut to the caller's role. They are computed at each ask, cached where it is expensive and its inputs did not change (C11). |

## Quality gate (C6, C8, C9, C12)

| Facet | Engine pick (pts) | Runner-up (pts) | Decision |
|---|---|---|---|
| 8a Templates | 8.4 CUE (1) | 8.3 JSON Schema in Go (0) | 8.4 CUE: Same language as the process data (6a). |
| 8b Editor | 8.7 Own language server (4) | 8.6 YAML language server (0) | 8.7 Own language server: Accepted: the same checks as the gate, for Markdown front matter and CUE alike; other editors need configuration only. |
| 8c Prose | 8.8 Vale with SE style (0) | 8.10 STE linter (-5) | 8.8 Vale with SE style: Fine if its install problems are solved. |
| 8d Monitors | 8.14 Daemon with watcher (4) | 8.13 Post-tool hooks (0) | 8.14 Daemon with watcher: The monitors check the warm in-memory model, which covers every file of interest. |
| 8e Trace | 8.26 Derived from what exists (10) | 8.20 Suspect fields (quack) (0) | 8.26 Derived from what exists: Accepted. |
| 8f Test selection | 8.40 Go test cache (6) | 8.41 Affected packages (3) | 8.40 Go test cache: Changed by CR-18: two layers. Top: SE's impact layer in Checks, independent of the language. It follows a change to the message types it touches and to the tests that use them. It stops at a contract whose tests still pass. A test runs only on proof that one of its inputs changed. A non-I/O test's inputs are its module's code and the message types it uses, because only I/O modules touch the outside world. An I/O module's test inputs are its module's code and the version of the outside tool it drives. I/O tests do not run on every merge into main. Below: the language's own selector refines inside a module, through a port of Checks; Go's test cache is the first adapter. A language with no adapter runs all tests of each affected module. |
| 8g Contracts | 8.45 Contract layer on the cache (2) | Whole suite on change (0) | 8.45 Contract layer on the cache: Accepted, with 8f. The contract layer is part of SE's impact layer and stops the ripple where a tested contract holds (CR-18). |
| 9f Release | R6 git-cliff (4) | R5 Change files (1) | R6 git-cliff: Accepted. |

## Merge queue (D3, C10, C11)

| Facet | Engine pick (pts) | Runner-up (pts) | Decision |
|---|---|---|---|
| 4b Checkpoint | R4.1 Commit on the work branch (0) | R4.17 Event file, union merge (-2) | R4.1 Commit on the work branch: Keep what exists. |
| 4c Handover | R4.31 The checkpoint commit (7) | R4.37 Git note (2) | R4.31 The checkpoint commit: Accepted. |
| 4d Undo | R4.18 Operation log (jj) (1) | R4.26 Forward commit (revert) (0) | R4.18 Operation log (jj): jj for undo only, so the push guard is not bypassed. It must state its purpose: SE counts its uses, and the next sunset review removes it if it is never used. Commits stay as they are (no micro-commits for undo's sake). |
| 9a Landing | L3 Merge train (12) | L2 Serial on the merged result (9) | L2 Serial on the merged result (changed): When a worker thinks its package is done, it opens a pull request into main. The pull request names the package's issue without a closing keyword. Its se binary fetches main, merges the package onto it, runs the checks on the merged result and pushes that tested commit to main. Git refuses the push when main has moved, and GitHub then marks the pull request merged. If main moved, it fetches, merges and retests (only affected tests, 8f; the bless holds, 9b). After the merge, SE closes the issue. Agents cannot close issues (the close command is on the block list), and GitHub refuses a pull request with no commits. A merge made outside SE leaves the issue open; that is accepted. Merging works with no central SE running and needs no train process and no integrator. The tracked pre-push hook (7e) runs the same checks. Changed from the merge train in 5.4: its gain is parallel merges, which the worker caps hardly use. Changed by CR-18 from a direct push with a lease. |
| 9b Bless bound to | L9 Output content hash (6) | L11 Exact tree, fast-forward (0) | L9 Output content hash: Accepted. |
| 9c Claim | T1 Branch push (0) | T5 Ready list (beads) (-2) | T1 Branch push: Accepted. |
| 9d Dispatch | Separate dispatcher (1) | T8 Issues as a projection (1) | Separate dispatcher: A deterministic SE component, no agent. GitHub issues hold the plan and its progress: one issue per package, blocked-by links, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body (agent-readable, rendered as HTML by the cockpit). The repository holds results and lasting documentation and stands on its own. Issues may refer to it; it refers to issues only with good reason. A decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, no other host (IF6, F4, F44.c, DEC14 reworded). The dispatcher replaces the integrator's dispatch act; with 9a there is no standing integrator (C1 reworded in 5.4). |
| 9e Buffer | S2 Person as the drum (6) | S1 WIP cap (3) | S2 Person as the drum: Accepted. |

## Small tools on the bus (D4, D6, C5)

| Facet | Engine pick (pts) | Runner-up (pts) | Decision |
|---|---|---|---|
| 4e SE version | R4.22 Answers file (1) | R4.23 Version line, auto switch (1) | R4.22 Answers file + R4.23 Version line (switch on the person's yes, not auto) (changed): Both. The project names the SE version it needs (version line, an older install switches on the person's yes, F1.e). An update also replays the template changes into the project's files (answers file). |
| 10g Benchmark | X3 Every task with and without (3) | X6 Replay for overhead (0) | X3 Every task with and without: Every task with and without (quality, on the person's yes). The benchmark also replays recorded sessions through SE's hooks and checks, to measure SE's overhead on every version at no model cost (5.3 finding). |
| 6f Explain | R6.31 Source on every value (3) | R6.34 Fixed read-only queries (0) | R6.31 Source on every value: Explain is a method on each kind of thing (like Python's __str__). A kind without its own falls back to a generic answer, by default asking the agent. |
