---
id: IO1.1
title: Doors named by role
kind: feature
in: [AT1.5, IS1.1, PG1.2, PG3.1]
where: [se/internal/io/]
estimate_min: 45
---
# IO1.1 Doors named by role

**Outcome:** Every door is named by what it does, so a new product behind a door changes no name outside it.

## For the person

- Pure renaming, no new behaviour: the Git door becomes `vcs`, the GitHub door becomes `forge`, and every other door
  named after a product gets a name by its role.
- One choice for you: the two new names, `vcs` (version control) and `forge` (the code host with issues and pull
  requests). Other names I considered: `history` and `host`.
- Risk: every open branch that touches a door must follow the rename. So it starts only after the branches now in
  build are merged, and no old name stays as an alias (DEC-U52, DEC-U66).

## Plan

- Rename `se/internal/io/git` to `se/internal/io/vcs`, and every use.
- In `ports.yaml` and the contracts: `git` becomes `vcs`, `git-host` becomes `forge`.
- Check every other door and outside thing for a product name, and rename it by role.
- No alias, no old name kept (DEC-U52, DEC-U66).
- Starts after the branches in build are merged, so that no branch has to follow a moving name.

## Changes at bless

None: the person blessed the design input with no change text.

## Interfaces

- No new way in or out. The Go package `se/internal/io/vcs` replaces `se/internal/io/git`, with the same
  `Real`, `Fake` and `RealIdentity` types. Every element gets the version control port as `IO.VCS` (was `IO.Git`).
- The outside things of `ports.yaml`: `vcs` (was `git`, owned by `vc`) and `forge` (was `git-host`, owned by `vc`
  and `work`). The contract examples of `contracts.cue` name the same outside things.

## Tests

- `TestDoorsNamedByRole` (`se/internal/io/roles_test.go`): no folder under `internal/io` has a product name;
  `vcs` and `forge` are there.
- `TestIOFieldsNamedByRole` (same file): no field of `IO` has a product name; `IO.VCS` is the `VersionControl`.
- `TestOutsideThingsNamedByRole` (`se/internal/hub/roles_test.go`): the embedded `ports.yaml` has no outside thing
  `git`, `git-host` or `github`, and has `vcs` and `forge`.

## Red

- `roles_test.go:38: door internal/io/git is named by a product: name it by its role (DEC-U67)`
- `roles_test.go:44: no door internal/io/vcs`
- `roles_test.go:54: field IO.Git is named by a product: name it by its role (DEC-U67)`
- `roles_test.go:58: IO has no field VCS of type VersionControl`
- `roles_test.go:21: outside thing "git" of ports.yaml is named by a product: name it by its role (DEC-U67)`
- `roles_test.go:21: outside thing "git-host" of ports.yaml is named by a product: name it by its role (DEC-U67)`
- `roles_test.go:26: ports.yaml has no outside thing "vcs"` (and the same for `"forge"`)

## Design output

### For the person

- Outcome reached: the version control door is `vcs` and the code host door is `forge`, in the code and in the
  contracts. A new product behind either door changes no name outside the door.
- What you accept: the names `vcs` and `forge` everywhere, with no alias and no old name kept.
- One choice I took: a program that the programs door runs by its own name (`go`, `vale`, `git-cliff`, `jj`) keeps
  that name. Its name is how SE calls it, so it is not a door.
- Risk: a branch that is open now and still imports `se/internal/io/git` or uses `IO.Git` will not build after this
  merge. The fix is a rename only.

### What was built

- `se/internal/io/git` moved to `se/internal/io/vcs`, package `vcs`. 49 importers follow.
- The field that holds the version control port is `VCS` in `io.IO`, `vc.Records`, `worktree.Options`,
  `worktree.CheckOptions`, `sandbox.Options` and `data.Doors` (renamed with gopls, so only these fields changed).
- The boundary check's folder constant is `boundary.VCSPort` = `internal/io/vcs/`. The rule text in
  `registry/manifests/checks.yaml` and its fixture name the version control port.
- `ports.yaml`: outside things `vcs` and `forge`. `contracts.cue`: 3 examples name `outside: vcs`, 5 name
  `outside: forge`. `contracts.json` and `contracts.md` regenerated with `contracts63.py`; the copies in
  `se/internal/hub/contracts/` are equal again.
- `ch6/i2/packages.yaml`: the `where` of VC1.1 and VC1.2 names `io/vcs`; the `where` of VC3.1 and VC3.2 names
  `io/forge` (VC3.2 is still open and named `io/github`).
- `ch8/blockscan` maps C37 to `internal/io/vcs`.
- The three role tests above. `gofmt`, `go vet` and `go test ./...` in `se/` pass; `SE_REAL=1` passes for
  `internal/io/...`, `internal/vc/...` and `internal/checks/boundary`.

### Differences from the design input

- I changed `contracts.cue`. The design input says "the contracts", and DEC-U67 names this package for the rename.
  `contracts63.py` checks that each outside thing of an example is in the instance's `io`, so `ports.yaml` alone
  cannot change.
- Other doors: `files`, `programs`, `harness`, `clock`, `osdoor`, `releases`, `statedir`, `watch`, `logfile` and
  `forge` are named by role already. No other door changed. No `model` door exists yet.
- Names that stay on purpose: the boundary check `boundary.git` and `boundary.Git` are about the git program
  itself (only the `vcs` door may run it), so the product name is its subject. Local variables that hold a Git fake
  in tests (`w.git`) stay.
- Old package files of chapter 7 and the book name `io/git`. They are records of what was built then, so they stay.

### Findings for later packages

- `contracts63.py` already failed before this package: the outside thing `git-host` (now `forge`) has two owning
  I/O modules, `work` and `vc`. The rule says one. MSG1.6 or a later forge package must choose one owner.
- The IO1.1 card is not in `ch6/i2/packages.yaml`. The card exists only on the issue.
- The outside thing `obs` is the name of SE's own page tool. It is not a door to a product that can change, so I
  did not rename it. If the person sees it as a product, a later package can name it `pages`.
- The `what` text of `vcs` and `forge` says "Git today" and "GitHub today": the product shows only as the present
  adapter.

### Time

- **Work:** 30 minutes: tests, the rename, contracts, the package file.
- **Overhead:** 15 minutes: reading the brief and the records, installing cue and gopls, merging, running the suite.
- **Lost:** 5 minutes: a sed rule renamed fields `x.git.` too, which I had to revert.

## Port to night

- The rename is done again on night's code: every import of `se/internal/io/git`, every `IO.Git` and every `Git:`
  field of the doors now say `vcs` and `VCS`. That includes files night added after this package, such as
  `app/release.go`, `app/work.go` and `settings/components.go`.
- Night's door table `boundary.DoorOutside` (B5) follows: the door `vcs` leads to `vcs`; the doors `forge` and
  `releases` lead to `forge`. Its test uses the new names.
- `se/internal/msg/contracts.cue` is a copy of `ch6/i2/contracts/contracts.cue` (MSG1.4). It is copied again. The
  generated Go types do not change. The `contracts.json` copies stay deleted, as on night.
- `TestOutsideThingsNamedByRole` reads the ports through night's `hub.Embedded()`, which now also gives an error.
- The paths of VC1.1, VC1.2, VC3.1 and VC3.2 in `ch6/i2/packages.yaml` name `io/vcs` and `io/forge` again.
