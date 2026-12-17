---
id: WE1.1
title: Worktree ready in one step
group: WE1
serves: [C1.a]
in: [SB1]
where: [se/internal/vc/worktree/setup.go]
estimate_min: 90
---
# WE1.1 Worktree ready in one step

Outcome: A worker gets a clean, ready workspace in one step, or a clear stop that says what to fix.

For the person:

- One call makes a fresh workspace for a worker: its own branch, the project's own hooks, the dependencies installed, and no settings carried over from another project.
- The workspace lives in SE's state folder, outside your project folder.
- A worker cannot start if Git has no name and email; SE stops at once and says how to set them. SE never invents an identity.
- If any step fails, nothing is left behind.
- Dependencies are installed for Go, uv and npm projects. Rejected: free setup commands in a setting.
- Risk: tested on Linux only; Windows is the known debt.

## Changes at bless

None. The person blessed the design input as it is. The Outcome line came from the review copy (DEC-U53).

## Interfaces

No CLI command, no NATS subject, no MCP tool and no file. All calls are Go calls inside SE.

- **In: `worktree.Setup(Options) (Ready, error)`.** Who calls: another module (AB2.1 `session/start`, AB3.1).
  - `Options`, part 1: `Git` (`sio.VersionControl` of the main checkout), `Identity` (`sio.Identity`), `Repo` (the
    main checkout folder), `Dir` (the new folder), `Branch`, `Base`.
  - `Options`, part 2: `Env` (the caller's `KEY=value` list), `Programs` (gives the programs port for a folder and
    an environment), `Venv` (says whether a `PATH` folder is a virtual environment; may be nil).
  - `Ready`: `Dir`, `Branch`, `Env` (the worker's environment), `Steps` (the steps done, in order, as text).
  - A refusal is a `*msg.Refusal` (Q5): `cause`, `expectation`, `remedy`.
- **In: `worktree.Folder(state, branch string) string`.** Who calls: the same modules, with `statedir.Root`.
  It gives `<state>/worktrees/<branch with / as ->`.
- **In: `worktree.Environment(env []string, venv func(string) bool) []string`.** Who calls: `Setup`, and WE1.2
  when it checks for an inherited environment.
- **Out: the version control port (`sio.VersionControl`).** `Branches()`, `Files(base)`, `AddWorktree(dir, branch,
  base)`, `WorktreeHooks(dir, hooks)`, and on a failure `RemoveWorktree(dir)` and `BranchDelete(branch)`.
- **Out: the identity door (`sio.Identity`).** `Identity()` gives `name`, `email`; Setup never calls `SetIdentity`.
- **Out: the programs port (`sio.Programs`).** `Run("go", ["mod", "download"])`, `Run("uv", ["sync", "--frozen"])`,
  `Run("npm", ["ci"])`, each in its folder of the worktree, with the worker's environment. The answer is
  `sio.Result` (`Exit`, `Stdout`, `Stderr`).
- **Out: `statedir.Outside(dir, repo, what)`.** It refuses a folder inside the repository.

## Hub decision

No change from DEC-U46.

## What the package does

It makes a fresh Git worktree ready for a worker in one call: a new branch from a base, the project's own hooks,
a Git identity that commits work, the dependencies installed, and an environment with nothing inherited from
another project. It gives back the folder and the environment the worker starts with. AB2.1 (`session/start`) and
AB3.1 call it; WE1.2 checks the result. DEC-U29 asked for it after earlier builds lost time on half-ready worktrees.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Package `se/internal/vc/worktree`, function `Setup(Options) (Ready, error)`. `Options`: the repository port, the base ref, the branch, the folder, the programs port, the environment of the caller. `Ready`: the folder, the branch, the environment for the worker, and the steps done. | The card's `where`. One call is the card's "one step". | A command: no caller needs one yet; AB2.1 calls the function. |
| W2 | The version control port gets `AddWorktree(dir, branch, base)` and `RemoveWorktree(dir)`, in the real door and the git fake. Ported from quack5 `src/modules/git` (`door_refs.go`). | Only the door runs Git (5.5 black box). The prelim plan names this reuse. | Run `git worktree` through the programs port: Git outside its door. |
| W3 | The folder is in SE's state folder, `<state>/worktrees/<branch with / as ->`, never inside the repository. `statedir.Outside` checks it. | A worktree inside the repository shows as untracked files and its tools scan the parent. | A sibling folder of the repository: it writes beside the person's projects. |
| W4 | Hooks: when the project tracks `.githooks/`, `Setup` turns on `extensions.worktreeConfig` and sets `core.hooksPath` to the worktree's `.githooks` for this worktree only (`git config --worktree`). Without `.githooks/`, it sets an empty per-worktree `core.hooksPath`, so no hook path of the main checkout or the person's global settings applies. | DEC-7e (the tracked hook); "nothing inherited" (the card). A shared hook path would run another checkout's hooks. | Copy the hooks into `.git/hooks`: a copy goes stale. |
| W5 | Identity: `Setup` reads `Identity()`. With none, it refuses with Q5 (cause, expectation, remedy `git config --global user.name` and `user.email`). It sets no identity itself. | VC1 D4: only Installation sets the identity. A worker that cannot commit must stop at the start, not at its first commit. | Make up a worker identity: commits under a name nobody owns. |
| W6 | Dependencies: one step per marker file at the worktree's top or in a top-level folder: `go.mod` gives `go mod download`; `uv.lock` gives `uv sync --frozen`; `package-lock.json` gives `npm ci`. Each runs through the programs port in its folder. A step that fails stops `Setup` with its output in the refusal. A missing program is a refusal that names RUNME. | The three ecosystems SE and its projects use today (Go; obs through uv; pages tools through npm). The lock files make the install repeatable. | A project setting with free commands: a shell string, against DEC-U28. Detect more ecosystems now: no project needs them. |
| W7 | Environment: the worker's environment is the caller's without the variables that bind to another project: `VIRTUAL_ENV`, `CONDA_PREFIX`, `PYTHONPATH`, `PYTHONHOME`, `NODE_PATH`, `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_CONFIG*`. `PATH` loses entries that point into another virtual environment (a `bin` or `Scripts` folder with a `pyvenv.cfg` beside it). | The card's "nothing inherited"; the planted gap of WE1.2 is an inherited virtual environment. | Start from an empty environment: the harness needs its own variables. |
| W8 | A folder or branch that already exists is refused with Q5; `Setup` changes nothing then. A failure after the worktree is added removes it again (`RemoveWorktree`) and deletes the branch. | One step: ready, or nothing left behind. | Reuse an existing worktree: it may hold another worker's state. |
| W9 | Tests run on the git fake and a programs fake. The door suite (`SE_REAL=1`) runs the card's test: a bare repository in a temporary folder seeded by `sandbox.Reset` with a Go module, then `Setup`, then `go build ./...` and `go test ./...` in the worktree pass at the first run. | DEC-U40: no GitHub sandbox; only the door suite meets real Git. SB1's finding. | A GitHub repository: DEC-U40. |
| W10 | Windows: `GOOS=windows go build ./...` passes and the paths use `filepath`. The Windows run of the door suite is not run here (debt D1). | Standing rule "harness-neutral": Windows is debt D1. | |

## Ports and message types

- `sio.VersionControl` (with `AddWorktree`, `RemoveWorktree`), `sio.Programs`, `statedir`.
- No hub message. No contract row in the verification table for WE1.1.

## Tests

`se/internal/vc/worktree/setup_test.go` (git fake, programs fake):

- W-1 `TestSetupMakesAReadyWorktree`: branch from base, hooks path per worktree, the identity read, `go mod
  download` run in the module folder, in this order.
- W-2 `TestNoIdentityRefused`: refused with Q5 before any change.
- W-3 `TestNoHooksFolderClearsHooksPath`: an empty per-worktree `core.hooksPath`.
- W-4 `TestInheritedEnvironmentDropped`: each variable of W7 and a virtual environment entry of `PATH` are gone;
  others stay.
- W-5 `TestDependencyStepPerMarker`: `go.mod`, `uv.lock`, `package-lock.json`, and none.
- W-6 `TestFailedStepLeavesNothing`: a failing `go mod download` removes the worktree and the branch.
- W-7 `TestExistingFolderOrBranchRefused`.
- W-8 `TestFolderOutsideRepository`: a folder inside the repository is refused.

Door suite (`se/internal/io/git/`, fake and `SE_REAL=1`):

- D-1 `AddWorktree` and `RemoveWorktree`: the folder is on the new branch at base; after removal, no folder and no
  worktree entry.
- D-2 (`SE_REAL=1` only) the card's test: a sandbox seeded with a Go module; after `Setup`, `go build ./...` and
  `go test ./...` pass in the worktree at the first run.

## Red

The tests ran first against stubs: the three port calls answered "not built", `Setup` gave an empty `Ready` and
no error, and `Folder` gave "". Each test failed as below.

- D-1 (fake and `SE_REAL=1`): `contract_test.go:76: AddWorktree: not built`.
- W-1 `TestSetupMakesAReadyWorktree`: `ready "" on ""; want "" on work/one`.
- W-2 `TestNoIdentityRefused`: `want a refusal with cause, expectation and remedy; got <nil>`.
- W-3 `TestNoHooksFolderClearsHooksPath`: `hooks "" (set false); want none, set for this worktree`.
- W-4 `TestInheritedEnvironmentDropped`: `env []; want ["HOME=/home/dev" "LANG=C.UTF-8" "GOFLAGS=-mod=mod"
  "PATH=/usr/local/bin:/usr/bin"]`.
- W-5 `TestDependencyStepPerMarker`: `runs []; want [": go mod download"]` (and the same for uv, npm and the
  folders case).
- W-6 `TestFailedStepLeavesNothing`: `want a refusal with cause, expectation and remedy; got <nil>`.
- W-7 `TestExistingFolderOrBranchRefused`: `want a refusal with cause, expectation and remedy; got <nil>`.
- W-8 `TestFolderOutsideRepository`: `Folder ""; want "/home/dev/.local/state/se/project/worktrees/work-one"`.
- D-2 (`SE_REAL=1`): `ready in ""; want ""`.

## Design output

Outcome: A worker gets a clean, ready workspace in one step, or a clear stop that says what to fix.

Reached on Linux. One call to `worktree.Setup` gives a worktree on its own branch, with the project's hooks and
the dependencies installed. Every failure is a refusal with cause and remedy, and nothing stays behind. The card's
test passes with real Git and Go: `go build` and `go test` pass in the new worktree at the first run. Windows: the
build passes; the run is debt D1.

For the person: nothing new since the bless. The behaviour is the blessed design. The changes below are details
of how the code meets it.

### What was built, and where

- `se/internal/vc/worktree/setup.go`: `Setup`, `Folder`, `Environment`. Tests W-1 to W-8 in `setup_test.go`
  (git fake, programs fake). D-2 in `real_test.go` (`SE_REAL=1`).
- `se/internal/io/io.go`: the version control port has a new group "Worktree" with three calls.
- `se/internal/io/git/worktree.go`: the three calls in the real door and in the git fake. D-1 is a new case of the
  door suite in `contract_test.go`, on the fake and on real Git.
- `se/internal/io/programs/programs.go`: `uv` and `npm` are on the program list (C38: one adapter each).

### How it differs from the design input

- **A third port call, `WorktreeHooks(dir, hooks)`.** W2 named two calls. A hook folder for one worktree is a Git
  setting, and only the door runs Git. So the door sets it.
- **No hooks is the null device, not an empty `core.hooksPath` (W4).** A measurement with Git 2.43 showed that an
  empty value makes Git look for hooks in the worktree's top folder. The door writes `os.DevNull` for "no hooks".
- **The identity is read first (W-1).** W-1 listed it after the hooks. W-2 asks for a refusal before any change, so
  `Setup` reads it before it changes anything.
- **The programs port runs in a folder through a function.** `sio.Programs` has no folder for each call. So
  `Options.Programs` gives the port for a folder and an environment. The real one is `programs.Real{Dir, Env}`.
- **Virtual environment folders of `PATH` (W7).** The OS port has no call that looks for a file. `Setup` drops
  `PATH` folders below `VIRTUAL_ENV` and `CONDA_PREFIX` by itself. The `pyvenv.cfg` check is the `Venv` function,
  which the caller gives.
- **The real door refuses any folder that is there (W8).** Git refuses only a folder that is not empty. The door
  refuses before Git makes the branch.
- **The git fake refuses to delete a branch that a worktree is on**, as Git does.
- **Not ported from quack5 (W2).** Each call is one Git command, so I wrote them from the Git commands. I did not
  attach quackitect.
- **D-2 is in the worktree package**, beside `Setup`, not in the door's folder.
- **The door's list test (`TestAdapters`) names `uv` and `npm` now.** That test is skipped today, because `apt` and
  `winget` are still on the list.

### Removed (DEC-U52)

Nothing. SE had no worktree setup before this package; no old path is left.

### Findings for later packages

- **AB2.1:** give `Programs` as `programs.Real{Dir: dir, Env: env}` and `Folder` with `statedir.Root`. A door must
  give `Venv` (a look for `pyvenv.cfg`), because the OS port cannot look for a file.
- **WE1.2:** reuse `Environment` for the "inherited virtual environment" gap. The git fake's `Worktree(dir)` gives
  the hook setting of a worktree for its tests.
- **Claims and liveness (the dependency review `-dep1`):** this package claims nothing. A claim of the worktree
  folder belongs to the caller, behind its own port, so a move to NATS does not touch `Setup`.
- **The retro's worktree cleanup** (`learn/retro.go` warns that it is not built) can use `RemoveWorktree` and
  `BranchDelete`.
- **A test that runs `go test ./...` in a folder must check the folder first.** In the first red run, an empty
  folder made the D-2 test run its own package again and again. D-2 now stops on an empty folder.
- **`extensions.worktreeConfig` is on for the whole repository** after the first `Setup`. Git older than 2.20 does
  not know it and refuses the repository. RUNME installs a newer Git, so the risk is low.

## Open

None.
