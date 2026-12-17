---
id: VC1.4
title: New project repository
group: VC1
kind: feature
serves: [F4.a, IF6.d]
in: [VC1.1, VC3.1]
do: "Create the Git repository and its GitHub remote for a new project."
out: repository creation
where: [se/internal/vc/create.go]
test: "a new sandbox project has its repository and remote"
estimate_min: 90
---
# VC1.4 New project repository

Outcome: A person or an agent gets a new project's Git repository and its GitHub remote from one request, with no
manual Git or GitHub step.

## For the person

1. `se new <name>` (PS6) asks `vc/write {op: init, name}`. SE makes a private GitHub repository `<your user>/<name>`
   first, then the local repository with the branch `main` and the remote `origin`.
2. Main choice: the GitHub repository is private. Rejected: public by default. You can make it public on GitHub.
3. The remote comes first, so a missing token or a taken name stops the request before any local file is written.
4. Nothing is pushed at creation. The remote stays empty until the first gate pushes (DEC-U82).
5. Each refusal has an ID, a cause and a remedy: a Git repository exists here, no GitHub token, the name is taken.
6. Risk taken: no test writes to GitHub (DEC-U40). The first real repository is made in real use.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | VC1.4 owns `vc/write {op: init}`. The responder of VC1.1 (`vc.Serve`) calls `vc.Create(name)` in `create.go`. | Answers VC1.1 open point 3; the card's `where`. | A separate request name (not in `contracts.cue`). |
| N2 | The forge door gets `CreateRepo(name) (Repo, error)`: `POST /user/repos` with `private: true`, `auto_init: false`. It answers the clone URL and the full name. | IF6.d: a project needs a GitHub remote. Empty, so the local `main` is the first history. | `auto_init: true` (a second first commit to merge). |
| N3 | Order: check that the folder has no `.git`, check the token, create the remote, then `git init -b main` and `git remote add origin <url>`. | Fail early with no local leftovers. | Local first: a failed remote leaves a repository without a remote, which IF6.d forbids. |
| N4 | When the local step fails after the remote exists, the refusal names the remote and says "delete it on GitHub or run se new again in an empty folder with another name". No automatic delete. | Deleting a repository is hard to undo. | Delete the remote on failure. |
| N5 | The port gains `Init(branch)` and `AddRemote(name, url)`, in the real adapter and the fake. | Build a port call only when a package calls it. | `os/exec` in `create.go` (VC1.3 forbids Git outside the port). |
| N6 | Token as VC3.1: `GH_TOKEN`, else `GITHUB_TOKEN`. The owner is the token's user. | One rule for the forge door. | An organization as owner (Open 1). |
| N7 | Error IDs (DEC-U81): `vc.create.exists`, `vc.create.no-token`, `vc.create.name-taken`, `vc.create.local-failed`. The texts of `exists` are those of the `project/new` example. | DEC-U81; the contract's error case. | Generic errors. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Create | PS6 (`project/new`), for the person's `se new <name>` | hub `vc/write` | `request {args: {op: "init", name: <name>}, actor, session}` | `#Answer {text: "<owner>/<name> at <url>; branch main; remote origin", needs_person: false}`, or a refusal (N7) |
| Remote | `create.go` | forge door `forge.Real.CreateRepo(name)`, HTTP `POST /user/repos` | `{name, private: true, auto_init: false}` | `{full_name, clone_url}`, or HTTP 422 (name taken), 401 (token) |
| Local | `create.go` | port `io.VersionControl.Init("main")`, `AddRemote("origin", url)` | - | error or nil |

## Tests

Element tests in `se/internal/vc/create_test.go`, with the Git fake and VC3.1's fake GitHub in memory:

- N-1 `TestNewSandboxProjectHasRepositoryAndRemote` (the card): an empty folder; the answer names the repository;
  the fake has branch `main` and remote `origin` with the fake's clone URL; the fake GitHub holds a private, empty
  repository.
- N-2 `TestExistingRepositoryRefused`: the `project/new` error case: the refusal texts of the contract; no call to
  GitHub.
- N-3 `TestNoTokenRefused`: no token: `vc.create.no-token`; no local change.
- N-4 `TestNameTakenRefused`: 422 from the fake: `vc.create.name-taken`; no local change.
- N-5 `TestLocalFailureNamesRemote`: the Git fake fails `Init`: `vc.create.local-failed` names the remote.
- N-6 `TestNothingPushed`: no push call on the Git fake.
- Contract: the `vc/write` init row and the `project/new` rows that reach `vc/write`, as the instance `vc`.
- Real suite (`SE_REAL=1`): `Init` and `AddRemote` of the real adapter in a temporary folder. No real GitHub call.

## Open

1. Question for the person: should a project live under an organization? Provisional decision: the token's user.
   A later package can add a setting for the owner.
2. Finding for the contracts: no request name covers the remote's creation on the forge, and the `project/new`
   example's `calls` shows only `vc/write init`. That fits N1, but `#Answer` carries the URL only as text.
