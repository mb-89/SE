# Row 9 Landing and flow: option search (step 4.3)

Functions: C10 Bless and merge, C11 Dispatch packages, C12 Release.
Requirements served: F56.b-f, F57.c-g, F58, C1, F15 (and F64, Q19 as they touch the row).
Hub message types of the row (from `model.py`):
C10 takes `request`, `package`, `result`, `verdict` and puts `item`, `package`, `answer`.
C11 takes `state`, `settings`, `package` and puts `package`.
C12 takes `request`, `result`, `finding`, `item` and puts `finding`, `answer`.

All web sources were checked on 2026-12-12. Repository sources: SE branch `main`, Quackitect branches `v4` and `v5`.

## 1. Options

The row has four sub-problems, so the table is grouped: landing (C10), taking and dispatch (C11), streams and the
buffer (C11, F57.c, F58), and release (C12).

### Landing (C10)

| ID | Name | What it does | Source (checked) | Message types in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| L1 | Old SE integrator (baseline) | One integrator per repository is the only writer of the integration branch. It takes delivered packages (the field report is the description), requires suite evidence for the exact tree, merges, closes the work item and escalates what it cannot decide. A red integration branch is its first job. | `SE@main:agents/integrator.md`, `guidance/work/integrator/01-procedure.md` | `package`, `result` → `item`, `package`, `answer` | shipped (own use) | prior art |
| L2 | Serial landing on the merged result ("not rocket science rule") | Merge each blessed package onto the current dev tip in a scratch tree, run the checks on that merged tree, and move dev only if they pass. One at a time. | [bors-ng](https://github.com/bors-ng/bors-ng); [matklad, GitHub merge queue](https://matklad.github.io/2023/06/18/GitHub-merge-queue.html) | `package`, `result`, `verdict` → `item`, `package` | shipped (hosted); local form shown by the probe | prior art, probe |
| L3 | Local merge train (speculative) | Queue the blessed packages. Test each on top of all the ones ahead, in parallel. Land in order. When one fails, drop it and restart those behind it without it. A window caps how many run at once. | [Zuul gating](https://docs.openstack.org/infra/zuul/gating.html); [GitLab merge trains](https://docs.gitlab.com/ci/pipelines/merge_trains/) | `package`, `result`, `settings` → `package`, `answer` | shipped (hosted CI); local form is an idea | prior art, TRIZ |
| L4 | Batch landing with bisection | Test several blessed packages as one batch. On a failure, split the batch to find the package that broke it. Batch size grows when the queue is long. | [Mergify batches](https://docs.mergify.com/merge-queue/batches); [Mergify dynamic batch size](https://mergify.com/blog/dynamic-merge-queue-batch-size) | `package`, `result` → `package`, `finding` | shipped (hosted) | prior art |
| L5 | Speculate only on likely passes | Predict which packages will pass and run speculative merges only for those above a threshold. | [Uber, CI at Scale: Lean, Green, and Fast](https://arxiv.org/abs/2501.03440) | `package`, `result` → `package` | shipped (at scale, one company) | prior art |
| L6 | Refinery agent | A dedicated agent claims a merge request item, locks the queue, rebases, checks for conflicts, runs the tests and squash-merges. A failed request is isolated, the queue goes on. The merge request is a record in the tracker, not a web page. | [Gas Town refinery, chapter 6 walk-through](https://adityasoni99.github.io/Code-IQ/gastown/chapters/06-refinery--the-merge-engineer-.html); [heise on Gas Town](https://www.heise.de/en/background/Full-Control-Gas-Town-Orchestrates-Ten-or-More-Coding-Agents-11178824.html?view=print) | `package`, `result` → `item`, `package` | shipped (alpha, secondary sources) | prior art |
| L7 | Topic landing | Packages that carry the same topic land together or not at all. A package is landable only when every package of its topic is. | [Gerrit cross-repository changes](https://gerrit.googlesource.com/gerrit/+/v3.4.4/Documentation/cross-repository-changes.txt) | `package`, `verdict` → `package` | shipped | prior art |
| L8 | Integration preview (megamerge or "next" branch) | Keep one throwaway merge of all open package branches, rebuilt often. It finds conflicts and broken combinations early. It is never the landing. | [Jujutsu megamerges](https://isaaccorbrey.com/notes/jujutsu-megamerges-for-fun-and-profit); [LWN on linux-next](https://lwn.net/Articles/287155/) | `package` → `finding` | shipped (kernel); described (jj) | prior art, TRIZ |
| L9 | Bless bound to the output's content | The output bless records the tree hash of the blessed output paths. After landing, SE compares hashes. Same hash: the bless stands. Other hash or a conflict there: the bless lapses and the item returns to the queue with the cause (F56.f). | Own probe (below) | `item`, `package` → `answer`, `item` | shown (probe) | TRIZ, probe |
| L10 | "A merge reverts nothing" landing check | Refuses a merge that writes a third version of a file only one side changed, so a landing cannot silently drop a package's work. Checks one merge, not the history. | `quackitect@v4:src/engine/amergereverts.go` | `package` → `finding`, `verdict` | shipped (own use) | prior art |
| L11 | Exact-tree evidence, fast-forward only | The taker rebases on the dev tip and runs its suite before it returns the package. Landing is a fast-forward of exactly that tree, so the integrator runs nothing. If dev moved, the package goes back to its taker. | `SE@main:agents/integrator.md` ("exact-tree suite evidence") | `package`, `result` → `package` | shipped (own use, part of L1) | trimming |
| L12 | Optimistic landing with automatic undo | Land on the bless, test after. On red, revert the landing as an undo event (Q19.b) and return the item to the queue. | Heuristic: "revert, then debug"; reverse of L2 | `package`, `result` → `item`, `package`, `finding` | idea | SCAMPER (reverse) |
| L13 | Agent resolves landing conflicts | On a conflict, an agent rebases and resolves it, then the package passes the checks again. Under F56.f the changed output means a new bless. | [Vibe Kanban overview](https://virtuslab.com/blog/ai/vibe-kanban/) (rebase conflict resolution) | `package`, `result` → `package` | shipped | prior art |
| L14 | Expediter at the pass | One role stands between makers and the person. It calls the next items, checks each one against the order before it leaves, and may send it back. Mapped: the integrator holds the pass; the person sees only checked plates (F56.a: an item joins the queue only once its mechanical checks pass). | [What is expo in restaurant kitchens](https://www.foodrepublic.com/1539644/what-is-expo-restaurant-kitchens/) | `package`, `result` → `answer`, `package` | described (other field) | analogy |

### Taking and dispatch (C11)

| ID | Name | What it does | Source (checked) | Message types in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| T1 | Old SE claim as a branch push (baseline) | The claim is a branch pushed at the newest dev commit with a push that holds only while the branch does not exist. Of two takers, the host lets the first one create it. A box owns a part through a lease branch `claims/part/<name>`, renewed with force-with-lease. A lease expires after `lease_hours` without a push. | `SE@main:components/delegation/claim.go`; `guidance/work/scheduling/04-atomic-issues-batched-boxes.md`; `docs/fleet.md` | `state`, `settings` → `package` | shipped (own use) | prior art |
| T2 | Claim under a custom ref namespace | A claim is a commit under `refs/se/claims`. Measured in Quackitect: a cloud box's Git proxy refuses pushes outside `refs/heads/` (HTTP 403), so only branch names work there. | `quackitect@v4:spec/design_input/claims-relay-trial.md` | `state` → `package` | shown (refused in the cloud) | prior art |
| T3 | Claim on the hub (key-value create) | The hub's key-value store gives the package to the first taker whose create succeeds. A time to live is the lease. Return is a delete that expects the taker's revision. | [NATS key-value store](https://docs.nats.io/nats-concepts/jetstream/key-value-store); own probe | `state`, `settings` → `package` | shown (probe) | SCAMPER (substitute), probe |
| T4 | Work-queue stream on the hub | Ready packages are messages on a work-queue stream. Each message goes to exactly one taker, who acks it. Takers pull; nobody pushes work to them. | [NATS JetStream streams, work-queue retention](https://docs.nats.io/nats-concepts/jetstream/streams); own probe | `package` → `package` | shown (probe) | SCAMPER (reverse), probe |
| T5 | Ready list plus atomic claim (beads) | A dependency graph computes the ready list (no open blockers). `bd update <id> --claim` sets the owner and in-progress in one step. | [beads](https://github.com/steveyegge/beads) | `state` → `package` | shipped | prior art |
| T6 | Lock file in a shared folder | A taker claims by creating a lock file next to the task; a second create fails. Works only on one machine or one shared disk. | [Reverse-engineered agent teams protocol](https://dev.to/nwyin/reverse-engineering-claude-code-agent-teams-architecture-and-protocol-o49) (generic idea taken; the harness feature itself is pruned) | `state` → `package` | shipped (in one harness) | prior art |
| T7 | Local ref claim | `git update-ref refs/claims/<id> <commit> ""` succeeds only when the ref does not exist. One machine only. | `git-update-ref` documentation; own probe | `state` → `package` | shown (probe) | probe |
| T8 | Plan in the repo, issues as a projection | The plan file is the source. Issues show it on the host: the assignee is whose turn it is, a label is the state. The cockpit reads the issues. | Iteration 2 options list (`ch4/i2/options.md`) | `state` → `package` | idea | prior art |
| T9 | Token per section, with a ticket for followers | Single-line railways let a train enter a section only while it holds the section's one token. Followers in the same direction travel on a ticket while the first holds the token. Mapped: one token per part; packages of the same part run on one box in a row (as old SE's "a box owns a part"). | [Token (railway signalling)](https://en.wikipedia.org/wiki/Token_(railway_signalling)) | `state` → `package` | described (other field) | analogy |
| T10 | Integrator dispatches, no separate dispatcher | The integrator does the work itself or starts a child session for it (C1.a). Dispatch is one of its acts, not a role. | C1.a; `SE@main:docs/fleet.md` (work queue per role) | `state`, `settings` → `package` | shipped (own use) | trimming |

### Streams and the buffer (C11: F57.c, F58)

| ID | Name | What it does | Source (checked) | Message types in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| S1 | WIP cap as the buffer (CONWIP) | Count the items in the person's queue. At the cap (5*), start no worker. A taken item leaving the queue frees one start. | [Kanban (development)](https://en.wikipedia.org/wiki/Kanban_(development)); [allaboutlean on CONWIP](https://www.allaboutlean.com/category/pull/page/4/) | `state`, `settings` → `package` | shipped (method) | heuristics |
| S2 | Drum-buffer-rope with the person as the drum | The person's bless rate is the constraint. The buffer sits in front of the person. New work starts only when the person consumes from it (the rope). | [allaboutlean, a critical look at DBR](https://www.allaboutlean.com/drum-buffer-rope/) | `state`, `settings`, `answer` → `package` | shipped (method) | analogy, heuristics |
| S3 | Feeding buffers at sync points | Where a stream joins another at a sync point, a feeding buffer absorbs its delay. A project buffer at the end protects the deadline. Buffer use is the early warning. | [Critical chain project management](https://en.wikipedia.org/wiki/Critical_chain_project_management) | `state`, `settings` → `answer` | shipped (method) | analogy |
| S4 | Monte Carlo forecast against the deadline | Sample the measured throughput many times and give the chance of finishing by the person's deadline (F58.b). | [ProKanban, forecasting delivery](https://prokanban.org/kanban-playbook/forecasting-delivery) | `state`, `log` → `answer` | shipped | prior art |
| S5 | Sync point as a barrier message | Each stream puts "reached sync point S" on the hub. The dispatcher starts the next packages of a stream only when every stream named at S has reached it (F58.c). | Heuristic: barrier synchronisation (bulk synchronous parallel) | `package`, `state` → `package` | idea | heuristics |
| S6 | Zuul window as the buffer | The merge train's window (how many items at the head get tested) and the buffer cap are one setting: blessed items wait in the train, unblessed in the person's queue. | [Zuul gating](https://docs.openstack.org/infra/zuul/gating.html) | `settings`, `package` → `package` | idea | SCAMPER (adapt) |
| S7 | One stream until a need is measured | Run streams with a cap of 1 until a project shows work that waits. F58's rules stay, but the first build uses one stream. | Trimming of F58 | `settings` → `package` | idea | trimming |

### Release (C12)

| ID | Name | What it does | Source (checked) | Message types in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| R1 | Old SE release kinds (baseline) | Each landing states its kind (patch, minor, major) with a reason; nothing defaults it. A release raises the version by the highest kind since the last release. Major needs the upgrade guide's section. The integrator releases only on SE's request. | `SE@main:guidance/work/delivery/02-release-kind.md`, `guidance/work/integrator/03-release.md` | `request`, `item` → `answer`, `finding` | shipped (own use) | prior art |
| R2 | Kind folded from commit trailers | `git log --format='%(trailers:key=Release-kind)'` since the last tag gives every kind; the highest wins. | Own probe | `item` → `answer` | shown (probe) | probe, SCAMPER (eliminate the field report as carrier) |
| R3 | svu as a Go library | Computes the next semantic version from Conventional Commits since the last tag. Importable as a Go package, so no extra binary. | [caarlos0/svu](https://github.com/caarlos0/svu) | `item` → `answer` | shipped | prior art |
| R4 | GoReleaser run locally | Builds, archives and publishes the release and its artifacts from the tag, with a token, from the person's machine. A snapshot mode tries it without publishing. | [GoReleaser quick start](https://goreleaser.com/quick-start/) | `request`, `result` → `answer`, `finding` | shipped | prior art |
| R5 | Change files (changesets, knope) | Each package writes a small change file with its bump kind and a summary. The release consumes them into the version and the changelog. Knope also reads Conventional Commits. | [knope README](https://docs.rs/crate/knope/0.22.3/source/README.md); [bonvoy comparison](https://zweer.github.io/bonvoy/comparison.html) | `item` → `answer` | shipped | prior art |
| R6 | Changelog and bump tools (git-cliff, cocogitto) | git-cliff writes the changelog from commits; cocogitto checks commits, bumps the version and writes the changelog, with hooks before and after the bump. Both are Rust binaries. | [git-cliff](https://raw.githubusercontent.com/orhun/git-cliff/main/README.md); [why git-cliff](https://seedcase-project-decisions.netlify.app/why-changelog-with-git-cliff/) | `item` → `answer` | shipped | prior art |
| R7 | Release branch as a train | Dev flows on; a release branch is cut on a schedule or on request. Fixes go to dev first and are carried to the release branch. | [Rust Book, appendix G](https://doc.rust-lang.org/book/appendix-07-nightly-rust.html); [RFC 507](https://github.com/rust-lang/rfcs/blob/master/text/0507-release-channels.md) | `request`, `item` → `answer` | shipped | prior art, analogy |
| R8 | Release as one more train item | F15.a's merge of dev into the release branch is an item in the local merge train (L2 or L3) with the release suite at full strictness as its check. One landing machine for both. | Combination of L2/L3 with F15 | `request`, `result`, `finding` → `answer`, `finding` | idea | SCAMPER (combine) |
| R9 | Release as process content | No release function: the release is a step with a checklist that the process engine (row 6) serves, using `git tag` and R4. C12 folds into C3. | Trimming of C12 | `request` → `answer` | idea | trimming |

## 2. Pruned options

| Option | What it breaks |
|---|---|
| GitHub merge queue, GitLab merge trains, Mergify, bors-ng, Zuul as hosted services | DEC15 and the fixed block "no CI": each runs its checks in hosted CI. Their logic stays as L2 to L4 in local form. |
| release-please and semantic-release as used | DEC15: both are driven by CI on the host. Their bump rules stay in R1 to R3. |
| Claims as `refs/se/*` from cloud workers (T2 for cloud) | F57.d (a cloud worker is a taker): the cloud Git proxy refuses those refs. T2 stays only for local takers. |
| Harness task list with file-lock claims, as the claim mechanism | Harness neutrality: it exists in one harness only. Its generic idea stays as T6. |
| Gas Town or beads as the whole flow (L6, T5 taken as is) | The fixed block "every function talks only to the hub" and YAML data: both keep their own database (Dolt or SQLite) as the source. Their ideas stay as options. |
| Person merges by hand after the output bless | F56.c: "On the bless, SE lands the work." |
| Taker lands its own package | C1 and L1: one integrator is the only writer of the integration branch. |
| Probabilistic speculation with a learned model (L5) at full scale | Not pruned as an idea, but its model needs a build history SE does not have; kept as an option for 5.1 to judge. |

## 3. Coverage

| Finder | Result |
|---|---|
| 1 Prior art and benchmarks | 22 options: L1-L8, L10, L13, T1, T2, T5, T6, T8, S4, R1, R3-R7, and the hosted forms pruned above. Old SE (`main`) and Quackitect (`v4`, `v5`) read. |
| 2 TRIZ | 3 options (L3, L8, L9). Contradictions below. |
| 3 Analogy | 5 options: L14 (kitchen expediter), T9 (railway token), S2 (drum-buffer-rope), S3 (critical chain), R7 (release train). |
| 4 Trimming | 4 options: L11, T10, S7, R9. |
| 5 Heuristics | 3 options: S1, S2, S5. |
| 6 SCAMPER | 6 options: T3 (substitute), T4 (reverse: takers pull), L12 (reverse: land then test), S6 (adapt), R8 (combine), R2 (eliminate the field report as the carrier of the kind). |
| 7 Probe | 6 options shown: L2, L9, T3, T4, T7, R2. Results below. |

**TRIZ contradictions.**
1. Landing must be strict (checks on the merged result), and the person must not wait. Principle: separation in time
   (preliminary action). Test the merged result in the background, in a train (L3).
2. Many takers work at once, and there is one writer of dev with no broken combinations. Principle 10, preliminary
   action: a throwaway integration preview finds conflicts before landing (L8). Principle 1, segmentation: partition
   the work by part, one taker per part (T1, T9).
3. The person blesses once, and landing may change the output. Principle 3, local quality: the bless covers only the
   blessed output paths, by content hash, not the whole commit (L9).

**Probe results** (a local bare repository, and an embedded NATS server 2.15.3 with nats.go 1.56.0; each probe runs
in about a second):
- Branch claim on a remote: 20 parallel pushes creating `claims/p1`; exactly one won. Note: on a host, two claims of
  the same commit would both "succeed"; the claim commit must name its taker, as old SE does.
- Local ref claim: `update-ref` with an empty old value; the second take was refused.
- Serial landing on the merged result: four packages, one broken. `git merge-tree --write-tree`, a scratch index
  and `checkout-index`; the broken one was dropped, the other three landed in order, in 91 ms with a trivial suite,
  with no worktree switch. The real cost is the suite.
- Bless bound to content: an unrelated landing ahead left the blessed `docs` subtree hash unchanged (bless stands); a
  landing that touched the same output made a conflict (bless lapses).
- Hub claim: 20 takers called key-value `Create` on one key; exactly one won, in about 1.3 ms. Return by delete with
  the expected revision worked.
- Hub work queue: 10 packages, 3 pulling takers; every package taken once, none twice.
- Release kind from trailers: patch, minor, patch since the base gave "minor".

Seams the probes did not cover: a hub claim is seen only by machines on the same hub, so a colleague's machine or a
cloud worker off the hub needs the branch claim as well (T1 with T3 together is not tried). The speculative,
parallel train (L3) was not probed; only the serial form (L2).

## 4. Open questions for the person

1. Must a colleague without SE (by hand in the HTML form, F57.d) be able to take a package while offline from the
   hub? If yes, the branch claim (T1) stays in every line, whatever the hub does.
2. Does a release need its own function (C12), or is it enough as a step of the process content (R9)?
