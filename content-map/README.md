# Content map: quack v1-v5, kern, SE (as of 2026-12-06)

An index into the earlier generations, for the concept book. Built by skimming headings and
history; nothing was modified. Detail per source: [quack.md](quack.md), [kern.md](kern.md),
[se.md](se.md). Failure records: [lessons.md](lessons.md).

## How to use it

References have the form `repo@ref:path` (optionally `#heading`). Open one with:

    git -C <repo-dir> show <ref>:<path>

| repo | dir | notes |
|---|---|---|
| quackitect | `/home/user/mb-89/quackitect` | versions are remote orphan branches `origin/v1`..`origin/v5` (`origin/v5` = `main`); experiments are `archive/*` tags whose files sit at the tree root |
| kern | `/home/user/mb-89/kern` | `main`; tags `v0.14.0`..`v4.12.0` |
| SE | `/home/user/SE` | use `origin/main` and exact tags `vX.Y.Z` (not the floating `vX`); `ff012043` = end of the October Go line; after `v24.0.0` only `se-v*` tags |

To find a heading inside a file: `git -C <dir> show <ref>:<path> | grep -n '^#'`.
To see when a file appeared: `git -C <dir> log --diff-filter=A --format='%h %ad' --date=short <ref> -- <path>`,
then `git tag --contains <hash> --sort=creatordate | head -1`.
"(uncertain)" marks things inferred from titles or headings only.

## Timeline

### quack (repo quackitect), 2026-06-28 to 10-11

| Version | Ref | Dates | Defined by |
|---|---|---|---|
| v1 | `origin/v1` (45 commits, one per iteration) | 06-28..07-19 | Human-adjudicated gate ledger over a V-model spec that compiles into a book (Motivation / Design input / Design output / V&V); Go `quack` engine; rigor ladder vibe/lean/systematic; milestones M1-M8; ~116 ADRs |
| v2 | `origin/v2` (133) | 07-22..07-25 | Name "SE" appears. MCP-only lane, ledger on its own branch, state machine, grants, phone loop. One 2,586-line design doc. Died of "enforcement without guidance" |
| v3 | `origin/v3` (1,568) | 07-26..08-28 | The cage: every native tool denied, the agent lives in the `se` MCP server. TypeScript engine, state machines and forms, guidance library, 69 iterations, retro and overhaul methods, a large trace (363 requirements, 482 RAID) |
| v4 | `origin/v4` (1,301) | 08-30..09-08 | Levels 0-3. Level 0 = hooks that hold without the agent's cooperation (cage dropped: 29k tokens/turn). Work tokens, Go engine, small rationale notes |
| v5 | `origin/v5` = `main` (9,859) | 09-08..10-11 | Level zero inside the harness (plugin, doors, Vale), tickets in groups that are branches, design_input / design_output / rationales. Ended with a benchmark: no quality gain, 11-16x cost |

### kern, 2026-11-13 to 12-04
Go core (index of names, NATS bus, host, fakes + contract suite). Born inside SE from the Go line's
index (11-13, `kern-v0.x` tags in SE), standalone at `v0.14.0` (11-17). Majors: v1 clock is an I/O
module (11-22), v2 GitHub writes only via filled templates (11-23), v3 I/O modules do no I/O unless
wired (11-24), v4 major in the module path (11-29). Two retros in `docs/`.

### SE, 2026-10-13 to 12-04

| Range | Dates | Defined by |
|---|---|---|
| Go line `264a026c..ff012043` | 10-13..10-14 | Go daemon `se` + plugin + fleet of cloud boxes on GitHub issues; `spec/principles.md`; roles worker, coordinator, reviewer, retro, overhaul |
| v1.0.0..v4.4.3 (separate root, `archive/se`) | 11-05..11-12 | Python plugin: SE (talks to the person), integrator, worker; work-model skill; v2 release kind from the field report; v3 public term list; v4 one issue per work, field report in the PR |
| v5.0.0..v5.134.2 | 11-12..11-22 | Se line becomes main. 134 minors in 10 days: kern split out, docs/ born (go-core, harvest, templates, method), forms, fleet, components, systematic-engineering draft skill |
| v6..v11 | 11-22 (one day) | Forms → templates engine, components finder, "release only when SE asks" |
| v12..v14 | 11-23..24 | On kern 2; retro agent; tests spawn no processes; upgrade guide |
| v15..v18 | 11-24..25 | README cut to one page, docs split into 20 pages; on kern 3; landings state their kind; local handover |
| v19..v24 | 11-27..29 | Drafts (systematic engineering) removed; prune repeated tests; doors refuse every reach; retros capped near 10% of time; scripts become components; expectations between modules |
| post-v24 (`se-v5.x`) | 11-30..12-04 | Rule book and work model become guidance notes (`guidance/rules`, `guidance/work`); decision guidance; retro #2326 "a terrible day" |

Prose growth (lines): skills 720 → 6,364; docs 0 → 21,262; guidance 0 → 6,030 between v1.0.0 and
origin/main (table in [se.md](se.md)).

## By concept-book chapter

### Part I, Design input

**1 Vision and value propositions**
- quackitect@origin/v1:spec/man-motivation.md — vision, goal system (Trust > Durability > Speed, conflicts named), pitch, business case; includes the chapter's own fill-instructions.
- quackitect@origin/v3:spec/trace/value-prop/ — six value props with metrics; `vp-rigor-without-toil.md` ("the rigor without the paperwork") is the most relevant to the redesign.
- quackitect@origin/v1:README.md — the pitch and the "vs Spec Kit / Kiro / OpenSpec" positioning (design input, not code generation).
- quackitect@origin/v2:product/spec/bootstrap/se-v2-design.md#1. What SE is, `#1b. The three pillars`.
- SE@ff012043:spec/principles.md — design principles, each with "Checked by".
- SE@origin/main:README.md#What it is — current one-paragraph vision (from v15.0.0; before that `README.md` lines 1-8, e.g. SE@v12.0.0:README.md).
- quackitect@origin/v1:product/quackitect/method/map/moore-vision.md, `pr-faq.md` — method cards for writing a vision.
- quackitect@26c4e7be4:docs/level-0-design.md#What Level 0 is — the vision of control that holds without the agent.

**2 Function and usage**
- quackitect@origin/v2:product/spec/bootstrap/se-v2-design.md#1c. One rhythm, three scales — UC-1..UC-10 (capture a note, adjudicate from phone, two agents two iterations, retro, cloud survives reclaim ...).
- quackitect@26c4e7be4:docs/use-cases.md (767) and `docs/user-stories.md` — use cases per level.
- quackitect@origin/v1:spec/usecases/ (11 `uc-*.md`) and `spec/ifus/ifu0001..0007` (instructions for use; `ifu0002-pong.md` walkthrough).
- quackitect@origin/v3:spec/trace/use-case/ (66) and `spec/trace/story/` (64).
- quackitect@origin/v5:spec/design_input/level-two.md — the loop, the standard process, person steps, delivery, as the user experiences it.
- SE@origin/main:guidance/work/01-roles-and-flow.md — who does what, from the person's request to the release.
- SE@origin/main:docs/start.md, `docs/install.md`, `docs/work-commands.md` — usage as documented today.

**3 Requirements**
- quackitect@origin/v1:spec/man-design-input.md — intended use, exclusions, design-input register, stakeholder tensions.
- quackitect@origin/v1:spec/trace/need-*.md — needs with success criteria, metric and target.
- quackitect@origin/v1:product/quackitect/method/templates/items/requirement.md, `need.md`, `config/schemas/requirement.json`, `method/map/ears.md`.
- quackitect@origin/v3:deliverable/machines/items/requirement.md + `spec/trace/requirement/` (363 records).
- SE@v18.0.0:drafts/skills/systematic/references/requirements.md — one record per requirement, EARS, `#What quackitect learned` (removed at v19).
- SE@v18.0.0:drafts/skills/systematic/references/clarify.md — clarify against the tree before writing requirements.
- quackitect@origin/v1:spec/stakeholders/ (11) and `spec/references/ref-iso-29148.md`, `ref-sya-re.md`.
- SE@origin/main:templates/requirement.md — what is left of requirements in SE today.

### Part II, Design output

**4 Architecture**
- quackitect@origin/v1:spec/man-design-output.md#Architecture and `spec/models/model-*.md` (agent lanes, engine layers, guard tree, module architecture).
- quackitect@origin/v2:product/spec/bootstrap/se-v2-design.md#3. Architecture, `#4. Repository layout`.
- quackitect@26c4e7be4:docs/level-0-design.md .. `level-3-design.md` — the level architecture.
- quackitect@origin/v4:spec/design_input/one-core-many-satellites.md — core + satellites, with a red team.
- SE@ff012043:spec/index.md — core and module contract, I/O vs compute modules, wiring; `#What v5 learned`.
- SE@origin/main:docs/go-core.md — the Go core design (kern's design doc), incl. `#What comes from quackitect v5`.
- kern@main:README.md, `docs/layout.md`, `docs/components.md`.
- SE@origin/main:docs/scripts-become-components.md — the move from scripts to components.

**5 Design**
- quackitect@origin/v1:spec/decisions/ — ~116 ADRs + named decisions (`state-model.md`, `suspect-bless.md`, `fill-adjudicate.md`, `planning.md`).
- quackitect@origin/v3:spec/version-planning.md — standing decisions and what was NOT adopted.
- quackitect@origin/v4:spec/rationale/ (42 decided/why/costs/revisit-when notes).
- quackitect@origin/v5:spec/design_output/ (30 notes, e.g. `doors.md`, `work.md`, `review.md`) and `spec/rationales/` (50).
- SE@origin/main:docs/templates.md, `docs/guidance.md` — the two central SE design notes.
- SE@origin/main:guidance/rules/des/ (des-001..020) and `gen/` — design rules.
- SE@origin/main:guidance/decision/ + `docs/decision-deck.md` — how design decisions reach the person.

**6 Tests**
- quackitect@origin/v4:spec/guidance/software-development/testing.md — test first, sizes, properties, fakes, "a guard that has never found anything".
- quackitect@origin/v5:spec/rationales/testing.md and `spec/design_input/examples-are-the-tests.md`.
- quackitect@origin/v3:spec/trace/test-spec/ (160) and `deliverable/machines/items/test-spec.md`.
- quackitect@archive/audit-tests-2026-10-06:audit/test-audit-go.txt — what was over-tested and why.
- SE@origin/main:docs/tests.md — test door, test budget, CI minutes, one suite run per tree.
- SE@origin/main:guidance/rules/tst/ (tst-001..007) and `guidance/work/06-tests.md`.
- SE@ff012043:spec/io.md#Test on fakes, real only in contract tests.
- kern@main:docs/tests.md — expectations between modules, hot tests, forbid lists.

**7 Implementation**
- quackitect@origin/v3:guidance/method/engineering.md — engineering rules.
- quackitect@origin/v4:spec/guidance/software-development/{writing-software,writing-go,shape-of-a-program,refactoring}.md.
- quackitect@origin/v4:spec/guidance/work-token.md — how a unit of work is written and used.
- quackitect@origin/v5:spec/guidance/code/code.md, `spec/guidance/working.md`.
- quackitect@origin/v1:product/quackitect/method/rigor/_shared/implementation.md (uncertain: not read).
- SE@origin/main:agents/worker.md + `guidance/work/worker/0{1,2,3}-*.md` — the worker's procedure.
- SE@origin/main:guidance/code/go/go-module-shape.md, `guidance/code/python/python-script-shape.md`.

### Part III, Proof and delivery

**8 Verification and validation**
- quackitect@origin/v1:spec/man-verification-validation.md — verdict first, strategy, verification, validation, accepted deviations.
- quackitect@origin/v1:product/quackitect/method/templates/M7-validation.md — meets the need, killer use cases end-to-end, acceptance.
- quackitect@origin/v5:spec/rationales/verifying.md, `spec/design_output/review.md`.
- quackitect@archive/bench-2026-10-10:RESULTS.md — validation of the system itself against a plain agent.
- quackitect@archive/experiment-cleanroom-c:EVAL.md — how to prove a harness beats a single agent.
- SE@origin/main:agents/reviewer.md, `guidance/work/reviewer/01-procedure.md`, `docs/fleet.md#Review gate`.
- SE@ff012043:spec/review.md — how a gate is reviewed.

**9 Shipping**
- quackitect@origin/v1:product/quackitect/method/templates/M8-handover.md and `spec/decisions/versioning.md`.
- quackitect@origin/v4:spec/design_input/nothing-broken-lands.md — what may land.
- SE@origin/main:guidance/work/delivery/01-integration-branch.md, `02-release-kind.md`, `guidance/work/integrator/03-release.md`.
- SE@origin/main:docs/upgrading.md — per-major upgrade guide (SE 6..24).
- SE@origin/main:docs/fleet.md — fleet, queue, stop hook, late push.
- kern@main:docs/release.md, `docs/upgrading.md`.
- quackitect@origin/v5:spec/examples/120_branches/release.md — release as an example.

## Topic index (alphabetical)

Shorthand: `Q vN <path>` = quackitect@origin/vN:<path>; `Q bench` / `cleanroom-x` = quackitect@archive/bench-2026-10-10 / archive/experiment-cleanroom-x (files at root); `SE <path>` = SE@origin/main:<path> unless a ref is given; `SE Go line` = SE@ff012043; `kern <path>` = kern@main:<path>.

- **Agents and roles** — Q v1 `origin/v1:product/quackitect/method/roles/README.md`; Q v3 `origin/v3:guidance/method/subagents.md`, `guidance/contract.md`; Q v5 `origin/v5:spec/guidance/coordinator/coordinator.md`, `.claude/skills/{dispatch,work}/SKILL.md`; SE Go line `ff012043:src/plugin/agents/*.md`; SE `origin/main:agents/*.md` (se, integrator, worker from v1.0.0; reviewer v5.11.0; retro v12.0.0; researcher v23.0.0), `guidance/work/01-roles-and-flow.md`.
- **Autonomy / human gates** — Q v1 `spec/decisions/pivot.md`, `fill-adjudicate.md`; Q v3 `guidance/contract.md#3. Autonomy is the person's dial`; Q v5 `spec/design_input/level-two.md#The bless`; SE `guidance/work/03-escalation-ladder.md`, `guidance/decision/09-bringing-decisions-to-the-person.md`.
- **Cost / token budget / speed** — Q v2 `se-v2-design.md#15. Speed`; Q v3 `vp-rigor-without-toil.md`, iterations i12, i60, i61, i68; Q v4 `26c4e7be4:docs/level-0-design.md#Why this layer exists`, `origin/v4:spec/guidance/engine_design_principles/guidance.md#1. Token economics`; Q bench `RESULTS.md`; SE `ff012043:spec/budgets.yaml`, `origin/main:docs/tests.md#Test budget`, `docs/go-core.md#The start budget: feedback within 1 s`; kern `docs/host.md#The catalog check's budget`, `docs/mcp.md#The tool list's size`.
- **Decisions** — Q v1 `spec/decisions/` (ADRs); Q v2 `product/spec/ledger/se/adr-*.md`; Q v3 `spec/version-planning.md`; Q v4 `spec/rationale/`; Q v5 `spec/rationales/`; SE `guidance/decision/`, `docs/decision-deck.md`, `templates/decision.md`, `guidance/rules/dec/`.
- **Design input / output split** — Q v1 `spec/man-design-input.md` / `man-design-output.md`; Q v4 `spec/design_input/`; Q v5 `spec/design_input/` + `spec/design_output/`. SE has no equivalent folder (design lives in `docs/*.md`).
- **Documentation / voice** — Q v1 `product/quackitect/design/voice.md`; Q v3 `guidance/voice.md`, `deliverable/machines/voice_matrix/`; Q v4 `spec/guidance/voice.md`, `spec/design_input/prose-under-control.md`; Q v5 `spec/guidance/voice.md`, `voice-checks.md`; SE `guidance/readme-is-one-page.md`, `guidance/rules/doc/`, `docs/documentation.md`.
- **Doors / I-O isolation** — Q v3 `deliverable/machines/doors.md` (declared departures); Q v5 `spec/design_output/doors.md`; SE Go line `ff012043:spec/io.md`; SE `docs/doors/mcp.md`, `docs/doors/copilot.md`, `guidance/rules/des/des-004.md` (one door per outside thing), v20 "doors-refuse-every-reach"; kern `docs/mcp.md#What is refused`, commit `7272d0a` (I/O modules forbid what they replace).
- **Enforcement: cage, hooks, guards** — Q v2 `se-v2-design.md#14. Enforcement`; Q v3 `README.md`, `spec/harness-portability.md`; Q v4 `26c4e7be4:docs/level-0-design.md`, `src/cage/*.md`; Q v5 `spec/design_output/level0.md`, `stop.md`; SE `docs/fleet.md#Stop hook`; kern `docs/mcp.md#The hooks door`.
- **Guidance (how the agent is told)** — Q v3 `guidance/` + `e5bb0aaae:product/spec/v3-plan.md` ("guidance over ledger"); Q v5 `spec/guidance/guidance.md`; SE `docs/guidance.md`, `guidance/guidance-comes-first.md`, `guidance/discover-cheap-load-late.md`.
- **Harvests of older systems** — Q v3 `spec/version-planning.md` (from v1/v2); SE `docs/harvest-2026-11.md` (from quack v1-v5, ctrl, Go line); SE `ff012043:spec/index.md#What v5 learned`; SE `docs/go-core.md#What comes from quackitect v5`.
- **Integration / landing** — Q v4 `spec/design_input/nothing-broken-lands.md`; Q v5 `spec/design_output/work.md`, `review.md`; SE Go line `ff012043:spec/coordination.md`, `spec/landing.yaml`; SE `guidance/work/delivery/01-integration-branch.md`, `guidance/work/integrator/`, `agents/integrator.md`, `templates/landing*.md`; kern `AGENTS.md#The landing`.
- **Issues and work model** — Q v1 milestone templates `product/quackitect/method/templates/M1..M8`; Q v3 work tokens `spec/trace/work-token/`, iteration i63; Q v4 `spec/guidance/work-token.md`, `backlog.md`, `spec/processes/*.process.yaml`; Q v5 `spec/design_input/the-agent-pulls-tickets.md`, `spec/processes/*.yaml`; SE Go line `ff012043:spec/issues.md`; SE `v1.0.0:src/skills/work-model/SKILL.md` → `origin/main:guidance/work/`, `guidance/work/02-issues.md`, `scheduling/04-atomic-issues-batched-boxes.md`.
- **Iterations / versions as units** — Q v1 `spec/decisions/versioning.md`, `spec/iterations/`; Q v3 `spec/iterations/i1..i69`, `spec/training-iterations.md`; Q v5 groups = branches (`spec/design_output/work.md`).
- **Knowledge base / notes** — Q v2 `se-v2-design.md#8e. kb — the knowledge layer (Benjamin)`; Q v3 `spec/trace/option/` (options pool), iteration i17; SE `guidance/work/worktrees/02-local-tickets-and-notes.md`.
- **Lessons learned / failures** — see [lessons.md](lessons.md).
- **Metrics and measurement** — Q v3 iteration i31 ("the process becomes measurable"), `spec/retros/2026-08-25/milestones.md`; Q v4 `spec/rationale/measuring-is-separate-from-refusing.md`; Q bench; SE `docs/running.md`, retro "Sizes"/"Metrics" sections.
- **Parallel agents** — Q v2 UC-4; Q v4 `spec/design_input/one-box-many-agents.md`; Q v5 `spec/design_input/the-cloud-runs-itself.md`; SE `docs/fleet.md`, `guidance/work/worktrees/`, `guidance/work/sessions/`.
- **Releases and versioning** — Q v1 `spec/decisions/versioning.md`; SE `guidance/work/delivery/02-release-kind.md`, v2.0.0 (release kind), v11.0.0 (release when SE asks), `docs/upgrading.md`; kern `docs/release.md`, `docs/upgrading.md`, v4.0.0 (major in path).
- **Retros / overhauls** — Q v1 `spec/iterations/i0013_comments/tasks/i13-bs19-retro-method.md` (uncertain); Q v3 `guidance/method/retro.md`, `overhaul.md`, `spec/retros/`, `spec/overhauls/`; Q v4 `spec/guidance/methods/retro.md`; Q v5 `spec/guidance/retro/*.md`, `archive/the-retro-is-a-ticket`; SE Go line `ff012043:spec/retro.md`, `overhaul.md`; SE `docs/retro-*.md`, `agents/retro.md`, `guidance/work/retro/01-procedure.md`, `templates/retro*.md`, `standing-questions.md`; kern `docs/retro-*.md`.
- **Rigor levels / tailoring** — Q v1 `product/quackitect/method/rigor/{vibe,lean,systematic}/`, `spec/decisions/planning.md`; Q v3 `deliverable/machines/rigor_matrix/`; Q v4/v5 trivial vs standard processes (`spec/processes/`).
- **Risks (RAID)** — Q v1 `spec/raid/` (24); Q v3 `spec/trace/raid/` (482); SE `templates/raid-entry.md`, `raid-register.md`.
- **Rules and gates** — Q v1 gates `spec/decisions/fill-adjudicate.md`; Q v3 `guidance/contract.md`, `guidance/refusals.md`; Q v4 `spec/design_input/prose-under-control.md`; Q v5 `spec/design_output/rules.md`, `spec/failures/` (refusal catalogue); SE Go line `ff012043:spec/principles.md`; SE `v4.4.3:src/skills/work-model/references/rules.md` → `origin/main:guidance/rules/` (`rule-ids.md`, gen/des/tst/doc/pub/wrk/dec).
- **Self-hosting / dogfooding** — Q v1 README ("dogfoods itself"); Q v3 `product.md#self_hosting`; Q v4 README "Which folder do I open".
- **State machines / processes** — Q v2 `se-v2-design.md#6. The state machine`; Q v3 `deliverable/machines/states/`, `spec/machine-format.md`; Q v5 `spec/design_input/level-two.md#The standard process`; dropped in SE (`docs/harvest-2026-11.md#What is dropped, and why`).
- **Templates** — Q v1 `product/quackitect/method/templates/` (M1-M8, items, documents); Q v3 `deliverable/machines/forms/templates/`; SE `forms/*.toml` (v5.96.0..v5.134.2) → `templates/` (v6+), `docs/templates.md`, `docs/templating.md`, `docs/what-should-be-templates.md`; kern `docs/components.md#Filled templates`.
- **Testing strategy** — see chapter 6; plus Q v3 overhaul seed "the suite carries its own weight", Q v5 `spec/design_output/doors.md#One contract test per door`, SE v20 "prune-repeated-tests".
- **Traceability** — Q v1 `spec/connections/*/edges.jsonl`, `spec/trace/`, `spec/decisions/suspect-bless.md`; Q v3 `deliverable/machines/trace-schema.md`, iteration i18 (blast radius); Q v5 `spec/design_input/the-editor-draws-the-trace.md`, `prototype/trace-view/`.
- **UI / owner surfaces** — Q v2 `se-v2-design.md#10. The board`, `#11. The phone loop`; Q v5 `spec/design_output/extension.md`, `tree-view.md`, `tui.md`; cleanroom-c `DESIGN.md#4. Q3: The owner's UI, and how the agent's view differs`; SE `skills/timeline/SKILL.md`.

## Gaps (little prior material)

- **Vision in SE**: only a README paragraph; the rich vision text is quack v1 (`man-motivation.md`) and v3 value props.
- **Requirements in SE**: practically none after v19; the requirement thinking lives in quack v1/v3 and SE's removed draft skill.
- **Implementation as a chapter**: mostly coding rules, little on implementation strategy.
- **Shipping to users**: release mechanics exist; nothing on adoption, onboarding outcomes or field validation beyond retros.
