---
id: ST1.6
title: Components in se.yaml
group: ST1
serves: [F11.h, F11.j]
in: [ST1.1, VC1.1]
where: [se/internal/settings/components.go]
estimate_min: 150
---
# ST1.6 Components in se.yaml

Outcome: A project names the components it needs in `se.yaml`, and SE finds and installs them by itself. In one
clone, a developer can use a local working copy of a component instead of its release.

## For the person

- Answer to your note: yes, editable is a tag, as you guessed. It is the field `editable: <path>` on the
  component's one entry, not a separate group. But the tag goes into the clone's own file `se.local.yaml`, beside
  `se.yaml`, which Git ignores. The path is true only on one machine, and F11.j keeps the editable record per clone.
- `se.yaml` stays the project's shared file: names, pins, `optional`, `dev`. `se.local.yaml` has the same shape and
  only adds `editable` to an entry. One rule: every fact about a component is a field of its one entry.
- An editable component is not locked: `se.lock` keeps the release of its pin, so a commit of the lock never
  carries one machine's working copy. Another clone, without `se.local.yaml`, gets that release.
- An editable path that does not exist, or has no `component.yaml` of that name, is refused for that clone. SE
  does not quietly fall back to the release: you would run a build you did not ask for.
- Rejected: a group `editable:` (a second list of the same names, which can drift); `editable` in `se.yaml` (a
  committed path breaks other clones and can hold a private user path).
- Still left out: the build against the working copy (ST1.7, a Go workspace) and the install (`RUNME setup`, IN1.8).

## Changed after send-back

The person sent the first version back: the editable mode must be in the design now. Changes:

- New decisions C10 to C15: the tag `editable`, the file `se.local.yaml`, and its rules with the pin, `se.lock`,
  `dev`, one version per name, and a clone where the path does not exist.
- C2 no longer leaves out old SE's `path` pin. `path` becomes the `editable` tag, in the per-clone file.
- The Outcome line, the section "Interfaces", the tests C-8 to C-13 and `estimate_min` are new.
- ST1.7 keeps the build against the working copy. ST1.6 now reads the tag, checks it, and puts it into the plan.

## Hub decision

No change from DEC-U46.

## What the package does

It reads the components list of `se.yaml` and the `editable` tags of `se.local.yaml`. It finds each component on
the clone's remotes, chooses the release its pin admits, and records the choice in `se.lock`. It resolves the tree
of components (a component's own `se.yaml` list), with the development-only rule. It replaces each editable
component in the install plan by its working copy. It gives the install plan to `RUNME setup`; it installs nothing.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Port old SE's `docs/components.md` (on old SE's `main`) to YAML: the mark `component.yaml` with `name` and `help`; releases are tags `v<major>.<minor>.<patch>`; finding goes through the remotes, `origin` first, then the others in Git's order; the repository named `<name>` beside each remote's repository; the first owner whose release carries the mark and fits the pin wins. | DEC-U11: reuse a working design, in YAML (C10). | A registry or an index service: outside the machine and the project. |
| C2 | `se.yaml`: `components: {<name>: {version: "^1.4", optional: true, dev: true}}`. `version` is the pin (a range of release tags, the old syntax). Absent `optional`: required. Old SE's `path` pin becomes the `editable` tag (C10). | F11.h; old design's `[components]`. | `ref` pins of old SE: a `ref` pins to a branch, which is not a release. |
| C3 | `se.lock` (YAML, committed): per component the chosen version, the commit, and the remote it came from. `Pin` writes it; a pin that the lock already meets is not resolved again. | DEC-U11 names a lock file. A clone gets the same versions. | Write the commit into `se.yaml`: the person's file would change on every update. |
| C4 | Development only: the `dev` entries of the root clone's `se.yaml` are resolved; the `dev` entries of any component's own list are skipped. | F11.h: a development-only one is installed only in its host's own clone (DEC-U12). | A setting per machine: the rule follows from the tree. |
| C5 | Resolution is recursive with one version per name: a name the tree reaches twice must have one release that every pin admits; else it fails, naming both paths and both pins. A name already on the path is that host. | Old design, "Several hosts, one tree". | Two versions side by side: the record DEC-U11 keeps old SE's rule. |
| C6 | The version control port gets three reads: `RemoteTags(url)` (`git ls-remote --tags`), `ShowRemote(url, tag, path)` (one commit, no history, one file), and `Tracked(path)` for C11. The real door and the fake have them. | Finding needs no clone and no API (old design). Only the door runs Git. | The GitHub API: blocked in cloud sessions (old design's measurement), and Git-host bound. |
| C7 | A remote that cannot be read is one warning naming the remote and Git's message, and finding goes on. A required component found nowhere is refused with Q5: the name, the remotes tried, and the remedy (add a remote of the owner that has it). An optional one found nowhere is a warning. | Old design; A27's fallback names the missing credential. | Stop at the first unreadable remote. |
| C8 | Each installed component becomes the setting `component.<name>`, on by default (ST1.1's finding). ST1.6 gives the list; ST1.1's `Params` already maps it. An editable component gets the same key. | One rule for components and settings. | A second key for editable ones. |
| C9 | The listing of every owner's offers (old design, through the API) is not built. | Not in the card; it needs the GitHub API. | |
| C10 | Editable is a tag: the field `editable: <path>` on a component's entry. The entry is written in `se.local.yaml`, at the clone's root, with the same shape as `components:` of `se.yaml`. A relative path is taken from the clone's root. | The person's note: a tag, not a group. One entry per name holds every fact about it, as `optional` and `dev` do. | A group `editable: [names]` or `editable: {name: path}`: a second list of the same names. It can name a component that `se.yaml` dropped, and C5 must merge two lists. |
| C11 | `se.local.yaml` holds only `components.<name>.editable`. Any other key there is refused with Q5, naming `se.yaml` or `cfg set` as the place. `se.yaml` with `editable` is refused with Q5, naming `se.local.yaml`. `se.local.yaml` that Git tracks is refused, with the remedy `git rm --cached se.local.yaml` and an ignore line. | `se.yaml` stays the project's shared file (DEC-U13). F11.j: the editable record is per clone. A user path in a commit is private data (PC1). | Editable in `se.yaml`: a committed path fails on every other machine. A third settings layer in `se.local.yaml`: ST1.1 has two layers, and no need for a third is known. Only the install record (JSON, written by the installer): the person cannot read or edit it. |
| C12 | The pin and `se.lock` ignore the tag. Resolution and `se.lock` are computed as if no entry were editable. The install plan then replaces each editable component by its working copy. `se.lock` never holds a working copy, nor a component that only a working copy needs. | A commit of `se.lock` from a developer's clone stays true for every other clone. The pin stays the contract for the release. | Lock the working copy's commit: it changes with every edit, and the commit may exist only on one machine. |
| C13 | One version per name: an editable component is the one version of its name in this clone's tree. Every pin on that name is taken as met, and the plan says "editable, pin not checked". Its dependencies come from the working copy's own `se.yaml`. A dependency new there, or with a pin that differs, is resolved with C1 and C5, put into the plan, but not into `se.lock`. A conflict is refused as in C5, naming the working copy. | A working copy has no release tag, so no pin can check it. Its own list is the one the developer edits. | Check the pin against the nearest tag of the working copy: it refuses most work in progress. Two versions side by side: C5. |
| C14 | `dev` and the tag: the tag works on any entry of the tree, `dev` ones of the root too. A working copy's own `dev` entries are skipped (C4): it is a component, not the root. SE itself counts as an entry of every tree, so `se: {editable: .}` works in SE's own clone (Story 9). A tag for a name the tree does not reach is refused with Q5, with the remedy to add the name to `se.yaml`. | C4 stays one rule. Story 9 runs SE from its own working tree. | Read a working copy's `dev` entries: the developer's clone is the root, not the working copy. |
| C15 | A path that does not exist, or a folder without `component.yaml` of the same name, is refused with Q5 for that clone: the name, the path, and two remedies (fix the path, or remove the tag). There is no silent use of the release. A clone on another machine has no `se.local.yaml` (Git ignores it), so it gets the release from `se.lock`. | The developer asked for the working copy; a quiet release runs the wrong build. The refusal stays in one clone. | Fall back to the release with a warning: a warning is easy to miss, and the test results then lie. |

## Interfaces

- **`RUNME setup` (IN1.8) calls `settings.Components(x, root)`.** In: the modules and the clone's root. Out:
  `Plan{Items []Item, Refused, Warnings []*msg.Refusal}`. `Item{Name, Version, Commit, Remote, Editable, Path, Dev,
  Optional, Via []string}`. `Via` is the path of hosts that reached the name. An editable item has `Editable: true`,
  `Path`, and no `Version` or `Commit`. A refusal stops the install; a warning does not.
- **`RUNME setup` (IN1.8) calls `settings.Pin(x, root)`.** It resolves the pins that `se.lock` does not meet, writes
  `se.lock`, and gives the plan as `Components` does. The tag has no effect on `se.lock` (C12).
- **ST1.7 reads the plan.** It builds each item with `Editable: true` against its `Path` (Go workspace). ST1.6 does
  not build.
- **The person or an agent writes `se.yaml`** (`components:`) by hand or through `cfg set --project` (ST1.2). Each
  entry: `version` (text, a range), `optional` (bool), `dev` (bool).
- **The person writes `se.local.yaml`** by hand, or through `RUNME setup install --editable <path> <name>` (ST1.7,
  IN1.8). Each entry: `editable` (text, a path). Nothing else.
- **`se.lock`** (file, committed): `components: {<name>: {version, commit, remote}}`. Written only by `Pin`.
- **The version control port** (door `se/internal/io/git/`): `Remotes() []Remote`, `RemoteTags(url) ([]Tag,
  error)` (the `Tag` type of `Tags`), `ShowRemote(url, tag, path) ([]byte, error)`, and `Tracked(path) (bool,
  error)` (`git ls-files --error-unmatch`) for C11. For a working copy, the files door reads `<path>/component.yaml`
  and `<path>/se.yaml`.
- **ST1.1's resolver** skips the top key `components` of `se.yaml`, as it skips `steps` and `template`. Today it
  refuses it as an unknown key. ST1.6 adds it to `skipped()`.
- **The hub:** no message, no contract row for ST1.6.

## Ports and message types

- `sio.VersionControl`: `Remotes`, and the new `RemoteTags`, `ShowRemote`, `Tracked`.
- The `se-yaml` door of ST1.1 (read), a read of `se.local.yaml` through the files door, and a write of `se.lock`.
- `msg.Refusal` for every Q5 problem.

## Tests

`se/internal/settings/components_test.go` (Git fake with two bare remotes, a files fake for working copies):

- C-1 `TestFoundOnRemoteAndPinned` (the card): `obs` on `origin`'s owner is found, the newest release that `^4.0`
  admits is chosen, and `se.lock` holds its version, commit and remote.
- C-2 `TestDevOnlyInHostsOwnClone` (the card): the root's `dev` entry is resolved; a component's own `dev` entry is
  not.
- C-3 `TestOriginFirst`: two owners offer `obs`; `origin`'s wins.
- C-4 `TestNoMarkIsNoComponent`: a release without `component.yaml` is skipped.
- C-5 `TestPinsWithNoCommonRelease`: refused, naming both paths and pins.
- C-6 `TestUnreadableRemoteWarns` and `TestRequiredMissingRefused`, `TestOptionalMissingWarns`.
- C-7 `TestLockMetIsNotResolvedAgain`.
- C-8 `TestEditableReplacesTheRelease`: `obs: {editable: ../obs}` in `se.local.yaml`; the plan has `obs` from the
  path, and `se.lock` is the same as without the tag.
- C-9 `TestEditableDependenciesNotLocked`: the working copy needs `vale` that the release does not; `vale` is in the
  plan, not in `se.lock`. A pin conflict of the working copy is refused, naming it.
- C-10 `TestEditableMeetsEveryPin`: two hosts pin `obs` to `^4.0` and `^4.2`; with the tag, no pin check and one
  `obs` in the plan.
- C-11 `TestEditablePathMissingRefused`: a missing path, and a path with another component's mark, are each refused
  with name, path and both remedies.
- C-12 `TestEditableOnlyInLocalFile`: `editable` in `se.yaml`, another key in `se.local.yaml`, a tracked
  `se.local.yaml`, and a tag for a name outside the tree are each refused with Q5.
- C-13 `TestSEEditableInItsOwnClone` (Story 9): `se: {editable: .}` gives `se` from the clone's root.

In `se/internal/settings/resolve_test.go`: `TestComponentsKeyIsSkipped`: `components:` in `se.yaml` gives no
refusal.

Door suite (`se/internal/io/git/`, fake and `SE_REAL=1` on bare repositories in a temporary folder): `RemoteTags`,
`ShowRemote` and `Tracked`.


## Red

The new reads of the version control door were stubs (`ErrNotImplemented`); `Components`, `Pin`, `ReadLock`,
`parsePin` and `parseVersion` gave nothing.

- Door suite, fake and real: `remote tags: [] not implemented, want v1.0.0 at <id> and v1.1.0 at <id> (the
  commits, peeled)`; `tracked a.md: false not implemented, want true`.
- C-1 `TestFoundOnRemoteAndPinned`: `se.lock obs: {Version: Commit: Remote:}, want {Version:4.2.1 ...}`.
- C-2 `TestDevOnlyInHostsOwnClone`: `plan "", want bench obs style: the root's dev entry, not obs's`.
- C-3 `TestOriginFirst`: `obs from  , want origin's owner a, 4.0.0`.
- C-4 `TestNoMarkIsNoComponent`: `obs , want 4.0.0: 4.1.0 has no mark, 4.2.0 names another`.
- C-5 `TestPinsWithNoCommonRelease`: `refused 0, want 1`.
- C-6 `TestUnreadableRemoteWarns`: `obs not found on alpha's owner: []`; `TestRequiredMissingRefused`: `want one
  refusal and no item`; `TestOptionalMissingWarns`: `want one warning and no item`.
- C-7 `TestLockMetIsNotResolvedAgain`: `lock moved to []; the pin ^4.0 met 4.0.0 already`.
- C-8 `TestEditableReplacesTheRelease`: `obs {Name: ... Editable:false Path: ...}, want editable from /w/obs`.
- C-9 `TestEditableDependenciesNotLocked`: `vale, which the working copy needs, is not in the plan`.
- C-10 `TestEditableMeetsEveryPin`: `without the tag, the pins conflict: want one refusal, got` none.
- C-11 `TestEditablePathMissingRefused`: `want one refusal` (both cases).
- C-12 `TestEditableOnlyInLocalFile`: `se.local.yaml is not a machine-local path: Git could take it`, and `want one
  refusal` in each of the five cases.
- C-13 `TestSEEditableInItsOwnClone`: `se {Name: ... Editable:false ...}, want editable from /w/app`.
- `TestPinSyntax`: `^4.0 admits 4.0.0: false, want true` (and every other admitted version); `pin "four": no
  error` (and the other bad pins).
- `TestLockFileShape`: `not found`.
- `TestComponentsKeyIsSkipped`: `refused: se.yaml sets components.obs.version, which no element registers`. Its first
  form called only `ParseProject` and passed on the stub: unknown keys are refused in `Resolve`. The test now calls
  both.

A mutation check after green: each of these rules, switched off, fails at least one test: the `dev` rule, the
editable tags, the lock from the release run only, the pin check skipped for a working copy, the start again for a
common release, origin first, the tracked check, the reuse of the lock.

## Output

### For the person

- Built as blessed: `se.yaml` lists the components, `se.local.yaml` holds the per-clone `editable` tags, and
  `se.lock` keeps the releases. A working copy never reaches `se.lock`.
- One change from the blessed text: a remote that cannot be read is named only when the component is found
  nowhere. An owner without that repository looks unreadable to Git, so a warning for each would be noise.
- Nothing is installed yet: the install is IN1.8, the build against a working copy is ST1.7.
- Risk taken: SE's own repository has no `component.yaml` today, so `se: {editable: .}` (Story 9) is refused there
  until one is added.

Outcome: A project names the components it needs in `se.yaml`, and SE finds and installs them by itself. In one
clone, a developer can use a local working copy of a component instead of its release.

**Reached in part.** SE now finds each component, chooses its release, keeps it in `se.lock`, and gives the install
plan with the working copies. The install itself is IN1.8, and the build against a working copy is ST1.7. Until
both are built, nothing is installed.

**Built.**

- `se/internal/settings/components.go`: `Components(x, root)` gives the plan; `Pin(x, root)` writes `se.lock` and
  gives the plan; `ReadLock`. The pin syntax of old SE, the finding on the remotes, the tree with one version per
  name, the `dev` rule, and the editable tags of `se.local.yaml` with all checks of C10 to C15.
- `se/internal/settings/components_test.go`: C-1 to C-13, `TestPinSyntax`, `TestLockFileShape`.
- `se/internal/settings/resolve.go`: `components` is a skipped top key; `resolve_test.go`:
  `TestComponentsKeyIsSkipped`.
- The version control door (`se/internal/io/`, `io/git/`): `RemoteTags`, `ShowRemote` and `Tracked`, in the real
  door and the fake, with two new rows in the contract suite. The fake has `Release`, a helper that publishes a
  release of another repository for a test.
- `se/internal/io/files/files.go`: `se.local.yaml` is a machine-local path (`files.Local`), so the door never
  commits it, and a new project's `.gitignore` gets the line. `se.lock` is owned by `ST1 Settings`.

`gofmt`, `go vet ./...` (Linux and Windows) and `go test ./...` in `se/` pass, the old tests included. The door
suites of `io/git` and `io/files` pass with `SE_REAL=1`.

**Reused.** Old SE's `docs/components.md` (finding, the mark, one version per name, the host on the path) and
`docs/modules.md` (the pin syntax, the machine-local file that wins over finding and is never committed). The
machine-local paths of C41 (`files.Local`) carry the "never committed" rule; no new mechanism.

**Differences from the design input.**

- The call is `settings.Components`, not `settings.Plan`: `Plan` is the type of its answer.
- C7: an unreadable remote is named only when the component is found nowhere: in the refusal of a required one, in
  the warning of an optional one. A component found on a later owner gives no warning. The usual case is an owner
  without that repository, which Git reports as unreadable; a warning for each would be noise (DEC-U62).
- C5: when a second pin does not admit the release already chosen, but another release fits every pin, the run
  starts again with both pins. Only when no release fits both is it refused.
- `Pin` writes no `se.lock` while the release tree has a refusal: a partial lock would be wrong for every clone.
- A remote that is a local path offers components too. Old SE's finding skipped it; the tests and the door suite
  use local bare repositories.
- `Tracked` uses `git ls-files`, not `--error-unmatch`: no output is "not tracked", with no error to read.

**Findings for later packages.**

- IN1.8: call `Pin` on install and update, then `Components`; stop on `Refused`, show `Warnings`. Install each item
  with `Commit` from `Remote`; hand each `Editable` item to ST1.7.
- ST1.7: build each `Editable` item from `Path` (a Go workspace). `RUNME setup install --editable <path> <name>`
  writes the tag into `se.local.yaml`; the person may also write it by hand.
- Story 9: SE's own repository needs a `component.yaml` with `name: se` at its root for `se: {editable: .}`. Today
  it has none, so the tag is refused there (C15).
- A working copy outside the repository, the installation, the temp folder and the home folder is refused by the
  files door. Such a path is rare; the refusal names the area rule.
- DEC-U67: the rename of `io/git` to `io/vcs` takes the three new reads with it.

## Open

1. **The name `se.local.yaml` (C10).** Kept as the blessed design says. Question for the person: is another name
   or place better, for example under the installation folder?
