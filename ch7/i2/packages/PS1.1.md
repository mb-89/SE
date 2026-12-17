---
id: PS1.1
title: Steps with parameters
group: PS1
serves: [F43, DEC-6a]
in: [SP2, IT1.3]
where: [se/internal/process/model.go]
estimate_min: 120
---
# PS1.1 Steps with parameters

Outcome: SE's process is written once: a step or gate is defined once and used everywhere with its own parameters.

For the person:

- SE's process is written once in CUE: a step is defined once with the parameters it takes, and each place that
  uses it sets only those parameters. A gate defined once serves every chapter with its own chapter and reviewers.
- A use that sets a parameter the step does not declare is refused, with the file and line of the use.
- A step also says which files it owns, so a checkpoint knows what to commit (VC2.1's open point).
- When a step's definition changes, every use of it is out of date, also the uses whose own values did not change
  (F43; SP2 found two hashes and takes this one).
- Risk taken: SE takes the CUE library as a dependency (about 9 MB more in the program, 2 ms more at start), pinned
  to the version that builds with SE's Go. Rejected: the old `model.toml`; a home-made model language.
- CUE runs natively in Go inside SE's process module (DEC-U46). A check of one item takes about 0.1 ms; the
  WebAssembly form of spike D took 2 to 4 ms and a 29 MB module.
- **Question for you:** the CUE version follows the hub. Every project uses the CUE version built into the SE
  version that serves it; a project cannot pin a CUE version of its own. Do you agree? Rejected: a CUE version
  per project (spike D's option A: about 9 s first start, 25 times slower checks).
- Left out: guidance per step and the pinned lock per use (PS1.2), the chapters' content (PS1.3, PS1.4).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Load a process | another module of SE (state, later PS1.2 and the process element's hub ask) | Go call `process.Load(fsys fs.FS)` | the process `.cue` files in a file system; SE's schema `se/process/model/step.cue` is always added | `*Model` and `[]msg.Finding` |
| Load with a cache | the owner of a `process.Cache` (M9) | Go call `NewCache(n).Load(fsys)` | the same | the same; the same files give the cached model |
| The installed process | `state.Model` when a project has no `process/model.toml` | Go call `process.Installed()` | none: the files embedded from `se/process/installed/` | `*Model` and `[]msg.Finding` |
| The uses | the caller of a load | Go call `Model.Uses()` | none | `[]Use`: `id`, `step`, `kind`, `name`, `with`, `tags`, `owns`, `inputs`, `repeatable`, `renamed_from`, `template`, `def_hash`, `res_hash`, `pos` (`file`, `line`) |
| A fault | the caller of a load | `msg.Finding` | | `rule` (`process.param` or `process.model`), `severity` error, `path`, `line`, `cause`, `expectation`, `remedy`, `link` |
| The process files | a person or an agent | CUE files: `#Name: #StepDef & {...}` defines a step; `uses: "<id>": #Name & {with: {...}}` uses it | | |

No CLI command, NATS subject, MCP tool or HTTP route is added: the process element's hub ask is a later package.

## Hub decision

Changed by DEC-U46. The model loads in the process element's module process, natively in Go (spike D,
`ch5/i2/spikes/cue-wasm/`). The hub pushes the process files as a declared input; `Load` already takes a file
system (M6). The module keeps no state; a loaded model may stay as a cache keyed by the hash of its files (M9). The
CUE version follows the hub (M3), which is the question above. Test M-8 is new.

## What the package does

It loads the process model from CUE files, resolves every use of a step with its parameters, refuses an undeclared
parameter with its place, and gives each use two hashes: the definition hash (out of date follows it) and the
resolved hash (whether its values changed). It ports the SP2 probe's model into SE.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | Package `se/internal/process`, `model.go`: `Load(fsys) (*Model, []msg.Finding)`, `Model.Uses() []Use`, `Use{ID, Step, Kind, With, Tags, Owns, Inputs, DefHash, ResHash, Pos}`. | The card's `where`. | |
| M2 | The schema: `#StepDef` of the SP2 probe (`#params`, `with: #params`, `kind`, `tags` as a set, `owns`, `inputs`) in `se/process/model/step.cue`, embedded in the binary. Uses live under `uses:` keyed by the use's id (`3.2`). | SP2: steps close their parameters, tags as a set, `with` named again in each child. | Tags as a list: a child cannot add to a parent's list (SP2). |
| M3 | CUE `cuelang.org/go` v0.15.4 in `se/go.mod`, compiled natively into SE. The CUE version follows the hub: it changes only with an SE release, for every project at once (proposed; see the question). | SP2: the last release that builds with Go 1.24, the version of `se/go.mod`. Costs measured there: +8.9 MB, +3 s cold build, +1.8 ms start. Spike D: native is about 25 times faster than CUE in WebAssembly. DEC-U46 needs no wazero, so no Go 1.25 either. | A newer CUE: needs Go 1.25 or later. CUE in WebAssembly per project (spike D, option A): 29 MB, about 9 s first compile, a forced GC. |
| M4 | Errors: one finding per CUE path (CUE's follow-up errors at the same path are dropped). An undeclared parameter: rule `process.param`, error, cause "<use> sets <param>, which <step> does not declare", expectation "a use sets only the parameters its step declares", remedy naming the declared ones; the place is the use's file and line. | SP2's answer; Q5. | Pass CUE's text through: it is not Q5 and repeats itself. |
| M5 | Hashes: `DefHash` of the expanded definition (`Syntax(cue.Final())`), `ResHash` of the use's concrete JSON. Both SHA-256, first 12 hex digits. | SP2: a hash of the raw syntax misses a change in a derived step. | One hash only: F43 needs the definition hash; PS1.2's lock needs both. |
| M6 | `Load` reads a file system, so the tests use `fstest.MapFS` and the binary uses the embedded process. A project's own process files are a later package. | Memory first. | Read the disk in `Load`. |
| M7 | No hub port is called. The verification row's `items/put` 4 and `vc/write` 3 belong to the process element's writers (the lock, PS1.2; `se new`, PS6); they are skipped here and named in the report. | Brief: build a port only when the package calls it. | Write a lock here: PS1.2's card (pinned per use). |
| M8 | Time: the load of the SP2-sized model (200 steps) is counted in instructions with the test kit's Cachegrind helper (DEC-U38), against SP2's measure. | Brief: no wall-clock time in a normal test. | |
| M9 | No state in the module (DEC-U46). The process files come with each ask as a declared input. The loaded `Model` may stay in memory as a cache keyed by the SHA-256 of those files; another key loads again. A restart loses only the cache. | The hub Pugh R23: disposable caches are allowed; a restart must give the same answers. Spike D: compiling `contracts.cue` (1,660 lines) takes 41 to 43 ms natively, so a cache saves that on each ask. | Keep the model per workspace in module memory: state, and a leak between workspaces. Load on every ask: tens of milliseconds each time. |

## Ports and message types

None of the hub. Types: `msg.Finding`. No contract row is built (M7).

## Tests

`se/internal/process/model_test.go` (in memory):

- M-1 `TestStepUsedTwiceWithDifferentParameters` (the card): `#Gate` used in two chapters resolves to two uses with
  their own `with`, `owns` and `inputs`.
- M-2 `TestUndeclaredParameterRefused` (the card): one finding, with the use's file and line and the declared
  parameters in the remedy.
- M-3 `TestDefaultApplies`: an unset parameter takes its default.
- M-4 `TestTagsAddUp`: a derived step has its parent's tags and its own.
- M-5 `TestDefinitionChangeTouchesEveryUse`: a changed default changes `DefHash` of every use of the step and of a
  derived step; `ResHash` changes only where the value changed.
- M-6 `TestOneFindingPerPath`.
- M-7 `TestLoadCost`: the instruction count of a 200-step load stays under its budget.
- M-8 `TestSameUsesAfterRestart` (DEC-U46): two loads of the same files, with the cache dropped between them, give
  equal uses and hashes; files of a second workspace give their own uses, not the cached ones.
- M-9 `TestInstalledProcess`: the installed process gives the steps of the old `model.toml`, in order.
- `se/internal/state/model_test.go` `TestInstalledModelPortedFromTOML`: `state.Model` without a project model gives the
  same steps as the old embedded `model.toml` (DEC-U52).

## Red

Run against a stub `model.go` with the types and empty functions, so each test compiles and fails on behaviour:

- M-1: `model_test.go:80: uses = 0, want 4`
- M-2: `model_test.go:114: findings = 0, want 1: []`
- M-3: `model_test.go:140: strict = <nil>, want the default false`
- M-4: `model_test.go:151: tags = []`
- M-5: `model_test.go:172: ch5/gate hashes "" "", want 12 hex digits`
- M-6: `model_test.go:186: findings = 0, want 2: []`
- M-7: `model_test.go:199: uses = 0, want 400`
- M-8: `model_test.go:233: second workspace gave 0 uses: []`
- M-9: `model_test.go:252: installed uses = []`

## Design output

Outcome: SE's process is written once: a step or gate is defined once and used everywhere with its own parameters.
**Reached** for SE's installed process and for any process files given to `Load`. A project's own CUE files are
not read yet (M6: a later package).

For the person:

- A step is defined once in CUE and used with parameters. `#Gate` used in two chapters gives two uses with their
  own chapter, reviewers, owned files and inputs. A derived step keeps its parent's tags and adds its own.
- A use that sets an undeclared parameter is refused: one finding with the use's file and line, and a remedy that
  names the declared parameters. Other faults give one finding per path, with the parameter's constraint as
  the expectation.
- Each use has two hashes: the definition hash (out of date follows it, F43) and the resolved hash.
- Removed (DEC-U52): the embedded `se/internal/state/model.toml`. SE's installed process is now
  `se/process/installed/steps.cue`, the same five steps. A project's own `process/model.toml` is still read; it
  goes when a project's CUE process files are read.
- Risk taken: CUE `cuelang.org/go` v0.15.4 is now in `se/go.mod` (SP2: about +9 MB in the program).

### What was built

- `se/internal/process/model.go`: `Load(fsys)`, `Installed()`, `Model.Uses()`, `Use`, and `Cache` (M9).
- `se/process/model/step.cue`: the schema `#StepDef` and a plain `#Step`. `se/process/installed/steps.cue`: the
  installed process. `se/process/process.go` embeds both.
- `se/internal/state/model.go`: with no project model, `Model` gives the installed CUE process.
- Tests: `se/internal/process/model_test.go` (M-1 to M-9), `se/internal/state/model_test.go`.
- `go test ./...`, `go vet ./...` and `gofmt -l .` in `se/` pass. M-7: 1.17 billion instructions for 200 steps and
  400 uses, budget 2.83 billion (300 ms, provisional factor).

### Differences from the design input

- **The cache is a value, not module state.** `TestNoGlobalState` (wave 2 and 3 reviews) forbids a package-level
  variable. `Load` keeps nothing; `NewCache(n).Load` keeps the last n loads by the SHA-256 of the files. Its owner
  builds it and passes it on. M-8 tests a new cache as the restart.
- **The schema has more fields:** `name`, `repeatable`, `renamed_from` and `template`, with defaults. The old
  `model.toml` has them, and its port needs them. `kind` defaults to `step`.
- **`#Step`:** a step with no parameters, for a step used once. The installed steps use it.
- **How a use names its step:** CUE does not keep it after unification. The loader reads it from the syntax of the
  use, the first `#Name` of its value. A use of no definition gets its resolved hash as its definition hash.
- **Files are merged into one CUE file** before the build, without package clauses. Positions stay per file.
- **A use written in parts** in several files has the place of its first part.
- Nothing relies on "a child can only narrow" (PS2.1). A derived step adds tags to a set; the definition hash is of
  the expanded definition, so it follows any change of the parent, a widening one too.

### Findings for later packages

- Each `state.Model` call without a project model compiles the installed process: about 0.9 ms and 0.5 MB. It runs a
  few times per command. When it matters, `app` can own a `process.Cache` and pass it on.
- PS1.3 and PS1.4: put chapters where `Load` reads them. `Installed()` reads only `se/process/installed/`; the
  chapters must be added to that embed, or `Installed` must read more folders.
- The project's `process/model.toml` (C42) is the last TOML process definition. The package that reads a project's
  CUE process files must port it and remove `parseModel` (DEC-U52).
- Contract rows skipped (M7): `items/put` 4 and `vc/write` 3. No port is called.
- `go mod tidy` also marked `fsnotify` and `golang.org/x/net` as direct: SE imports them already.

## Open

Nothing for the person.
