# Modularization: what exists

Research input for the design discussion on modules (A: overlays that add skills, tools and
guardrails, combined per machine; B: code and text as modules with stable interfaces). It
collects what exists and designs nothing. Status as of 2026-12-06.

Markers: **[checked]** read in the code, doc or issue named, at the ref named; **[secondary]** a
claim of a doc, retro or issue that was not verified in code, or a vendor's documentation page;
**[unchecked]** general knowledge, not looked up.

Refs: SE = `/home/user/SE` at `origin/main` `42429140` (4 Dec); kern = `/home/user/mb-89/kern`
`main` `5a2c217` (4 Dec); quack = `/home/user/mb-89/quackitect` branches `origin/v1`..`origin/v5`.

## 1. SE today

### How the parts are tied in

One word for every part: **component** ("plugin", "part" and "module" name nothing else, person's
decision of 22 Nov; `docs/components.md` "A component") [checked]. A component is a separate Git
repository found by its name, pinned in the host's `se.toml` `[components]` and cloned into
`.se/modules/<name>`. No Git submodules, no vendoring [checked].

| Part | How SE ties it in | Pin | Required? |
|---|---|---|---|
| kern | `se.toml` `[components.kern] go = "components/go.mod"`: the pin is the `require kern/v4 v4.12.0` line; `go.mod` replaces kern by the clone in `.se/modules/kern`. SE's own Go components compile with kern into the `se` binary (`components/release.toml`, `se-v5.7.2`) | exact Go version | required |
| obs | `[components.obs] version = "^10.4.0"`; called as a CLI (`obs-document`, `obs-components`) by SE's Go `components/render/obs` | semver range | required |
| obs-html | `[components.obs-html] version = "^0.6.0"`; installed by obs (`obs-components install`) into `<se>/.se/obs-local` | semver range | required |
| obs-html-style-generic | not in SE's list; required by obs-html's own `se.toml` (`^1.0`), so it arrives through obs-html | semver range | required by obs-html |
| se-golib, se-pylib, se-templates | not referenced by SE (`se.toml` `[templates] repositories = []`; no line in `pyproject.toml` or `components/go.mod`) | — | — |

All [checked] in `se.toml`, `components/go.mod`, `components/release.toml`,
`docs/boot.md` "Required components".

- **The lock is never committed.** `se.lock` and `uv.lock` are ignored caches; every suite run
  re-resolves to the newest release each range admits (`sync --fresh`), and a verdict is keyed by
  the resolved versions (`docs/modules.md` "The lock") [checked in doc, not in code].
- **The tree is recursive, one version per name.** Each component's own `se.toml` `[components]`
  is resolved too; two incompatible pins fail `sync` (`docs/modules.md` "The tree") [checked in doc].
- **Finding.** By name under the owners of the checkout's remotes, `origin` first. The design says
  the mark is a `component.toml` in the release (`docs/components.md` "The mark"), but the code still
  reads the GitHub topic `component` (`scripts/se_modules.py:38`, `:786`), and kern, obs and obs-html
  carry no `component.toml` (local clones and `gh api .../contents/component.toml` 404); only
  obs-html-style-generic has one [checked]. Design and code disagree.
- **No SE pin in projects.** A project may not pin SE; SE works on every project at the SE that
  runs (`docs/method.md` "The pin", SE#1767, closed 23 Nov) [checked]. Reason: "obs doesn't argue
  about the way an agent works over it"; with pins, every SE change needed a pin move in every
  project, and projects "drifted on old majors" (SE#1767) [checked].
- **Release proof across repositories.** A component's release runs its consumers' suites first
  (`se_modules.py candidate`, `docs/modules.md` "Candidates before the tag"); kern's release job
  runs SE's suite against the candidate (kern `docs/release.md`) [checked in docs].

### What a component can add to SE

| Kind | Mechanism | State |
|---|---|---|
| Guidance (rules, procedures) | `guidance/` tree of each module in `se.toml` order, then the project's; "modules come first", a project note may `overrides:` a module note, never the reverse (`docs/guidance.md` "Resolution", `scripts/se_guidance.py` docstring) | built [checked]; no component ships a `guidance/` tree (kern, obs, obs-html checked) [checked] |
| Skills | Every guidance note is also a skill; `se_plugin.py build` writes SE's notes into `skills/` (179 skill folders today) | SE's own only [checked]. A component's skills are not installed anywhere: open SE#2386 `component-skills-installed` (3 Dec) proposes `~/.se/component-skills/` as a separate plugin, filled at each start [checked] |
| Outside skills per role | `se.toml` `[roles.<role>] skills = ["<plugin>@<marketplace>:<skill>"]`, preloaded into the agent | all empty [checked] |
| Templates | name resolves project `templates/` → template repositories in `[templates] repositories` order → SE's; a `<name>.overlay.md` may add or tighten, never loosen (`docs/templates.md` "Template repositories", `components/template/overlays.go`) | built [checked]; no template repository in use |
| Tools (MCP), commands | kern components declared in `component.toml` and switched on in `wiring.toml`; kern's MCP door serves their commands as tools | built for SE's own 37 component folders [checked] |
| Guardrails | kern I/O modules declare forbid lists; hooks door; SE's hooks in the plugin manifest; commit checks in `se.toml` `[commit_checks]` | SE-wide, not per component |
| Runtimes | `[runtimes]` per component, union over the tree, got through RUNME | doc [checked in doc] |

### How the combined set is built on a machine

1. **RUNME** installs git, curl, Claude Code, uv and the `se` binary from `se.toml` `[runme]`, then
   `claude plugin install se --marketplace <clone>` (the clone is the marketplace) (`docs/install.md`) [checked in doc].
   Cloud: the environment's setup script clones SE into `~/.claude/skills/se` (loads as `se@skills-dir`) [checked in doc].
2. **SessionStart hook** (`.claude-plugin/plugin.json` → `scripts/bootstrap.sh --hook`) → `se_bootstrap.py`:
   update SE itself to its newest release, across majors (from 24.0.0); place the component tree at
   its lock; fetch or build `se` into `~/.se/bin`; start one kern core per checkout; obs installs
   obs-html (`docs/boot.md`, `docs/install.md` "Cloud sessions") [checked in doc].
3. **Per query**: guidance and templates resolve over module trees then the project at the time they
   are asked (`se_guidance.py collect`, Go `template` component) [checked].
4. **Copilot** reads the same `agents/` and `skills/` through a second generated manifest,
   `.github/plugin/plugin.json`, with its own hooks (`.github/hooks/se.json`) and MCP entry (`.github/mcp.json`) [checked].

### What a user can override locally

- `~/.se/local.toml` (read, never written): `[paths] <name> = <dir>` uses a local checkout of a
  component as is, and `[paths] se` holds SE at its version; `[urls]` prefix rewrites for mirrors;
  `[hooks] core = "off"`; `public_identity` (`docs/running.md` "Machine-local") [checked].
- Environment switches: `SE_HOOK_CORE`, `SE_KERN`, `SE_TEMPLATES_GATE`, `OBS_LOCAL_FOLDER`,
  `SE_DEFAULT_AGENT`, ... One table, `scripts/switches/*.toml`, lists 28 switches and the layers each
  reader consults: environment, `~/.se/local.toml`, `se.toml`, `wiring.toml`, `.se/wiring.toml`,
  public-check-local (`scripts/se_switches.py`) [checked].
- `.se/wiring.toml`, the untracked "ad hoc overlay": adds instances (an ad hoc component) on top of
  `wiring.toml`. It cannot switch a tracked instance off: `Merge` only appends, and a duplicate is
  refused (kern `index/wiring.go:96`, `cli/cli.go:393`). Worse, any overlay in a project without
  its own `wiring.toml` makes the core serve the project's wiring, so all SE tools leave the door.
  Open since 22 Nov: SE#1552 `overlay-switches-instances-off` [checked].
- A project's `guidance/` may override module notes; a project's `templates/` shadow SE's [checked].
- What a user cannot do: hold a different SE per project (no pin), add skills from a component
  (SE#2386), or turn off one SE tool per project (SE#1552) [checked].

### What went wrong

- **SE version drift in sessions.** Cloud snapshots booted old SE: "8 of 11 workers ran SE 13.2.0"
  while landings needed v21-v23 (kern retro `docs/retro-2026-11-24-to-29.md`, finding 4/8); a
  snapshot "ten majors behind" (`docs/install.md` "Cloud sessions"); "sessions ran an installed SE
  5.134.2 older than the checkout's 12.x" (SE `docs/retro-2026-11-13-to-24.md` "Has the process gone stale?") [checked].
- **Churn of majors.** SE: 364 `vX.Y.Z` tags, 24 majors 5-29 Nov (`git tag`); kern: 4 majors in 8
  days (v1.0.0 22 Nov to v4.0.0 29 Nov, a v5 planned). `docs/upgrading.md` reached 1,110 lines and carries obs's and obs-html's sections too,
  needing a long-file exemption (SE#2265, open) [checked].
- **Pin moves across repositories.** A kern bump also needed the template's battery pin moved,
  found only by the complete suite (#1066); `se.lock` held obs 10.0.0 while obs-html 0.5.0 needed
  10.3.2, 12 CI failures (#1773); workers set `**Component kinds:**` by hand three times (SE#2228,
  kern retro #97 finding 5); SE stayed on `kern v3.0.0+incompatible` while kern was at v4 (kern retro #97) [checked].
- **Machine-shared state.** Two SEs sharing one obs machine folder reinstalled each other's
  obs-html, 30-119 s per start (`docs/boot.md`, SE#1991) [checked]; obs-html install failed on a
  GitHub 403 and passed on rerun (SE#2000) [checked].
- **Too many processes.** Each component runs as its own MCP server with uv Python, "about 12 per
  session and 50 per machine"; a hook hung 18 min (SE#2355 `one-kern-for-components`, open) [checked].
- **SE leaking into foreign projects.** SE's git hook refused a push in a non-SE project with a
  remedy that cannot work there; an agent committed an obs source folder to a project without obs
  and replaced the project's review skill with its own (SE#2401, #2402, #2418 findings 17-18, open) [checked].
- **Interfaces kept by hand drift.** "Hand-maintained interface inventories duplicate the template
  catalog" (`docs/retro-2026-11-24-to-25.md`); outputs no code reads (SE#2029) [checked].
- **Design ahead of code.** `docs/components.md` lists six packages; the `component.toml` mark and
  kern's `components` verb have not landed (see Finding, above) [checked].
- **Fan-out at the end.** The stop on 30 Nov left work across 7 repositories, stale branches in SE,
  obs, obs-html and se-pylib, and a Python-to-Go port that "doubles the code until it ends" (SE#2434, 6 Dec) [checked].

## 2. kern

kern is the Go core: an index of names, an embedded NATS bus and a host process; "each component
reads and writes names, so the core can check a whole wiring before anything runs and refuse a
second writer" (README) [checked]. Design doc: SE `docs/go-core.md`.

**How it modularizes code.**
- A component declares itself in one `component.toml`: `name`, `contract`, `io`, `help`, typed
  `[inputs]`, `[outputs]`, `[config]`, `[commands]`, `[requests]`; types are named JSON shapes
  (SE `docs/go-core.md` "The component contract") [checked in doc].
- `wiring.toml` binds ports to names (`[instances]`, `[wires]`, `enabled = false`). The catalog
  check runs at start, before any process, within 20 ms for 200 instances, and refuses a missing
  `help`, an unbound input, a second writer (the bus's per-instance NATS permissions enforce it) [checked in doc].
- Only an I/O module reaches the outside; each declares a **forbid list** (calls, imports, commands,
  hosts) that other components may not use, scanned before commit (`docs/tests.md` "Forbid lists") [checked].
- Boundary rule: kern holds "what every application needs, and nothing that names an application"
  (`AGENTS.md` "What belongs in kern") [checked].

**How interfaces are declared and checked.**
- **Expectations** (`expect.toml` per component): a reader states the least it relies on of each
  name it reads or request it sends, matched by type, with `exact` paths; a writer `[[claim]]`s
  names. Expectations pool by name, never by component pair (Pact without named pairs). The
  completeness check over a wiring fails on `unclaimed`, `claimed twice`, `unmet`; `CheckShared`
  also refuses a wire with no pooled expectation (`unpooled`) (`docs/tests.md` "Expectations") [checked].
- **Hot tests**: an I/O module meets the pool against the real service and records the answers;
  readers' fakes answer from the recordings; a recording older than 30 days is stale, one that no
  longer fits is `misfit` [checked].
- **Pending expectations**: a reader's new expectation is "an input to its reader, never an order
  to its claimer"; it blocks only the reader's landing until the claimer meets it; no flag is
  stored, "new" is computed against `KERN_EXPECT_BASE`; `tools/expect pending` lists them per
  claimer (`docs/tests.md` "Pending expectations") [checked]. SE's work model applies it to
  planning: the provider's issue is filed first and blocks the reader's; an `Expectation:` item
  found mid-work is counted as a planning miss (`guidance/work/scheduling/...expectations-between-modules`) [checked].
- **Contract suite**: one `cases.json` run against the Go fake, the Python fake and the real core [checked].

**What happens when an interface changes.** `tools/release api` compares every exported Go name
and signature with the last release and refuses a removal or change unless the release is major,
and refuses removing a name not first marked `Deprecated:`; `release guard` refuses a changed
binary without a version raise; from v2 the module path carries the major (`kern/v4`), at most
the current API and one facade; consumers' suites run before the tag (`docs/release.md`) [checked].
SE has the same for its script surface (`docs/api-surface.toml`, `scripts/api_surface.py`) [checked].
No "stability levels" (experimental/stable tiers) exist in kern or SE: searched kern docs and SE
docs/guidance, none found [checked]. Stability is semver majors plus deprecate-then-remove.

**What worked** (kern retro #97, `docs/retro-2026-11-24-to-29.md`) [checked]:
- "Expectations and the pool: the new reader needed no fake of GitHub ... met it on the first run".
- "The fakes with contract suites ... new verbs took one case each and every divergence was one failing subtest."
- The major rename "was mechanical and fully proven by `go build`, the suite and the template's tests in one pass".

**What was heavy** [checked unless marked]:
- Four majors in 8 days (v1 to v4, 22-29 Nov), the last an import rewrite in kern, its template and every consumer; SE lagged on `v3+incompatible`.
- Write verbs could not be hot-tested; claiming them needed a separate decision (retro #97 on #77, #79).
- Each SE reader must keep its own expectation file and SE its own `CheckShared`, across two repositories ("SE: pool-se-shared-names", retro #97).
- The architecture is not running as designed: one Python MCP server per component instead of one kern (SE#2355).
- Two implementations of finding components (kern's Go, obs's Python) held to one note (`docs/components.md` "The one owner") [checked in doc].

## 3. quack

- **v1: overlays already existed.** "Override, don't fork": engine resources resolve
  most-specific-first, workspace `overlay/` → the vehicle's committed overlay → the vendored
  engine; "Drop a file at the same relative path to override it"; `quack resolve <path>` names the
  winning layer (`origin/v1:product/quackitect/project_types/default/guides/vehicles-and-overlays.md`) [checked].
  Vehicles vendor the engine under `tools/vendor/`, white-label it and can nest [checked].
  Modules (i23) arrived late: dotted ids, one ledger, imported modules read-only with provenance,
  import/update as a dry-run manifest, a "module overlay: local changes over imported payload"
  (`spec/models/model-module-architecture.md`, `spec/iterations/i0023_modules/M4-decision.md`) [checked].
  Rigor ladder vibe/lean/systematic: "A floor; guides cascade up the ladder" (`method/rigor/README.md`) [checked].
- **v2: modules by default.** "Multiple modules are the standard state"; weakly linked, declared
  dependency direction, cross-module references only through a declared seam; "The module INTERFACE
  is the urgent design object": a module contributes artifact types + schemas, guidance slices,
  check lanes, render views; "the module travels, the content never does"; dependencies frozen
  during an iteration, pulled at start and pushed at ship (`se-v2-design.md` Pillar 4-6, §1c) [checked].
  v2 lasted four days and died of "enforcement without guidance" (content map) [secondary].
- **v3: one format, per-host shims.** Asked "can one config format serve everything?": yes for
  declarative parts (instructions, rules, agents, skills, the MCP entry, which Copilot in VS Code
  reads from `.claude/` by default); no for hooks (VS Code's Claude hooks are preview, cannot be
  committed, ignore matchers, map 8 of ~31 events, fire twice when declared in both places).
  "ONE FORMAT FOR WHAT IS DECLARATIVE. PER-HOST SHIMS FOR WHAT EXECUTES." (`origin/v3:spec/harness-portability.md` Part 9) [checked; host facts as of Aug 2026, secondary today].
- **v4: core and satellites, then red team.** One interface per part, star not mesh; the red
  team: "the mesh is hypothetical", "a registry is a new failure mode", "the discipline is a check,
  not a topology"; only the in-harness tool registration survived (`origin/v4:spec/design_input/one-core-many-satellites.md`) [checked].
  Level zero moved into a Claude Code plugin API marked early access, risk accepted:
  "Two doors to one set of tools is the drift this project has already paid for twice" (`level-zero-is-a-module.md`) [checked].
- **v5: every part is a module.** Dumb core; only `io` modules reach out, each with its fake;
  gave up one-line outside access; "A fake cost code a person kept in step"
  (`origin/v5:spec/rationales/every-part-is-a-module.md`) [checked]. v5 also white-labelled its
  plugin (`spec/config/brand/plugin.json`) [checked]. It ended with no quality gain at 11-16x cost (bench) [secondary].

## 4. The other repositories

| Repo | What it gives SE | Interface |
|---|---|---|
| obs (v10.6.3) | builds SE's documentation, decks, Timeline, retro and research reports from Markdown | CLI `obs-document` / `obs-components`, called by SE's Go `components/render/obs`; its own component finder in Python, installs into a machine folder (`spec/design_input/components.md`) [checked] |
| obs-html (v0.7.0) | obs's HTML adapter | `adapter.json` (`contractVersion: 1`, `capabilities`), the command `obs-html`; requires its default style [checked] |
| obs-html-style-generic (v1.0.0) | default look of obs-html | `style.css` at the root and `component.toml` (`name`, `help`); the only repository with the designed mark [checked] |
| se-pylib (v0.2.0) | shared Python for projects SE serves; holds `se_script.py` | uv dependency pinned to a tag; not used by SE yet [checked] |
| se-golib (v0.1.0) | shared Go library | `go.mod` require; a stub [checked] |
| se-templates (v0.1.0) | language-neutral templates | a template repository in `[templates] repositories`; holds only a README [checked] |

All three libraries started 29 Nov from `se new repo` and have no topic `component`; each carries
an `se.toml` with no SE pin (`se-pylib/se.toml`) [checked]. The obs family has the topic
`component` [checked via `gh api`].

## 5. Outside prior art

**Claude Code plugins** (code.claude.com `plugins-reference`, `plugins/install`, fetched 6 Dec) [secondary]:
- A plugin bundles skills, commands, agents, hooks, MCP servers, LSP servers, output styles,
  workflows, monitors, themes, `bin/` executables on PATH, and `userConfig` prompts. Manifest
  `.claude-plugin/plugin.json` is optional; `dependencies` on other plugins and `engines` ranges exist.
- Combining: every component is namespaced `plugin:name`; hooks and MCP/LSP servers merge.
  A `CLAUDE.md` in a plugin is not loaded; instructions must be skills.
- Scopes: user (`~/.claude/settings.json`), project (`.claude/settings.json`, committed; each
  collaborator still installs), local (`.claude/settings.local.json`), managed (org, cannot be
  turned off). Precedence for one plugin: local > project > user; managed wins.
- Marketplaces: `marketplace.json` in a repo, `#ref` pins a tag; auto-update off for third-party
  marketplaces. Marketplace plugins do not load in cloud sessions (SE `docs/install.md`) [checked in SE doc].

**GitHub Copilot** (docs.github.com cheat sheet and "About plugins", fetched 6 Dec) [secondary]:
- Instructions: `.github/copilot-instructions.md`, `.github/instructions/*.instructions.md`
  (path-specific), `AGENTS.md`, personal and org settings.
- Custom agents: `.github/agents/`, user `~/.copilot/agents`, org/enterprise `.github-private`;
  user overrides repo overrides org (search summary).
- Agent skills: `.github/skills`, `.claude/skills`, `.agents/skills`; personal `~/.copilot/skills`,
  `~/.agents/skills`; org-level "coming soon".
- Hooks: `.github/hooks/*.json` (preview in VS Code). Prompt files: `.github/prompts/` (IDEs only).
- Plugins: bundle agents, skills, hooks, MCP and LSP configs; marketplaces (`marketplace.json`,
  `name@marketplace`); repository defaults in `.github/copilot/settings.json` `enabledPlugins`;
  enterprise policy can require or block. "Agent Plugins 1.0" puts skills and MCP servers in
  standard locations for compatible clients; other parts are client-specific.
- Copilot Extensions as GitHub Apps were disabled on 10 Nov 2025 in favour of MCP servers
  (github.blog changelog 2025-09-24) [secondary].

**Overlays elsewhere** [unchecked]:
- Nix overlays: functions `final: prev: {...}` composed in order; a later overlay sees and can replace earlier packages.
- VS Code extensions: contribution points declared in `package.json`, activation events, one namespace per extension, settings user > workspace > folder.
- XDG: `$XDG_CONFIG_HOME` then `$XDG_CONFIG_DIRS`, first found wins per file.
- git config: system < global < local < worktree < command line; last value wins, multi-valued keys accumulate.

**Can one module format serve both harnesses?** Partly. SE already ships one `agents/` and one
`skills/` read by both, with two generated manifests and per-host hooks [checked]. quack v3 drew
the line at "declarative shared, executable per host" [checked]. Today both harnesses read
`SKILL.md` folders, `.claude/skills`, and MCP configs, and both have plugin manifests and
marketplaces, but hooks, settings and agent fields differ [secondary].

## 6. The person's added points

### 6.1 Discovery through remotes

- **The idea** (SE#1589, 22 Nov, verbatim): "the same way OBS pulls everything that's ... adjacent to
  it. It pulls everything from the current remotes. The same way it would work with Kern." and
  "tag it with optional or needed ... SE would fail loudly if it is cloned from somewhere where Kern
  isn't found." Design: `docs/components.md` "Finding a component" [checked].
- **The code**: `scripts/se_modules.py` `Finder` (`:881`) [checked]:
  1. `se_home.remotes(root)`: `origin` first, then the other remotes; each remote's address is
     parsed into host and owner (a local path offers nothing); each owner read once.
  2. `host_listing` → `github_listing` (`:781`): GitHub search `topic:component user:<owner>`, once
     per owner and run, with `GH_TOKEN`/`GITHUB_TOKEN` if set, retried on 403/429. Any host but
     github.com, or `SE_COMPONENT_LISTING=off`, has no listing: the repository beside the remote is
     read directly, its mark unchecked.
  3. The repository `<name>` beside the remote (`se_home.beside`), after `[urls]` rewrites from
     `~/.se/local.toml`.
  4. `remote_tags` (`:864`): `git ls-remote --tags`, only `v<semver>` tags.
  5. The first owner, in remote order, with a release the pin admits wins; within it the highest admitted release.
- **So**: an SE cloned from an organization's remote finds components under that organization; `git
  remote add` of another owner adds a second source; a same-named fork under an earlier remote
  stands in for the original. Nothing committed names an address (`url` keys are refused) [checked in doc and code].
- **Browsing what the user may install**: SE has no command for it. `components list` (every
  component every owner offers) is designed as kern's verb and not built (`docs/components.md`
  "The packages", package 1). obs has its own `obs-components` listing for its adapters and styles
  (obs `spec/design_input/components.md`). The start greeting can name a project's offered and
  newer components only through a project's own listing command (`docs/start.md`) [checked].
- **What broke** [checked]:
  - Relative addresses (`../obs.git`) read as filesystem paths on a clean sync (SE#1525), which led to finding by name.
  - obs rewrote its history; all 59 tags moved, and every existing clone failed `fetch` ("would clobber existing tag"), fresh clones passed (SE#810).
  - GitHub answered 403 to the listing in CI; obs-html reported "no repository offers this component", passed on rerun (SE#2000). The search API needs a login and is rate limited.
  - Only github.com can be listed; Enterprise Server is open work (obs#907, listed in SE#2434).
  - Two finders exist (SE's Python, obs's Python), kern's Go one is designed only; the mark moved from topic to `component.toml` on paper but not in code (section 1).
  - Cross-repository reads fail in cloud sessions: kern's workers could not read SE's issues, as adding SE to the session was refused (kern retro #97, "Cross-repository issues unreadable") [checked].

### 6.2 Nested dependencies, update and downgrade

- **Declared**: per host in `se.toml` `[components.<name>]`, one of `ref` (full SHA), `version`
  (range: `^1.4`, `~1.4.2`, `1.4`, `1.4.2`, `>=1.2,<2`) or `go` (the `require` line of a `go.mod`);
  `optional = true`; `path` for a subfolder. Runtimes in `[runtimes]` (`docs/modules.md`) [checked].
- **Nested**: each placed component's own `se.toml` is resolved; one version per name, the newest
  all pins admit, else `sync` fails naming both paths and pins; a cycle back to a host is checked,
  not resolved (`docs/modules.md` "The tree", `se_modules.py` `Tree`) [checked in doc].
- **Locks**: `se.lock` records the chosen version and commit, but is a local cache, never committed;
  `sync --fresh` (every suite run, CI) takes the newest each range admits; `--unlock NAME` for the
  start's update; `lock NAME VERSION COMMIT` sets one entry after a trial start (`se_modules.py:1694-1736`) [checked].
  A moved tag that points elsewhere than the lock is refused, naming `update` [checked in doc].
- **Update**: `se update` / `/se:update` moves SE to its newest release across majors, then the
  pins, then follows the upgrade guide sections in between; each move is tried in a temporary
  worktree first and switched only if it starts; a failed move "stays at the version in use"
  (`docs/boot.md` "The update", `docs/start.md` "Start and refresh") [checked in doc].
  `breaking` lists releases beyond a pin and never moves them [checked].
- **Downgrade**: no command for it [checked: no "downgrade" in docs, guidance or the scripts].
  What exists: a `ref` pin can be moved back with `update <name> --to <ref>`, which prints the
  commits "dropped, if the pin moves back"; a range cannot (`--to` refused; narrow the range by
  hand); a `go` pin by editing `go.mod`; SE itself only by `[paths] se` in `~/.se/local.toml`
  (stays where it is) or a manual checkout; a failed plugin trial puts Claude Code's record of the
  plugin back to the old install (`docs/start.md`) [checked in doc]. Because locks are not
  committed and every suite run takes the newest, an old combination cannot be reproduced from the
  repository alone; the verdict records the versions it ran with (`scripts/verdicts.py`) [checked in doc].

### 6.3 Registration and plug-in points

A part registers by a declaration file or by its place in a folder; there is no single registry.

| Plug-in point | How a part registers | Conflict / precedence |
|---|---|---|
| kern component (ports, config, commands) | `component.toml` or Go `index.*` declarations; switched on by an instance in `wiring.toml` | catalog check at start refuses a second writer, an unbound input, a port and verb of one name (kern 3), a duplicate instance; overlay cannot shadow [checked] |
| MCP tools | a command declared `read-only` or `writes` with an `mcp` line; a served output | tool name clash refused by `mcp.Tools`; tool list measured against a budget [checked] |
| Hook guards | a component declares `index.Guards`; `wiring.toml` `[hooks]` maps host events to commands (SE: `Stop`, `SubagentStop`); the hooks door fronts the files guard | one parse, first segment that breaks a rule refuses; `hooks switch --off` [checked] |
| Host hooks | SE's plugin manifests (Claude) and `.github/hooks/se.json` (Copilot), generated by `se_plugin.py build` | SE-wide only; a component cannot add one [checked] |
| Guidance / skills | a note in `guidance/**` with `name`, `description`, `tags`, `overrides` | names unique across all trees (duplicate refused); depth then tag count then modules-before-project; project may override module, not the reverse; orphan refused; resolutions pinned in `tests/guidance-pins.yaml` [checked] |
| Outside skills | `se.toml` `[roles.<role>] skills` | preloaded into the agent; missing ones named at start [checked] |
| Templates | a file in `templates/` of the project, a template repository, or SE | project → template repos in order → SE; no fallback to another repo's same name; overlays only add or tighten [checked] |
| Tests | each repository's `se.toml` `[tests]`, `[tests.beside.*]`, `[tests.checks.*]`, `[tests.live.*]`; `[commit_checks]` run by SE's commit hook | per repository; kern's checks run inside kern's checkout [checked] |
| Guardrails (doors) | an I/O module's forbid list | another component using an entry is refused before commit [checked] |
| Switches | a file per module in `scripts/switches/` ("a later module adds a file of its own") | names unique across files; layer order per switch [checked] |
| Runtimes | `[runtimes]` per component | union, intersecting ranges must meet [checked in doc] |

A component outside SE today plugs into none of SE's agent-facing points except templates and
guidance, and none uses those (section 1). Copilot and Claude see SE's 179 skills as one plugin's.

### 6.4 kern and MCP

- `<app> mcp --root <checkout>` is one stdio MCP server per application binary (SE's is `se mcp`,
  launched by `scripts/se_mcp.sh`). It builds its tool list from the catalog without the core
  (`host.Catalog`: compiled-in components, `wiring.toml` with its overlay, declared
  `component.toml`s), then starts or attaches to the core and holds a session lease (kern `docs/mcp.md`) [checked].
- **How several modules' tools combine**: one tool per switched-on instance with read-only
  commands (`<instance>`, with a `command` argument), one `<instance>_write` per instance with
  writing commands, one tool per served output, plus `status` and `greeting`. So tools group by
  instance, not by command; a write goes through the instance's request port to its I/O verb, never
  straight out. Name clashes between instances, served outputs and the door's own tools are refused.
  Answers are paged at 45,000 bytes; `mcp --tools` and `mcp.Measure` hold the list to a budget [checked].
- **SE's door today** serves 10 tools: `github_write`, `greeting`, `guidance`, `integration`,
  `overhaul`, `queue`, `status`, `templates`, `templates_write`, `work_queue`
  (`components/cmd/se/testdata/tools.json`) [checked]. It is declared for Copilot
  (`.github/mcp.json`, `.github/plugin/plugin.json`) but off in the Claude Code manifest:
  `se.toml` `[plugin] claude_mcp = false`, "Off on this branch until the owner answers" [checked].
- **Cost**: SE's Python command groups each run as a placed process, "about 12 per session and 50
  per machine" (SE#2355, #2419 finding 26: "One kern core per session") [checked].
- quack v4/v5 had the same door problem: the MCP server spawned before SessionStart raced its build
  ("six cloud sessions died there"), which motivated in-harness tool registration (`level-zero-is-a-module.md`) [checked].

### 6.5 In-code components and the slow tests

- **What kern gives**: a component folder with its declaration, `expect.toml`, fakes from the
  pooled expectations, and a forbid list. A change inside a component is tested by its own tests and
  by the claimers' `Meet`; readers' tests use fakes, not the other component (kern `docs/tests.md`) [checked].
- **What SE has**: 37 folders under `components/` (Go, about 100k lines with tests), 10 with an
  `expect.toml`, `CheckShared` over SE's wiring in `components/cmd/se/shared_test.go` [checked].
  But most of SE's behaviour sits in 91 Python scripts (42,707 lines; `work_tickets.py` alone
  12,294 lines with "nine jobs", `se.toml` `[long_files]`), "placed" as components by wrapping
  their argparse groups (`docs/start.md` "Commands as components") [checked]. The wrapper gives a
  command surface, not a boundary: scripts import each other (`sibling("<name>")`), and their tests
  are 159 files, 53,075 lines [checked].
- **The link to slow tests**: test selection follows the Python import graph and Go package deps
  (`scripts/impact_selection.py`, `docs/tests.md` "Selected runs"). Measured there, a one-file change
  to `scripts/verdicts.py` selects 84 of 124 test files and 16 Go packages; `components/checks/hygiene.go`
  80 files; `templates/work.md` 20 files and 15 packages [checked in doc]. Any change to
  `conftest.py`, `se.toml` `[tests]` or `pyproject.toml` selects everything. With no contract between
  scripts, the graph is the only boundary, and it is wide. Results: the 91-minute battery and "a
  terrible day" (retro #2326), agents running the full battery against orders (#2419 finding 23) [checked].
- **What the person asked for**: "Contracts limit what gets tested ... A module whose own code and
  contract are unchanged is not tested again ... no contract change, no retest across that boundary"
  (SE#2426, overhaul #2423 finding 2, open) [checked]. The port of Python to Go was the planned
  route to components and doubled the code while it ran (SE#2434) [checked].
- **What an agent lacked**: a component with one owner folder, a declared interface it may not
  change alone, and its own suite. The work model has the rule for between-module expectations
  (planned, gated, counted) but SE's Python has no modules to apply it to [checked; the reading is mine].

## Mechanisms compared

| | What a module can add | How layers combine | Scopes | Interface checks |
|---|---|---|---|---|
| Old SE | guidance notes (= skills), templates + overlays, kern components (tools, commands), runtimes; component skills not installed (SE#2386) | guidance: modules first, project may `overrides:`; templates: project → template repos → SE, overlays only tighten; wiring overlay only adds | machine (`~/.se/local.toml`, env, `~/.se/bin`), project (`se.toml`, `guidance/`, `templates/`, `.se/wiring.toml`); no per-project SE version | catalog check at start; guidance orphan check and pinned resolutions; API-surface diff; consumers' suites before a tag |
| kern | components: ports, commands (MCP tools), I/O doors with forbid lists | `wiring.toml` + `.se/wiring.toml` append; duplicate refused | checkout | `component.toml` schema, single writer on the bus, pooled expectations, pending expectations, hot-test recordings, `release api` |
| quack | v1: method resources, modules (dotted ids); v2: types, schemas, guidance slices, check lanes, views | v1: file at the same path wins, workspace > vehicle > engine, `quack resolve` names the winner | workspace, vehicle, engine | dry-run import manifest with provenance; declared seams |
| Claude Code plugins | skills, agents, commands, hooks, MCP, LSP, styles, bin, userConfig | namespaced per plugin; hooks and servers merge | managed > local > project > user | `claude plugin validate`; `dependencies`, `engines` |
| Copilot | instructions, agents, skills, hooks, MCP, plugins | user agent > repo > org; policy wins | personal, repo, org/enterprise | none for content |

## Lessons

1. **Overlays were tried and dropped once.** quack v1 had file-level override with a resolver
   naming the winner; SE rebuilt the idea piecemeal (guidance overrides, template overlays, wiring
   overlay, `local.toml`, 28 switches over 6 layers) with different rules per kind.
2. **Monotonic overlays are easy to check.** Template overlays may only add or tighten; guidance
   overrides must be more specific. The wiring overlay could not switch anything off (SE#1552).
3. **Pinning the method per project failed; one floating SE per machine failed too.** Pins made
   every change a fan-out of pin moves (SE#1767); without pins, stale snapshots ran old SE in most
   sessions (kern retro #97). Neither gave "each user changes theirs without touching anyone else's".
4. **Cross-repository changes are the main cost.** Pin moves, component kinds by hand, majors in
   kern and SE weekly, upgrade guides for others' components, leftovers in 7 repositories (SE#2434).
5. **kern's interface tools worked where used.** Pooled, type-matched expectations and contract
   suites made new verbs one case each. The cost is the number of majors and two repos to keep in step.
6. **Design ran ahead of code.** The component mark, the `components` verb, module guidance and
   component skills are designed or built but carry no content in any component.
7. **Process count matters.** One process per component (SE#2355) and 12 per session were heavy;
   quack v4's red team already warned that a registry is a new failure mode.
8. **Keep SE out of what it does not own.** Hooks and conventions leaked into foreign projects
   (SE#2401, #2402, #2418): scope must follow a marker, not the machine.
9. **Discovery by remotes is elegant and fragile.** It needs no registry, but it rides on
   GitHub's search API (login, rate limits, github.com only) and on tags never moving (SE#2000, #810).
10. **No downgrade path, no committed lock.** Always-newest keeps everyone current, but an old
    combination cannot be rebuilt from the repository, and going back is a hand edit.
11. **A wrapper is not a component.** SE wrapped its scripts' commands as kern components, but the
    import graph stayed the boundary, so one-file changes select most of the suite (docs/tests.md).
12. **Share what is declarative, adapt what executes.** quack v3 and SE agree: skills, agents and MCP
   entries can be one format; hooks need a shim per harness.
