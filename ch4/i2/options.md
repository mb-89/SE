# Step 4.3, iteration 2: option search per row

Rows are the 10 clusters of 4.1 (hub structure). Options come from iteration 1's search (`ch4/options-prior-art.md`,
checked 2026-12-07; it is still current) and from new searches for what changed: the hub, pages, the event record.
No scores here; 5.1 judges. Evidence: shipped, shown, described, idea.

## Fixed blocks: the person already decided

| Row | Fixed option | Decision |
|---|---|---|
| 1 Hub | Embedded NATS in the Go binary, one subject per name, one writer per subject, as in kern; in-process connection, no TCP listener. Kept for its performance, because parts can run on other machines, and because other languages can connect. Not a dogma: the graft check (5.3) may reopen it if a candidate needs | CR-15 (H1 to H3), `ch8/git-research.md` row 10 |
| 5 Installation | One polyglot RUNME script; winget or the system package manager; SE itself installs nothing | DEC16, C14 |
| S1 Call listener | The existing Go tool (project files, `tools/call-listener.zip`) | F60 |
| All rows | Go binary (DEC13; kept so the language does not change again), Git (DEC14), YAML data (DEC12), no CI (DEC15), child sessions (DEC11) | RAID register |

Open inside the hub block, for chapter 6: how a request finds the module that answers (kern's index), and what the hub
does when none answers. Option for the in-process link: NATS `DontListen` with an in-process client
([natsembed](https://pkg.go.dev/github.com/tmacro/natsembed), shown; [NATS request-reply](https://docs.nats.io/concepts/request-reply), shipped).

## Open rows

**2 Person and pages** (D1, D5, C14)
| Option | What it does | Evidence |
|---|---|---|
| Go `html/template` over the base page, data inlined | SE renders each template as one self-contained HTML file; a small inline script saves the answers into the file | shipped (Go); the save-into-file part is described |
| JSON Schema form library inlined ([jsonform](https://cdnjs.com/libraries/jsonform), [Brutusin json-forms](https://github.com/kaveh1018/json-forms)) | Generates the form from the template's schema in the browser; inlined into one file | shipped (libraries); inlining is an idea |
| Local review server (old SE `html::`) | SE serves the pages on localhost while it runs; files for colleagues are exported | shipped (own use) |
| Cockpit as a Claude artifact | The queue and status in an artifact with a database | shown (this project); Claude-only, so an optional view |
| Trim: no pages, Markdown only | Colleagues edit Markdown | pruned: breaks IF4.c, IF5.b |

**3 Agent binding** (D2)
| Option | What it does | Evidence |
|---|---|---|
| Claude Code plugin: agent file, hooks, MCP server (`se mcp`) | One installable unit; hooks for guards and findings, MCP for tools | shipped (harness); `se mcp` shown (own use) |
| Project settings files only (`.claude/settings.json`, agent file in the repo) | No plugin; RUNME writes the files | shipped |
| MCP only, no hooks | Tools only; findings ride on answers (piggyback) | shipped; guards fall back to Git hooks only (DEP4) |
| Harness-neutral adapter layer (Agent Skills + MCP + hooks per harness) | Keeps Q13 open for Copilot later | described (A7, iteration 1) |

**4 Record and state** (D3, C1)
| Option | What it does | Evidence |
|---|---|---|
| Commits as events (old SE checkpoints) | Each step end is a commit with a trailer; state is a fold over the log | shipped (own use) |
| Append-only event file with union merge ([worklog](https://github.com/SpillwaveSolutions/wiki_ticket_sdd/wiki/Design-Doc)) | State is a fold over the events; Git's union merge joins concurrent writes | shown (July 2026) |
| Events in Git refs, CRDT merge, leases ([grite](https://arxiv.org/html/2606.19616)) | A write-ahead log in `refs/`, per branch; advisory leases | shown (June 2026 paper, crate shipped) |
| Claims and status as refs (`refs/se/claims/<item>`) | Races decided by Git; works across machines | described (`ch8/git-research.md` row 3) |
| beads | Git-backed issue graph with ready work | shipped (iteration 1) |
| Migration on version moves: `se migrate` with template versions, or Copier update | Moves a project to a new SE version (Q6) | Copier shipped; `se migrate` described |

**6 Process engine** (C2, C3, C5)
| Option | What it does | Evidence |
|---|---|---|
| Own step library and chapter manifests in Markdown with front matter, parameters as masks | The agreed direction from chapter 3 | described (own) |
| Old SE guidance notes and templates; quack lazy guide catalog | Load per step | shipped (own use) |
| Agent Skills loaded on demand | Harness loads a skill per step | shipped |
| SPEM 2.0 / EPF Composer model (method content vs process) | Library and use kept apart | shipped (prior art only) |
| Task runner (`just`, go-task) as the step graph | Steps as tasks with dependencies | shipped |

**7 Settings and guards** (C4, C7)
| Option | What it does | Evidence |
|---|---|---|
| Layered YAML settings (chat over project over default) read at each use | F11.e as written | described (own) |
| Harness PreToolUse hooks plus Git hooks (lefthook, prek) | Guards before an action, and at push for everyone | shipped |
| Old SE hook gate, doors, switches | Baseline | shipped (own use) |
| Ratchet baseline: findings may not grow | Lenient while working | shipped (pattern) |

**8 Checks, trace and tests** (C6, C8, C9)
| Option | What it does | Evidence |
|---|---|---|
| Templates as JSON Schema, checked by a Go validator | F44 checks; the agreed model | shipped (libraries) |
| CUE or Pkl for templates | Typed configuration with inheritance | shipped; adds a language |
| Vale and the Vale agent plugin | Prose rules (F32) | shipped |
| quack trace (suspect, bless, edges); StrictDoc; OpenFastTrace | Trace and suspects | shipped |
| Go test cache plus `go list -deps`; testmon; Bazel/Nx affected | Proven test selection (F29) | shipped |
| Users' expectations as provider tests, against a fake hub (Q11.c) | Consumer-driven contracts in-process | Pact shipped for services ([pact-go messages](https://github.com/pact-foundation/pact-go/blob/v2.0.5/docs/messages.md)); in-process form is an idea |

**9 Landing and flow** (C10, C11, C12)
| Option | What it does | Evidence |
|---|---|---|
| Local "not rocket science" landing by the integrator | Land only what passes on the merged result | described (local form) |
| Claims as refs, dispatch to child sessions | One taker per package | described |
| Plan in the repo, GitHub issues as a projection | The cockpit reads issues; the plan stays the source | idea (discussed) |
| Release tools: cocogitto, git-cliff, changesets | Version and notes | shipped |

**10 Learning** (C13, D6)
| Option | What it does | Evidence |
|---|---|---|
| Read the harness transcripts (ccusage style) | Time and tokens per step | shipped |
| Notes in a session artifact, field report at the end | F54 as agreed, Claude first | shown (this project) |
| Repeated-sequence miner over the operation log | Proposes tools (F22.d) | idea (iteration 1) |
| Benchmark history on its own branch | The one owner of numbers | shipped (own use) |

## Other finders on rows 4 and 9

**Row 4, TRIZ.** Contradiction: the state must reach every machine, but it must never be stored (F4.f). Separation in
time resolves it: store only the events (inputs) and fold them into the state at each read (C11). Every option in row 4
already does this; the choice is where the events live: commit trailers, one append-only file, or refs.

**Row 4, analogy.** Bookkeeping: the journal is the only record, balances are derived, and a correction is a new entry
(a reversal), never an edit. New option: **reversal entries** for undo (F4.e, Q19.b): an undo is an event, so nothing
recorded is lost.

**Row 4, probe.** A synthetic log of 2,000 checkpoint commits with trailers, folded by `git log` with trailer output:
about 15 ms on the reference machine. Commit trailers are fast enough for Q18's 2,000 items; no cache needed (C11).

**Row 9, TRIZ.** Contradiction: landing must be strict (every check on the merged result) and the person must not wait.
Separation in time: check a speculative merge in the background, and keep the bless when the landed output is
unchanged (F56.f). New option: **a local merge train**, as in Zuul's speculative gating and merge queues: queue the
blessed items, test each on top of the ones ahead, land in order. Evidence: shipped as hosted CI; the local form is an
idea.

**Row 9, probe.** `git merge-tree --write-tree` tells a clean merge from a conflict without a worktree, in about 2 ms.
The integrator can test a package against the dev branch before any checkout.

## Coverage

Prior art ran for every open row. Trimming ran for every row: it removed only "no pages" (row 2). TRIZ, analogy and
probes ran for rows 4 and 9, which held only near-twins. SCAMPER did not run: skipped, as the rows already hold
alternatives of different kinds.
