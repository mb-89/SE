---
id: MOD1
title: Modules bring everything
group: MOD1
kind: audit
serves: [DEC-U88]
in: []
where: [ch7/i2/packages/MOD1.md, se/internal/module/testdata/echo/]
estimate_min: 75
---
# MOD1 Modules bring everything

Outcome: an agent adds a new module to SE by writing one folder, and SE takes it in from that folder alone,
with no change to the hub, the core or any shared file.

Bottom line: the search finds 14 places that break DEC-U88, grouped into 11 move cards (MOD1.1 to MOD1.11).
One new file per module, `module.yaml`, takes every part the shared files hold today. A resolver replaces
`wiring.yaml`: each module declares the standard names it reads, writes, answers and calls, and the hub binds them
from a table at start. The table also removes HUB1.6's 50 ms lookup per name. The test module `echo` (MOD1.12)
is the acceptance test of the whole group.

## For the person

1. **The list.** 14 places break the rule; each has one move card (section "The places"). You bless the list. The
   largest move is the command line: `se` imports each module's Go package today (MOD1.8, 240 min).
2. **No wiring file.** Each module names the standard names it reads, writes, answers and calls in its own
   `module.yaml`. The hub builds the binding table at start from these declarations. Rejected: local port names
   plus a default name per port. That gives two names per port, and no module needs to attach elsewhere today.
3. **Fast registration.** The hub decides who answers each name from the table, before any module starts. A
   module's endpoint is checked by one map lookup. HUB1.6's `$SRV.INFO` gather (up to 50 ms per name) goes.
4. **`se.yaml` changes little.** Its `components:` list (ST1.6) already names the modules a project takes in. It
   becomes the only list: the hub routes a workspace only to the modules its `se.yaml` names. No new section.
5. **Where it does not work.** A project cannot choose between two modules that write one name, except by taking
   in only one. Two copies of one module under different names are not possible. Both have no case today.
6. **Core and modules.** I propose the core is: the hub, the doors, the registry, the command line, the agent
   binding, the settings resolver and the installer. Everything else is a module, Log and Items included. A core
   call to a missing module gets "no module answers <name>" and goes on. Please confirm or move parts.

## Decisions

| ID | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | One file per module, `module.yaml` (format `module/1`), in the module's folder. It holds the manifest of today (commands, parameters, guards, help) and adds names, owned paths, formats, rules, hooks and the contract fragment's file name. | One place to read a module. The manifest format (MF1.1) is the start, so the loader and its refusals stay. | One file per part (`ports.yaml`, `rules.yaml`, ...) in the module folder: five files to find again, against the person's "not 5 places". |
| D2 | A module declares standard names, not local ports: `reads`, `writes`, `answers`, `calls`. | Today every port in `wiring.yaml` binds to exactly one standard name, so the local name adds nothing. | quackitect's local names with a wiring file (`src/q/wiring.go`): it keeps the shared file the rule removes. Local names with a default name per port (the person's first form): two names per port and no use for the second. |
| D3 | A name family: `findings/*`. A writer writes `findings/<its module>`; a reader reads the family and gets every member present. | Today `agent`, `pages` and `work` read a list of four names, one per writer module. That list names modules. | One name with many writers: breaks "a value has one writer" (DEC-U16). |
| D4 | A read is required or optional. A core part's reads and calls are always optional: a missing writer reads as the contract's default ("?"), a missing responder gives a refusal at once. | DEC-U88: the core never relies on a module being present. quackitect's `BuiltIn` mark is the same idea for an unwired in-port. | Refuse the hub start when a name has no writer: one missing module would stop every project. |
| D5 | The resolver runs in the hub per workspace: at register, and again when the workspace's `se.yaml` components change. It is a pure function from declarations to a table. | Different workspaces on one hub take in different modules. A pure function is tested in memory. | One resolve per hub: projects would share one module set. |
| D6 | The resolver refuses, with cause, expectation and remedy: two writers of one name, two responders of one request, a required read or call with no module, a declared name that no contract defines, a type mismatch. Only the modules concerned do not start; the others run. | The rules of today's wiring check (MSG1 D1), now per module. | Refuse the whole workspace: one bad module would stop all work. |
| D7 | The installer copies each module's `module.yaml` and contract fragment into the install record (`components/<name>/`). The hub and the registry read declarations from there. | The hub knows every declaration before any module process starts, with no handshake. | Read declarations from each module's hello: the table exists only after every module started, and routing waits for it. |
| D8 | A module's hello names must equal its declaration (the check `supervise.go` does today against the record's `names`). | The table and the running module cannot drift. | No check: a module could serve an undeclared name. |
| D9 | One request responder is enforced by NATS permissions: in a workspace account, only the hub's user may subscribe to request subjects. | It refuses a second responder in another process with no lookup. HUB1.6's card test still holds. | `$SRV.INFO` lookup before each `Answer` (HUB1.6 M4): up to 50 ms per name. |
| D10 | Contracts split: the core `contracts.cue` keeps the 15 message types and the names the core writes or answers. Each module brings `contracts.cue` in its folder, same CUE package `msg`. The hub unifies them once at start. | A module's request is a module's part. CUE unifies files of one package with no code. | Keep one shared file: every new request changes a shared file. |
| D11 | A standard name is a shared word, not a module name. `vc/read`, `items/get`, `log/append`, `benchmark/run` name a role or a topic: fine. Names that list writers (`findings/checks` read beside `findings/items`) are not. | The issue asked this. Only D3's case reads like a list of modules. | Rename every name to a neutral word: much churn, no gain. |

## The wiring: solution and cost

**How it works.** At register, the hub reads the workspace's `se.yaml` components and the core parts. For each, it
takes the declaration from the install record (D7). It builds two maps: name to writer or responder, and name to
readers or callers. It applies D6's checks. It sets the account permissions (D9). Then routing reads the maps.

**Cost.** About 20 modules with about 20 names each give 400 entries. Building the maps is a few thousand map
operations: well under 1 ms. The CUE unify of the fragments (D10) is the largest part. I guess 20 to 50 ms once per
hub start, not per workspace and not per name. The binding check at `Answer` is one map lookup. This replaces up to
50 ms per name in HUB1.6.

**What changes in `se.yaml`.** Nothing in its form. `components:` (ST1.6) already lists each module with its pin,
`optional` and `dev`. Two meanings change:

- It is the full list. A module that is installed but not named is not routed for this workspace.
- `optional: true` now also means: a missing optional module gives no finding. A missing required module gives one.

The core parts are never in the list. `se new` writes the list from the project template (DEC-U65), not from core
code.

**Where it does not work.**

- Two modules that write one name: the project takes in one. No per-project choice of writer exists.
- Two instances of one module with different names (for example two version-control modules for two remotes): not
  possible without local port names. No case today.
- A module that must attach to a name other than its default changes its own `module.yaml`. The project cannot
  override it. An override in `se.yaml` would bring back a wiring file under another name.
- Message types stay shared: a module cannot bring a new message type, only names over the 15 types. A new type is
  a core change (a contract change, DEC-U75).

## The places

Each row is one place found by the search. "Card" is the move card in the next section.

| # | Place | What it holds | Generic mechanism | Card |
|---|---|---|---|---|
| P1 | `se/internal/hub/contracts/wiring.yaml`, its copy `ch6/i2/contracts/wiring.yaml`; read by `hub/route.go` (`Embedded`, `Port`), `hub/fakehub`, `tests/contracts/gen.go` | The 16 instances and every binding of a port to a name. | Declarations in `module.yaml` (D2), resolver (D5, D6). | MOD1.2 |
| P2 | `se/internal/hub/contracts/ports.yaml`, its copy in `ch6/i2/contracts/` | The ports, `io` and `proof` of every instance; the `outside` table with `readers: [process]`. | `reads`/`writes`/`answers`/`calls`, `io` and `proof` in `module.yaml`. Each door declares its outside thing. | MOD1.2 |
| P3 | `se/internal/registry/manifests/*.yaml` (7 files), embedded by `registry/manifest.go` (`Builtin`); the hint in `app.go` and `app/mcp.go` names that folder | Each module's commands, parameters, guards, help. | `module.yaml` in the module folder (D1); the registry reads the install record (D7). | MOD1.3 |
| P4 | `ch6/i2/contracts/contracts.cue` and its copy `se/internal/msg/contracts.cue` | Every module's names, examples and the `commands` each story reaches. | Core file plus a fragment per module (D10). | MOD1.4 |
| P5 | `findings/checks`, `findings/items`, `findings/process`, `findings/install`, read as a list by `agent`, `pages`, `work` | Readers that list each writer module. | Family `findings/*` (D3). | MOD1.4 |
| P6 | `se/process/guards/` (`programs.yaml`) | Shared block lists in `blocklist/2`. PS3.1's send-back moves them. | `rules:` in `module.yaml` (or `rules/` in the module folder); the guard gathers from the install record. | MOD1.6 |
| P7 | `se/internal/install/release/checks/{files,git,harness,programs}.yaml` and `checks/blocklist.go` `shellModules()` | The door block lists in one installer folder, and a Go list of their names. | Each door brings its rules; the guard reads every installed rules file. | MOD1.6 |
| P8 | `se/internal/checks/formats.json` | The format of every module's stored files. | `owns: [{path, format, local}]` in `module.yaml`. | MOD1.5 |
| P9 | `se/internal/io/files/files.go` `Default()`, `Local()`, `Installer`; `settings.Owner` | Which element owns each path; which paths are machine-local. | The same `owns:` entries; the files door gets the merged table from `registry/manifests`. | MOD1.5 |
| P10 | `se/internal/items/item.go` `Owners()`, `remedy()`, `owner()` (`case "learn", "benchmark", "process"`, `case "pages"`) | Items names three writer modules, their paths and remedies. | Items checks the caller against the merged `owns:` table; the remedy comes from the owner's entry. | MOD1.5 |
| P11 | `se/internal/agent/plugin/plugin.go` `Hooks()` (table H of AB1.1); `install/release/agents/se-prose-review.md` | Which program answers each hook duty; an agent file of the prose check. | `hooks:` in `module.yaml` (event, matcher, the name the duty calls); a module brings its agent files. The generator gathers both. | MOD1.7 |
| P12 | `se/internal/app/app.go` `commands()`, `old.go`, `work.go`, `release.go`, `showcase.go`; imports of `checks`, `learn`, `land`, `state`, `testsel`, `guidance`, `install` | The command line calls module functions by name and compiles them in. | Every command comes from a manifest (RG1.2) and calls its request through the hub. | MOD1.8 |
| P13 | Instance names in module code: `release.Instance = "checks"`, `app/work.go` `workInstance`, `learn/retro.go` `Port("learn")`, `hookclient`, `typed`, `mcp`, `cli/line.go` | Code that opens the port of a wiring instance, one of them another module's. | A module opens its port by its own `module.yaml` name, read from its embedded file. | MOD1.9 |
| P14 | `se/internal/hub/route.go` `stamp`: `NameOf(m) == "log"`, `!= "settings"` | Two module rules (keep a read-back line's stamp; keep the origin of a settings message) inside the hub. | A field in the type's contract, for example `keeps: [source]`. The hub reads the field. | MOD1.10 |

Also in the plan, `ch6/i2/packages.yaml`:

- Line `shared: [se/internal/registry/manifests/, se/process/guards/, se.yaml]` makes shared folders the registration
  points.
- `where` of MF1.2, SH1.1 and PS3.4 points into shared folders. MSG1.6 says "wire them" in `wiring.yaml`.
- HUB1.4's card text still says the elements run inside the hub process (replaced by DEC-U46).

These are the plan, not code; card MOD1.11 is for the integrator.

Checked and fine: `cmd/se/main.go` builds the IO with every door (doors are not modules). `settings/components.go`
reads the module list from `se.yaml` (that is the list the rule allows). `hub/supervise.go` starts what the install
record names, with no module name in code. The cockpit frame (`pages/frame`) lists no module.

## Move cards

| Card | Title | Do | Test | estimate_min |
|---|---|---|---|---|
| MOD1.1 | Module declaration file | Define `module/1` from `manifest/1` plus `reads`, `writes`, `answers`, `calls`, `io`, `proof`, `owns`, `rules`, `hooks`, `contracts`; load it with today's refusals. | Every field loads; an unknown field and a name in two lists are refused. | 120 |
| MOD1.2 | Resolver replaces the wiring | Build the name table per workspace from the declarations of the `se.yaml` components and the core; enforce D6 and D9; delete `wiring.yaml`, `ports.yaml` and their copies. | Two writers, two responders and an unmet required read are refused; an optional read gets its default; registration does no network lookup. | 240 |
| MOD1.3 | Manifests into module folders | Move each manifest to its module folder as `module.yaml`; the installer copies it into the install record; the registry reads it from there. | `registry/manifests/` is gone; `se help` and `se mcp` list the same commands as before. | 90 |
| MOD1.4 | Contract fragments | Split `contracts.cue` into core and one fragment per module; make `findings/*` a family; the hub unifies once at start. | Every seeded bad message gives the same refusal as today; a reader of `findings/*` gets each present writer. | 180 |
| MOD1.5 | Owned paths from the modules | Replace `formats.json`, `files.Default`, `files.Local` and `items.Owners` with the merged `owns:` entries. | Each path has the same owner, format and local flag as today; a writer outside its paths is refused with its own remedy. | 120 |
| MOD1.6 | Rules from the module folders | Move the block lists of `se/process/guards/` and `install/release/checks/` into the module and door folders; delete `shellModules()`. Coordinate with PS3.1. | Each blocked command of today is still blocked; a module's new rule needs no file outside its folder. | 90 |
| MOD1.7 | Hook duties from the modules | Build table H from the `hooks:` entries; each module brings its agent files. | `hooks.json` holds today's rows; a module's new hook duty appears with no change to `plugin.go`. | 90 |
| MOD1.8 | Command line without module code | Route each command in `commands()` and `old.go` through its manifest and request; remove the module imports of `app`. | `go list -deps se/cmd/se` names no module package; every story command still answers. | 240 |
| MOD1.9 | A module's own identity | Each module opens its port by its own declared name; release code stops using `checks`. | No module code names another module's instance. | 60 |
| MOD1.10 | Type rules out of the hub | Move the `log` and `settings` stamp rules into a contract field. | A read-back log line keeps its stamp; `route.go` names no message type. | 30 |
| MOD1.11 | Plan points into module folders | Integrator: remove `shared:`, fix `where` of MF1.2, SH1.1, PS3.4, MSG1.6 and HUB1.4's text. | `verify65.py` passes; no card's `where` is a shared folder. | 30 |
| MOD1.12 | Test module | Add the `echo` module (section below) and the acceptance test. | See "Tests". | 90 |

Order: MOD1.1 first; then MOD1.3, MOD1.4, MOD1.5, MOD1.6, MOD1.7 in any order; MOD1.2 after MOD1.4; MOD1.8 after
RG1.2; MOD1.12 last. HUB1.6's send-back should wait for MOD1.2, which removes the gather.

## The test module

`echo` lives in `se/internal/module/testdata/echo/` and nothing outside it names it. It holds:

- `module.yaml`:
  - one command `echo` with places shell, session and tool, request `echo/say`;
  - one parameter `echo.prefix` (text, default `>`);
  - one guard rule: the command `echo --loud` is refused, with cause, expectation and remedy;
  - `answers: [echo/say]`, `writes: [echo/last]`, `reads: [settings/effective]`, `calls: [log/append]` (optional);
  - `owns: [{path: .se/echo/, format: echo/1, local: true}]`;
  - one help topic `echo`.
- `contracts.cue`: `echo/say` (request, answer) and `echo/last` (value of type `state`), with one example each.
- `main.go`: the module program; it runs `module.Run` with its declared names.

## Interfaces

| Way | Who calls | Through | Messages |
|---|---|---|---|
| Declaration | the installer, then the hub and the registry | file `module.yaml` and `contracts.cue` in the module folder, copied to `components/<name>/` of the install record | `module/1` fields of D1 |
| Module list | the person or an agent | `se.yaml` `components:` (ST1.6) | `{<name>: {version, optional, dev}}` |
| Resolve | the hub, at workspace register and on a `se.yaml` change | Go call in `se/internal/hub/` | in: declarations; out: the name table, or `msg.Refusal` per refused module (cause, expectation, remedy) |
| Name table to readers | settings, help, the guard, the files door | value `registry/manifests` (existing) | `item` per module, now with `owns`, `rules`, `hooks` |
| Start | the hub supervisor | `hub.hello` (existing) | `Hello{protocol, module, version, names, pid}`; names must equal the declaration |

## Tests

- T1 `TestResolverRefusesTwoWriters`: two declarations write `echo/last`; the second module is refused, the first runs.
- T2 `TestResolverOptionalRead`: no Log module; `echo` starts, `log/append` gets "no module answers".
- T3 `TestResolverRequiredRead`: a module requires the name `x/y`, which no module writes; only that module is refused.
- T4 `TestRegistrationNoLookup`: `Answer` on the real in-process hub sends no `$SRV.INFO` request.
- T5 `TestFindingsFamily`: two writers of `findings/a` and `findings/b`; a reader of `findings/*` gets both.
- T6 `TestEchoFromItsFolder` (acceptance): install `echo` from its folder alone into a fake install record; add it
  to `se.yaml`; the hub starts it; `se echo hi` answers; `se cfg get echo.prefix` gives `>`; `se echo --loud` is
  refused by the guard; `echo/last` is read; `se help echo` shows the topic.
- T7 `TestNoModuleNamedInCore`: a source scan of the core packages finds no module name from the install record.

Each move card brings its own tests; MOD1 itself writes T6 and T7. They stay red until MOD1.1 to MOD1.10 are
merged, so MOD1.12 is the last card.

## Open

- Q1 (for the person, item 6 above): which parts are core. The choice decides which reads must be optional.
- Q2: `contracts.cue` in `ch6/i2/` is a chapter 6 file. The brief forbids changing it; MOD1.4 needs a contract change
  card from the integrator (DEC-U75).
