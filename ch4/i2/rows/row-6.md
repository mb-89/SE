# Row 6: Process engine (C2 Propose next, C3 Resolve step, C5 Explain)

Step 4.3, option search for one row. No scores and no recommendation: 5.1 judges.

The row's functions and their hub messages (`model.py`):

| Function | Requirements | Reads | Puts |
|---|---|---|---|
| C2 Propose next | F7, F56.a, F57.g | request, state, settings | answer |
| C3 Resolve step | F8.a, F8.b, F13.a, F13.c, F43, F44.b, F61 | state, item, settings | step |
| C5 Explain | F8.g | request, item, settings | answer |

Web sources were checked on 2026-12-12. Old systems: old SE is `SE@main`, Quackitect is `Q@v1` to `Q@v5`.

## 1. Options

| ID | Name | What it does | Source (checked) | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| R6.1 | Old SE: guidance resolution by tags (baseline for C3) | A note reaches every template that carries all its tags. General notes print before specific ones; a specific note may override a general one; module notes come before project notes. A committed table pins each template's resolution, so a change shows as a diff. | `SE@main:docs/guidance.md#Resolution` | state, item, settings → step | shipped (own use) | prior art |
| R6.2 | Old SE: engine version on each template (baseline for F44.b) | Every template carries a version. An older binary refuses a newer checkout's templates and names both versions and the update. | `SE@main:docs/templates.md#The engine's version` | item → step, finding | shipped (own use) | prior art |
| R6.3 | Old SE: start status report (baseline for C2) | At session start, SE answers from disk and a cached check, never the network, and reports where the work stands. There is no derived "next step"; the agent reads the handover and decides. | `SE@main:components/start/status.go`, `docs/start.md` | session, state → answer | shipped (own use) | prior art |
| R6.4 | Quackitect v4: process as YAML with SIPOC activities | A process file lists states and activities. Each activity is a SIPOC row with criteria, the role that does it, the state it moves to, and whether the engine hands it out (`pulled`). `pull` hands out the next activity from the role's queue. The drawing is derived. | `Q@v4:spec/processes/standard.process.yaml`, `src/engine/process.go`, `src/engine/pull.go` | request, state, settings → answer, step | shipped (own use) | prior art |
| R6.5 | Quackitect v5: nested steps with evidence and gates | A process is a YAML tree of steps. Each step names who does it, its input, a checklist, the evidence it must produce (by form: text, list, command, verdict), and where to go on failure. A gate step asks one question. Each ticket records `process` and `process_hash`, which freezes the process version it runs under. `ticket pull` names the next leaf. | `Q@v5:spec/processes/group.yaml`, `spec/examples/110_tickets/pull-next.md`, `spec/tickets/quack-why-answers-a-name.md` (front matter) | request, state, item → answer, step | shipped (own use) | prior art |
| R6.6 | Quackitect v4 `ask` and v5 `why` | v4: the agent gets a read-only SQL index of the tree; only SELECT and WITH pass. v5: `quack why <name>` answers a value's provider and file, its inputs down to the files, and every reader. | `Q@v4:src/engine/ask.go`; `Q@v5:spec/tickets/quack-why-answers-a-name.md` | request, item → answer | shipped (own use) | prior art |
| R6.7 | Task (go-task): checksum up to date | A task lists `sources` and `generates`. Task compares checksums and skips a task that is up to date. `task --status` exits non-zero when a task is not. Written in Go, configured in YAML. | taskfile.dev; github.com/go-task/task/issues/1741 (2026-12-12) | state → answer | shipped | prior art |
| R6.8 | DVC pipelines: lock hashes and stage reuse | `dvc.yaml` defines stages; `dvc.lock` records the hashes of each stage's deps, params and outs. `dvc status` lists the stages whose deps or outs changed. `foreach` and `matrix` turn one stage definition into many named uses (`build@uk`, `build@us`). | dvc.org/doc/command-reference/status; dvc.org/doc/user-guide/project-structure/dvcyaml-files; dvc.org/doc/user-guide/dvc-files/advanced-dvc-yaml (2026-12-12) | state, settings → answer; item → step | shipped | prior art |
| R6.9 | Snakemake: why a job runs | Rules with wildcards are one definition with many uses. `-n --reason` prints, without running, why each job would run. `--list-params-changes` and `--list-code-changes` list outputs whose parameters or rule changed. | snakemake.readthedocs.io (API reference, `printreason`); manpages.ubuntu.com/manpages/jammy/man1/snakemake.1.html (2026-12-12) | request, state → answer | shipped | prior art |
| R6.10 | rustc red-green with early cutoff | The compiler saves the dependency graph of its queries. A node whose inputs changed is re-run; if its result hash is unchanged it turns green again and stops the invalidation of its readers. | rustc-dev-guide.rust-lang.org/queries/incremental-compilation.html (2026-12-12) | state → state, answer | shipped | prior art |
| R6.11 | Build systems à la carte: scheduler and rebuilder | A paper that splits every build system into two choices: the order of work (scheduler) and whether a task is rebuilt (rebuilder: dirty bit, verifying traces, constructive traces). It comes with executable Haskell code. | microsoft.com/en-us/research/publication/build-systems-a-la-carte/ (2026-12-12) | state → answer | described (paper with code) | prior art |
| R6.12 | Bazel `--explain` | Writes, for each build action, why it ran or why it was up to date ("action command has changed", "one of the files has changed"). | bazel.virtuslab.com/book/2~4~4/; buildbuddy.io/changelog/bb-explain (2026-12-12) | request, state → answer | shipped | prior art |
| R6.13 | `git config --show-origin --show-scope` | Prints each setting with the file it came from and its scope (system, global, local, command). | patchwork.kernel.org/patch/11339471/ (the patch that added `--show-scope`) (2026-12-12) | request, settings → answer | shipped | prior art |
| R6.14 | `kubectl explain` | Prints a field's documentation from the schema the server serves, by path (`pods.spec.containers`), and nested fields with `--recursive`. | kubernetes.io/docs/reference/kubectl/generated/kubectl_explain (2026-12-12) | request, item → answer | shipped | prior art |
| R6.15 | BMAD `bmad-help` | Reads a catalog of workflows, finds which are done by matching files in the output folders, treats required rows as gates and the rest as soft order, and recommends the next workflow. | docs.bmad-method.org/reference/workflow-map/; tessl.io/registry/skills/github/bmad-code-org/BMAD-METHOD/bmad-help (2026-12-12) | request, state → answer | shipped | prior art |
| R6.16 | Role per step, worklist per role | Each step names the role that does it. The answer to "what next" lists only what waits for the caller's role. BPMN user tasks do this with candidate groups and a task list; Quackitect v4 does it with `by`, `role` and `pulled`. | docs.camunda.org/manual/7.21/reference/bpmn20/tasks/user-task; `Q@v4:src/engine/process.go` (2026-12-12) | request, state, settings → answer | shipped | prior art (merged with SCAMPER adapt) |
| R6.17 | Typed step parameters, `with` at each use | A step declares its inputs with types and which are required. Each use passes values with `with`; a value of the wrong type fails. As GitHub Actions reusable workflows do with `on: workflow_call`. Only the schema shape is taken, not CI. | docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows (2026-12-12) | item, settings → step | shipped | prior art |
| R6.18 | CUE as the resolver of templates and parameters | Schema and data unify; defaults and constraints sit in the schema; one value may be checked against several schemas. A Go library loads and checks a configuration. It reads YAML. | cuelang.org/docs/about/; github.com/cue-exp/cueconfig (2026-12-12) | item, settings → step | shipped (cueconfig is experimental) | prior art |
| R6.19 | Checkpoint as a Git commit trailer | Separation on condition: the state must be known, but must not be stored (F4.f). Store the event, not the state: each finished step ends in a commit with a trailer `SE-Checkpoint: <use> <input hash>`. The state is derived at each read from the trailers and the current input hashes. | probe P1 below | state, item → answer | shown (probe) | TRIZ |
| R6.20 | Step definition is an input of each use | Segmentation: a step is defined once and used many times with parameters. The definition file is one of the inputs of each use, so a change to it makes every use out of date (F43), with no extra rule. | probe P1 below | item, settings → step, answer | shown (probe) | TRIZ |
| R6.21 | Resolve and freeze at step start | Prior action: when work on a step starts, C3 resolves its guidance, tools, parameters and template versions once and records their version ids with the step's start. Later reads look them up; a move to newer versions is an explicit act (F44.b). | old SE pinned resolutions (R6.1), Q v5 `process_hash` (R6.5) | state, item, settings → step | idea | TRIZ |
| R6.22 | Next from position, never stored (turn-by-turn navigation) | A navigator never stores the next turn. It computes it from the current position each time, and says "recalculating" when it is off route. For SE: next is computed at each ask; a state it cannot place is said out loud (F7.f). | everyday car navigation; Garmin help: "Why might the system not automatically sequence to the next waypoint?" (www8.garmin.com, 2026-12-12) | request, state → answer | described | analogy |
| R6.23 | Standard operations on routing sheets (manufacturing) | A plant keeps a library of standard operations. A routing uses them in order with parameters per product, and each work centre sees only the operations waiting at its station. | manufacturing routing and traveler practice (general knowledge) | request, state, settings → answer, step | described | analogy |
| R6.24 | Electronic checklist that skips sensed items (aviation) | The checklist shows the next undone item for the current phase; items the aircraft senses as done are skipped. For SE: a step part a tool can prove done is not asked of the agent. | patents.justia.com/patent/20100174423 (automatic checklist management) (2026-12-12) | state, item → step, answer | described | analogy |
| R6.25 | Explain is a link resolver | C5 does no reasoning of its own. Every stop and finding already carries its "why" link (Q5.d); C5 only resolves a name to its book section, glossary entry or resolved value with its source. | trimming; Q5.d | request, item, settings → answer | idea | trimming |
| R6.26 | Resolve step to skill names only | C3 resolves only which guidance and tools a step needs and puts their names; the harness loads them on demand ("discover cheap, load late"). Skills are read by Claude Code and by Copilot. | iteration 1 K3.2 (Agent Skills) | state, settings → step | shipped (as harness feature) | trimming |
| R6.27 | C1 colors, C2 only picks | Row 4's Derive state computes green, unknown and out of date; C2 only picks the earliest out-of-date step for the caller's role. C2 shrinks to a filter. | trimming; `model.py` (C1 already puts state) | request, state, settings → answer | idea | trimming |
| R6.28 | Process as data, engine stays dumb | Fold the process knowledge into data (YAML) so the engine is small and generic: chapters, steps, gates, roles and order are rows; the engine only walks them. | Unix rule of representation (E. Raymond, The Art of Unix Programming, 2003) | item, settings → step, answer | described | heuristics |
| R6.29 | Query and command apart | `next` and `explain` are queries and change nothing; recording a checkpoint is a separate command. Two calls give the same answer (F7 test). | command-query separation (B. Meyer, Object-Oriented Software Construction) | request, state → answer | described | heuristics |
| R6.30 | Start with a linear step list | The first engine walks one ordered list of step uses with "reads" links; a general DAG, streams and early cutoff come when a test needs them. | Gall's law (J. Gall, Systemantics, 1975) | request, state → answer | shown (probe P1 is this) | heuristics |
| R6.31 | Resolution with source on every value | Each resolved value carries where it came from (template, parent template, step, use, setting override), as `git config --show-origin` does, so Explain only prints it. | R6.13 taken to C3 | item, settings → step (with sources) | idea | heuristics |
| R6.32 | Tagged guidance on nested steps | Combine old SE tag resolution (R6.1) with Quackitect v5 nested steps (R6.5): a step's guidance and tools resolve by its tags, and a nested step inherits its parent's tags. | `SE@main:docs/guidance.md`; `Q@v5:spec/processes/group.yaml` | state, item, settings → step | idea | SCAMPER (combine) |
| R6.33 | Pinned resolution per step use | Put old SE's pinned resolution table to other use: pin each step use's resolved guidance, tools and template versions; a change shows as a diff and makes the use out of date. | `SE@main:docs/guidance.md` (`tests/guidance-pins.yaml`) | item, settings → step, finding | idea | SCAMPER (put to other use) |
| R6.34 | Explain as fixed read-only queries | Modify Quackitect v4 `ask`: the four F8.g questions (what SE does, why it stopped, what a term means, where a value comes from) become four fixed read-only queries over process, log, glossary and settings; a free SELECT stays for the agent. | `Q@v4:src/engine/ask.go` | request, item, settings → answer | idea | SCAMPER (modify) |
| R6.35 | Next toward a goal | Reverse the walk: the caller names a goal (a gate, a milestone); the answer is the first out-of-date step on the path to it, as Make builds toward a target. Without a goal, the goal is the last gate. | Make targets; R6.11 | request, state → answer | idea | SCAMPER (reverse) |
| R6.36 | Hand-back line is context, not the decision | Eliminate Quackitect v5's "next" line as a decision: the engine derives next; the line the previous hand left is shown beside it as a note. | `Q@v5:spec/examples/110_tickets/pull-next.md` | request, state, item → answer | idea | SCAMPER (eliminate) |

## 2. Pruned options

| Option | What it is | Breaks |
|---|---|---|
| Agent decides next by reading the process | No engine; the agent reads the process prose and the handover (old SE today, Superpowers, GSD). | F7.a, F7.b: two calls must give the same answer from the step states. |
| The flow answers next | C2 becomes a view of row 9's flow. | F57.g: the flow runs without F7, and F7 without the flow. |
| Stored state file | A status file holds the progress: GSD `STATE.md`, BMAD `bmm-workflow-status.yaml`, Taskmaster `tasks.json` status (github.com/eyaltoledano/claude-task-master, checked 2026-12-12). | F4.f: the state is derived, never stored on disk. Taskmaster's ranking (priority, dependency count, id) is kept for 5.3. |
| BPMN engine as runtime (Camunda, Zeebe) | A process server runs the model and keeps task lists. | Fixed blocks: Go and the embedded hub, one binary; Q17 and C14 (an extra server to install). Its role idea is kept as R6.16. |
| LangGraph or a durable-workflow runtime | A graph runtime with a checkpointer and `interrupt()` for the person (docs.langchain.com/oss/python/langgraph/interrupts, checked 2026-12-12). | Fixed block Go; F4.f (its checkpointer stores the state); C1.d (it runs its own agents, not child sessions). |
| Bazel, Shake or Snakemake as the runtime | Use the build tool itself to run SE's process. | Q17 and C14 (large extra install); fixed block Go. Their ideas stay as R6.9 to R6.12. |
| Kiro specs as the process | Requirements, design, tasks, each confirmed before the next. | IF1 and the harness-neutral rule: it lives in one IDE. Its gate idea is in R6.5. |
| `dvc.lock` as a committed lock file of hashes | One file in the repository holds the last hashes of every stage. | Open: it is a record of checkpoints, not derived state, so it may pass F4.f; it duplicates what R6.19 keeps in Git history and conflicts on parallel branches (F57). Listed here so 5.3 sees it; R6.8 keeps the rest of DVC. |
| Spreadsheet recalculation (analogy) | Dirty cells propagate to their readers; only the dirty chain recalculates. | Merged: a twin of R6.10. |

## 3. Coverage

- Prior art: 18 options (R6.1 to R6.18), plus 6 pruned. 18 web searches; old SE and Quackitect v1 to v5 read.
- TRIZ: 3 options (R6.19 to R6.21). Contradiction: the engine must know the last checkpoint of each step, and must never store state (F4.f). Resolved by separation on condition (store the event, derive the state), segmentation (definition once, uses many) and prior action (resolve once at step start).
- Analogy: 3 options (R6.22 to R6.24); 1 merged (spreadsheet).
- Trimming: 3 options (R6.25 to R6.27); 2 pruned (agent decides, flow answers).
- Heuristics: 4 options (R6.28 to R6.31).
- SCAMPER: 5 options (R6.32 to R6.36); adapt merged into R6.16.
- Probe: 1 run (P1), which shows R6.19, R6.20 and R6.30.

### Probe P1: derive step states and next from Git alone

A 70-line Go program (`row-6-probe/main.go`) reads a hard-coded process (two step definitions, `write` and `gate`, used twice each with a parameter `ch`). It hashes each use's inputs as Git object ids at HEAD, the definition file included. It reads the last `SE-Checkpoint` trailer per use from `git log`. A use is out of date without a checkpoint or with a changed hash, unknown when its inputs are unchanged but a step it reads is not green, else green. Next is the first out-of-date use. No file is written.

Run in a scratch repository:

| Event | ch1.write | ch1.gate | ch2.write | ch2.gate | next |
|---|---|---|---|---|---|
| Fresh project | out of date | out of date | out of date | out of date | ch1.write |
| Every use checkpointed | green | green | green | green | done |
| `ch1/draft.md` edited | out of date | out of date | unknown | unknown | ch1.write |
| ch1.write checkpointed again | green | out of date | unknown | unknown | ch1.gate |
| ch1.gate checkpointed again | green | green | green | green | done |
| `gate` definition edited (F43) | green | out of date | unknown | out of date | ch1.gate |

Two calls gave the same answer and left `git status` clean. One call took 19 ms. What it shows: F7.a, F7.b, F43's "a change reaches every use" and F4.f work with Git and no state file. Unknown turns green again without rework once its upstream is green with the same inputs (the early cutoff of R6.10). What it does not show: roles, streams, uncommitted edits (it hashes HEAD only), or speed on a large history.

## 4. Open questions for the person

1. Where do green, unknown and out of date get computed: in Row 4's Derive state (C1 puts `state`) or here in C2? The probe did both in one place. R6.27 is the split.
2. Should a checkpoint count uncommitted edits? The probe hashes HEAD only, so a change is out of date only once it is committed.
3. Is a committed lock file of hashes (like `dvc.lock`) a stored state under F4.f, or a record of checkpoints that F4.b allows?
