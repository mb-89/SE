# SE (systematic engineering, mb-89/SE)

Repo: `/home/user/SE`. Use `origin/main` (local checkout is on a `claude/*` branch; fetch done).
Fetch: `git -C /home/user/SE show <ref>:<path>`.

## Three lines in one repo (important)

`origin/main` has two root commits:

1. **The October Go line** — root `264a026c` (10-13 "SE opens: the check, the hook, CI and the agent
   rules"), ends at **`ff012043`** (10-14, PR #538). Go daemon `se` + Claude plugin + fleet of cloud
   boxes taking GitHub issues. Started two days after quack v5 ended. Everything is under `spec/`
   and `src/`. Read at ref `ff012043`.
2. **The "se line" v1.0.0 to v4.4.3** — root `086469da` (11-05 "Initial public release"), Python
   scripts + plugin agents. Not an ancestor of `origin/main`; preserved as tag `archive/se` and the
   `v1`..`v4` tags. Read at `v1.0.0` .. `v4.4.3`.
3. **`v5.0.0` (`848f14bd`, 11-12) "SE becomes main: the tree of the rewritten se line"** — a single
   commit on top of `ff012043` that replaces the tree with line 2. Everything after is linear on `origin/main`.

Tag kinds: `vX.Y.Z` = SE releases (exact); `vX` = floating major pointer (avoid; use exact);
`se-v*` = the Go binary (`se-v0.1.0` 11-13 .. `se-v5.7.2` 12-04); `kern-v0.x` = kern while it lived
in SE (11-13..11-17). **After `v24.0.0` (11-29) no more `vX` tags**: refer to post-v24 state by
`se-v5.x` tags or commit (e.g. `9ffafd7f`, `se-v5.3.1` contains it).

## Timeline of majors (dates 2026-11 unless noted)

| Range | Dates | What defined it |
|---|---|---|
| Go line `264a026c..ff012043` | 10-13..10-14 | Go daemon, fleet of cloud boxes, issues with manifests, retro/overhaul/reviewer agents, `spec/principles.md` |
| v1.0.0..v1.12.0 | 11-05..11-09 | plugin with SE, integrator, worker agents; skills catch-up, decision, work-model; issue templates (work, field-report, retro) |
| v2.0.0 | 11-09 | field report declares the release kind; breaking = major |
| v3.0.0 | 11-09 | public term list + local list per source (publishability) |
| v4.0.0..v4.4.3 | 11-11..11-12 | one issue per work; field report lives in the PR description; rule book (`rules.md`) from v4.2.0 |
| v5.0.0 | 11-12 | se line becomes main on top of the Go line |
| v5.1..v5.134.2 | 11-12..11-22 | explosion: kern split out, `docs/` (go-core, harvest, method, templates, copilot, doors), forms, fleet, components, `drafts/skills/systematic` (requirements) |
| v6..v11 | all 11-22 | forms→templates (v6), instructions from 22 Nov (v7), components finder (v8), template = one Markdown note (v9), only the fill writes a claimed path (v10), release only when SE asks (v11) |
| v12..v14 | 11-23..11-24 | builds on kern 2, tests spawn no processes, retro agent (v12); upgrade guide, breaking releases reported (v13); template manifests (v14) |
| v15..v18 | 11-24..11-25 | README cut to one page and docs split into `docs/*.md` (v15, `625b2534`); builds on kern 3, roles follow kern's retro (v16); landings state kind (v17); handover is local (v18) |
| v19..v24 | 11-27..11-29 | drafts folder goes, zero failures/warnings to land (v19); prune repeated tests, doors refuse every reach (v20); retro trigger at ~10% of time, one version-control door (v21); review stages in Go (v22); scripts become components, prompts as templates (v23); expectations between modules (v24) |
| post-v24 (`se-v5.x`) | 11-30..12-04 | rule book becomes guidance notes `guidance/rules/*` and `guidance/work/*` (`9ffafd7f`); decision guidance; retro #2326 ("a terrible day"); rule gen-007 "Fix, don't refuse" (`6e3c5375`, later removed `93d0f988`) |

## Prose growth (lines of .md), a measure of the scar tissue

| tag | AGENTS.md | agents/ | skills/ | docs/ | guidance/ | README | files |
|---|---|---|---|---|---|---|---|
| v1.0.0 | 63 | 295 | 720 | 0 | 0 | 233 | 61 |
| v4.4.3 | 98 | 384 | 1,791 | 0 | 0 | 565 | 83 |
| v5.50.0 | 173 | 616 | 2,037 | 3,086 | 0 | 1,633 | 306 |
| v5.134.2 | 223 | 660 | 2,373 | 5,107 | 0 | 2,302 | 384 |
| v12.0.0 | 253 | 846 | 2,887 | 5,646 | 259 | 2,683 | 486 |
| v16.0.0 | 264 | 905 | 3,203 | 16,602 | 364 | 35 | 641 |
| v24.0.0 | 331 | 1,273 | 4,069 | 20,303 | 421 | 35 | 866 |
| origin/main | 9 | 407 | 6,364 | 21,262 | 6,030 | 35 | 1,394 |

(docs/ includes ~11k lines of retros; skills/ at main are generated from guidance/.)

## Documents by area, with when they appeared

### Vision / what SE is
- `v1.0.0:README.md` lines 1-8 — "A process plugin for AI agents ... project-neutral". Same intro through **v14** (in v12: `v12.0.0:README.md` lines 1-8; README is 2,683 lines of mixed reference).
- `v15.0.0:README.md#What it is` (and unchanged to `origin/main:README.md`) — "SE turns AI coding agents into a small engineering team ... Its process is written down as checked rules, so a weaker model follows it as a strong one does." The clearest vision statement.
- `ff012043:spec/principles.md` (251) — design principles 1..n (Mechanize first, Single point of truth, Locality, Modularity, Thin adapters, ...) each with "Checked by". Became the rule book (`v4.4.3:src/skills/work-model/references/rules.md`, then `origin/main:guidance/rules/`; old numbers mapped in `origin/main:guidance/rules/rule-ids.md#Old principle numbers`).
- `ff012043:README.md` — Go line intro (plugin + daemon + fleet).
- `origin/main:docs/method.md#Why` (from v5.134.2) — method stays in SE, projects do not pin it.

### Work model, roles, agents
- `v1.0.0:src/skills/work-model/SKILL.md` (394) → `v4.4.3` (572) → split into `origin/main:guidance/work/00-work-model.md` + subfolders (11-30). Sections: roles and flow, escalation ladder, integration branch, rules for all roles, freshness/scheduling, worktrees, tests, what the project provides.
- `origin/main:guidance/work/01-roles-and-flow.md`, `02-issues.md`, `03-escalation-ladder.md`, `04-rules-for-all-roles.md`, `05-friction-and-observation.md`, `06-tests.md`, `scheduling/04-atomic-issues-batched-boxes.md`, `delivery/01-integration-branch.md`, `delivery/02-release-kind.md`, `integrator/0{1..4}-*.md`, `worker/0{1..3}-*.md`, `retro/01-procedure.md`, `reviewer/01-procedure.md`.
- Agents: `src/agents/{se,integrator,worker}.md` from v1.0.0; `reviewer.md` from v5.11.0; `retro.md` from v12.0.0; `researcher.md` from v23.0.0. `agents/*.md` are generated copies. Big before 11-30 (e.g. `v24.0.0:agents/integrator.md`), slim after.
- Go line roles: `ff012043:src/plugin/agents/{worker,coordinator,reviewer,retro,overhaul}.md`; work model in `ff012043:spec/issues.md` (787; manifests, leaves vs parents, stuck work, Stop hook, the box, fan-out) and `spec/coordination.md`.
- Catch-up (SE's own procedure): `v1.0.0:src/skills/catch-up/SKILL.md` → `origin/main:guidance/se/catch-up/0{0,1,2}-*.md`.
- Decisions with the person: `v1.0.0:src/skills/decision/SKILL.md` + `references/decision-deck.md` → `origin/main:guidance/decision/00..10-*.md`, `docs/decision-deck.md` ("How decisions reach the person"), `docs/deck-state.md`, `templates/decision.md`, `templates/pugh.md`.

### Architecture and design
- `origin/main:docs/go-core.md` (945; from v5.27.4) — **the Go core design and plan**: naming, the core, "What comes back from the Go line", "What comes from quackitect v5", single writer enforced by the bus, component contract, start budget 1 s, discover cheaply/load late, GitHub in the cloud. kern's design document.
- `ff012043:spec/index.md` — core and module contract, I/O vs compute modules, wiring file, testing, migration, **"What v5 learned"**.
- `ff012043:spec/io.md` — I/O modules ("doors"): snapshot, rate limits, a door declares what it guards, fakes behave, one contract suite per fake.
- `origin/main:docs/components.md`, `docs/modules.md`, `docs/scripts-become-components.md` (v23), `docs/guidance.md` (guidance design; from v5.129.1), `docs/templates.md` (661; from v5.128.1), `docs/templating.md`, `docs/what-should-be-templates.md` (survey), `docs/doors/mcp.md`, `docs/doors/copilot.md` (from v5.76.1), `docs/copilot.md`.
- Rule book design rules: `origin/main:guidance/rules/des/des-001..020.md` (locality, modularity, thin adapters, one door per outside thing, KISS/YAGNI, functional core, ...), `gen/` (mechanize first, single point of truth, fail open for advice/closed for enforcement, blameless), `dec/`, `doc/`, `pub/`, `wrk/`, `tst/`, `p-go/`.
- Small guidance notes: `guidance/guidance-comes-first.md`, `discover-cheap-load-late.md`, `parse-dont-validate.md`, `enums-before-fields.md`, `generated-files-are-marked.md`, `readme-is-one-page.md`, `python-ad-hoc-go-system.md`.

### Requirements and systematic engineering
- `v18.0.0:drafts/skills/systematic/SKILL.md` + `references/requirements.md` (**"What quackitect learned"**: extend before writing, unverifiable fluent records, tolerances with no source, design restated as requirement), `references/clarify.md`, `references/process.md`, `references/cards/{use-cases,stakeholders,quality-scenarios,options,prior-art,spike,design-brief,working-a-problem}.md`. Present v5.73.2 (11-14) to v18.0.0; **removed at v19.0.0** ("drafts-folder-goes ... the idea lives in backlog issue").
- `origin/main:templates/requirement.md`, `templates/raid-entry.md`, `templates/raid-register.md`, `templates/pugh.md` — template remnants of the SE method.
- `origin/main:docs/harvest-2026-11.md#Systematic engineering, slides and writing` — what was taken from quack.

### Tests
- `origin/main:docs/tests.md` (432; from v15) — test door, **test budget**, CI minutes, landing without CI, one suite run per tree, selected runs, progress log, resuming the battery.
- `origin/main:guidance/work/06-tests.md`, `guidance/project/tests.md`, `guidance/rules/tst/tst-001..007.md` (fakes that behave, fast tests, measured performance no blind waits, every mechanical rule is a check), `guidance/pull-request/field-report/tests-spawn-no-processes.md`, `flake-at-base.md`.
- `ff012043:spec/io.md#Test on fakes, real only in contract tests`.

### Integration, landing, release, shipping
- `origin/main:guidance/work/delivery/01-integration-branch.md`, `02-release-kind.md`, `03-suite-at-a-moved-pin.md`, `guidance/work/integrator/03-release.md`, `agents/integrator.md`.
- `origin/main:docs/fleet.md` (463; from v15) — fleet check, work queue, dispatcher, retro due, overhaul due, stop hook, late push, review gate, godmode.
- `origin/main:docs/upgrading.md` (1,110) — per-major upgrade guide SE 6..24 (good log of what each major broke).
- `origin/main:templates/{landing,landing-report,release-trailer,delivery-notice,merge-message,field-report}.md`, `.github/pull_request_template.md`.
- `ff012043:spec/landing.yaml`, `spec/coordination.md#Merging into main`.

### Retros, overhauls, harvests
- `origin/main:docs/retro-2026-11-12-to-13.md` (2,287; from v5.23.2), `docs/retro-2026-11-13-to-24.md` (6,496; from v13.2.0), `docs/retro-2026-11-24-to-25.md` (2,527; from v19.0.0).
- `2e05f0be:docs/retro-2326.md` (12-03; deleted next day in `ac22a49f`) — the "terrible day" retro (landing time, 91-min battery).
- `origin/main:docs/harvest-2026-11.md` (from v5.67.3) — reading of quack v1..v5, ctrl, SE Go line: 510 ideas → adopt/adapt/drop with reasons.
- `origin/main:docs/obs-3-range-trial-2026-11.md` — trial of moving to obs 3.
- Go line: `ff012043:spec/retro.md` ("do SE's rules hold across what landed?"), `spec/overhaul.md` ("is the design still right?"), `spec/review.md`.
- Templates: `origin/main:templates/{retro,retro-doc,retro-deck,retro-judgment,retro-due,standing-questions,overhaul,overhaul-questions,overhaul-judgment}.md`.

### Cost, time and budgets
- `ff012043:spec/budgets.yaml`, `spec/stop.yaml`, `spec/models.yaml`.
- `origin/main:docs/go-core.md#The start budget: feedback within 1 s`, `docs/tests.md#Test budget`, `#CI minutes`, `docs/running.md` (metrics).
- Commits: `v21.0.0` "one-retro-trigger-logic ... keeps retros near 10% of the time"; `se-v4.0.0` "status-fast-again".

### Remote branches (not inventoried; uncertain value)
`origin/overhaul-to-go`, `origin/no-libse`, `origin/commit-speed`, `origin/rehearsal`, `origin/retros-live-on-github`, `origin/form-gate-under-copilot`, `origin/claims/part/landing`.

## Products SE worked on (one line each)
- `/home/user/obs` — Obsidian-notes-to-documents builder (1,303 commits, 11-05..11-30); `spec/manifest.md`, `docs/upgrading.md`.
- `/home/user/obs-html` — HTML adapter/style for obs (709 commits, 11-05..12-04); `docs/retro-until-2026-11-25.md`, `docs/maintaining.md`.
