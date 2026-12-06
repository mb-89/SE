# quack / quackitect (v1 to v5)

Repo: `/home/user/mb-89/quackitect`. Fetch any reference with
`git -C /home/user/mb-89/quackitect show <ref>:<path>`.

## How the five versions are identified

Each version is an **orphan branch** (its own root commit, no shared history) on the remote.
Only `main` exists locally; use the `origin/` names.

| Version | Ref | Dates | Commits | Root commit | Engine / shape |
|---|---|---|---|---|---|
| v1 | `origin/v1` | 06-28 to 07-19 | 45 (one per iteration, i0001 to i0027) | `815aa8a64` "quackitect v0" | Go `quack` engine, gate ledger, Obsidian spec book |
| v2 | `origin/v2` | 07-22 to 07-25 | 133 | `bda6af4d8` "B0: v2 scaffold" | MCP-only lane, ledger on a branch; name "SE" first appears |
| v3 | `origin/v3` | 07-26 to 08-28 | 1,568 | `70cc66b03` "v3 root" | TypeScript engine, caged agent, state machines, 69 iterations |
| v4 | `origin/v4` | 08-30 to 09-08 | 1,301 | `26c4e7be4` "Level 0: the log viewer, and the design it was built from" | Levels 0 to 3, work tokens, Go engine |
| v5 | `origin/v5` = `origin/main` = `main` (`f54eb2e22`) | 09-08 to 10-11 | 9,859 | `581b26476` "level zero: the voice rules, held inside the harness" | Level zero in the harness, tickets/groups, VS Code sidebar |

The "9,859 commits, 2026-09-08 to 2026-10-11" of `main` is **v5 only**. v1 to v4 are visible
only through `origin/v1` to `origin/v4`. Each later README says so ("v3 ... like v2 before it").

Tags:
- `archive/wk-*` (122 + 2): single-file archived **v4 work tokens** (dated 09-04 to 09-07), e.g.
  `archive/wk-00b78575d6:wk-00b78575d6.md`. Not worth reading one by one.
- `iter/i12-tool-surface`: v2 iteration i12 record (inside `origin/v2`).
- `archive/*` named tags: v5-era side branches and experiments, see "v5 experiments" below.
- `kept/vale-styles-first-cut`: v5 Vale prose rules spike (09-11).

## v1 (`origin/v1`) — the gate ledger and the spec book

What defined it: "a human-driven gate ledger. The agent fills checks. A human adjudicates
them." A spec that compiles into a book (`spec/book.html`) structured exactly like the
concept book's Parts I to III. Rigor ladder (vibe / lean / systematic), milestone templates M1 to M8.

Key documents (all under `origin/v1:`):
- `README.md` — pitch ("rubber duck that went to engineering school"), vs Spec Kit/Kiro/OpenSpec table.
- `spec/man-motivation.md` — **vision**: big idea, to-be state, goal system (Trust > Durability > Speed, conflicts named), business case. Has fill-instructions comments (a chapter template).
- `spec/man-design-input.md` — intended use, exclusions, design-input register, stakeholder tensions.
- `spec/man-design-output.md` — architecture (partitioning, interfaces, structural models), detailed design, design rules.
- `spec/man-verification-validation.md` — verdict first, strategy, verification, validation, accepted deviations.
- `spec/man-project.md` — approach, iteration timeline, RAID.
- `spec/man-overview.md`, `spec/man-fundamentals.md`, `spec/man-guidance.md`, `spec/man-agent-guide.md`, `spec/man-preset-*.md` (reader presets: agent, architect, auditor, newcomer, onepager).
- `spec/toc.md` — the book's chapter order.
- `spec/decisions/` — 131 files: ~116 `adr-*.md` plus named decisions. Most useful:
  `pivot.md` (gate ledger, autonomy later), `planning.md` (type over rigor floor; never remove a killer check),
  `state-model.md` (completion derived from evidence, never stored), `suspect-bless.md` (input change → SUSPECT until re-attested),
  `fill-adjudicate.md` (filled_by vs adjudicated_by; killer checks are gates), `versioning.md` (each version an iteration = a branch),
  `structure.md` (≤5 visible files per level), `guidance.md` (lazy guide catalog), `test-method.md`, `test-surface.md`, `adr-rules-as-config.md`.
- `spec/usecases/uc-*.md` (11), `spec/ifus/ifu0001..0007` (instructions for use, incl. `ifu0002-pong.md` walkthrough), `spec/stakeholders/stk-*.md` (11).
- `spec/trace/need-*.md` (needs with success criteria and metrics), `spec/trace/fn-*.md` (functions), `spec/trace/nbr-*.md` (neighbours).
- `spec/models/model-*.md` (agent lanes, engine layers, guard tree, module architecture).
- `spec/raid/raid-*.md` (24 risks, e.g. `raid-reviewer-habituation.md`, `raid-over-blocking.md`, `raid-metadata-sprawl.md`, `raid-register-scope-creep.md`).
- `spec/references/ref-*.md` — literature cards (Pahl/Beitz, ISO 29148, ISO 25010, arc42, EARS, Nygard ADR, Spec Kit, Kiro, Spolsky rewrite, ...).
- `spec/guides/guide-pruning.md` — reusable pruning method (spec, code, logs, prose and rules).
- `spec/iterations/i00NN_*/` — M1-frame ... M8-handover per iteration; `i0011_geronticide/M1-frame.md` (removing old exemptions), `i0017_pruning/`, `i0024_hygiene/`, `i0025_clean_state/`.
- `product/quackitect/method/` — the method as product: `rigor/{vibe,lean,systematic}/rigor.md|checklist.md`, `templates/M1-frame.md`..`M8-handover.md`, `templates/items/*.md` (need, requirement, decision, raid, ...), `map/*.md` (method cards: `moore-vision.md`, `pr-faq.md`, `ears.md`, `c4-arc42.md`, `atam-lite.md`, `quality-scenarios.md`, `fitness-functions.md`, `pugh-matrix.md`, `tdd-red-green.md`, `raid.md`), `config/schemas/requirement.json`, `need.json`.

## v2 (`origin/v2`) — SE v2 bootstrap: lane, ledger, state machine

What defined it: "SE — Systematic Engineering. A process layer over a git repository"; agent
reaches the project only through the `se` MCP server; ledger migrated from v1 (226 nodes).
Lasted four days. Its post-mortem (in v3's plan): enforcement landed first, guidance never shipped.

- `product/spec/bootstrap/se-v2-design.md` (2,586 lines) — **the big design doc**. §1 What SE is,
  §1b pillars (guidance-first, MCP-only lane, update-toll, modules, kb), §1c use cases UC-1..UC-10,
  §3 Architecture, §6 state machine, §7 grants, §8 edit model, §8c dependencies, §8e kb (Benjamin),
  §12 Policies, **§14 Enforcement — what is actually load-bearing**, **§15 Speed — where the time
  actually goes** (round trips, not compute), §16 open questions, §17 bootstrap plan, §20 spike.
- `product/spec/bootstrap/B-log.md` — bootstrap session log B0 to B6 + owner rulings.
- `product/spec/ledger/se/adr-*.md` (522 nodes, ADRs carried from v1 plus new).
- `README.md` — layout: `workspace/` (agent territory) vs `product/spec` (MCP-only).

## v3 (`origin/v3`) — the cage, machines and guidance

What defined it: "The agent is caged: its native tools are blocked, and its whole world is the
`se` MCP server." Order inverted from v2: channel and visibility first, guidance early, ledger
last. State machines (`deliverable/machines/states/*.md`), forms, items; 69 iterations; retros
and overhauls as methods. Note: README describes a `project/` folder; on 08-20 the two levels
were collapsed (`c318aedab`), so at the tip files sit at the root.

- `README.md` — "v2's post-mortem in one line: enforcement without guidance regresses below convention".
- `spec/v3-plan.md` (tip) and the original `e5bb0aaae:product/spec/v3-plan.md` — order of work,
  standing laws ("Prose rules do not change agent behavior; refusals do", "each mechanism must name the failure it is load-bearing for").
- `product.md` — what the product declares about itself.
- `guidance/contract.md` — the 13 binding session rules ("the lane is the only door", "autonomy is the person's dial", "walk, do not ruminate").
- `guidance/method/engineering.md` — engineering rules (linter law, data is not code, churn acceptable, rule of cool).
- `guidance/method/retro.md` (704 lines) — retro method ("fix what produced it, never only what it produced"; "Has the process gone stale?").
- `guidance/method/overhaul.md` (448) — overhaul method ("the markdown the agent runs is code"; lints land frozen; false-positive budget; "migration cost is never a reason to keep something wrong").
- `guidance/method/{boot,front-desk,lane,autonomous-run,cloud-runner,subagents,tour,machine-authoring,template-authoring}.md`, `guidance/voice.md`, `guidance/refusals.md`, `guidance/craft/{software,ux}.md`.
- `spec/version-planning.md` (1,273) — standing decisions D1.., everything harvested from v1/v2, "NOT adopted" sections (golden root, waiver, reified connections).
- `spec/harness-portability.md` (1,387) — what the system asks of its harness; tier A/B/C mechanisms; five breaks; "the cloud agent cannot walk an iteration".
- `spec/training-iterations.md` — disposable re-walk iterations as a benchmark.
- `spec/overhauls/2026-08-20/plan.md` (seeds: lane tells the truth, every write path guarded, green computed once, suite carries its own weight, one home per idea) and `findings.md` (findings per v2 hash).
- `spec/retros/2026-08-25/milestones.md` (gates cost half the round: 698 of 1,533 calls), `contract-check.md`.
- `deliverable/machines/doors.md` — declared departures ("doors") and why each stands.
- `deliverable/machines/items/*.md` — item kinds: requirement, value-prop, use-case, story, test-spec, design-spec, interface, element, raid, option, work, experiment.
- `deliverable/machines/states/*.md` — walk states: frame, diverge, converge, find_* (prior art, analogy, contradiction...), work, retro, overhaul, leave.
- `deliverable/machines/methods/meth-*.md` (74 method cards), `rigor_matrix/rows/`, `voice_matrix/rows/`.
- `spec/trace/` — the record: `value-prop/` (6: `vp-rigor-without-toil.md`, `vp-systematic-engineering.md`, `vp-autonomy-range.md`, `vp-qualities.md`, `vp-the-engine.md`, `vp-the-ledger.md`), `requirement/` (363), `use-case/` (66), `story/` (64), `test-spec/` (160), `raid/` (482), `option/` (276), `work-token/` (272), `function/`, `interface/`, `flow/`, `element/`, `design-spec/`, `experiment/`.
- `spec/iterations/i1..i69-*/` — iteration records with `evidence/`. Names read as goals, e.g. `i12-performance-hold-the-one-second-rule-on-`, `i31-the-process-becomes-measurable-a-walk-re`, `i36-the-harness-is-not-claude-measure-what-e`, `i45-the-suite-carries-its-own-weight-helpers`, `i60-the-walk-gets-fast-and-it-is-measurable-`, `i63-work-tokens-become-the-unit-of-work-and-`, `i69-the-method-checks-what-it-claims-to-chec`.

## v4 (`origin/v4`) — levels, work tokens, rationale notes

What defined it: Level 0 = mechanical control by hooks that does not depend on the agent
(natives re-enabled because v3's cage cost ~29,300 tokens a turn for 41 replacement tools);
Level 1 = work tokens and the pull; Level 2/3 above. Go engine; `spec/` split into guidance,
work, rationale, design_input, processes, schemas.

- Root commit docs (later moved to `_to_delete/`, then `doc/`): `26c4e7be4:docs/level-0-design.md`
  (724; "What Level 0 is", "Why this layer exists"), `level-1-design.md`, `level-2-design.md`,
  `level-3-design.md`, `cross-cutting-design.md`, `output-discipline-design.md`,
  **`use-cases.md`** (767, use cases per level), **`user-stories.md`** (191),
  `field-report-2026-08-29-render-and-invalidation.md`.
- `README.md`, `AGENTS.md` (which box you are on; the branch is your instruction).
- `spec/guidance/behaviour.md` (ruminating reads like working; a concern is a note, not a halt; fear is not a design input),
  `backlog.md`, `work-token.md` (a criterion that cannot fail; red first; half a mechanism ships),
  `engine_design_principles/guidance.md` (token economics; checks over prose), `methods/retro.md`
  (an improvement nobody scored is a guess; a number nobody watches grows), `methods/reviewing.md`,
  `software-development/{testing,refactoring,writing-go,writing-software,shape-of-a-program}.md`, `voice.md`.
- `spec/design_input/` — `nothing-broken-lands.md` (gate on new failures vs baseline, not absolute red),
  `one-core-many-satellites.md` (architecture + red team), `one-box-many-agents.md` (collisions),
  `level-zero-is-a-module.md`, `prose-under-control.md` (why the rules do not hold: 59 rules vs 4,627 examples),
  `the-prose-toolchain.md`, `claims-relay-trial.md`.
- `spec/rationale/*.md` (42 small decided/why/costs/revisit-when notes), e.g. `measuring-is-separate-from-refusing.md`,
  `the-floor-is-look-and-shout.md`, `the-guard-scrutinises-rather-than-forbids.md`, `one-token-in-hand.md`, `workers-share-one-tree.md`.
- `spec/processes/{standard,trivial,funnel,note}.process.yaml`, `spec/schemas/work-token.schema.yaml`.
- `spec/work/` (236 work tokens), `src/cage/{cloud-runner,first-turn,hooks-the-harness-fires}.md`.

## v5 (`origin/v5` = `main`) — level zero in the harness, tickets, design_input/output

What defined it: a VS Code sidebar + Go engine; level zero (plugin, doors, MCP, stop hook, Vale
voice rules); tickets in groups that are branches; processes as routes; design notes split into
`design_input/` and `design_output/` plus `rationales/`. Ended 10-11 with a benchmark showing v5
did not help and cost 11 to 16 times more; SE (Go line) starts two days later.

- `README.md`, `AGENTS.md`, `docs/index.md` (stub).
- `spec/design_input/` (17): **`level-two.md`** (levels, the loop, standard process, gates, final acceptance, delivery, bless),
  **`the-agent-pulls-tickets.md`** (1,143; ticket lifecycle, route, evidence per step, test verb, groups are branches, the retro, hands),
  `examples-are-the-tests.md`, `the-cloud-runs-itself.md` (dispatcher, workers, feature/fix groups, known costs, what the owner rejects),
  `the-migration-runs-in-slices.md`, `the-write-door.md`, `one-server-holds-the-shape.md`, `the-index-holds-the-model.md`, `copilot.md`.
- `spec/design_output/` (30): `level0.md` (1,961), `work.md` (1,016), `doors.md` (391; one door per outside thing, one contract test per door),
  `review.md`, `rules.md`, `pull.md`, `index.md`, `model.md`, `projection.md`, `vehicle.md`, `failures.md`, `stop.md`, `tools.md`, `migration.md`, ...
- `spec/rationales/` (50): `testing.md`, `verifying.md`, `one-implementation-survives.md`, `go-holds-the-core.md`,
  `every-part-is-a-module.md`, `the-processes-speak-nats.md`, `git-stays-the-archive.md`, `dispatch-stays-mechanical.md`, `changes-settle-in-waves.md`, ...
- `spec/guidance/` — `working.md`, `arguing.md`, `tickets.md`, `voice.md`, `code/{code,testing,tests,examples}.md`, `coordinator/coordinator.md`, `review/{design,reviewing}.md`, `retro/{audit,chapter,check,classify,collect,effect,feedback,read,signals}.md`, `cloud/cloud.md`.
- `spec/funnel/` (6 candidate ideas: `the-bench-reruns-design-inputs.md`, `the-retro-reads-the-structure.md`, ...).
- `spec/failures/` (62) — **refusal/error definitions** of verbs (e.g. `pull-bless-agent.md`), not post-mortems.
- `spec/examples/` — examples-as-tests (`120_branches/release.md`, `110_tickets/pull.md`, ...).
- `spec/processes/{standard,trivial,group,note,person,question,retro,experiment}.yaml`, `spec/vocabulary/`, `spec/wiring.yaml`.
- `spec/tickets/` (1,465 tickets), `prototype/trace-view/` (trace view prototype, code).
- `.claude/skills/{dispatch,work}/SKILL.md`, `.claude/commands/` (150).

### v5 experiments and reviews (archive tags; trees are separate, files at the root)

- `archive/bench-2026-10-10:RESULTS.md` — **benchmark: v5 vs plain vs plain+stop rule** on the owner's own closed tickets. Verdict: v5 no quality gain, 11 to 16x cost, 2 to 13x slower; "What helps is a stopping rule." Also `DESIGN.md`.
- `archive/experiment-cleanroom-a:{DESIGN,EVAL,COMPARE,LIVE,README}.md` — clean-room "harness for long agent work" (Python) and comparison with quackitect level two.
- `archive/experiment-cleanroom-b:{DESIGN,EVAL,COMPARE}.md` — "baton"; `DESIGN.md#0. Where the framing goes wrong`; `COMPARE.md#What level zero cost this session`.
- `archive/experiment-cleanroom-c:{DESIGN,EVAL,COMPARE}.md` — "hx"; first principles, event log, leases, gates and evidence; EVAL with honest reading.
- `archive/review-2026-10-10:README.md` + `groups/*.md` — 12-reviewer code review, 92 confirmed findings.
- `archive/audit-tests-2026-10-06:audit/test-audit-go.txt`, `audit/test-audit-goldens-rules.txt`, `audit/test-audit-js.txt` — test audits: 95% of golden lines removable, parity tests past their phase.
- `archive/spike-mod-ui:spike/mod-ui/REPORT.md` — UI spike report.
- `archive/the-retro-is-a-ticket`, `archive/the-box-runs-the-route`, `archive/the-work-group-draws` — each adds two `spec/tickets/*.md` briefs (09-12/13).
- `archive/se-claims`, `archive/group-level0` — big v5 trees (claims tokens, level0 group); not inventoried (uncertain value).
