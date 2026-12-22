---
id: WE1.2
title: Readiness check
group: WE1
serves: [F57.d]
in: [WE1.1]
where: [se/internal/vc/worktree/ready.go]
estimate_min: 120
---
# WE1.2 Readiness check

Outcome: Before a worker starts, or when it resumes, SE can say whether its workspace is ready. It names each
missing part with its cause and its remedy.

## For the person

- Changed at bless: a readiness problem is a finding, and the status bar shows it as it shows every finding. No
  separate "deteriorated" state. A gap that blocks work is `critical` (no dependencies, another project's hooks, no
  identity). A gap that does not block work is `info` (an inherited environment, a tool that cannot answer).
- SE checks a worker's workspace for four gaps: dependencies not installed, hooks of another project, no Git
  identity, and an environment inherited from another project. Each gap gives one finding with cause and remedy.
  A ready workspace gives no finding.
- The rules are written in CUE, not in Go (your rule). Go only collects the facts: what Git, the identity and the
  install tools say. A CUE file turns the facts into findings, with the texts the person reads.
- The check never installs, downloads or changes anything. It asks each install tool offline whether all is
  there. Rejected: run the install again and see whether it changed something (slow, and it changes the workspace).
- No command of its own. SE runs the check when a worker session starts or resumes (AB2.1). Rejected: an `se`
  command now; no caller needs it yet, and AB2.1 can add one.
- An inherited environment is one finding that names every variable and `PATH` folder, not one finding per
  variable. The list of what counts as inherited stays where WE1.1 put it, so setup and check cannot disagree.
- Every finding and every refusal has a fixed ID that a code search finds, a description and a remedy (DEC-U81).
- Risk: the offline question for uv (`uv sync --check`) needs a recent uv. An older uv gives a finding "cannot
  check", not a false "ready".

## Changes at bless

The person blessed the design input with this change: "we established the status bar. I feel like if we are
deteriorated, that should just go into errors. errors that block are critical, errors that dont block are info".

- R7 changed: no rule has severity `error`. A gap that blocks work is `critical`; a gap that does not is `info`.
- There is no readiness state of its own. The findings go where findings go, and the status bar counts them.
- DEC-U81 came after the design input: each refusal of the check carries its ID in `detail.id`, because `#Refusal`
  has no ID field yet (see Open).

## Interfaces

No CLI command, no NATS subject, no MCP tool. All calls are Go calls inside SE. The findings are `msg.Finding`;
publishing them on a findings subject is the caller's work.

- **In: `worktree.Check(CheckOptions) ([]msg.Finding, error)`.** Who calls: another module, AB2.1 (`session/start`
  and resume), after `worktree.Setup`. Later IS1.3 names it in the brief.
  - `CheckOptions`:
    - `Git` (`sio.VersionControl` of the main checkout), `Identity` (`sio.Identity`);
    - `Dir` (the worktree folder), `Branch`;
    - `Env` (the environment the worker runs with, `KEY=value`);
    - `Programs` (gives the programs port for a folder and an environment, as in WE1.1);
    - `Venv` (as in WE1.1; may be nil).
  - The answer: the findings, in rule order, then by path. None means ready.
  - `error` only when a port fails (Git cannot read the worktree, a program cannot start for a reason that is not
    "not installed"). It is a `*msg.Refusal` (Q5): `cause`, `expectation`, `remedy`, and the ID in `detail.id`
    (`worktree.check.facts`, `worktree.check.port`).
  - Each finding: `type` `finding`, `id` `<rule>@<what>`, `rule` (below), `severity` `critical` or `info`, `path` (the marker
    file, for dependencies), `cause`, `expectation`, `remedy`, `link` (this file's path in Git).
- **Rules.** Critical: `worktree.deps` (one per marker file whose dependencies are missing), `worktree.hooks`,
  `worktree.identity`. Info: `worktree.env`, `worktree.unchecked` (an install tool is missing or too old to answer
  offline).
- **Out: the version control port.** `Files(branch)` (is `.githooks/` tracked, which marker files) and one new call,
  `WorktreeHooksPath(dir) (string, error)`: the `core.hooksPath` that Git uses in that worktree, from any scope; ""
  when none is set. Real door: `git -C <dir> config --get core.hooksPath`. Git fake: the worktree's value, else the
  fake's global value.
- **Out: the identity door.** `Identity()` gives `name`, `email`. Check never calls `SetIdentity`.
- **Out: the programs port.** One offline question per marker file, in its folder, with the worker's environment:
  - `go.mod`: `go mod download` with `GOPROXY=off` and `GOFLAGS=-mod=mod` added. It fails when a module is not in
    the cache.
  - `uv.lock`: `uv sync --locked --check --offline`.
  - `package-lock.json`: `npm ls --offline`.
  The answer is `sio.Result` (`Exit`, `Stdout`, `Stderr`). Exit 0: installed. Another exit: missing, and the output
  goes into the cause.
- **Out: `worktree.Environment(env, venv)`** of WE1.1: what it drops from `Env` is the inherited part.
- **Rules file.** `se/internal/vc/worktree/ready.cue`, embedded. It takes `facts` and gives `findings`.

## What the package does

A worktree can be ready at setup and stop being ready later. For example, a cache is cleared, a hook path is set by
hand, or the global identity is removed. Or the worker starts from a shell with another project's virtual environment. WE1.1
makes a worktree ready; WE1.2 checks it. The check collects facts through the ports, then CUE turns the facts into
findings. A critical finding stops the worker before it starts work; an info finding does not. The findings go where all findings go.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `Check(CheckOptions) ([]msg.Finding, error)` in `se/internal/vc/worktree/ready.go`, beside `Setup`. Findings are `msg.Finding`; a port fault is a `*msg.Refusal`. | The card's `where`. The finding type is SE's one shape (Q5, MSG1). A gap is a finding, not an error: the caller sees all gaps at once. | Stop at the first gap: the person fixes one thing and runs again for the next. |
| R2 | The rules live in `ready.cue`, embedded. Go fills `facts` (identity set, hooks have and want, each marker's answer, the inherited variables and folders). CUE computes `findings` with comprehensions and holds every text the person reads. Go decodes them into `msg.Finding` and runs `Check()` on each. | The person's rule: where CUE provides the logic, use CUE. The rules and texts change without Go. CUE also checks the facts' shape (`#Facts`). So a fault in the Go collector is a refusal, not a silent pass. | Rules in Go: against the rule. CUE as a validator only, with findings made from CUE's error texts. The texts are CUE's, not the person's, and change between CUE versions (PS1.1 had to map them by hand). |
| R3 | Hooks: the wanted path is `<dir>/.githooks` when the branch tracks `.githooks/`, else the null device (WE1.1's finding). The check reads the path Git uses in the worktree, from any scope (`WorktreeHooksPath`). Any other value is the gap "another project's hooks". | It finds both a per-worktree path set by hand and a global path that leaks in. The comparison is in CUE; Go only reads. | Read only the per-worktree setting: misses a global `core.hooksPath`. Look into `.git/hooks`: with the null device it is never used. |
| R4 | Dependencies: one offline question per marker file of WE1.1's list (`deps`). Nothing is downloaded or installed. A tool that is not installed, or that does not know the offline flag, gives `worktree.unchecked`, not "ready". | The card's "name each missing part"; a check must not change what it checks. One list of markers, shared with Setup. | Run the install again (it changes the workspace and needs the network). Look for folders (`node_modules`, `.venv`): a half-filled folder passes. |
| R5 | Identity: `Identity()`; an empty name or email is the gap. The remedy is the same as WE1.1's refusal. | VC1 D4: only the person sets it. | Read the identity per worktree: the identity door has no folder, and WE1.1 reads it the same way. |
| R6 | Environment: the gap is what `worktree.Environment(env, venv)` drops from `env`. One finding lists every dropped variable and `PATH` folder. The remedy: start the worker with `Ready.Env` from Setup. | WE1.1's finding: reuse `Environment`. One source for "inherited", so setup and check agree. One gap, one finding (the card). | Move the list of inherited variables into CUE now: it changes WE1.1's Setup too; a later package can, if the person wants it. One finding per variable: an inherited virtual environment would give two or three. |
| R7 | Severity (changed at bless): `critical` for a gap that blocks work (`deps`, `hooks`, `identity`), `info` for one that does not (`env`, `unchecked`). Finding id `<rule>@<what>`: `worktree.deps@<folder>/<marker>`, `worktree.hooks@<dir>`, `worktree.identity@git`, `worktree.env@<dir>`, `worktree.unchecked@<program>`. | The person's bless: no "deteriorated" state; findings, with blocking ones critical. Another project's hooks run foreign code on every commit, so they block. Ids keyed per thing, so one fix closes one finding (DI1.1's rule). | `error` for every rule (the design input before the bless). A readiness state of its own in the status bar. |
| R8 | Tests on the git fake, an identity fake and a programs fake. The door suite (`SE_REAL=1`) plants each gap in a real worktree made by `Setup`. | No network and no real Git in a normal test (brief). | |

## Ports and message types

- `sio.VersionControl` (`Files`, new `WorktreeHooksPath`), `sio.Identity`, `sio.Programs`.
- Message type `finding` (`msg.Finding`); refusal `msg.Refusal`.
- No hub subject. No contract row in the verification table for WE1.2 (F57.d's rows belong to WQ3.5 and IT16).

## Tests

`se/internal/vc/worktree/ready_test.go` (git fake, identity fake, programs fake):

- R-1 `TestReadyWorktreeGivesNoFinding`: a worktree from `Setup` with every fake answering "fine" gives none.
- R-2 `TestNoDependencies` (card): the `go mod download` question exits 1; one finding `worktree.deps`, path
  `go.mod`, the tool's output in the cause.
- R-3 `TestOtherProjectsHooks` (card): the hooks path is another repository's `.githooks`; one finding
  `worktree.hooks`. Also a global path with no worktree setting.
- R-4 `TestNoIdentity` (card): an empty email; one finding `worktree.identity`.
- R-5 `TestInheritedVirtualEnvironment` (card): `VIRTUAL_ENV` and its `bin` in `PATH`; exactly one finding
  `worktree.env` that names both.
- R-6 `TestEachGapOneFinding` (card): all four gaps at once give four findings, one per rule; `deps`, `hooks` and
  `identity` are `critical`, `env` is `info`.
- R-7 `TestCheckChangesNothing`: only the offline questions run (`GOPROXY=off`, `--offline`), no install command,
  and the git fake has no change.
- R-8 `TestToolMissingIsUnchecked`: `uv` not installed gives `worktree.unchecked`, never "ready".
- R-9 `TestFindingsMeetTheType`: each finding passes `msg.Finding.Check`; ids are unique.
- R-10 `TestBadFactsRefused`: facts that break `#Facts` give a Q5 refusal with ID `worktree.check.facts`, not an
  empty list.
- R-11 `TestPortFaultRefused`: a failing `WorktreeHooksPath` gives a Q5 refusal and no findings.

Door suite (`se/internal/io/git/contract_test.go`, fake and `SE_REAL=1`):

- D-3 `WorktreeHooksPath`: after `WorktreeHooks(dir, x)` it gives `x`; with only a global `core.hooksPath` it gives
  the global value; with none, "".

Door suite in `se/internal/vc/worktree/real_test.go` (`SE_REAL=1` only):

- D-4 the card's test on real Git and Go: a worktree from `Setup` gives no finding. Then each gap is planted in
  turn: an empty `GOMODCACHE`, a hooks path of another repository, an empty global Git config, and `VIRTUAL_ENV` with
  its `bin` in `PATH`. Each gives exactly one finding of its rule.

## Red

The tests ran first against stubs: `Check` gave no finding and no error, and `WorktreeHooksPath` answered "not
built" in the real door and the fake. Each test failed as below.

- D-3 (fake and `SE_REAL=1`): `contract_test.go:77: none set: "" WorktreeHooksPath: not built; want ""`.
- R-1 `TestReadyWorktreeGivesNoFinding`: `runs []; want one offline question per marker`.
- R-2 `TestNoDependencies`: `findings []; want one worktree.deps critical`.
- R-3 `TestOtherProjectsHooks`: `findings []; want one worktree.hooks critical`.
- R-4 `TestNoIdentity`: `findings []; want one worktree.identity critical`.
- R-5 `TestInheritedVirtualEnvironment`: `findings []; want one worktree.env info`.
- R-6 `TestEachGapOneFinding`: `findings []; want ["worktree.identity critical" "worktree.hooks critical"
  "worktree.deps critical" "worktree.env info"]`.
- R-7 `TestCheckChangesNothing`: `runs []; want [": go mod download" "/py: uv sync --locked --check --offline"
  "/web: npm ls --offline"]`.
- R-8 `TestToolMissingIsUnchecked`: `findings []; want ["worktree.unchecked info" "worktree.unchecked info"]`.
- R-9 `TestFindingsMeetTheType`: `findings []; want 5`.
- R-10 `TestBadFactsRefused`: `want a refusal worktree.check.facts with cause, expectation and remedy; got <nil>`.
- R-11 `TestPortFaultRefused`: `want a refusal worktree.check.port with cause, expectation and remedy; got <nil>`.
- D-4 (`SE_REAL=1`): `no dependencies: findings []; want ["worktree.deps critical"]`.
- R-2b `TestUvWouldCreateEnvironment` came during the build (see below); it had no red run.

## Design output

Outcome: Before a worker starts or resumes, SE can say whether its workspace is ready. It names each missing part
with its cause and its remedy.

Reached. `worktree.Check` gives no finding for a worktree from `Setup`. Each of the four planted gaps gives exactly
one finding, on the fakes and with real Git and Go (`SE_REAL=1`). AB2.1 still has to call it.

### For the person

- Built as blessed, with your change: a readiness problem is a finding. No identity, missing dependencies and
  another project's hooks are `critical` (they block work). An inherited environment and a tool that cannot answer
  are `info`. There is no readiness state of its own.
- The rules and every text you read are in one CUE file, `se/internal/vc/worktree/ready.cue`. Go only collects the
  facts and runs no rule.
- Found while building: uv's offline check answers "fine" when the workspace has no Python environment at all. The
  CUE rule reads uv's "Would create project environment" and gives a `critical` finding then.
- A tool that is missing or cannot start gives an `info` finding ("not checked"), never "ready".

### What I built, where

- `se/internal/vc/worktree/ready.go`: `Check(CheckOptions)`, the fact collector, and the CUE run. Tests R-1 to
  R-11 and R-2b in `ready_test.go`; D-4 in `real_test.go` (`SE_REAL=1`).
- `se/internal/vc/worktree/ready.cue` (embedded): `#Facts`, `#Finding`, and the rules. The severity of each rule is
  here.
- `se/internal/io/io.go`: the version control port has `WorktreeHooksPath(dir)`. The real door asks
  `git config --get --default "" core.hooksPath` in the worktree; the git fake reads the worktree's own setting,
  then its repository settings. D-3 is a new case of the door suite, on the fake and on real Git.

### How it differs from the design input

- **The go question adds only `GOPROXY=off`.** It does not add `GOFLAGS=-mod=mod`, so the worker's own `GOFLAGS`
  stays as it is (D-4 needs `-modcacherw` there).
- **uv's "would create" answer is a gap** (R-2b). uv 0.11 exits 0 with no environment; see "For the person".
- **A tool that cannot start is `worktree.unchecked`, not a refusal**, for any start error. The design input kept a
  refusal for "a reason that is not not installed". One rule is simpler, and it never says "ready".
- **`worktree.unchecked` is keyed by the marker file** (`worktree.unchecked@py/uv.lock`), not by the program, so two
  folders with the same tool give two ids.
- **Two more refusal IDs**: `worktree.check.options` (an option missing) and `worktree.check.rules` (the CUE file is
  broken). All refusal IDs are in `detail.id`.
- **D-4 makes its own repository and a Go module proxy in a temporary folder** (`file://`). So a real dependency is
  installed and then hidden with an empty `GOMODCACHE`. No network.

### Removed (DEC-U52)

Nothing. SE had no readiness check before; no old path is left.

### Findings for later packages

- **AB2.1:** call `worktree.Check` after `Setup` and on resume, with the same `Programs` and `Venv`. A `critical`
  finding stops the start; publish all findings where findings go.
- **The `#Refusal` contract has no ID field (DEC-U81).** This package puts the ID in `detail.id`. The contract change
  that adds `id` should move these refusals to it.
- **Three tables could join this CUE file**: the install steps per marker (WE1.1 `markers`), the offline questions
  (`ask`), and the list of inherited variables (WE1.1 `bound`). They are Go today. One CUE file would serve Setup and
  Check; it changes WE1.1, so I left it.
- **The status bar (AB5)** must count `critical` findings. I did not check which letter of DEC-U61 counts them.
  `info` findings need no count (DEC-U62); the agent shows them on request.

### Checks

- `gofmt -l .` in `se/`: nothing. `go vet ./...`: passes. `go test ./...`: passes.
- `SE_REAL=1 go test ./internal/io/git/ ./internal/vc/worktree/`: passes (Git 2.43, Go, uv 0.11.32, npm 10.9.9).

### Time

- **Work:** 60 minutes: the bless change, tests, CUE rules, collector, the door call, the real test, the write-up.
- **Overhead:** 25 minutes: reading in, the records and the base merge, reports.
- **Lost:** 5 minutes: a gofmt round, and probing uv by hand when its offline check answered 0.

## Open

- The `#Refusal` contract needs the ID field of DEC-U81. Until then the ID is in `detail.id`.
