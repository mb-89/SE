# 5.4 Decision records

One record per facet of the chosen line W that had more than one option. Points are weighted marks against what exists today (`facets/`); the person's reason is from the walk (`walk.json`).

## Ratings

P = how likely the choice proves wrong, I = impact if it does (1 to 5). A tripwire and fallback are set where I is 4 or more, or P times I is 9 or more (dec-007). A tripwire that only watches (a double-check) states its purpose like any rule. If it has not fired for a while, the next sunset review removes it.

| Record | Choice | P | I | Tripwire |
|---|---|---|---|---|
| DEC-3a | R3.22 Generated from SE's registry | 3 | 2 |  |
| DEC-3d | MCP beside native tools | 2 | 3 |  |
| DEC-6a | R6.18 CUE | 2 | 3 |  |
| DEC-7a | A8 Settings as items | 2 | 3 |  |
| DEC-7d | D1 Pre-tool hook to the hub | 2 | 3 |  |
| DEC-7e | E1 Tracked pre-push hook | 2 | 3 |  |
| DEC-2a | O1 Go template, one self-contained file | 2 | 3 |  |
| DEC-2b | O3 Save in place (File System Access) | 3 | 2 |  |
| DEC-6c | R6.19 Input hashes at checkpoints | 2 | 3 |  |
| DEC-8a | 8.4 CUE | 2 | 3 |  |
| DEC-8g | 8.45 Contract layer on the cache | 2 | 3 |  |
| DEC-6e | R6.32 Tagged guidance on steps | 2 | 2 |  |
| DEC-7b | B2 Re-stated at compaction | 2 | 2 |  |
| DEC-10d | M5 Hub log | 2 | 2 |  |
| DEC-10e | A6 Exceedance per step + A3 Repeated sequences | 2 | 2 |  |
| DEC-8b | 8.7 Own language server | 2 | 2 |  |
| DEC-8d | 8.14 Daemon with watcher | 2 | 2 |  |
| DEC-9e | S2 Person as the drum | 2 | 2 |  |
| DEC-4e | R4.22 Answers file + R4.23 Version line (switch on the person's yes, not auto) | 2 | 2 |  |
| DEC-8c | 8.8 Vale with SE style | 3 | 1 |  |
| DEC-8e | 8.26 Derived from what exists | 1 | 3 |  |
| DEC-3b | R3.11 Thin hub client | 1 | 2 |  |
| DEC-6b | R6.33 Pinned resolution per use | 1 | 2 |  |
| DEC-7f | F3 One action | 2 | 1 |  |
| DEC-2c | O26 Own widget per field type, from the template | 1 | 2 |  |
| DEC-2e | O29 Ticket rail | 1 | 2 |  |
| DEC-6d | R6.16 Worklist per role + R6.35 Toward a goal | 1 | 2 |  |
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
- **Forced by:** Guidance +1: Skills are written from the same registry that resolves a step's guidance. So SE can name which guidance file a harness was given.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R3.4 One manifest, packager per harness (APM) (-3 points): Guardrails -1: Probe P3: APM kept the Copilot matcher as `Bash` (Copilot names it `bash`). Copilot also reads .claude/settings.json. So the guard hook can miss a tool or fire twice.
  - R3.2 Harness plugin (0 points): scored 0 against 5 for the choice
  - R3.5 Generator from one folder (0 points): Version moves -1: Adds an outside generator whose version and folder format SE updates must track.
  - R3.25 Install script registers (-3 points): Stays in bounds -1: The script writes and removes entries in harness settings files itself. It does not install one unit the harness can uninstall as a whole. So a leftover or a clobbered hand edit is possible.
- **Binds:** SE keeps a generator per harness it supports; each harness's file formats are SE's to follow.
- **Back-check:** APM (Microsoft) packages for many harnesses with a lockfile and hashes, and its community tracks format changes for free; we pay that tracking ourselves. Quackitect v5 generated its commands the same way and kept them in step.
- **Probability wrong:** 3
- **Impact if wrong:** 2

### DEC-3b 3b Hook to SE: R3.11 Thin hub client

- **Element:** Agent binding
- **Choice:** R3.11 Thin hub client (7 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: P1 measured 7 to 10 ms per hook call for the whole process. Bash plus a uv-started Python script costs more per call (not measured).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R3.10 HTTP hook to SE (1 points): Guardrails -1: When SE is not listening the hook's error path decides. Copilot allows on a timeout. So a guard may pass silently unless the harness treats a refused connection as deny.
  - R3.1 Shell scripts (old SE) (0 points): scored 0 against 7 for the choice
- **Binds:** Every hook is one small program that talks to the hub; the hub must be up for hooks to reach SE.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-3d 3d Tool reach: MCP beside native tools

- **Element:** Agent binding
- **Choice:** MCP beside native tools (0 points)
- **Why:** SE's tools via MCP, chosen for discovery: the agent finds them in its tool list on both paths. No gateway: the ACP stream and the pre-tool hook see every call. No cage: SE warns and does not interrupt, except for the block list. The doors stay: a block list of shell commands (Git, for example), enforced through the ACP permission requests and the pre-tool hook.
- **Forced by:** the person's call in the walk, over the best-marked option
- **Evidence:** marks the walk
- **Rejected:**
  - R3.9 Cage: SE tools only (3 points): excluded: with a cage the guard sits in the MCP tools; D1 then guards nothing
  - R3.16 MCP gateway (4 points): scored 4 against 0 for the choice; the person chose otherwise (see Why)
- **Binds:** SE's tools reach the agent as MCP beside its native tools. The guard sees native calls only through the pre-tool hook and the ACP permission requests.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-6a 6a Process data: R6.18 CUE

- **Element:** Process steps
- **Choice:** R6.18 CUE (2 points)
- **Why:** Accepted: CUE for process and template schemas. Conditions: agents understand it well, it renders well as HTML and as Markdown. The items themselves stay Markdown with YAML front matter (CUE checks YAML too). So most ground truth stays Markdown.
- **Forced by:** Tools +1: Schema and data unify and are checked by a Go library, so a wrong process file is refused deterministically.
- **Evidence:** marks sourced
- **Rejected:**
  - R6.5 Nested steps with evidence (v5) (0 points): scored 0 against 2 for the choice
  - R6.4 SIPOC activities (v4) (-3 points): Guidance -1: Flat activities: guidance cannot attach to a nested part of a step.
  - R6.30 Linear step list (-8 points): Two fronts -1: Streams and a DAG are deferred until a test needs them. So build and design cannot run as parallel branches of the process.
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
  - R6.17 Typed parameters, set at each use (0 points): scored 0 against 6 for the choice
  - R6.18 CUE unification (-3 points): Guidance -1: Unification merges values order-free, so saying where one resolved value came from is harder than with explicit `with`.
- **Binds:** Each use records the exact version of the guidance and tools it resolved; an update changes nothing until a use is re-resolved.
- **Back-check:** Lockfiles (npm, Cargo, Nix) do the same; they learned that lockfiles drift without a routine to refresh them.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-6e 6e Guidance: R6.32 Tagged guidance on steps

- **Element:** Process steps
- **Choice:** R6.32 Tagged guidance on steps (3 points)
- **Why:** Tags pick the step's guidance; SE opens the step with it, and a person gets the printed notes on the page. The agent's own skill discovery stays on: every skill stays listed by name. The agent may load any it finds useful. SE logs which it loaded.
- **Forced by:** Guidance +1: A nested step inherits its parent's tags and adds its own. So guidance narrows to the step instead of a whole template.
- **Evidence:** marks guessed
- **Rejected:**
  - R6.26 Skill names only (2 points): Without an agent -1: The step yields skill names that a harness loads. A person by hand gets names, not the printed notes.
  - R6.1 Tags (old SE) (0 points): scored 0 against 3 for the choice
- **Binds:** Steps carry tags that pick their guidance; the agent's own skill discovery stays on and SE logs what it loaded.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-7a 7a Settings store: A8 Settings as items

- **Element:** Settings
- **Choice:** A8 Settings as items (2 points)
- **Why:** A setting is a Markdown item from a setting template. The description is in the body, and the value (at least the default) is in the front matter. Table views edit them later. A change ripples like any item change. The usual change is a session override. Agents read and write only through the warm model, whose generic write-protect list holds the settings files. So an agent cannot change a setting. A person can. This keeps F64 (settings are a person's act). Native tools bypass the warm model. So the settings paths are also on the doors' block list (pre-tool hook and ACP permission). The watcher also flags a settings change that did not come through the page (5.3 finding).
- **Forced by:** Project state and recovery +1: A project setting is shown and recovered like any other item, with its history in the repository. So the same state view covers it (row 7 A8).
- **Evidence:** marks guessed
- **Rejected:**
  - A3 Scoped YAML files (0 points): scored 0 against 2 for the choice
  - A5 Files true, hub KV a projection (1 points): scored 1 against 2 for the choice
  - A4 Hub KV only (-1 points): Project state and recovery -1: Project settings live only in one machine's KV bucket, not in the repository. So a colleague's clone or a fresh machine does not see them. Also, F11.c's repository record is missing (row 7 A4, F11.c).
  - A7 Event-sourced (1 points): Version moves -1: Old events must stay replayable after every format change. That is a known cost of event sourcing (Fowler, cited in row 7).
- **Binds:** Settings are Markdown items guarded by the warm model's write list, the doors' block list and the watcher. A person changes them on the page or the CLI.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7b 7b Chat holds: B2 Re-stated at compaction

- **Element:** Agent binding
- **Choice:** B2 Re-stated at compaction (6 points)
- **Why:** Accepted.
- **Forced by:** Guidance +1: After a compaction or resume the agent gets its non-default settings back in context. So it follows them, and SE can point to what it was told (row 7 B2; PreCompact and SessionStart compact in both harnesses' hook docs).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - B1 File keyed by session (0 points): scored 0 against 6 for the choice
  - B3 Rebuilt from the transcript (-2 points): Guardrails -1: Take a replay that does not tell a person's line from an agent's line. Such a replay applies a settings command the agent wrote. That gets around the reserved-act check (F64).
- **Binds:** SE re-states the session's state after every compaction or resume. It states the package, the step, what waits for the person and the open critical and error findings, at most four lines. It never lists settings values (the person, at AB4.3's bless). It must know when a compaction or resume happened.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-7d 7d Guard stands: D1 Pre-tool hook to the hub

- **Element:** Agent binding
- **Choice:** D1 Pre-tool hook to the hub (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - D3 MCP cage (-5 points): Efficiency -2: The cage cost 29,300 tokens per turn in quackitect v3 and was dropped in v4. That cost is far beyond twice the overhead of a hook call (row 7 D3).
  - D2 OS sandbox (-5 points): Guardrails -2: A sandbox only fences files. It gives no verdict per action. So a refused --no-verify and a reserved-act command from the agent (C3) are no longer enforced. Guard levels are not enforced either (row 7 D2, pruned: OS sandbox as the only wall).
- **Binds:** Every guard stands in the pre-tool hook, which asks the hub; without the hub the hook must fail closed for the block list.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7e 7e Push guard: E1 Tracked pre-push hook

- **Element:** Process steps
- **Choice:** E1 Tracked pre-push hook (1 points)
- **Why:** Accepted.
- **Forced by:** Version moves +1: The hook is tracked in the repository. So a new hook version reaches every clone with a pull instead of a reinstall per clone (row 7 E1, core.hooksPath).
- **Evidence:** marks guessed
- **Rejected:**
  - E2 Local gate remote (0 points): Project state and recovery -1: Work sits in a local bare repository before it is forwarded. So a crash between gate and forward leaves the state split across two remotes.
  - E3 Hook by RUNME (0 points): scored 0 against 1 for the choice
- **Binds:** The push guard is a hook tracked in the repository; it works only where SE is installed (no CI, DEC15).
- **Back-check:** pre-commit and husky ship hooks the same way and learned they are skipped with --no-verify; our block list covers that flag.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-7f 7f Override: F3 One action

- **Element:** Process steps
- **Choice:** F3 One action (0 points)
- **Why:** Not time-boxed: a wall that comes back by itself changes behaviour nobody understands. One action, at most per session.
- **Forced by:** Guardrails +1: The wall stands again after one let-through action. So a forgotten override cannot leave a guard down (row 7 F3, Codex per-request approval).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - F2 Time-boxed (3 points): scored 3 against 0 for the choice; the person chose otherwise (see Why)
  - F4 Lowered level (0 points): scored 0 against 0 for the choice
  - F1 Tag (-1 points): Modularity -1: A separate override object beside guard levels is a second mechanism. F4 uses the settings change alone (row 7 F4 trimming).
- **Binds:** An override lets one action through and the wall stands again; a person who needs more repeats it, each logged.
- **Probability wrong:** 2
- **Impact if wrong:** 1

### DEC-10b 10b Close: R8 Empty session, no report

- **Element:** Learn
- **Choice:** R8 Empty session, no report (6 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: A session with no notes and no findings closes with no agent turn (row 10 R8).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R2 Session-end hook (0 points): scored 0 against 6 for the choice
  - N8 Digest at checkpoints (-1 points): Efficiency -1: Mapping notes to findings at every compaction is a model turn per checkpoint, not once per session.
- **Binds:** A session with nothing to say leaves no report; the retro reads absence as nothing found.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-10d 10d Measure: M5 Hub log

- **Element:** Log
- **Choice:** M5 Hub log (3 points)
- **Why:** Through a log module: the hub stays plain and empty; everything it does comes in through a module. Long-term store for replay and the retro: a private per-session artifact in Claude (as for notes). Logs never go into the repository; without artifacts, old logs stay local only.
- **Forced by:** Project state and recovery +1: Step times and SE tool calls come from the hub's own log. That log exists even when a transcript is missing or unreadable (row 10 M5, F22.h).
- **Evidence:** marks guessed
- **Rejected:**
  - M1 Transcript adapters (0 points): scored 0 against 3 for the choice
  - M3 OpenTelemetry (-1 points): Version moves -1: The GenAI semantic conventions are still marked development. A local collector is one more outside tool to keep (row 10 M3).
  - M4 ccusage (-1 points): Version moves -1: An npm tool that reads Claude Code's transcript layout, so it moves with both (row 10 M4).
- **Binds:** The log is a module on the hub in a format outside tools read. Old logs live as private per-session artifacts, never in the repository. Without artifacts they stay local.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-10e 10e Retro finds: A6 Exceedance per step + A3 Repeated sequences

- **Element:** Learn
- **Choice:** A6 Exceedance per step + A3 Repeated sequences (6 points)
- **Why:** Both: exceedance per step and the repeated-sequence miner (retries filtered). The retro ranks findings by total time, cost per run times how often it runs. An expensive step and a cheap one done often are both worth a look.
- **Forced by:** Efficiency +1: The retro finds the costly steps without a model reading transcripts.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - A4 Model induction (-1 points): Efficiency -1: Each retro adds a model reading past trajectories.
  - A8 Micro-retro at close (0 points): scored 0 against 6 for the choice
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
  - B3 Made once by a strong model (-2 points): Guardrails -1: The tool goes from proposal to tool without the inner loop's two blesses. So unreviewed work lands (row 10 B3 against B2).
  - B4 Skill evaluated with and without (-1 points): Efficiency -1: Each accepted proposal adds eval runs with and without the skill.
- **Binds:** Retro and overhaul findings enter the plan as ordinary work items and wait their turn.
- **Probability wrong:** 1
- **Impact if wrong:** 1

## Cockpit (D1, D5, C14, C1, C2)

### DEC-2a 2a Page: O1 Go template, one self-contained file

- **Element:** Pages
- **Choice:** O1 Go template, one self-contained file (1 points)
- **Why:** Always a self-contained file; it tries the server first and falls back to the data island in the file (pages must go by email). A reserved act in a returned file carries no proof of a person. Accepted: the person who collects the file is responsible for it (5.3 finding).
- **Forced by:** Two fronts +1: A colleague or a hand taker fills the page offline with nothing behind it. Then they return the file (probe P1: saved copy reopened with the network off, Go reads the answers back). So a hand-taken package does not wait for SE to be running.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - O12 Local page served by SE (htmx) (0 points): scored 0 against 1 for the choice
  - O14 Page inside the harness (MCP Apps) (-6 points): Two fronts -1: The page exists only while a harness session is open. A colleague without SE and an agent cannot use it. So hand takers and offline review drop out.
  - O17 PDF form (-4 points): Project state and recovery -1: A PDF form is a static snapshot. It cannot show the current state of an item.
  - O16 Word round trip (-7 points): Efficiency -1: Comments on unaccepted insertions are lost and some round trips break the file (pandoc issue 9833). That costs the person extra correction rounds.
- **Binds:** Every page is one self-contained file that works by email; it tries the server first, then its own data island.
- **Back-check:** TiddlyWiki has lived as one self-saving HTML file for twenty years; it paid with browser save quirks and large files.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-2b 2b Answers back: O3 Save in place (File System Access)

- **Element:** Pages
- **Choice:** O3 Save in place (File System Access) (2 points)
- **Why:** With the download as the fallback that always works; a server is used when it is there, which is rare (online sessions).
- **Forced by:** Project state and recovery +1: The answers go into the very file SE reads. So the item's state is current without the person moving a download back. It works only in Chromium (web.dev table), elsewhere it is the datum.
- **Evidence:** marks sourced
- **Rejected:**
  - O2 Save as download (0 points): scored 0 against 2 for the choice
  - O4 Feedback server named in the page (1 points): Guardrails -1: The probe server accepts posts with Access-Control-Allow-Origin * from any page. Without proof of who answered (open question 2), an answer or bless can be posted by anyone who reaches the port.
  - O34 File only (0 points): scored 0 against 2 for the choice
  - O28 Mail link (-6 points): Efficiency -1: The answers arrive as mail text that the person or an agent must read and enter into SE. That is an extra model call or manual step per answer.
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
  - O10 JSON Schema form library (-3 points): Lean output -1: Every page carries a whole form library. Most of it is for schema features no template uses (rule of least power, row 2 heuristics).
  - O13 MCP elicitation (-9 points): Efficiency -1: Form mode takes flat schemas only (MCP spec 2025-11-25). So a nested template needs several elicitations, which means more times the person is asked.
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
  - O9 Anchoring library inlined (-1 points): Version moves -1: An outside library (Apache Annotator, incubator) is inlined into each review copy. It must be tracked across updates.
  - O22 Git notes (1 points): scored 1 against 0 for the choice; the person chose otherwise (see Why)
  - O16 Word comments (-5 points): Efficiency -1: Comments on unaccepted insertions are dropped (pandoc 9833); the person must find and redo them.
- **Binds:** Comments live in the page file and stay private; findings are the public channel.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-2e 2e Overview: O29 Ticket rail

- **Element:** Work queue
- **Choice:** O29 Ticket rail (5 points)
- **Why:** Accepted in principle, like the corporate cockpit; tickets link to their pages; a 'waiting for you' filter. The concrete form is researched in chapter 6 (prior art to orient on).
- **Forced by:** Two fronts +1: The rail is the one queue in plan order (F56.a) with ages. So a waiting item is seen before a worker starves.
- **Evidence:** marks guessed
- **Rejected:**
  - O7 Decision deck (0 points): Two fronts -1: Batching decisions into one pass holds back items until the pass. So the build front waits on the person longer.
  - O5 Local review server (0 points): scored 0 against 5 for the choice
  - O15 Agent platform page store (-2 points): Stays in bounds -1: Project state is written to a hosted store outside the machine and the project.
- **Binds:** The overview is a ticket rail in plan order; its concrete form is researched in chapter 6.
- **Back-check:** Kitchen ticket rails and kanban boards show one queue to the one who acts. The corporate cockpit's 'ready for you' queue worked the same way.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-6c 6c Out of date: R6.19 Input hashes at checkpoints

- **Element:** Work queue
- **Choice:** R6.19 Input hashes at checkpoints (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - R6.7 Task checksums (-3 points): Project state and recovery -1: Task keeps its checksums in a local folder outside Git. So a clone on another machine sees every step out of date. The datum's trailers travel with the history (probe P1).
  - R6.8 Lock file (DVC) (-4 points): Two fronts -1: A committed dvc.lock conflicts when parallel branches each record stages (row 6 pruned list).
  - R6.10 Red-green, early cutoff (-2 points): Project state and recovery -1: rustc keeps the dependency graph of its last run on disk. That stored graph can go stale after a crash or branch switch. The datum derives everything at each read. The datum already shows the early cutoff itself (probe P1: unknown turns green without rework).
- **Binds:** Each checkpoint stores the hashes of its inputs; a changed hash marks the step out of date.
- **Back-check:** Build tools (Bazel, Nix) key results by input hashes; they learned that a missed input gives a silent stale result.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-6d 6d Next: R6.16 Worklist per role + R6.35 Toward a goal

- **Element:** Work queue
- **Choice:** R6.16 Worklist per role + R6.35 Toward a goal (9 points)
- **Why:** With 'toward a goal': the out-of-date steps on the path to the caller's goal (default: the next gate), cut to the caller's role. They are computed at each ask and cached where it is expensive and its inputs did not change (C11).
- **Forced by:** Two fronts +1: Each role sees only what waits for it (Camunda candidate groups, quack v4 pulled). So the person's reviews and the build pool's work run side by side (F7.c).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R6.22 From position, never stored (0 points): scored 0 against 9 for the choice
- **Binds:** 'What next' is computed per caller from role and goal at each ask, cached only where expensive.
- **Back-check:** Camunda's candidate groups give each role its own task list; it learned that lists need a clear owner per task.
- **Probability wrong:** 1
- **Impact if wrong:** 2

## Quality gate (C6, C8, C9, C12)

### DEC-8a 8a Templates: 8.4 CUE

- **Element:** Process steps
- **Choice:** 8.4 CUE (1 points)
- **Why:** Same language as the process data (6a).
- **Forced by:** Tools +1: CUE derives a template by unification and points to file and line. Probe P2 showed JSON Schema's allOf derivation adds spurious unknown-field errors once the parent part fails. CUE's closed definitions should not repeat that. Embedded as a Go library, so no extra process.
- **Evidence:** marks guessed
- **Rejected:**
  - 8.3 JSON Schema in Go (0 points): scored 0 against 1 for the choice
  - 8.5 Typed records (TRLC) (-3 points): Tools -1: TRLC ships only in Python (row 8: 'shipped (Python); idea for Go'). So each check starts an outside process. Its own record language gives no direct tool schema or HTML form for F44.c.
- **Binds:** Templates are CUE, the same language as the process data.
- **Probability wrong:** 2
- **Impact if wrong:** 3

### DEC-8b 8b Editor: 8.7 Own language server

- **Element:** Checks
- **Choice:** 8.7 Own language server (4 points)
- **Why:** Accepted: the same checks as the gate, for Markdown front matter and CUE alike; other editors need configuration only.
- **Forced by:** Tools +1: The editor shows exactly the findings of the C6 checks (row 8: 'No second checker'). That includes checks a schema cannot express such as broken references (probe P3). So editor and gate never disagree.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.6 YAML language server (0 points): scored 0 against 4 for the choice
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
  - 8.10 STE linter (-5 points): Lean output -1: stelint checks only against ASD-STE100 (F32.c). The foreshadowing and terms rules that the Vale style decides (probe P4) fall away.
  - 8.11 Review agent per rule (-13 points): Efficiency -2: Each prose check costs model calls, one criterion per rule, where Vale costs none.
- **Binds:** Prose checks use Vale with SE's style; Vale must install cleanly on Windows and Linux.
- **Back-check:** Vale is used by GitLab and Datadog docs; its rule packages need upkeep as the style grows.
- **Probability wrong:** 3
- **Impact if wrong:** 1

### DEC-8d 8d Monitors: 8.14 Daemon with watcher

- **Element:** Checks
- **Choice:** 8.14 Daemon with watcher (4 points)
- **Why:** The monitors check the warm in-memory model, which covers every file of interest.
- **Forced by:** Guardrails +1: The watcher sees every file change in the project. That includes changes made by a shell command, another tool or the person's editor. A post-tool hook sees those only as tool calls.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.13 Post-tool hooks (0 points): scored 0 against 4 for the choice
- **Binds:** Monitors run in the daemon against the warm model and see every file change, also hand edits.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-8e 8e Trace: 8.26 Derived from what exists

- **Element:** Checks
- **Choice:** 8.26 Derived from what exists (10 points)
- **Why:** Accepted.
- **Forced by:** Efficiency +1: No link tables or edges for the agent or person to write and keep. Trace comes from a map file, test doc comments and the import graph.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - 8.28 Git trailers (-7 points): Lean output -1: Trace of a code region from blame degrades when code is moved or reformatted. A commit touching several requirements blurs which region serves which. So orphans are found less reliably.
  - 8.20 Suspect fields (quack) (0 points): scored 0 against 10 for the choice
  - 8.21 Doorstop (-4 points): Tools -1: A Python process per trace or integrity check instead of an in-process Go read.
  - 8.22 OpenFastTrace (-1 points): Tools -1: A JVM start per trace run is a large per-call overhead.
- **Binds:** Trace links are derived from what exists; nobody writes link tables.
- **Probability wrong:** 1
- **Impact if wrong:** 3

### DEC-8g 8g Contracts: 8.45 Contract layer on the cache

- **Element:** Checks
- **Choice:** 8.45 Contract layer on the cache (2 points)
- **Why:** Accepted, with 8f: the contract layer is part of SE's impact layer and stops the ripple where a tested contract holds (CR-18).
- **Forced by:** Efficiency +1: Probe P1: a helper change reran its users' tests. The contract layer keeps them closed while the contract results stay the same.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - Whole suite on change (0 points): scored 0 against 2 for the choice
- **Binds:** Each module's contract tests stop the ripple where the contract holds, in SE's layer for every language; contracts must be kept current.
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
  - R2 Kind from trailers (0 points): scored 0 against 4 for the choice
  - R9 Process content (-1 points): Guardrails -1: Without a function folding the kind, the bump rests on a checklist being followed. Nothing computes and checks the highest kind.
  - R5 Change files (1 points): Version moves -1: Change files are a stored format. Also, changesets or knope are outside tools (Node or Rust) to pin.
  - R4 GoReleaser locally (-2 points): Guardrails -1: GoReleaser takes the tag as given. Nothing folds or checks the release kind. So a wrong bump is not stopped.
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
  - R4.25 Side ref, gates on the line (-5 points): Two fronts -1: Steps between gates live on a local ref. Row 9 (T2) measured that a cloud box's Git proxy refuses pushes outside refs/heads/. So a cloud worker that crashes mid-package loses every step since its last gate. The datum pushes each step's commit on the work branch.
  - R4.15 Event log in refs (-6 points): Two fronts -1: The log lives in refs/grite/wal. Cloud workers cannot push refs outside refs/heads/ (row 9 T2, measured). So a cloud worker's events are lost on a crash.
  - R4.17 Event file, union merge (-2 points): Project state and recovery -1: Probe 2: concurrent appends merge cleanly. But two equal events fold into one unless each carries an id. Also, hosted merges do not run merge drivers. The datum's commit trailers have neither weakness.
- **Binds:** A checkpoint is a commit on the work branch, as today.
- **Probability wrong:** 1
- **Impact if wrong:** 1

### DEC-4c 4c Handover: R4.31 The checkpoint commit

- **Element:** Version control
- **Choice:** R4.31 The checkpoint commit (7 points)
- **Why:** Accepted.
- **Forced by:** Project state and recovery +2: The handover reaches every machine with the next push (row 4 R4.31). The datum's local file is read only on the same machine. A cloud session writes none. Row 4 prunes this as breaking F4.c when the file stands alone.
- **Evidence:** marks sourced
- **Rejected:**
  - R4.2 Local file (0 points): scored 0 against 7 for the choice
  - R4.37 Git note (2 points): scored 2 against 7 for the choice
- **Binds:** The handover travels in the checkpoint commit and reaches every machine with the branch.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-4d 4d Undo: R4.18 Operation log (jj)

- **Element:** Undo
- **Choice:** R4.18 Operation log (jj) (1 points)
- **Why:** jj for undo only, so the push guard is not bypassed. It must state its purpose: SE counts its uses, and the next sunset review removes it if it is never used. Commits stay as they are (no micro-commits for undo's sake).
- **Forced by:** Project state and recovery +1: Every operation is logged with a snapshot. The command jj op revert undoes one operation and keeps the later ones (jj operation log docs, row 4 R4.18). This is finer than the datum's return to the last good tag.
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - R4.26 Forward commit (revert) (0 points): scored 0 against 1 for the choice
  - R4.21 Shadow repository (0 points): Stays in bounds -1: A second repository is written outside the project's history; Cline keeps it in the editor's storage. It must be placed inside SE's installation to meet Q3, and it copies the project's files there.
- **Binds:** jj is installed for undo only, as a side tool over version control. It works locally and never pushes, so it needs no pre-push hook. SE counts its uses and the next sunset review removes it if unused.
- **Back-check:** jj's operation log undoes any repository operation; it learned to coexist with Git by writing Git commits, so the push guard still sees them.
- **Probability wrong:** 2
- **Impact if wrong:** 1

### DEC-9c 9c Claim: T1 Branch push

- **Element:** Work queue
- **Choice:** T1 Branch push (0 points)
- **Why:** Accepted.
- **Forced by:** nothing marked better than what exists today, so what exists stays (tie rule)
- **Evidence:** marks the walk
- **Rejected:**
  - T3 Hub key-value (-5 points): Two fronts -1: Probe: one of 20 takers wins in about 1.3 ms. But a hub claim is seen only on the same hub. So a colleague's machine or a cloud worker (F57.d) cannot take or see it (row 9 seams). The datum's branch claim reaches every taker.
  - T4 Hub work queue (-5 points): Two fronts -1: Probe: 10 packages, 3 pulling takers, each taken once. But only takers on this hub can pull. So off-hub takers of F57.d are left out (row 9 seams).
  - T5 Ready list (beads) (-2 points): Two fronts -1: The claim is atomic only inside beads's own database. Two machines can both claim before they sync. The datum's push is decided by the host (row 9 probe: exactly one of 20 pushes won).
  - T7 Local ref (-5 points): Two fronts -1: Probe: update-ref with an empty old value refuses the second take, but only on one machine. Cloud workers and colleagues cannot claim this way (F57.d).
- **Binds:** A worker claims a package by pushing its branch; two pushes of the same branch conflict on the host.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-9e 9e Buffer: S2 Person as the drum

- **Element:** Work queue
- **Choice:** S2 Person as the drum (6 points)
- **Why:** Accepted.
- **Forced by:** Two fronts +1: New work starts only when the person consumes from the buffer. So the queue neither runs dry nor floods (drum-buffer-rope, row 9 S2).
- **Evidence:** marks guessed, sourced
- **Rejected:**
  - S1 WIP cap (3 points): scored 3 against 6 for the choice
  - S7 One stream until needed (0 points): scored 0 against 6 for the choice
- **Binds:** New work starts only when the person consumes from the buffer; the person's pace sets the system's.
- **Back-check:** Drum-buffer-rope (Goldratt) paces a line by its bottleneck; it learned that the buffer size must be watched or the drum starves.
- **Probability wrong:** 2
- **Impact if wrong:** 2

## Small tools on the bus (D4, D6, C5)

### DEC-4e 4e SE version: R4.22 Answers file + R4.23 Version line (switch on the person's yes, not auto)

- **Element:** Installation
- **Choice:** R4.22 Answers file + R4.23 Version line (switch on the person's yes, not auto) (1 points)
- **Why:** Both: the project names the SE version it needs (version line, an older install switches on the person's yes, F1.e). Also, an update replays the template changes into the project's files (answers file).
- **Forced by:** Version moves +1: The project records its template source and version. An update moves it and replays the template's changes into the project's files. That is the migration Q6 asks for (Copier, row 4 R4.22). The datum only names the version.
- **Evidence:** marks sourced
- **Rejected:**
  - R4.32 Installation lockfile (0 points): scored 0 against 1 for the choice
- **Binds:** A project names the SE version it needs and keeps an answers file. An update switches only on the person's yes and replays template changes.
- **Back-check:** Copier and cruft replay template updates from an answers file; they learned that hand edits conflict with the replay and need a merge.
- **Probability wrong:** 2
- **Impact if wrong:** 2

### DEC-10g 10g Benchmark: X3 Every task with and without

- **Element:** Benchmark
- **Choice:** X3 Every task with and without (3 points)
- **Why:** Every task with and without (quality, on the person's yes). Also, recorded sessions are replayed through SE's hooks and checks. This measures SE's overhead on every version at no model cost (5.3 finding).
- **Forced by:** Efficiency +1: Each task runs with and without SE, with a deterministic verifier. So the plain-agent comparison of Q1 comes from paired runs (SkillsBench, row 10 X3). The datum re-walks archived iterations, which have no plain-agent twin. A cited critique warns that hand-made tasks can overfit.
- **Evidence:** marks sourced
- **Rejected:**
  - X6 Replay for overhead (0 points): Efficiency -1: Measures only SE's own overhead. Row 10 says quality still needs X1 to X5. So it alone cannot show same or better quality than a plain agent (Q1).
  - X2 Harbor dataset (0 points): Stays in bounds -1: Needs a container engine installed on the machine. That is outside SE's installation and the project (row 10 X2, open question 1).
  - X1 Rewind (old SE) (0 points): scored 0 against 3 for the choice
- **Binds:** The benchmark runs every task with and without SE on the person's yes, and replays recorded sessions for overhead at no model cost.
- **Probability wrong:** 1
- **Impact if wrong:** 2

### DEC-6f 6f Explain: R6.31 Source on every value

- **Element:** Explain
- **Choice:** R6.31 Source on every value (3 points)
- **Why:** Explain is a method on each kind of thing (like Python's __str__). A kind without its own falls back to a generic answer, by default asking the agent.
- **Forced by:** Guidance +1: Every resolved value carries its origin (template, parent, step, use, override). So Explain prints where a value comes from without searching, as git config --show-origin does (row 6 R6.13, R6.31).
- **Evidence:** marks sourced
- **Rejected:**
  - R6.25 Link resolver (-2 points): Guidance -1: Explain does no reasoning of its own. It only resolves the link a stop already carries (row 6 R6.25). So it cannot answer "what SE does now" beyond a link. The datum runs a query over the process, log, glossary and settings for each of the four F8.g questions.
  - R6.34 Fixed read-only queries (0 points): scored 0 against 3 for the choice
- **Binds:** Every kind of thing has an explain method; the default asks the agent; every resolved value carries its source.
- **Probability wrong:** 1
- **Impact if wrong:** 2

## In the RAID register

These decisions carry a tripwire, so they live only in the RAID register (each entry's From names its record):

- DEC-3c: RAID DEC19
- DEC-3e: RAID DEC23
- DEC-7c: RAID DEC22
- DEC-10a: RAID DEC24
- DEC-10c: RAID DEC20
- DEC-4a: RAID DEC29
- DEC-8f: RAID DEC25
- DEC-9a: RAID DEC26
- DEC-9b: RAID DEC21
- DEC-9d: RAID DEC18
## Changes after 5.4

Design changes made later, each with its reason. A change with a tripwire lives in the RAID register instead; its
entry is named here. The usage itself is in the stories (`stories/`).

### DEC-U1 One help, which runs nothing (from the 6.1 walk)

- **Element:** Help (was Explain; the ID of the element does not change)
- **Change:** One help for every question: `/se:help <question>` in a session, `se help <words>` in the shell. Each
  element registers its help entries beside its commands. `se explain` and `se why` are dropped. Replaces DEC-6f.
- **Why:** Three entry points for one question confuse the person. The shell form starts no agent, so it is fast and
  free. Help that runs a command would hide what changed; it names the command instead.
- **Rejected:** Separate explain and why commands (DEC-6f); help that runs the command it finds.
- **Applies to:** F8.g, C5, the element Explain, Story 3.

### DEC-U2 Each command declares its places, and earns its keep (from the 6.1 walk)

- **Change:** Each command declares what it does in the shell (`se <command>`), in a session (`/se:<command>`) and as
  a tool for the agent (MCP). A place it declares nothing for, it does not appear in. A command exists only where it
  has a mechanical part; all else is plain words to the agent.
- **Why:** A command without a mechanical part only repeats what the agent does from words. Every command costs code,
  help and tests. Usually the shell does the mechanical part and the session adds a skill.
- **Rejected:** One shell command per step and tool, generated from the registry (old IF4.b, Q20).
- **Applies to:** IF4.b, Q20, DEC-3a, every story.

### DEC-U3 Every act of a person is reachable without a shell (from the 6.1 walk)

- **Change:** Every act of a person is reachable as `/se:<command>` or on a page. Where a page exists, the page is the
  person's place. The shell keeps what is local to the machine.
- **Why:** In a cloud session the person has no shell.
- **Open for 6.4:** how a person opens an SE page from a cloud session (SP5 assumes a local server).
- **Applies to:** IF4, F11, F64.

### DEC-U4 The status bar replaces the start report and `se check` (from the 6.1 walk)

- **Change:** While SE runs, one row under the prompt shows SE's version, the queue, the open notes and the
  specification issues. It also shows the counts of findings, what is in work, and help. In the shell, `se status`
  prints what needs no agent.
- **Why:** The person sees the state all the time without asking. It also shows that SE is loaded.
- **In the RAID register:** A25 (spike SP6). If SP6 fails, the start report and `se check` stay.
- **Applies to:** IF4.a, F10, F11.f, Story 3.

### DEC-U5 One filter language (from the 6.1 walk)

- **Change:** Every list in the shell, the session and the pages takes one filter language: Obsidian Bases. The box
  also takes quackitect's filter as its short form (words, `name: value`, `and`, `or`, `not`, brackets, KQL wildcards
  and Lucene `/regular expressions/`) and turns it into Bases. Text changed with IT3.1, as blessed.
- **Why:** Reuse, and one language to learn. The trace filter also replaces a delta function: `iteration: 2 and
  se.downstreamOf: CR-4` (IT3.2, as blessed). Delta reviews at each gate are parked.
- **Applies to:** a new facet, IF4.c (the cockpit), the trace.

### DEC-U6 One settings command, with guarded settings (from the 6.1 walk)

- **Change:** `cfg get` and `cfg set`. A key can be a query; a write to more than one key needs `--batch`. A guard is
  a setting whose change is a reserved act and needs `--why`. Defaults change only in SE's source code.
- **Why:** A wildcard write without `--batch` is most likely a mistake, so SE warns and changes nothing. The person must
  be able to switch a guard off in a live chat. That rests on SP7 (RAID A13, DEC22). The system can break, so every
  guard can be switched off at once (`cfg set guard.* off --batch --why`). This replaces old SE's god mode, which is not
  built again. Switching one guard off is the override. There is no `se override` and no one-action override (this
  replaces that part of DEC-7f: the person sees no need for it).
- **Applies to:** F11, F51, DEC-7a, DEC-7f, PS3, Story 3.1.

### DEC-U7 Corrections hold for the session; the retro makes rules (from the 6.1 walk)

- **Change:** A correction holds for the rest of the session and SE notes it. The next retro decides whether it
  becomes a rule. This includes forbidden words.
- **Why:** A rule must justify its existence. Turning every remark into a rule grows the rule set back into scar
  tissue (R2).
- **Applies to:** F8.e, the Guidance measure in chapter 1, UC4.

### DEC-U8 Only design decisions are recorded (from the 6.1 walk)

- **Change:** SE records a decision with its options and reason only when the chosen option is not obviously better.
  An overruled proposal or the order of work is not recorded.
- **Why:** A record exists so that the same question is not argued again. Trivial choices only add noise.
- **Applies to:** F8.d, UC4.

### DEC-U9 Notes stay open until they have a disposition (from the 6.1 walk)

- **Change:** `/se:note` or `se note` records a note and does nothing else. Notes stay private, never in Git. Where the
  harness lets a session make artifacts, notes go into one private notes artifact per project, one document per note.
  Else they go into the local log. An artifact stays until it is deleted, so a collector on any machine reads it. A
  retro deletes each note it collected. A note stays open until a collector gives it a disposition. A collector is a
  worker's field report when its work is done, a gate, or a retro. A retro collects the notes of the local sessions on
  its machine, the main session's included. A gate does not pass while a note it collects is open. An overhaul runs at
  the start of the retro it is due in.
- **Why:** A note closed into a field report at session end can be lost (R18). An open count makes it visible. The
  main session writes no field report, so the retro collects its notes. Three collectors cover the usual cases; a
  fourth store is not worth its cost.
- **Accepted gaps,** only where notes are in the local log: a worker that stops before its field report (rare). Another
  gap is notes of a session on a machine where no later gate or retro runs. A third is a cloud session whose machine is
  replaced before a gate or a retro.
- **Rejected:** open notes as items in the project repository (notes stay private). 5.4 record 10a rejected the session
  artifact as the store (N4), because it depends on the harness. The person accepts that dependency behind an adapter,
  with the local log as the fallback.
- **Applies to:** F22.g, F54.c, F61.g, DEC24, R18, LN1, Story 7.

### DEC-U10 The agent pushes only through `se push` (from the 6.1 walk)

- **Change:** In a managed folder, the Git hook applies the same rules to a person and an agent. The agent's raw
  `git push` is refused and names `se push`, a tool for the agent only.
- **Why:** Agents write ad hoc scripts around a push. One door gives one call and one place to check. When the push
  package is designed, earlier transcripts show what the door must cover; if nothing, `se push` goes.
- **Applies to:** F26.

### DEC-U11 Components from the remotes, with dependencies and an editable mode (from the 6.1 walk)

- **Change:** SE finds component repositories on the clone's Git remotes, `origin` first. Only `RUNME setup` installs
  or removes one, never a session. Dependencies reuse old SE's design (`docs/components.md` on old SE's `main`) in
  YAML: a `component.yaml` mark, a `components:` list in `se.yaml` with pins, `optional`, `dev`, and a lock file.
  `--editable <path>` builds against a local source through a Go workspace, per clone.
- **Why:** Reuse of a working design. An install may need a build, which does not belong in a session. A record per
  clone lets several clones on one machine run different builds (SP1 checks it).
- **Rejected:** One version per machine (old SE).
- **Applies to:** F1, F11, Q17, Installation, Story 3.1, Story 9.

### DEC-U12 The benchmark is a dev dependency of SE (from the 6.1 walk)

- **Change:** The benchmark is a component, and SE lists it with `dev: true`. It is installed only in SE's own clones.
- **Why:** A customer's project gets no benchmark question (C12). The overhaul only mints work items; the benchmark is
  its evidence, so the overhaul may ask whether to run it first.
- **Applies to:** F55, UC13, Story 9.

### DEC-U13 Settings in `se.yaml` (from the 6.1 walk)

- **Change:** `se.yaml` at the top level holds the settings as key-value pairs, and its key `project:` marks an SE
  project. Other tools keep their sections in the same file, such as `runme:`. A file with only such sections marks no
  SE project. Each parameter's description is Markdown, one per parameter.
- **Why:** C10 says YAML. Values are no prose; descriptions are.
- **Rejected:** `se.toml`; settings in a Markdown file.
- **Applies to:** F13, ST1 D2, Story 4.

### DEC-U14 Planning, the build and the gates live in the cockpit (from the 6.1 walk)

- **Change:** The cockpit holds the plan and its bless, backlogging, the progress map and the queue. It also holds the
  process view with the gates and their bless, and the trace filter. Each work item is a page with Bless and Send back.
  The retro report is a page. Their shell commands are dropped.
- **Why:** Every interface element earns its keep. One page with one filter language replaces many hyper-specific
  commands; for anything else the person asks the agent.
- **Open for 6.4:** the cockpit's requirements, collected into IF4.c and the Pages design inputs.
- **Applies to:** IF4.c, F22, F53, F61, Stories 10 to 12.

### DEC-U15 The person confirms a release (from the 6.1 walk)

- **Change:** Confirming a release is a reserved act: `y` at the shell prompt or the button on the release
  confirmation page, never the agent. There is no `--yes`.
- **Why:** A release reaches customers and cannot be taken back. Full autonomy stays backlogged (F64.d).
- **Applies to:** F15, F64.a.

## Changes in 6.3 (contracts between elements)

The data are in `ch6/i2/contracts/`; `ch6/i2/contracts63.py` checks them and writes `ch6/i2/contracts.md`.

### DEC-U16 Two kinds of names: values and requests

- **Change:** A value has one writer and any number of readers (quackitect's wiring). A request has any number of
  callers and one responder; its subject names the kind of request, never an element (MSG1 open point 1).
- **Why:** Requests come from three doors (shell, chat, page); one writer per name would split each request in three.
  One responder keeps "who answers" decided at start, and a replacement element answers the same name.
- **Also:** The hub stamps `at` on every message, so no pure module reads the clock for it (R63-16). Subjects are
  per name; this replaces MSG1 D5, and HUB1's `Subscribe` takes a name.
- **Applies to:** MSG1 D5, HUB1 D4, every element.

### DEC-U17 One status summary, from the Work queue

- **Change:** `work/state` holds the counts of the status bar of Story 3 (Q, N, S, I, W, E, C). It also holds the step
  in work or a foreign project, and the out-of-date steps. The status bar, `se status` and the cockpit only render it.
  The version comes from the install record, and its star from what RUNME last said is new. The agent's own short text
  stays inside Agent binding.
- **Why:** Four surfaces showed the same counts with no owner (C62-19). The Work queue already derives the project
  state from findings, the trace and the queue.
- **Applies to:** DEC-U4, F10.a, IF4.a, IF4.c, SP6.

### DEC-U18 Version control owns Git and the Git host

- **Change:** The Version control element is the one port to Git and to GitHub's issues and pull requests (IF6).
- **Why:** The Work queue and Learn both used GitHub issues; each outside thing gets one I/O module (CR-19 6.3).
- **Applies to:** Version control, Work queue, Learn, VC1.

### DEC-U19 Two new I/O modules: Clock and Programs

- **Change:** Clock publishes the time; Programs runs every outside program that no other I/O module owns (go, vale,
  git-cliff, jj). The harness's process stays with Agent binding, obs with Pages, Git with Version control: each
  outside thing has one owning I/O module (`outside:` in `ports.yaml`).
- **Why:** Only I/O modules touch the world (CR-18). Without them, Checks, Learn and Undo would each start processes,
  and the Work queue would read the clock itself.
- **Applies to:** Checks, Learn, Undo, Work queue.

### DEC-U20 `page` goes; `note` comes

- **Change:** No `page` message: obs serves the pages as files, and a returned form is a request. A `note` type
  carries notes; Learn keeps them through two adapters: the notes artifact through the agent's artifact tools,
  then the local log (DEC-U9).
- **Why:** A page in a message duplicated the file; a returned form is an `items/put`, checked against its template (PG2). Notes need a type that the gate and the status summary can read
  without their text leaving the private store.
- **Applies to:** MSG1, LN1, Pages, Learn.

### DEC-U21 One manifest per element

- **Change:** Each element declares, in one manifest, its commands with their places, its help entries and its
  parameters. The registry publishes the manifests; the command line, the agent tools, the skills, Help and
  Settings read them.
- **Why:** Three registrations per element (RG1, EX1, ST1) would drift apart (C62-17).
- **Applies to:** RG1, EX1, ST1, DEC-U1, DEC-U2.

### DEC-U22 A reserved act carries the proof of a person

- **Change:** A request for a reserved act carries its proof: a page button, a shell prompt, or a typed command
  caught before the model (SP7). Its responder asks the guard, which checks the proof against F64.
- **Why:** Three ways to prove a person, one check (C62-20). The responders stay free of the rung logic.
- **Applies to:** F64, PG4, PS3, SP7.

### DEC-U23 Components extend SE by reading values

- **Change:** A component reacts to what SE publishes; it never hooks into another element's flow. The benchmark
  reads `release/status` and publishes its advice, which the chat and the release page show.
- **Why:** The release stays the same with or without the benchmark (DEC-U12); a component adds no contract to
  Checks (C62 note 5).
- **Applies to:** Benchmark, Checks, DEC-U11, DEC-U12.

### DEC-U24 The Work queue owns `se push`; Checks gives the verdict for a tree

- **Change:** `push/package` is answered by the Work queue: merge onto main, `checks/verdict` for the merged tree,
  push (DEC26). The pre-push hook asks for the same verdict and reuses it for the same tree.
- **Why:** PS3, Story 3 and WQ4 named two flows and two owners (C62-13). One verdict per tree runs the slow part
  once (R22).
- **Now:** The push asks the checks in its own process (`checks.Blocking`), and a Git hook asks the same. The request
  is gone: nothing answered it.
- **Applies to:** DEC26, DEC-U10, PS3, WQ4, CK1.

### DEC-U25 The command line is an actor element

- **Change:** The `se` command line is its own element in the actors layer, beside Agent binding and Pages. It is
  generated from the manifests; its y/N prompt is one proof of a person.
- **Why:** The shell is a door of a person (R63-11). In Process steps, the process layer would touch the terminal.
- **Applies to:** RG1, Process steps, DEC-U22.

### DEC-U26 Work packages are cut by shape and measured, not estimated

- **Change:** A work package does one thing: one process sentence, one output, the few files it owns and the tests
  that show it. Things that fit together stay in one work package. Each work package gets its own worker. SE measures
  its design input and its design output from start to done. Nothing is estimated, and no time limit is fixed. Measured
  times stay in the local log, never in the repository or an issue. The retro lists the slowest work packages, and
  the next cut splits such work. The plan schedules by the order and count of work packages; `days` goes. Each page
  of the cockpit is its own work package; its design input, written in the loop, defines the page and its HTML in
  detail.
- **Why:** Estimates were too long; a measured time is true. Time is private. A good size: one process sentence,
  one output, one or two owned files, one or two tests and one or two inputs. Small work packages are fine.
- **Applies to:** F57.h, F58.b, Story 11, Story 12, 6.4, `prelim/plan.yaml`.

### DEC-U27 The person is the bottleneck: a buffer with two marks

- **Change:** SE counts the items that wait for the person, design inputs and outputs together. Between a low mark (5*)
  and a high mark (10*), SE keeps the number of workers. When the count falls to the low mark, SE starts more workers.
  Above the high mark, SE lets workers finish their current work and then stops them. Each new worker goes to the front
  with fewer items waiting. So design inputs and outputs wait about one to one. If design inputs need two workers to
  keep up, SE runs two. Both marks are settings. This replaces the single queue size of F57.c. Inside the flow there is
  no fixed number of workers: the person's pace is the throttle, and when the person stops reviewing, the workers stop.
  The cap of C1.d (default 1) holds only outside the flow; its 3* inside streams was a guess and goes.
- **Why:** The person in the middle is the slow part, and must stay the only bottleneck. Design input was the slow
  front in earlier work: designs waited to be drafted while workers were free. Two marks keep the number of workers
  steady instead of starting and stopping them at every item.
- **Applies to:** F57.c, C1.d, RAID A4, Work queue (dispatcher), 6.4.

### DEC-U28 Shell-safe commands

- **Change:** No code goes through a quoted shell argument: a script goes into a file and runs by its path. Long text
  goes in a file or on standard input. No shell is nested in another. PowerShell is 7.3 or later. SE's own tools start
  programs with an argument list, never a shell. A guard refuses the risky forms before they run, with the file route as
  remedy (enabler SH1). The brief names the session's shell.
- **Why:** Quoting breaks commands in almost every session on Windows, and reminders did not hold. Others report the
  same; a check that refuses the command holds (`ch6/i2/shell-research.md`).
- **Applies to:** SH1, IS1 (the brief), PS3, RG1, every `se` command that takes long text.

### DEC-U29 Lessons from earlier builds, worked into the plan

- **Change:**
  - A worker environment enabler (WE1): a fresh worktree is ready in one step (dependencies, the project's own hooks,
    identity, nothing inherited), with a readiness check.
  - The plan tools have their own tests, on Windows and Linux, before any worker uses them (PL1).
  - The brief says: the person's current words beat stale text in a card. A rename the person orders covers every
    reference. Check evidence against the latest shared code. Run lint and type checks before the full gate (IS1).
  - A finding can go to a later work package as an open point instead of a send back. A send back also sends back the
    work built on it (F57.e, F57.i).
  - A changed input that changes no decision, goal or test is aligned by the agent: the bless stands, and the version
    history shows it. Only a change that breaks the design (a decision, goal or test must change) reaches the person,
    as an align note (F57.i). In earlier work, the person got too many notes for trivial changes.
  - The design input's bottom line ends with what the person decides. A design whose input changed after its freeze gets
    an "Align notes" section; its page shows its version history.
  - Each learning in a field report gives what went wrong, the proposed fix, the owner and place, and its state
    (done or proposed) (LN1).
  - Each page work package is tested in a real browser with a screenshot check, and the server refuses every action
    the page shows as unavailable.
  - Before a group of work packages starts, a fresh reader reads its design inputs.
  - A request to someone outside (IT, a product owner) is a work package without worker time, with an earliest date.
- **Why:** In earlier field reports, setup and tool problems came up again and again, more than product problems.
  A page passed its unit tests but failed in the browser. A worker lost a review round to a stale name in a card.
- **Applies to:** WE1, PL1, IS1, LN1, F57.e, F57.i, the design input shape, the 6.4 cut.
- **Also:** `prelim/plan.py` and `reuse.py` are ad hoc Python for this iteration only. The plan tool PL1, in Go,
  replaces them; no Python ships.

### DEC-U30 The cut prepares work packages; the design input is written in the loop

- **Change:** 6.4 cuts the work and prepares each work package's card: one process sentence, the inputs with their
  links. The card also holds the references and what to look for in them. It holds the open points it inherits, the
  outputs, the files it owns, its tests and its reviewer. 6.4 writes no design input. A worker writes each design input
  inside the loop (F56), from its card, without searching around. The preliminary design inputs in
  `prelim/design-input/` are rough starting material for their workers, not finished inputs.
- **Calibration** (for this and later cuts): a waiting card is about 40 words: a title and one process sentence of about
  10 words. It holds its inputs as package IDs (about two) and outside inputs. It holds one output in a few words, one
  or two owned files, and one or two tests as short phrases. It also holds what the trace needs (element, serves,
  reviewer). The cutting agent also writes in what it already knows and the worker would otherwise have to find out.
  Examples are a source and what to look for, or a pitfall. It does this without extra research. A design input written
  in the loop adds several hundred words (up to about 1,300). After the input bless, the build worker fills the design
  output, the page's second half (`prelim/README.md`, "Design output shape"). That is a few hundred words, more when it
  has many deviations or learnings. Today's preliminary cards stay as they are. Only the sizes are the model, not the
  earlier form. The work item page (IF4.c) is one page for the card, the design input and the design output in all their
  states. It is a page work package, and its design input designs the form.
- **Why:** Design inputs written up front for every package would delay the start of the build. With the design input
  inside the loop, the first packages build while later ones are designed. Each design input uses what the earlier
  packages taught. This worked in earlier work.
- **Applies to:** 6.4 (step model e1009), F56, F57.a, the page work packages.

### DEC-U31 Choices of the 6.4 cut

- **Change:** Items owns the filter language (IT3); the shell, the session and the pages use `items/query`. The
  release is its own group of work packages (CK5). Version control has two ports in two groups: Git (VC1) and the
  host (VC3). The element manifests (MF1), the clock (CL1) and the programs module (PR1) are enablers. Spikes SP8
  (notes artifact, RAID A28), SP9 (pages from a cloud session, RAID A26) and SP10 (Git inside SE's process, Q21) are
  added. The board's content moves into the repository through BD1.
- **Why:** Each was carried to 6.4 (R63-4, R63-12 to R63-15, R63-30). The filter belongs where the index is, so one
  filter gives the same items everywhere (IF4.e).
- **Applies to:** `ch6/i2/packages.yaml`, `ch6/i2/cut64.py`.

### DEC-U32 Trivial work packages and the side tools in a story

- **Change:** The plan may mark a work package as trivial (F56.g). The person's bless of the plan covers both its tabs:
  its agent freezes the design input and builds the output. SE merges it when SE's own test run passes. No person
  blesses it on its own; the person may still open it and send it back. When the work needs a decision or changes an
  interface, the mark lapses and the item joins the queue. The planner marks only boilerplate: ports, adapters and
  generators behind fixed contracts. `cut64.py` refuses a mark on a package that meets the person. Such a package is a
  page, a spike, or a person channel (IF4, IF5, F15, F56, F61, F64, Q9, Q20). It can also be a command or page action,
  or a spike input. The cut marks 27 work packages; WQ5.8 builds the rule. Undo, the call listener and `se tool` stay:
  Story 15 uses them on day 8, and `se tool` is not a hub request (F62.b).
- **Why:** The person spends most review time on the pages. Clear boilerplate needs no human judgement, so it keeps
  part of the queue moving in that time. The plan bless keeps blessing a reserved act of the person (F64). This is
  a trial: the retro looks at what the trivial packages sent back. Also: function C10 is now "Bless and merge".
- **Applies to:** board F56, step 6.4; `ch6/i2/packages.yaml`, `ch6/i2/cut64.py`;
  `stories/story-15-share-for-review-and-discuss-in-a-call.md`; `ch6/i2/contracts/names.yaml`.

### DEC-U33 Where each test is written

- **Change:** A test is written where all it needs is known. 6.5 writes no test; it allocates each verification
  sentence. A sentence served by one package goes to that package. One served by packages on one chain goes to the
  last of them, whose test runs against the real earlier packages. Only a sentence served by unordered packages
  goes to 6.6, which writes its integration test now, unless a story acceptance test already checks it. Contract
  tests are generated from the 6.3 schemas. Package tests are written by the worker in the design input (DEC-U30).
  Every test starts red where it is written: acceptance and integration tests before the plan bless (F57.b),
  package tests before their build.
- **Why:** A test across packages needs only the contracts, which 6.3 fixed. A test inside a package needs its design,
  which the loop writes. On the draft cut, of 250 sentences, 172 go to one package. 39 go to the last package of a chain
  and 39 to 6.6, fewer after the story tests.
- **Applies to:** board steps 6.5, 6.6 and 6.7 (6.7 now names the projection, not estimates, DEC-U26).

### DEC-U34 Contracts between code get no human review

- **Change:** The element contracts are CUE assume-guarantee contracts (research in
  `ch6/i2/contract-language-research.md`). The agent that writes an assumption writes it in that syntax; no prose
  carries a rule. Every contract test is generated from the contracts. Nobody reviews a contract between code. Three
  mechanical checks replace the review: CUE checks the form and every example. Also, both sides test against the same
  contract, so a disagreement fails a test. And person-facing behaviour comes only from blessed sources. The requests a
  person reaches take their examples from the story lines. A rule that no requirement or story gives is a missing
  requirement, and it goes to the person as an align note (F57.i). Errors and warnings are not such rules: the agent
  writes each in the Q5 form. No story is written for them. Only two things reach the person, as one list. They are
  conflicts between stories, requirements and contracts, and person-visible behaviour that nothing gives.
- **Why:** The person judges what a person touches: commands, pages, reserved acts, requirements. Those are already
  blessed in chapters 3 and 6.1. Everything between code is checkable, so a review there adds nothing.
- **Applies to:** `ch6/i2/contracts/`, `ch6/i2/contracts63.py`, 6.5 step 2, 6.6.

### DEC-U35 The work plan: six streams, green points as milestones

- **Change:** The plan has six streams, each a set of elements: Base, Process and checks, Agent and learning, Flow,
  Pages, Installation and side tools (`ch6/i2/streams.yaml`). A package that waits on another stream is a sync point.
  The milestones are the green points: each integration test and each story acceptance test at the last package it
  needs. M1 to M4 are gone: the schedule is only an order (enablers first, then the longest chain). The sync points keep
  the streams from drifting apart. The projection is in rounds until measured times exist. The person blessed the plan.
  It is to be shown in the cockpit (PG7) and fixed in the next iteration if it does not work.
- **Why:** The board's 6.7 makes the green points the only milestones, and progress counts what works. A whole
  story often passed later than its milestone's label: Story 3 needs the package push of the inner loop (WQ4.2). The
  streams follow the dependencies of the cut, so most hand-offs stay inside a stream.
- **Applies to:** `ch6/i2/streams.yaml`, `ch6/i2/plan67.py`, `ch6/i2/plan.md`, `ch6/i2/packages.yaml`, `ch6/i2/cut64.py`.

### DEC-U36 Red for the right reason before the build

- **Change:** The cut gets the acceptance runner (group AT1, element Checks, enablers). AT1.1 ports the iteration 1 case
  runner with its red and can-fail modes. AT1.2 makes runner cases from the story usage blocks and the integration
  tests. AT1.3 is the red run. AT1.4 generates the contract tests as runner cases, and AT1.5 is the boundary import
  check (Q11.d). A test turns green at the last package it needs. That package must come after its case exists. 6.8 is
  checked in concept form by `ch6/i2/red68.py`: each test's red reason, and each want can fail if SE does nothing. The
  person confirmed that the plan bless covers AT1.1 to AT1.5 and spike SP11 (push time on a managed machine, R22). Both
  were added after the bless.
- **Why:** 6.8 found no runner in the cut for the stories and the integration tests. It also found no package that
  generates the contract tests, and no import check for IT29. Three tests held already on the concept files or with SE
  doing nothing (IT23, IT28, IT35). Their then now needs the built system.
- **Applies to:** `ch6/i2/packages.yaml`, `ch6/i2/integration.yaml`, `ch6/i2/red68.py`.

### DEC-U37 The fixes of Gate 6

- **Change:** A story's green point follows every line of its usage, through the usage words of `streams.yaml`.
  Every package with contract tests waits on the contract kit, and the red run takes the contract test cases. The
  trivial rule also covers the session start report (F4.c), the call listener (F60, IF8) and the side tools (F62):
  22 packages stay trivial. The process content is ported from the board's step models. F58 runs the streams in
  chapter 7, planned in 6.7. AB3.3 drives a stand-in harness, since Story 13 stays backlogged. Spike SP12 runs ACP
  on the person's machine before AB2.2. Open questions of Gate 5 sit on the cards they touch (field `open`).
  The person blessed these fixes and IT23, IT28 and IT35, and gave Gate 6 the verdict passed.
- **Why:** The Gate 6 review (`gate-reviews/i2-gate6/report.md`): story tests turned green too early, the contract
  tests had no red run, and five trivial marks met the person.
- **Applies to:** `ch6/i2/packages.yaml`, `streams.yaml`, `plan67.py`, `red68.py`, `cut64.py`, `usage61.py`,
  `integration.yaml`; `tools/raid.py`; board F58 and the 6.1 and 6.7 step models.

### DEC-U38 Time in the requirements, instructions in the tests

- **Change:** Requirements keep their times, marked * for the reference machine. Only the benchmark measures time. It
  runs A and B in turns on one machine and judges over repeats, never by a fixed limit alone. It also measures the
  conversion factor in instructions per millisecond on the reference machine. Every other test counts instructions
  under Cachegrind, against the time budget times that factor. A normal test that reads wall time to judge a result
  fails a guard test; a timeout that only stops a hanging test is allowed.
- **Why:** The first night run put seven wall-clock asserts into normal Go tests, and one failed under load. The
  overhaul tier only covered the case-file suite, and the can-fail runner (AT1.1) was not built yet. Cloud boxes
  share their host, so a fixed time limit there is noise. They also have no hardware counters, but Cachegrind counts
  instructions for Go binaries within about 0.1 % between runs.
- **Applies to:** HANDOVER (Timing), the benchmark (BM1), the test kit.

### DEC-U39 Broken links and the change message of Items

- **Change:** A link to a missing item is a finding of Checks (rule `links.missing`). SE's language server (DEC-8b)
  shows it in the editor where the link is written. Items only keeps the link index. It reports nothing of its own about
  links. The message `items/changed` carries the items of the last burst of file changes plus the ids removed in it. It
  never carries the whole project. The contract examples that show a whole project are fixed to this form.
- **Why:** The night built both reports (IT1.5): one finding needs one owner. Pages, Checks, Process and Work read
  `items/changed` to refresh what changed; a removed item must reach them too (IT1.2).
- **Applies to:** IT1.2, IT1.5, `ch6/i2/contracts/contracts.cue` examples of `items/changed`.

### DEC-U40 No GitHub sandbox; the style stays provisional

- **Change:** Every element tests against the contracts of Version control. Only the version control door's own test
  meets real Git, on a bare repository in a temporary folder. No test or agent run uses a repository on GitHub. SB1
  keeps its local bare-repository reset and its guard. Its reset of a remote by URL has no caller and goes. Pages built
  during iteration 2 use the style through `obs-html --style` on a checkout of the style's provisional branch. A release
  comes with the acceptance of the obs work, done by the agent.
- **Why:** The person: one door test meets the real world, and a GitHub sandbox solves no problem that the local
  bare repository does not. Nothing should wait for a release step of the person.
- **Applies to:** SB1, AT1.1, WE1.1, PG1, obs-html-style-generic.
- **Changed by:** DEC-U92. The setup installs the style at a fixed commit of that branch.

### DEC-U41 Elements run in the hub, started on first use

- **Change:** One process per machine: the hub. The first SE agent that finds no hub starts it as a detached process.
  Every agent connects with its own workspace. The hub exits when idle. The hub process also runs the elements (Log,
  Items, the clock, help, version control). They are known at start from the manifests. Each is started per workspace
  only on its first request. The routing code holds no element logic; the elements stay separate packages. The hub
  always answers at once: while an element starts, a request gets "starting, ask again in N s" with cause and remedy. On
  an idle stop the elements save their values to the state folder and load them at the next start. The hub is one Go
  program with every element compiled in and installed with it. Go spreads the work over cores. The one exception: a
  provisional component in another language (for example Python) runs as its own process. It attaches to the hub over
  the bus to serve its names. Hub off is no design target. Package HUB1.4 builds it.
- **Why:** The night built Log, Items, the clock and help as libraries that nothing starts. A second process beside
  the hub gives nothing the hub cannot. A caller that waits seconds for an index breaks the hub's promise to answer
  fast. The person decided this in the chat.
- **Applies to:** HUB1, LOG1, IT1, CL1, EX1, VC1; `ch6/i2/packages.yaml` (HUB1.4).

### DEC-U42 Typed commands: one accepted risk, one minimum version

- **Change:** An agent that starts a second Claude in its own shell can pass a typed `/se:` command as the person's.
  This is an accepted risk, like `se cfg set` and the y/N prompt (DEC-U25). SE needs Claude Code 2.1.346 or newer,
  the first version whose hook catches a typed command before the model sees it.
- **Why:** SP7 (`ch5/i2/spikes/typed-commands/note.md`). The person accepted SP7's output in the cockpit.
- **Applies to:** DEC-U22, AB4, AB6, the install check of the Claude Code version.

### DEC-U43 The cockpit is a standalone page on GitHub

- **Change:** The person's cockpit is one HTML file with no install and no data of its own. It reads the work packages
  from GitHub issues and writes the person's answers back as labels and comments. It polls with ETags every 10 s by
  default, each repository on its own turn. So GitHub sees little load. An unchanged poll costs no rate. Each item lives
  in the repository it is about (SE items in SE, obs items in obs). The cockpit reads a list of repositories and shows
  one queue. The sandbox repository holds tests only. The agents and the cockpit never talk to each other. GitHub is the
  only shared state. A first use needs a GitHub token; the page itself explains how to make one.
- **Why:** A server in a cloud session cannot be reached from the person's machine, and the artifact cockpit made
  each agent write ask the person. The person runs the page on the machine they use. SP4 measured the polling cost
  and the body limit; SP5 gave the page pattern and the island.
- **Size rule:** when a design input with its output does not fit one issue body (65,536 characters), the package is
  too big. Split the package.
- **Applies to:** DEC-U27 (the buffer), IS1, WQ2, VC3, package CP1. Replaces the artifact cockpit.

### DEC-U44 Elements are WebAssembly modules in the hub, one instance each (replaced by DEC-U46)

- **Change:** This replaces "every element compiled in" of DEC-U41; the rest of DEC-U41 holds. Each element is a
  WebAssembly module that the hub loads on the element's first request in a workspace. Each workspace loads the modules
  of its own build (DEC-U11). In editable mode the hub swaps a module when its build changes. A module has no network,
  files or programs of its own. The hub hands in only the doors, so the rule "only doors touch the outside" holds by
  construction. A fault in a module stops that module only; the hub answers "starting, ask again" and loads it again.
  One instance per module at the start, no pools. Inside the hub, requests between modules go in memory; NATS stays the
  hub's door for everything outside it. That is agents, the shell, pages and provisional components in other languages.
  A call cycle between modules is refused with cause, not left to hang. The hub measures each module's time per request.
  The first profile decides whether a module needs more.
- **Why:** Go cannot load and unload Go code in a process on Windows (the plugin package). WebAssembly through wazero
  gives crash isolation, versions per workspace and hot swap in one process. Measured: a swap takes 5.8 ms. A 1 KB
  message takes 256 µs against 22 µs native, about 0.5 % of the 50 ms hook budget. Also, 4 instances use 4 cores. The
  person chose one instance per module and profiling first.
- **Applies to:** DEC-U41, DEC-U11, HUB1.4, AT1.5 (the door rule), every element package.


### DEC-U45 Every page is readable on a phone

- **Change:** Every page SE makes or uses is readable on the screen the person looks at. This goes down to a phone of
  about 6.5 inches (about 400 CSS pixels wide). This covers the cockpit, the pages, the Pugh and decision pages and the
  obs-html style. No sideways scroll of the page. Text is at least 14 px. Wide tables and matrices reflow or scroll
  inside their own box. The page test kit (PG1.5) checks each page at 412 px wide as well as on a desktop.
- **Why:** The person reads and answers from a phone.
- **Applies to:** CP1, PG1.5, every page package, the obs-html style, the Pugh format.

### DEC-U46 Modules as processes on the NATS hub, one per version

- **Change:** This replaces DEC-U44 and the "compiled in" part of DEC-U41. The NATS hub stays: one per machine, one
  account per workspace. Each element is a module: one process per module version per machine. It is shared by every
  workspace on that version and started when SE starts (see below). An OS lock per module version makes a second copy
  impossible. The hub takes the same lock for itself. Modules keep no state: values live in the workspace's process
  model. A module's private state lives in a sidecar per workspace and module in the hub's memory. The hub hands a
  module its declared inputs and writes its declared outputs, so a module holds no handle to any workspace. A test
  restarts each module between two asks and fails it if the answers differ. One index per machine: a workspace declares
  its folders and queries only those. Folders are not owned. Claims: any module or workspace claims resources. A
  resource is free at zero claims. Claims die with their claimer. Hot swap: start the new version, move the workspaces,
  drain the old one. At most two versions live. Module services use NATS micro, a start handshake with a protocol
  version, and restart limits. On Windows they use a job object so no module outlives the hub. Restart time after a
  crash does not matter; a second copy must never start.
- **Why:** The hub Pugh matrix (`ch5/i2/hub-pugh.md`, spikes in `ch5/i2/spikes/`). B passes every gate and wins every
  weight draw; no outside system fits as a whole. The person blessed B once the outside survey found none better.
- **Pure code over a state set:** module code is pure. Everything a module keeps lives in a separate data structure,
  its state set, one per workspace. The hub binds the right state set to each request; the module only works over
  it. So one module process serves any number of state sets, and a state set can be replaced while the module runs.
  A second module process is never started because two users hold different data.
- **Everything through the hub, checked:** a module talks only to the hub. A linter refuses module code that uses
  files, network, programs or system calls directly. It guards against unknown misuse, not against malice; no OS
  sandbox. A module can be disabled or uninstalled.
- **Modules are installed, and installed modules run:** a module is its own program, installed with the installer script
  from the person's remotes. The installer lists every module the remotes offer. Declared dependencies are always
  installed. Every installed module starts when SE starts; there is no start on first request and no idle stop. To stop
  using a module, uninstall it. Each module has its own version, so a change to one module swaps only that module.
  Rejected: every module built into the one `se` program (a rebuild would swap all modules).
- **Open:** Windows is not measured (process start, swap, lock, job object). Data a module carries in memory between
  requests is caught by the test, not by the mechanism.
- **Applies to:** DEC-U41, DEC-U44, DEC-U11, HUB1.4, IT1 (the index), every element package.

### DEC-U47 One install path for every component, bus or not

- **Change:** Every component is installed, discovered, updated and uninstalled the same way, through the installer
  script and the person's remotes. This holds for hub modules and side tools alike. Side tools such as the cockpit page
  and the call listener do not attach to the bus. But the installer lists them, installs them and removes them like
  modules. A component's manifest says whether it attaches to the hub; only hub modules start with SE.
- **Why:** The person: the cockpit and the call listener "are also components, even though they don't attach to the
  bus. You would install them the same way. So they also need to be discovered."
- **Applies to:** DEC-U46, DEC-U43 (the cockpit), IN1 (installer), RG1 (registry), MF1 (manifests), the side tools
  (Installation, Undo, Benchmark, Help, Call listener).

### DEC-U48 At most 4 workers build at once; bless with text is bless with changes

- **Change:** At most 4 work packages are in `se:build` at once. A blessed design input waits in the buffer
  (`se:input-blessed`) until a worker is free. When a worker hands in its output, the dispatcher starts the next
  blessed package in plan order. Running workers are never stopped to meet the limit. The limit is one setting;
  its default is 4.
- **Bless:** The cockpit has one bless button. A bless with text in the changes box is a bless with those changes;
  a bless with an empty box is a plain bless. The answer comment keeps `act` "bless-with-changes" for a bless with
  text, so agents read it as before.
- **Why:** The person: one worker per bless left the buffer empty and the work spread too wide. "We do need an
  upper limit for worked on, and I would say that's 4 agents at the moment." A separate button for changes is not
  needed: "if I put changes into the changes box, it's blessed with those changes."
- **Applies to:** the dispatcher (WQ), the integrator's start rule today, CP1 (the cockpit), DEC-U27 (the buffer).

### DEC-U49 Answers to the person's cockpit actions go back into the cockpit

- **Change:** When the person sends an item back, or asks a question in a bless note, the agent answers on the issue.
  The answer is an ordinary comment that starts "Reply to your note:", and an updated body where the design changes. A
  sent-back item then goes back to `se:wait-input`. The cockpit shows such replies at the top of the item. A plain
  confirmation ("done as you said") is not written anywhere: the person assumes it.
- **Why:** The person: "I can't work in the cockpit and at the same time read the chat. So any answer from you to
  an action I did in the cockpit, you need to send back to the cockpit."
- **Applies to:** CP1 (the cockpit), the worker brief, the integrator, WQ (the dispatcher).

### DEC-U50 Every package carries the agent's own estimate; SE calibrates it out of sight

- **Change:** Every design input has `estimate_min` in its front matter: the agent's own guess of the minutes the
  build takes. SE measures the real time of each build (from `se:build` to `se:wait-output`) and keeps a calibration
  factor, the median of real over estimate. The factor is never shown to agents, so their guesses stay their own.
  The cockpit shows two calibrated durations: how long the buffer is and how long the items in work still need,
  spread over the worker limit. It sets no target: the person decides how long a buffer they want.
- **Why:** The person wants to fill the buffer for a known time before going away. They said: "if I want to go for an
  hour, I just prepare the buffer to be like 1.5 hours long." Early values are rough; the calibration corrects them.
- **Applies to:** CP1, the worker brief, DEC-U48 (the worker limit), LN (learning from measures). Replaces the "no
  time estimates" line of `ch6/i2/packages.yaml` (DEC-U26) for design inputs.

### DEC-U51 A version list at the top of every package

- **Change:** Every package issue starts with a short version list: version, date, event and one short sentence
  of what changed. The first row is "Initial version". A rework after a send-back adds "Changed after send-back"
  with its one sentence; a built output adds "Design implemented". The person's own actions (bless, accept, send
  back) come from the answer comments, and the cockpit shows them in the same list. The list is open at the top of
  an item; there is no diff view.
- **Why:** The person: "every time a change was made, it was written down why the change was made… just one short
  sentence, not more." An earlier cockpit had such a list; its diff view did not work well, so none is built here.
- **Applies to:** CP1, the integrator (it writes the rows), the worker brief (a worker's report gives the one
  sentence), DEC-U49.

### DEC-U52 No grandfathering: port over, then remove the old

- **Change:** A new check or rule has no list of old exceptions that "may only shrink". Its rules are fixed by whoever
  implements it. Old code that breaks them is a real finding. A new path replaces an old one: once the new path works
  and its tests pass, the old behaviour is ported over. The old code is removed in the same package, or the package
  names the one package that removes it.
- **Why:** The person, on AT1.5 and CK1.3: "we dont grandfather in. once the system works, port over and remove
  the old." Checks guard against oversight, not malice, so simple rules without exceptions are enough.
- **Applies to:** every package; AT1.5 (boundary check), CK1.3 (monitors), PR1 and VC1.3 (their offender lists).

### DEC-U53 Every package states its outcome first

- **Change:** Every design input starts with one sentence "Outcome:", before "For the person". It says what the
  person or an agent can do once the package is built that they cannot do today. It is not the list of files or
  commands. The Output section repeats the line and says whether the outcome was reached.
- **Why:** The person, on IS1.1: "whatever this ticket is supposed to do, its not clear to me. for all tickets: what
  is the outcome you are achieving?"
- **Applies to:** every package, also the ones that wait for a bless today (DEC-U52: no grandfathering).

### DEC-U54 Everything is served first; a snapshot is the one way to save, and each page decides what it holds

- **Change:** Every page of SE's UI is served first: app pages, the cockpit and documents too. There is no page
  that is built as a file first. To keep or send a page, the person makes a snapshot of it. All pages share one
  snapshot mechanism; what a snapshot holds is decided by each page and can be overridden per page:
  - a document snapshot holds all of its content;
  - a cockpit snapshot holds no data;
  - another UI may or may not hold its momentary data, and a page may ask the person what goes in.
  A snapshot shows a small marker that it is a static snapshot (where on the page is decided later). A snapshot
  can be changed after it is made: for example, colleagues add comments to a sent document. It then becomes a
  snapshot with their comments.
- **Why:** The person, on PG1.2: "everything is served first and has a snapshot function, and the snapshot
  function can be overwritten by whatever is snapshotted… saying generally, that we always store everything, that's
  not true… the only thing that they all share is the mechanisms, but the details… need to be specific to whatever
  we are doing."
- **Now:** SE serves no page but a form (DEC-U90 replaces "served first", DEC-U91). The one snapshot mechanism stays.
- **Applies to:** PG1.2 (reworked), PG1.4 (the standalone mode is served. Its snapshot is per template), PG3.1 (the
  review copy is a document snapshot), PG1.3 (save in place writes into a snapshot).

### DEC-U55 Documents have a review sidebar, served or as a snapshot

- **Change:** A document page has a review sidebar, built on the comment system obs-html already has. Only the
  mechanism is shared; the behaviour of each document is decided later, per document.
  - **Served:** a comment goes to the server at once. It is stored as a note, and a connected agent is told.
  - **Snapshot:** comments added to a snapshot are stored in it on save. The reader sends the snapshot back with
    the comments.
  - Snapshot files go to the project's review folder and stay out of Git.
  - A document opens in the document view (pages), but the reader can switch to the other view, as in obs-html,
    and still comment.
  - The sidebar and the comments work on a phone (DEC-U45).
- **Why:** The person, on PG3.1: it overlaps with DEC-U54. "if we serve the document and we make comments, then the
  comments can go back to the server instantly… If the review comments are added to a snapshot, then on saving, they
  will be stored, and then you can send back the snapshot with the comments. Again, only the mechanisms are
  generic."
- **Now:** SE serves no page (DEC-U90): what stands here of a served page is gone; the snapshot stays.
- **Applies to:** PG3.1 (reworked), PG1.2, PG1.3, PG1.4.

### DEC-U56 Any page can be reviewed: one menu, one comment system, the review copy is a snapshot

- **Change:** This widens DEC-U55 from documents to every page.
  - A review copy is a snapshot (DEC-U54) of whatever is reviewed. It looks the way the page looked when it was
    sent: a document looks like a document, an app page like the app page.
  - The document view is only a view setting. It renders the same content as the normal view, laid out more like a
    document. Any page can switch to it; a review copy does not have to be in it.
  - Every page built on SE's page system has the same menu: the view setting, the comment system and the snapshot.
    The cockpit too, once it is built on that system.
  - A colleague comments on any snapshot: marks a spot with the comment marker, writes the comment, saves the
    snapshot with it and sends it back. Example: a cockpit snapshot where something does not work.
  - Comments do not need a review copy. Any page, served or a snapshot, takes comments. Example: colleagues who use
    the cockpit day to day send comments on it directly.
- **Why:** The person, on PG3.1: "A review copy of anything looks the way it looked when we sent it… the document
  view, it's just a setting… a review thing doesn't have to look like a document. A review thing looks like the thing
  we want to review… It's just all going to go through one system… you're over fixating on the documents."
- **Now:** SE serves no page (DEC-U90): what stands here of a served page is gone; the snapshot stays.
- **Applies to:** PG3.1 (reworked again), PG1.2, PG1.4, CP1 (the cockpit moves onto the page system later).

### DEC-U57 Every dependency is a design element; a dependency nothing uses goes

- **Change:** Every dependency is modeled like any other design element.
  - This covers Go modules in `se/go.mod` and the programs SE runs.
  - Each dependency names the elements that use it and what for.
  - A check fails when a dependency has no element that uses it, or when two dependencies do the same job.
  - The check finds what this review found by hand: `BurntSushi/toml` after TOML left SE, and a second YAML library.
- **Why:** The person, on the dependency review DEP1: "We don't use Toml anymore. Our system should catch that.
  Like every dependency is a design element that should be modeled, and if nothing uses it, it should go."
- **Applies to:** DEP1 (its proposed hygiene card becomes this check), CK1 (checks), MF1.1 (manifests).

### DEC-U58 Undo stays on probation; SE counts its use (replaced by DEC-U83)

- **Change:** Undo stays in SE, on probation.
  - SE counts each use of undo, per session and per agent, in the Log.
  - When no agent uses undo over a review period, undo goes, and its package and tests go with it (DEC-U52, DEC-U57).
  - Undo works on Git's reflog. jj goes, as the dependency review proposed (DEP1, point 8).
- **Why:** The person: "I was never a fan of it, but I had multiple sessions with agents where they all said it's
  important… agents know better how to do their work than I… we keep it in, and we count how often is it used,
  and when no agent ever uses it, we throw it out again. So it's in on probation."
- **Applies to:** UN1 (undo on the reflog, with the use count), SP3 (dropped), TL1.1 (the undo side tool), DEP1.

### DEC-U59 One shared notes artifact is SE's note store; local files are the fallback

- **Change:** SE keeps notes in one private notes artifact, shared by all agents and all projects of the person.
  - The artifact is made once. No session needs an approval for it.
  - Each note carries its project, so one artifact serves every project. This replaces "one notes artifact per project".
  - Local files stay as the fallback: where no artifact tools exist, or a write fails, the note goes to the local store.
  - A note in the local store moves to the artifact once the artifact can be reached.
- **Why:** SP8 and one follow-up test: a fresh worker in auto mode read and wrote the artifact with no prompt. The
  person: "Like if I have to create it once, that's okay. If I have to create it for every session, that's not
  okay." Then: "use the shared notes artifact as SE's note store, with locals as fallback".
- **Applies to:** AB7 (notes artifact port), LN1.2 (store choice), LN1.1 (built: the local `Store` stays), LN1.4
  (collectors), DEC-U9.

### DEC-U60 No archives or large binaries in Git

- **Change:** Git holds no archive (`.tar.gz`, `.tar.xz`, `.zip`) and no file over 1 MB.
  - Run data, transcripts and other bulk output go outside Git, for example as release assets. A small index file in Git
    names each one and its SHA-256.
  - A check refuses a commit that adds such a file (DEC-U57's checks, CK1).
  - SE and its agents fetch branches by name, never every branch of a remote.
- **Why:** A download of the repository carried about 110 MiB of benchmark archives (`runs/…tar.gz` on the
  `bench-results` branch), and it came down twice. The person: "we cant have that".
- **A benchmark record** holds three things and nothing else:
  - what ran, with versions: the benchmark, SE, the harness, the model and every tool;
  - the commands that reproduce the run;
  - the results, as a small table.
  It holds no transcripts and no message logs. Raw run output stays on the machine where it ran.
- **Done:** the archives are removed from the history of `bench-results` and `bench/icae-pilot` (rewritten and
  force-pushed with the person's yes). The same was done to `bench/scb-pilot`. A fetch of both first branches is now
  about 5 MiB.
- **Why, part two:** The person: "every benchmark needs to have basically commands to reproduce it. So what
  versions of what ran, what were the commands to reproduce it, and then the results, and not this spam."
- **Applies to:** the `bench-results` and `bench/icae-pilot` branches, the benchmark harness, CK1, IN1, the worker
  brief.

### DEC-U61 The status bar is one two-line band above the prompt (from the AB5 try)

- **Change:** SE's status bar is one band above the prompt, always two lines. There is no row under the prompt. This
  replaces DEC-U4's row under the prompt.
  - Line 1: `SE<major><*>`, the counts, free room for more counts, and `[+]` at the right, for example
    `SE13* Q03 N02 S04 I02 W01 E01 C00`. `*` marks a newer SE; its cell stays reserved without one.
  - Each count is a letter and two digits: `99` means 99 or more, `??` means not known.
  - A count at 0 or not known is grey. W uses the theme's warning colour; E and C use its error colour.
  - Line 2: `STATE` and the state text, in the same column as line 1's counts, and `[?]` (help) at the right, under
    `[+]`. A long state text is cut before it.
  - Monospaced, and every slot reserved, so nothing moves when a value changes.
  - Nothing opens on hover. Only `[+]` (a tap on the phone) opens more. It opens a separator line and a small dashboard.
    The dashboard has one line per item, with the full version, the day of the installed code and the slash command that
    gives more.
  - In a folder above several projects the counts are the sums. Line 2 names one project with its state, and shows the
    next one every 10 seconds.
  - No badge, no image and no update counter.
  - Every command it names is a slash command (`/se:…`), because the person works through an agent.
- **Why:** The try showed that the band draws in the desktop app, VS Code and a cloud session in the Claude app.
  The cloud showed both rows, and the person keeps only the band. Copilot draws no plugin rows and is not a goal.
- **Next:** `/se:status` with a filter (`/se:status S` lists only the specification issues). A modular band, where
  each module attaches its own part, comes later.
- **Applies to:** DEC-U4, AB5, IF4.a, the try kit in `ch5/i2/spikes/status-bar`.

### DEC-U62 Everything shown must earn its place

- **Change:** Every piece of text in every SE surface (cockpit, pages, status bar, reports) must be actionable or
  needed to act. If it is not, it is not shown.
  - No text that repeats a heading or a count ("Nothing here.", "Packages an agent holds now.").
  - No internal detail, such as an estimate's calibration state.
  - No value that is 0 or empty where a count already says so, and never an estimate for an empty set.
  - The person asks an agent for details when they want them.
- **Why:** The person, on the cockpit: "Everything in a UI needs to earn its place. If it's not actionable, don't
  show it. I can always ask the agent for details."
- **Applies to:** CP1, AB5, DEC-U61, every page (DEC-U54), the worker brief.

### DEC-U63 Doors, the hub and modules are three different things

- **Change:** SE's structure has three kinds of part.
  - **Doors** lead to the outside world: files, programs, network, the clock, Git, a model. Only a door touches it.
  - **The hub** is the fabric between the modules. It connects them and does no work of its own. It is not a door.
    Where it must touch the outside world, it goes through a door like any module. Examples are to start a process, hold
    a lock or read the clock.
  - **Modules** (components) do the work. They reach each other through the hub and the world through doors.
- **Why:** The person, on AT1.5: "Doors are doors to the outside world relative to our system. The hub is the
  interconnecting fabric inside." The design input had made the whole hub a door, and so hid 19 real uses of the
  outside world in the hub's code.
- **And:** a check is never less strict than before. A finding that disappears after a rule change must have been a
  false positive; a real one is fixed.
- **Applies to:** DEC-U46, AT1.5 (B3), HUB1.x, the worker brief.

### DEC-U64 Comments that come back are notes

- **Change:** A comment that comes back into SE from outside (a returned snapshot, a review, an issue comment) is a
  note. It is not a new door and not a new channel: it comes in through the files door like any file.
  - It is outside information: private by default, and not assumed correct. Most comments are partly wrong.
  - It goes where notes go and is weighed like any note. Nothing acts on it as an instruction.
- **Why:** The person, on PG1.2: "Comments that come back in are not a new channel. They are outside information,
  usually private, and not necessarily correct. So they just become notes."
- **Applies to:** PG1.2, PG1.3, PG3.1, DEC-U9 (notes), DEC-U54, DEC-U55.

### DEC-U65 The template comes first, shown as a draft in the design input

- **Change:** A package that creates or moves content of a kind (requirements, RAID entries, notes, …) needs that
  kind's template first.
  - The template is its own item and its own package, before any package that writes that content. Its design
    input shows a draft of the template, the same way a page design shows a draft of the page.
  - The mechanism that checks items against templates (PS2.1, PS2.2) is built before the first template.
  - The order is: the check mechanism, then the template, then the items. A content package depends on both.
  - The template is a file in `se/process/templates/`.
- **And, for every move from the old system:** the content is copied into items. The old source is deleted in the same
  package. Every tool that read the old source (the trace among them) reads the items. There is never a time with two
  sources (DEC-U52).
- **Why:** The person, on BD1.1: "if we haven't defined the template, it makes no sense to port all of this". They also
  said: "once we have requirements as items, you copy stuff over, you delete the board. We're not doing this where we
  have two."
- **Plan:** PS2.7 (requirement template) and PS2.8 (RAID template) are new; BD1.1 and BD1.2 now wait for PS2.2 and
  their template. The person: "we should have the template items first, and the mechanisms that test that something
  adheres to templates first, and then we build the items."
- **Applies to:** BD1.1, BD1.2, BD1.3, PS2.2, PS2.6, PS2.7, PS2.8, every content package, the worker brief.

### DEC-U66 No backwards compatibility

- **Change:** SE builds nothing for old formats, old files or old commands. No migration code, no reader for an old
  format, no special message for an old file.
  - A project that has only an old file (for example `se.toml` without `se.yaml`) is simply not an SE project.
  - When something old must be upgraded, the person tells an agent, and the agent ports it by hand.
- **Why:** The person: "We are bootstrapping. We're not building machinery for stuff that is maybe used twice
  ever. If we need something old upgraded, we just tell the agent."
- **Applies to:** ST1.5, IN1.6, every package; the worker brief. It goes with DEC-U52 (port over, then remove the old).

### DEC-U67 Doors are named by their role, never by a product

- **Change:** A door's name says what it does, not which product sits behind it.
  - The Git door is the **version control** door, `vcs`. The Git host door (GitHub today) is the **forge** door,
    `forge`. A model client door is `model`, not a vendor name.
  - The product name appears only inside the real adapter (for example the address `api.github.com`).
  - `ports.yaml`'s outside things follow: `git` becomes `vcs`, `git-host` becomes `forge`.
- **Why:** The person: "I want the doors to be more generic. The door to Git should not be called Git, it should be
  called version control. And the door to GitHub shouldn't be called GitHub." A forge is the usual name for a Git
  host such as GitHub, GitLab or Codeberg.
- **Plan:** IS1.1 and VC3.1 build the forge door under `se/internal/io/forge/`. One later package renames
  `io/git` to `io/vcs` and the outside things in `ports.yaml`, after the branches in build are merged.
- **Applies to:** every door, DEC-U63, IS1.1, VC3.1, VC3.2, AT1.5 (B5), the worker brief.

### DEC-U68 A missing estimate is an error, and a writer refuses a wrong shape

- **Change:** Every open item carries `estimate_min` in its front matter: plan cards, design inputs and outputs.
  - An item without it is a problem in the cockpit. It never counts as zero minutes, and no count of
    "without estimate" is shown.
  - Each writer runs the cockpit's own item checks before it writes to an issue. A write that fails the
    checks is refused, so a hand-back in the wrong shape never reaches the person.
  - An answer comment is the person's record. Only the person writes it, through the cockpit. An agent never
    writes it for them, also not for a bless given in chat: the agent puts the item in front of the person.
- **Why:** The person: "We're not accepting something without an estimate... that will throw errors everywhere,
  and then somebody will have to fix this. Not grandfathering in." And: "the worker just can't send something back
  that hasn't the right shape. This shouldn't happen."
- **Plan:** CP1.3 adds the problem and the writer check. CS1 brings every existing card into shape.
- **Applies to:** DEC-U50, DEC-U52, DEC-U66, CP1 (the cockpit), every writer of issues, the worker brief.

### DEC-U69 The cockpit's queue heads carry numbers only

- **Change:** A queue head shows its count and one time pill: "12 · 3 h 20 min". There is no lead sentence.
  - The time uses the largest sensible units: minutes, hours and minutes, or days and hours.
  - "Blessed, waiting for a free worker" has no "building 3 of 4". What builds is under "Being worked on".
  - The cockpit shows its own version. When a newer version is in Git, the version gets a star and links to the
    file in Git for download.
- **Why:** The person: "We have the buffer, we have the number, and then just give me a pill with the estimate
  time... I think the whole line can go." And: "the cockpit can show us which version it has, and if there's a
  newer one available, the version is going to have a star."
- **Applies to:** DEC-U62, CP1.3.

### DEC-U70 The buffer is work a free worker can start now

- **Change:** The buffer holds only startable work: blessed inputs, sent-back items and ready cards, each with no
  open blocker.
  - A blessed or sent-back item with an open blocker is listed under Blocked.
  - A ready card is buffer work too: a free worker writes its design input. The integrator starts ready designs,
    not only blessed builds.
  - A full buffer next to a free worker slot is a fault of the integrator.
- **Why:** The person: "We can't have a buffer with 14 packages and then we have nothing being worked on."
- **Applies to:** DEC-U48, CP1.3, the integrator.

### DEC-U71 Every hand-back splits its time into work, overhead and loss

- **Change:** Each worker ends its Output with a `### Time` section of three lines, in minutes of its own session:
  - **Work:** time on the package itself: design, code, tests, the write-up.
  - **Overhead:** time the process costs: reading in, merging the base, waiting for tools and checks, reports.
  - **Lost:** time that bought nothing: failed steps, rework, merge conflicts, a reset container. One short line
    names each cause.
- The integrator adds the measured numbers under it at hand-back: the build time from the labels, the session's
  tokens and cost. These are mechanical. The worker does not see them before it writes its own split.
- Package size stays as it is.
- **Why:** The person: "Can every agent give an estimate how much overhead, how much actual work, how much did we
  lose to failures in the process or to churn?" And: "let's keep the size."
- **Applies to:** the worker brief, the integrator's hand-back check, IS1.4.

### DEC-U72 Agents do not look at the calibration

- **Change:** The estimate calibration lives in one file in Git, so every device of the person sees the same times.
  - Its first lines say: agents do not read this file, because it biases their estimates.
  - The agents that plan a chapter and the agents that work a step do not open it. Each estimate stays the
    agent's own guess. The cockpit calibrates.
  - A worker's report carries only mechanical timings. It never quotes the calibration.
  - The file is not hidden or encrypted. The warning is enough.
- **Why:** The person: "On the calibration file, in the first lines, tell the agents that they are not supposed to
  look into this because it will bias their judgments. Then the agent who plans the work just doesn't look into it.
  And the agents who do the work also don't look into it. That's it."
- **Applies to:** DEC-U50, CP1.3, the worker brief, every agent that estimates.

### DEC-U73 Hub values live in memory; a stopped hub starts at the defaults

- **Change:** Amends DEC-U41. A hub value lives only while the hub runs. An idle stop, a crash or a reboot resets
  every value to its contract default. The elements do not save values on an idle stop and do not load them at a
  start. Their writers set them again.
  - HUB1.5 keeps the values in memory (JetStream memory storage), not on disk.
  - A value that must outlive the hub belongs in the config, or later in a marked value (DEC-U74).
- **Why:** The person: "If nobody uses that thing anymore and it goes away, we don't need to store the old values.
  It's dangerous to store them. If the system is switched off, when it's switched on, we are back at the defaults.
  That's the normal behavior."
- **Applies to:** DEC-U41, HUB1.4, HUB1.5.

### DEC-U74 A parked idea is one line in backlog.md with its notes

- **Change:** When the person says "park this" about an idea, the integrator writes one line in `backlog.md` and the
  idea's notes in `ch8/`. Nothing is planned and no package is made. A parked idea becomes a function only when the
  person takes it out of the backlog.
  - This is not the cockpit's Park (CP1.3), which sets an item that waits for the person aside.
- **Why:** The person asked where a parked idea goes: "It's an idea that's backlogged? Probably a function that's
  backlogged. Figure something out."
- **Applies to:** backlog.md, ch8, the integrator.

### DEC-U75 A small contract change needs no bless from the person

- **Change:** A contract change that only adds what a blessed package needs (a request, an operation, an argument)
  does not wait for the person. The integrator approves it and starts it. The person sees it as an output.
  - A change that alters a requirement, a story or behaviour the person sees still goes to the person.
- **Why:** The person, on IS1.1 and VC3.1 needing labels in the forge contract: "Just do it, if it makes sense. Not
  every contract change needs me. This is not substantial."
- **Applies to:** contracts.cue, the worker brief ("Do not change contracts.cue"), the integrator.

### DEC-U76 The integrator accepts an output that went to plan

- **Change:** The integrator accepts a worker's output without the person when all of these hold:
  1. It has no question for the person, and no choice taken alone that changes a contract, a record or what the
     person sees.
  2. Its deviations are details that do not change what a later package gets. With 3 or more dependents, it has
     no deviation.
  3. The outcome is reached as blessed. A part that waits for an unbuilt package goes into that package's card.
  4. Each finding that changes a later package goes into that package's card. The person sees it when they bless
     that card. A finding with no effect stays in the output.
  5. Every item it depends on is accepted, and the Go checks pass after the merge into night.
  6. The integrator does not accept its own work.
- **Record:** the label `se:accepted` and a comment "Accepted by the integrator (DEC-U76): " with one line why. It
  has no `se:answer` marker, so it never looks like the person's answer. The cockpit lists these items under
  "Accepted by the integrator", each with Send back.
- **Why:** The person: "Anything that had no deviations and completely went to plan, I shouldn't bless. The more
  dependencies it has, or the more deviations or open points, we should know." Findings that change a later
  package matter most; a finding with no effect is not important.
- **Applies to:** the integrator, the cockpit (CP1.3), the worker brief.

### DEC-U77 The cockpit is the downloadable file, and its views live in it

- **Change:** SE's cockpit is the one HTML file of DEC-U43 (`tools/cockpit/cockpit.html`), which the person downloads
  and opens. It reads GitHub live (issues, and repository files where a view needs them), so SE need not run. In the
  terms of DEC-U54 it is the cockpit's snapshot: it holds no data.
  - The cockpit views of the plan (frame, plan, progress, process, trace, settings) are views in this file, not pages
    that SE serves. Each view stays its own package with the person as reviewer.
  - The queue view is the file's queues (CP1). WQ6 goes.
  - A filter in the file runs in the browser: the one filter language (DEC-U5) as WebAssembly or as a port.
- **Why:** The person: "The thing that I downloaded, that's how we're going to do the cockpit. I want to have it like
  that in the future, downloadable HTML."
- **Applies to:** CP1, PG5 to PG10, WQ6 (dropped), DEC-U43, DEC-U54 (the cockpit's snapshot is this file).

### DEC-U78 Templates load like the style: one generic set, overlaid

- **Change:** SE's generic templates live in the repository se-templates, as the generic style lives in
  obs-html-style-generic. Every project loads them. A project or another repository adds templates, and a later set
  overlays an earlier one by name; the project's own set comes last.
  - One mechanism loads every template, SE's own included. No element has a path of its own for "built-in"
    templates.
  - se-templates is a component (ST1.6). The templates now embedded in `se/process/templates/` move there.
- **Why:** The person: "We only use one mechanism for everything. Templates are the same as style. We have a generic
  set of templates that we always load, and others can load others. They overlay."
- **Applies to:** PS2.1, PS2.6 to PS2.9, EX1.3, ST1.6, se-templates.

### DEC-U79 A page design input comes with a clickable HTML mockup

- **Change:** The design input of every package of kind page comes with a mockup. It is one HTML file on obs-html that
  the person clicks through and comments on. It shows each state of the page with made-up data. The mockup is
  `ch7/i2/packages/<ID>.mockup.html`, linked first under "For the person".
- **Why:** The person: "Every page design input comes with a clickable HTML mockup, yes, and we're going to spend a
  lot of time on those." Human review uses HTML.
- **Applies to:** the worker brief, every page package (PG2.3, PG5 to PG15, CP1).

### DEC-U80 The two parts are called design input and design output

- **Change:** The two parts of a package file are the design input and the design output, everywhere a person reads
  them. The output part starts at the heading `## Design output`, not `## Output`. The cockpit, the brief, the
  templates and every package file use these words. The labels `se:wait-input` and `se:wait-output` stay.
- **Why:** The person, at PS2.6's bless: "i like design input and design output more. why not that? (everywhere)".
- **Applies to:** PS2.6 (templates and the move of every package file and the brief), CP1.3 (the cockpit), no old form
  kept (DEC-U66).

### DEC-U81 Every error has an ID, a description and a remedy

- **Change:** No error is generic. Every error SE or one of its tools gives has an ID, a description and, where
  possible, a remedy. The ID is a fixed text that a search of the code finds. The Q5 refusal shape (cause,
  expectation, remedy) gains this ID. A tool checks what it needs early and fails at once with such an error; an
  unsupported operating system is one example.
- **Why:** The person, at TL1.2's send-back: "on failure, tools should throw understandable error messages. we can
  make that a general rule: no generic error. every error has an ID (so it can be searched in code), a description,
  a remedy if possible."
- **Applies to:** the #Refusal contract and every new error; TL1.2 (rework: only the early, clear error, no new
  system declarations).

### DEC-U82 Steps commit; only gates push

- **Change:** A step commits its work and never pushes. Only a gate pushes.
- **Why:** The person, at VC2.3's bless: "in general, i dont want steps to push. commit: ok push: no. gates push".
- **Applies to:** VC2.3 and every step and tool that writes to Git.

### DEC-U83 Undo is plain Git; SE does not count it

- **Change:** SE has no undo tool. An agent takes back a local step with plain Git, as its guidance says. SE does
  not count the use of undo.
  - It replaces DEC-U58: no probation, no count and no sunset review. jj still goes.
- **Why:** The person, at UN1's bless: "ok drop it: A. also: we dont need to log undos." The tool would only wrap
  two Git commands. With no tool, nothing is on probation, so a count has no use.
- **Applies to:** UN1 and the agent guidance of version control.

### DEC-U84 The hook is a bridgehead; the daemon holds every rule

- **Change:** The hook that the harness calls is a bridgehead. It holds no rule and no contract.
  - It sends each event as it comes to the daemon, and does what the answer says.
  - When the daemon does not answer, the hook does nothing and the call passes.
  - The daemon answers "pass" by default. Only an event type that a filter catches goes to an element.
  - The daemon builds and checks the typed messages, with CUE compiled once at its start.
- **Why:** The person, at MSG1.4's cost report: "the code in the hooks is really just a bridgehead. And the content
  of the bridgehead is always on the other side of the bridge." An earlier version had this as "level zero": one
  forwarder for every event, and no rule in it. A hook that compiles the contracts at each call costs about 125 ms.
- **Applies to:** AB1.2 (the hook client), MSG1.4 and every harness adapter. A spike checks HTTP hooks as the bridgehead.

### DEC-U85 Claims count users; unique IDs come from an ID service

- **Change:** A claim on the hub is a usage counter only (DEC-U46). A resource is free at zero claims, and a claim dies
  with its claimer. A claim is never a lock.
  - Nothing needs a general lock today. A lock gets its own mechanism when a need comes.
  - Record numbers stop being claims. Every unique ID comes from an ID service (VC2.5).
  - The ID service takes a prefix from a fixed list (for example requirement, design input, risk). A new prefix
    needs a description. It gives one ID or several, atomic, also with no central service.
  - A number that counts up needs a central service that is not always there, so the ID is likely a short hash
    after the prefix. VC2.5's design input settles the form.
- **Why:** The person, at HUB1.7: "this should just be a usage counter"; "One is the usage counter, the other is a
  lock. ... let's design it once we have a need." And: "whenever you need a unique ID, or maybe even a number of
  unique IDs, you call a service for that. You give it a prefix."
- **Applies to:** HUB1.7, VC2.4 and VC2.5.

### DEC-U86 SE listens on a local TCP port for the hooks

- **Change:** The daemon opens one TCP port on the loopback address. The harness hooks reach the bridgehead
  (DEC-U84) through it.
  - Only the loopback address. A process on another machine cannot connect.
  - Claude Code calls the port with its HTTP hooks. A thin forwarder does it for events and harnesses with no HTTP
    hook (SessionStart, Copilot).
  - When nothing listens, the hook passes the call.
- **Why:** The person, at SP13: "Allow local TCP port". SP13 measured 0.72 ms per call for an HTTP hook, 4.89 ms for a
  thin forwarder, and 16.42 ms for the se-hook of today. The hub block said "no TCP listener" before.
- **Applies to:** AB1.5 and the hub. AB1.5's design input settles the port number and a second SE on one machine.

### DEC-U87 Say process model, index and private state; never "KV"

- **Change:** SE's texts do not use the word "KV". Many things are key and value pairs, so the word tells nothing.
  - **Process model:** the shared named values on the hub, with standard names (for example `findings/checks`).
  - **Index:** the map of the files on disk (IT1).
  - **Private state:** what one module keeps for itself and nobody else reads.
  - The tool name (a NATS JetStream bucket) is a detail of the build. It stays in code, not in cards or summaries.
- **Why:** The person, at IT1.6: "please stop using KV as a word. its not clear, and a lot of thinks are key value
  pairs. use: index, process model. private state of modules can be called private state."
- **Applies to:** every card, design input and design output from now on. The cards HUB1.5, LOG1.4, IT1.6 and CK1.5
  are renamed.

### DEC-U88 A module brings everything; the core names no module

- **Change:** Everything that belongs to a module lives in the module. A new module is added from the module alone.
  - The module brings its commands, settings, sentinel rules, ports, owned paths, formats and help.
  - The hub and the other core parts reach modules only through generic mechanisms, such as registration.
  - The core never names a module and never relies on a module being present.
  - No shared file lists modules or holds a module's part. Examples to remove: the shared guards folder, the
    wiring file, the table of path owners.
- **Why:** The person: "I want to be able to register a new module and all its functionalities just from the module
  itself. I don't want to have to put stuff in 5 places." And: "the hub can't reference any modules."
- **Applies to:** every card and every module. An audit lists each place that breaks the rule, with a card to move it.

### DEC-U89 One word for yes: Bless

- **Change:** The person blesses a design input and a design output alike. SE's pages, helpers and rule texts say
  "Bless" and "blessed" for that yes, from now on.
  - A blessed design output gets the label `se:output-blessed`. Older issues keep `se:accepted`; it is the same
    state, for good. SE never writes the old name.
  - The integrator blesses an output that went to plan (DEC-U76). Its comment starts
    "Blessed by the integrator (DEC-U76): ". An older comment with the old start counts the same.
  - Old records, comments and closed issues stay as they are. This record gives the words for DEC-U76 and DEC-U51.
- **Why:** The person, at CP1.7: "we don't need to call something accepted and the other thing blessed. Just call
  them all blessed." At the bless: "It's sufficient if it doesn't have to rewrite old stuff... just from now on, use
  bless."
- **Applies to:** CP1 (the cockpit), `check.cjs`, `tools/cards.py`, SE's issue writer, the design output check, the worker
  brief, `HANDOVER.md`, the integrator.

### DEC-U90 SE serves no page

- **Change:** SE has no web server for pages and opens no browser. This replaces "served first" in DEC-U54, and the
  served half of DEC-U55 and DEC-U56.
  - What waits for the person is an issue, and the cockpit of se-flow shows it. `se cockpit` gives its link.
  - A page of SE is a file. `pages/snapshot` makes it, with the one mechanism for all pages, and the page saves itself.
  - The one HTTP server of SE is the local port for the hooks (DEC-U86). It shows no page.
- **Why:** The person: "if everything becomes issues, then we don't need a web server anymore ... You can remove the
  web server."
- **Now:** SE serves a form to the person at the same computer (DEC-U91). Every other page stays as this record says.
- **Applies to:** Pages, PG1.2, PG1.3, PG1.6, PG2.2, DEP6.

### DEC-U91 SE serves a form to the person at the same computer

- **Change:** SE serves one kind of page: a form that a person fills in. This replaces "SE serves no page" in DEC-U90 for forms, and
  nothing else of it.
  - The way is the local port for the hooks (DEC-U86). There is no second port, no second server and no process for each page.
  - `se form <document>` gives a link. The address works on this computer only and has a key of its own. It ends when the form is
    complete, or after two hours.
  - Save sends the filled page to SE. SE reads it as it reads a form that came back as a file, so there is one check (IF5.b).
  - `se form wait` ends when the person presses Save. The name that it takes opens no page, for each user of a machine sees
    the words of a command. The agent runs it in the background and goes on by itself.
  - Where the browser does not reach SE, as in a cloud session, `se form` makes the file. Its answer says why.
  - A form does not become an issue. Save is no proof of a person (DEC-U22): an agent can open the address too.
- **Why:** The person, asked whether a form as a file in the chat is good enough: "Damn forgot about that. Forms are no issues. Bring the
  server back in, model it properly, make sure we don't overlook again why we have it. SIPOC should have prevented that and we should
  have had a use case for it."
- **Rejected:** the server of before (one `obs-html serve` for each page, with a port and a list of servers of its own). A form is drawn by
  SE and not by obs, and one door to the network is enough.
- **Applies to:** IF4.h, UC21, Pages, Agent binding, DEC-U54, DEC-U86, DEC-U90, PG1.6, PG2.2, PG2.3.

### DEC-U92 The setup of SE brings obs

- **Change:** `RUNME setup install` and `upgrade` also install obs, obs-html and the style of the pages. They draw the
  documentation, the process page, the review copies and the report of a retro. SE has no drawing code of its own for these.
  - Each of the three has one fixed commit, in `se/internal/io/home.go`, and one day fixes the versions of their Python
    packages. To take a newer obs, change those lines.
  - All of it lies in `~/.se/obs`. An obs that the person has stays as it is, and a removal of SE leaves nothing.
  - uv installs it. The sources are the repositories of mb-89 on GitHub and the package index of Python. Where uv is missing,
    it comes at a fixed version and checksum from its own release channel, `https://astral.sh/uv/`, and on Windows from
    winget. uv brings a Python where the machine has none that fits.
  - The build of obs-html fetches its maths library with npm, once. Where npm is missing, a Node of a fixed version and
    checksum comes from its release channel, `https://nodejs.org/dist/`, and goes after the build. On Windows it comes from
    winget, and stays.
  - obs is a component of its own: `RUNME setup install obs`, `remove obs`, and a line in `RUNME setup list`.
  - The folder has some 260 MB, and 380 where it needs a Python of its own. The setup says so before it starts.
  - The settings of uv that the person has, such as a mirror of their company, hold here too. They can change where a package
    comes from.
  - SE works without it. With no network the setup installs SE, warns, and exits with 0; only a page then says what it needs.
    A session start installs nothing and asks no network. A network that does not answer holds up the setup for some
    seconds, and the setup that opens a session tries once a day.
- **Why:** The person said yes to "Shall SE use obs to draw its documentation pages, as you once wanted?". Before, no session
  could make a page until somebody typed two long commands.
- **Applies to:** Installation, Pages, PG15, DEP6, Q7.
