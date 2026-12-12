# Step 4.3, iteration 2: row 4 Record and state (D3, C1)

Functions: D3 Keep the repository (IF6, F4.a, F4.b, F37.a, F37.g) and C1 Derive state (F4.c to F4.f, F7.b, Q19).
D3 puts `item` and takes `item`, `package`. C1 puts `state`, `finding` and takes `item`, `session`, `trace`.
Fixed for every option: Go, Git, YAML data, no CI, child sessions, the RUNME script, the hub.
Web sources were checked on 2026-12-12. Old systems: SE branch `main`, Quackitect branches `v1` to `v5`.

The row holds five questions. Each option answers one or more of them:
where the record lives (R), how the state is derived (S), how a session hands over and resumes (H),
how the SE version is recorded (V), how a change is undone (U).

## 1. Options

| ID | Name | What it does | Source (checked) | Message types in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| R4.1 | Old SE: checkpoint commits and catch-up (baseline) | R, S, H. Each step ends in a commit with trailers. At start, catch-up reads the handover, `git log`, `status`, `worktree list`, unmerged branches and open issues, and sorts each worktree. | `SE@main:guidance/se/catch-up/02-procedure.md` | item, session → state | shipped (own use) | prior art |
| R4.2 | Old SE: local handover file from a template | H. `.se/handover.md` is untracked and written at the close of a catch-up from a typed template (state, open issues, branches, decisions, resume). Only the next start on the same machine reads it. A cloud session writes none. | `SE@main:templates/handover.md` | session → item (local) | shipped (own use) | prior art |
| R4.3 | Old SE and kern: the warm files model | S. Every managed folder is kept in memory. A watcher and a hash check keep it in step with the disk, and writes use compare-and-swap. | `SE@main:docs/go-core.md` ("The files module") | item → item, state | shipped (kern) | prior art |
| R4.4 | Quackitect v1: state derived from evidence, plus a ledger | S, U. A check's state comes from its evidence and is never stored. Adjudications such as grants are pairs of ledger events, not config. | `quackitect@v1:spec/decisions/state-model.md`, `adr-grant-ledger-events.md` | item → state | shipped (own use) | prior art |
| R4.5 | Quackitect v4: hold is local, claim travels | R. Who holds a work item on this box stays in the engine under `.se`. The claim that other boxes need goes into the note that travels in Git. A holder name found in a note is never read. | `quackitect@v4:spec/rationale/the-hold-is-engine-state.md` | package → item | shipped (own use) | prior art |
| R4.6 | Quackitect v4: a save is refused when it cannot be read back | R. Before it writes, the save reads the text back with the same reader that opens the file. Reading stays lenient: a bad note is named but still read. | `quackitect@v4:spec/rationale/the-record-refuses-what-it-cannot-read-back.md` | item → item, finding | shipped (own use) | prior art |
| R4.7 | Quackitect v5: handover schema | H. `.se/HANDOVER.md` has front matter checked by a schema: kind, a status enum (todo, held, done), urgent, depends_on. One reader reads it once and deletes it. | `quackitect@v5:spec/schemas/handover.schema.yaml` | session → item | shipped (own use) | prior art |
| R4.8 | Verifying traces (Shake, Make) | S. The record keeps the hashes of each step's inputs at its last run. A step is up to date when the current hashes match. Constructive traces (Bazel, Nix) also keep the results, so they can be reused. | [Build systems à la carte, Mokhov, Mitchell, Peyton Jones](https://www.microsoft.com/en-us/research/publication/build-systems-a-la-carte/); [Hackage `build` Trace](https://hackage.haskell.org/package/build-1.1/docs/Build-Trace.html) | item, trace → state | shipped | prior art |
| R4.9 | DVC lock file | S. `dvc.lock` records each stage's dependencies, parameters and outputs with hashes. `dvc status` shows which stages changed. `dvc freeze` marks a stage as unchanged on purpose. | [dvc.org lock](https://dvc.org/doc/command-reference/lock), [running pipelines](https://doc.dvc.org/user-guide/pipelines/running-pipelines) | item → state | shipped | prior art |
| R4.10 | Snakemake rerun triggers | S, V. A job reruns when one of these changed: mtime, input, params, code or software environment. The tool keeps the metadata. The software environment counts as an input, so a tool version change makes a job out of date. | [Snakemake issue 1694](https://github.com/snakemake/snakemake/issues/1694) | item, settings → state | shipped | prior art |
| R4.11 | Entire: checkpoint per commit, session on a side branch | R, H. A commit carries an `Entire-Checkpoint` trailer. The prompt, transcript, tool calls and tokens go to the branch `entire/checkpoints/v1`, so the working branch stays clean. One session can make many checkpoints. | [docs.entire.io checkpoints](https://docs.entire.io/guides/checkpoints/overview) | session → item | shipped | prior art |
| R4.12 | Progress file plus Git history for a fresh context | H. A long-running harness writes an init script, a progress log and a first commit. Each new context reads the progress file and the Git log before it works. | [Anthropic engineering: effective harnesses for long-running agents](https://anthropic.com/engineering/effective-harnesses-for-long-running-agents) | session, item → item | described (a pattern; any harness) | prior art |
| R4.13 | git-bug: operations in refs | R, S. Each issue is a chain of commits under `refs/bugs/<id>`. Each commit holds an operation pack, and the state is replayed from the operations. It works offline and syncs on push and pull. Custom refs need their own refspec. | [git-bug data model](https://www.github.com/MichaelMure/git-bug/blob/master/doc/model.md) | item → item, state | shipped | prior art |
| R4.14 | Gerrit NoteDb: metadata as a commit chain | R. All review data is a commit chain under `refs/changes/../meta`. It is the only database in Gerrit 3.0 and later. | [Gerrit note-db](https://gerrit-review.googlesource.com/Documentation/note-db.html) | item → item | shipped | prior art |
| R4.15 | grite: event log in refs, CRDT merge, leases | R, S. An append-only event log lives in `refs/grite/wal`, and a view is rebuilt from it. Sync is a fetch or push followed by a CRDT merge. Advisory locks expire under `refs/grite/locks/`. | [arXiv 2606.19616](https://arxiv.org/html/2606.19616), [github.com/neul-labs/grite](https://github.com/neul-labs/grite) | item, package → item, state | shown (paper, crates shipped) | prior art |
| R4.16 | beads, JSONL form | R, S. Open work is a JSONL file in the repository with a cache and a merge driver. Agents ask for ready work. Current versions moved to Dolt (pruned below). | [beads JSONL sync](https://steveyegge.github.io/beads/core-concepts/jsonl-sync), [pkg.go.dev v0.24.3](https://pkg.go.dev/github.com/steveyegge/beads@v0.24.3) | item → state | shipped (older versions) | prior art |
| R4.17 | Append-only event file, union merge | R. Events are lines in one file, and `.gitattributes` sets `merge=union`. Concurrent appends merge without conflict. git-annex keeps its log branch this way. | [git-annex git-union-merge](https://sources.debian.org/src/git-annex/5.20141125/doc/git-union-merge.mdwn) | item → item | shipped (git-annex); probe 2 | prior art |
| R4.18 | Jujutsu operation log | U. Every operation that changes the repository is logged with a snapshot. `jj undo` steps back, `jj op restore` returns to an earlier operation, and `jj op revert` undoes one operation and keeps the later ones. It runs on top of a Git repository. | [jj operation log](https://sources.debian.org/src/jujutsu/0.30.0-1/docs/operation-log.md), [jj-undo man page](https://man.archlinux.org/man/jj-undo.1.en) | request → item | shipped | prior art |
| R4.19 | Git revert and reflog | U. `git revert` undoes a commit with a new commit, so the record keeps both. The reflog finds any earlier tip on this machine. | git-scm.com; probe 3 | request, item → item | shipped | prior art |
| R4.20 | Aider: one commit per edit, `/undo` | U. Each edit by the agent becomes its own commit. Uncommitted work by the person is committed first, apart from the agent's edits. `/undo` drops the last commit. | [aider.chat git](https://aider.chat/docs/git.html) | item → item | shipped | prior art |
| R4.21 | Shadow Git repository per task (Cline, Roo Code) | U. A second Git repository outside the project's history records a commit after each tool use, including untracked files. Restore can reset the workspace, the task, or both. | [docs.cline.bot checkpoints](https://docs.cline.bot/core-workflows/checkpoints), [Roo Code checkpoint system](https://deepwiki.com/RooCodeInc/Roo-Code/5.6-checkpoint-system) | item → item | shipped (in those tools; the pattern is harness-neutral) | prior art |
| R4.22 | Template version in an answers file (Copier) | V. `.copier-answers.yml` records the template's source and version (`_commit`). An update moves it and replays the template's changes. | [example update to v1.4.0](https://gitea.psi.ch/bec/iss_bec/pulls/6.patch); copier.readthedocs.io | item → item | shipped | prior art |
| R4.23 | Version line with automatic switch (Go `toolchain`) | V. `go.mod` names the toolchain the module needs. With `GOTOOLCHAIN=auto`, an older Go fetches and runs the named one. | [Go proposal 57001](https://go.googlesource.com/proposal/+/master/design/57001-gotoolchain.md) | item, settings → state | shipped | prior art |
| R4.24 | Checkpoints record only input hashes | S, R. A checkpoint commit carries trailers `SE-Step` and `SE-Inputs: <folder>=<tree hash>`. The state is derived from the newest checkpoint per step against the current tree hashes. Nothing else is stored (resolves contradiction 1). | idea, built on R4.8; probe 1 | item, trace → state | shown (probe 1) | TRIZ |
| R4.25 | Fine checkpoints on a side ref, the main line moves at gates | R. Each step's checkpoint is a commit on a local ref (`refs/se/wip/<branch>`). A gate squashes or merges onto the work branch and pushes. The history stays readable, and a crash loses nothing (resolves contradiction 2). | idea; Git refs as in `ch8/git-research.md` | item, session → item | idea | TRIZ |
| R4.26 | Go back by a forward commit | U. A return to the last good state is a new commit that restores the tree of the last good tag or checkpoint (`git restore --source=<tag> .`). Nothing in the record is removed (resolves contradiction 3). | idea | request, item → item, finding | idea | TRIZ |
| R4.27 | Reversal entries | U. As in bookkeeping, a correction is a new entry that cancels the old one, never an edit. Each undo becomes one event in the record. | accounting practice (journal and reversal) | request → item | described | analogy |
| R4.28 | Structured handover (SBAR) | H. Nurses hand a patient over as situation, background, assessment and recommendation. WHO and the NHS recommend it. The handover template asks the same four things: where we are, how we got here, what is at risk, what to do next. | [PMC10353630](https://pmc.ncbi.nlm.nih.gov/articles/PMC10353630); [HealthXchange SBAR](https://www.healthxchange.sg/news/improving-clinical-handovers-with-communication-framework-sbar) | session → item | shipped (practice) | analogy |
| R4.29 | Gate tags as generations | U, S. NixOS keeps each build as a generation and lists the old ones at boot, so a rollback is a pick from a list. Here each passed gate is a tag, and "last good state" is the newest gate tag, or a pick from the list. | [NixOS wiki](https://wiki.nixos.org/wiki/Translations:NixOS/54/en), [Wikipedia NixOS](https://en.wikipedia.org/wiki/NixOS) | request, item → item, state | shipped (NixOS) | analogy |
| R4.30 | Resume by replay, finished steps read back | S, H. In durable execution, a restarted worker replays the history. Finished activities are not run again: their results are read back. Here a resumed session refolds the record, and a step with a valid checkpoint is never redone (Q19.a). | [Temporal event history](https://docs.temporal.io/encyclopedia/event-history.md) | session, item → state | shipped (pattern) | analogy |
| R4.31 | The handover is the checkpoint commit | H. Before a compaction or a clear, the handover is written as the body of a checkpoint commit with an `SE-Handover` trailer. No handover file exists, and the handover reaches every machine after the next push. | idea | session → item | idea | trimming |
| R4.32 | The installation's lockfile records the SE version | V. F4.d moves to D4: the project's RUNME lockfile names the SE version and the component versions, and C1 only reads it. | idea; lockfiles as in `ch8/git-research.md` | item → state | idea | trimming |
| R4.33 | Undo is plain Git | U. SE does no undo of its own. It names the commit that broke the work and the last good one, then on the person's yes runs `git revert` or R4.26. | idea; R4.19 | request, item → item, finding | described | trimming |
| R4.34 | Crash-only start | S, H. There is no clean-stop path: every start, resume or compaction runs the same recovery, which derives the state from the record. A crash and a normal stop take the same path, so that path is always tested. | [Candea and Fox, Crash-only software, HotOS IX](https://www.usenix.org/legacy/events/hotos03/tech/full_papers/candea/candea_html/) | session, item → state, finding | described (paper), shipped (GoogleFS, as the paper's follow-ups report) | heuristics |
| R4.35 | Intent record before a risky change (write-ahead) | U. Before a change that cannot be undone, SE writes the intent and its fallback into the record, then acts (Q19.b: fallback named first). | write-ahead logging (databases) | request → item, finding | described | heuristics |
| R4.36 | Local things stay local, shared things travel | R. Machine-local facts (holds, caches, unpushed work) stay under `.se`. Facts other machines need (claims, checkpoints, handovers) go into Git. | heuristic; from R4.5 | item → item | shipped (own use) | heuristics |
| R4.37 | Handover as a Git note on the last checkpoint | H. Substitute: the local handover file (R4.2) becomes a note under `refs/notes/se-handover` on the checkpoint commit. It travels with its refspec and stays out of the diff. | idea; git-scm.com/docs/git-notes | session → item | idea | SCAMPER (substitute) |
| R4.38 | Checkpoint links to its session | H. Combine: the checkpoint trailer (R4.1) also carries the session id, as Entire does (R4.11), so the record leads to the transcript. Row 10 reads the same link. | idea; R4.11 | session → item | idea | SCAMPER (combine) |
| R4.39 | Package state derived from branches | S. Modify: old SE's catch-up sorted worktrees by hand into live, stale, finished and superseded. The same four become derived states of each package branch, from its last commit time, checkpoint and merge state. | `SE@main:guidance/se/catch-up/02-procedure.md` step 2 | item, package, session → state | described | SCAMPER (modify) |
| R4.40 | State published on change | S. Reverse: a session does not ask for the state at start. C1 puts a fresh `state` on the hub after each `item` change, and every door that needs it takes it. Kept in memory only (F4.f). | idea; R4.3 | item → state | idea | SCAMPER (reverse) |

## 2. Pruned options

| Option | What breaks |
|---|---|
| Checkbox state in `tasks.md` (Spec Kit and OpenSpec skills): done is `[x]`, resume starts at the first `[ ]` ([skills.sh spec-kit-implement](https://skills.sh/ahgraber/skills/spec-kit-implement)) | F4.f and C11: the checkbox is a stored result that goes stale on the next change |
| Make style with no checkpoint: a step is done when its outputs exist (iteration 1 K2.9) | F7.b: it cannot tell "out of date" from "green". Git keeps no mtimes, so F4.c fails on a fresh clone |
| LangGraph checkpointer ([docs](https://docs.langchain.com/oss/python/langgraph/persistence)) | F4.f: it stores state snapshots in a database. Python library (Go fixed) |
| Temporal as the engine | DEC14 and the fixed blocks: a server and a database outside Git. The pattern stays as R4.30 |
| beads on Dolt; Dolt itself ([dolthub/dolt](https://github.com/dolthub/dolt)) | DEC14 (projects live in Git) and C10 (YAML): a second database beside Git |
| Claude Code checkpoints and `/rewind` as the undo ([docs](https://code.claude.com/docs/en/checkpointing)) | IF1 and the harness rule (one harness only). It also misses changes made by shell commands, and it covers one session only (Q19) |
| Copilot SDK session persistence and Copilot Memory ([docs](https://docs.github.com/en/copilot/how-tos/copilot-sdk/use-copilot-sdk/session-persistence)) | The harness rule. They keep the conversation or the account's memory, not the project's state in Git (F4.c) |
| Old SE's local-only handover as the only handover (R4.2 alone) | F4.c: "on any machine". A cloud session writes none |
| Open host issues read as a source of the state (old SE catch-up step 1) | IF6.b: issues are a view of the plan, never read back. IF6.c: the state must work without a remote |
| A stored state file that every step rewrites | F4.f: "no state file exists" |

## 3. Coverage

- Prior art: 23 options (R4.1 to R4.23). 7 from the old systems, 16 from about 30 web searches.
- TRIZ: 3 options (R4.24 to R4.26). The contradictions:
  1. The state must survive any crash and reach any machine (F4.b, F4.c), but it must never be stored (F4.f).
     Separation in time: store only the input hashes at checkpoints, and derive the state at each read.
  2. Record after every step (Q19.a), but keep the shared history readable and push only at gates (F4.b).
     Segmentation (principle 1) and another dimension (principle 17): fine records on a side ref, coarse ones on the line.
  3. Go back to the last good state (F4.e), but lose nothing recorded (F4.e, Q19.b).
     Do it in reverse (principle 13): going back is a new forward commit.
- Analogy: 4 options (R4.27 to R4.30): bookkeeping, nursing handover, NixOS generations, durable execution. HPC
  checkpoint and restart (iteration 1 K2.10) is a twin of R4.1 and was merged there.
- Trimming: 3 options (R4.31 to R4.33). "No checkpoint at all" was tried and pruned (F7.b).
  Suspect marks after a change (F37.c) are left to row 8 (C8 Trace): C1 only takes `trace`.
- Heuristics: 3 options (R4.34 to R4.36): crash-only software, write-ahead logging, local versus shared.
- SCAMPER: 4 options (R4.37 to R4.40), from substitute, combine, modify and reverse.
  Adapt gave only twins of R4.3 and R4.7. Put to other use gave a twin of R4.29. Eliminate gave twins of the trimming options.
- Probe: 3 probes, all run here with Git 2.43. They test options; they add none.
  1. R4.24 (verifying trace in trailers), a chain of steps where each reads the step before it.
     After an input change, the first step is out of date and every later step is unknown, as F7.b says.
     After a hand edit of one output, its reader is out of date and the rest stay unknown.
     Deriving 50 steps took 6 ms, and 1,000 steps took 31 ms, using one `git log` and one `ls-tree`.
     Hashing the uncommitted working tree with a temporary index took 37 ms, and the person's index was left alone.
     No cache is needed at this size (C11.d).
  2. R4.17 (union merge): two branches appended different lines to one event file and merged without a conflict.
     The same line appended on both sides appears once. So events need unique ids, or two equal events become one.
     Hosted merges do not run merge drivers.
  3. R4.19 and R4.26 (undo by revert): `git revert` restored the good content.
     The log kept all three commits (checkpoint, breaking change, revert), so nothing recorded was lost.

## 4. Open questions for the person

1. Fine checkpoints: should each step's checkpoint be a commit on the work branch (R4.1), or on a side ref with only
   gates on the line (R4.25)? This decides how readable the history is.
2. The handover reaches other machines only if it goes into Git (R4.31, R4.37). Is it fine that a handover is pushed
   and readable by anyone who reads the repository, unlike the private notes?
3. Do uncommitted edits count as "inputs changed since the last checkpoint" (F7.b)? Probe 1 shows this costs about
   37 ms a read.
