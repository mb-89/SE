---
id: ST1.6
title: Components in se.yaml
group: ST1
serves: [F11.h]
in: [ST1.1, VC1.1]
where: [se/internal/settings/components.go]
---
# ST1.6 Components in se.yaml

For the person:

- A project lists the components it needs in `se.yaml` under `components:`, by name, each with its pin (a version
  range). An entry may be `optional`, or `dev` (development only). No address is written: SE finds each component
  on the clone's own Git remotes, `origin` first.
- A component is a repository with a `component.yaml` mark, and its releases are its `v` tags. This is old SE's
  component design, now in YAML (DEC-U11).
- A development-only component is installed only in the clone of the project that lists it. Example: SE's
  benchmark is in SE's own clone, never in a project that uses SE.
- The exact version and commit chosen for each pin are kept in a lock file, `se.lock`, committed with the project.
- Left out: the install itself (only `RUNME setup` installs, IN1) and the editable mode.
- Rejected: addresses in `se.yaml` (a clone of a fork would fetch from the original); one version per machine.

## Hub decision

No change from DEC-U46.

## What the package does

It reads the components list of `se.yaml`, finds each component on the clone's remotes, chooses the release its
pin admits, and records the choice. It resolves the tree of components (a component's own `se.yaml` list), with
the development-only rule. It gives the install plan to `RUNME setup`; it installs nothing.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Port old SE's `docs/components.md` (on old SE's `main`) to YAML: the mark `component.yaml` with `name` and `help`; releases are tags `v<major>.<minor>.<patch>`; finding goes through the remotes, `origin` first, then the others in Git's order; the repository named `<name>` beside each remote's repository; the first owner whose release carries the mark and fits the pin wins. | DEC-U11: reuse a working design, in YAML (C10). | A registry or an index service: outside the machine and the project. |
| C2 | `se.yaml`: `components: {<name>: {version: "^1.4", optional: true, dev: true}}`. `version` is the pin (a range of release tags, the old syntax). Absent `optional`: required. | F11.h; old design's `[components]`. | `ref` and `path` pins of old SE: `path` is the editable mode (a later package); `ref` pins to a branch, which is not a release. |
| C3 | `se.lock` (YAML, committed): per component the chosen version, the commit, and the remote it came from. `Pin` writes it; a pin that the lock already meets is not resolved again. | DEC-U11 names a lock file. A clone gets the same versions. | Write the commit into `se.yaml`: the person's file would change on every update. |
| C4 | Development only: the `dev` entries of the root clone's `se.yaml` are resolved; the `dev` entries of any component's own list are skipped. | F11.h: a development-only one is installed only in its host's own clone (DEC-U12). | A setting per machine: the rule follows from the tree. |
| C5 | Resolution is recursive with one version per name: a name the tree reaches twice must have one release that every pin admits; else it fails, naming both paths and both pins. A name already on the path is that host. | Old design, "Several hosts, one tree". | Two versions side by side: the record DEC-U11 keeps old SE's rule. |
| C6 | The version control port gets two reads: `RemoteTags(url)` (`git ls-remote --tags`) and `ShowRemote(url, tag, path)` (one commit, no history, one file). The real door and the fake have them. | Finding needs no clone and no API (old design). Only the door runs Git. | The GitHub API: blocked in cloud sessions (old design's measurement), and Git-host bound. |
| C7 | A remote that cannot be read is one warning naming the remote and Git's message, and finding goes on. A required component found nowhere is refused with Q5: the name, the remotes tried, and the remedy (add a remote of the owner that has it). An optional one found nowhere is a warning. | Old design; A27's fallback names the missing credential. | Stop at the first unreadable remote. |
| C8 | Each installed component becomes the setting `component.<name>`, on by default (ST1.1's finding). ST1.6 gives the list; ST1.1's `Params` already maps it. | One rule for components and settings. | |
| C9 | The listing of every owner's offers (old design, through the API) is not built. | Not in the card; it needs the GitHub API. | |

## Ports and message types

- `sio.VersionControl`: `Remotes`, and the new `RemoteTags`, `ShowRemote`.
- The `se-yaml` door of ST1.1 (read), and a write of `se.lock` through the files door.
- No hub message; no contract row for ST1.6.

## Tests

`se/internal/settings/components_test.go` (Git fake with two bare remotes):

- C-1 `TestFoundOnRemoteAndPinned` (the card): `obs` on `origin`'s owner is found, the newest release that `^4.0`
  admits is chosen, and `se.lock` holds its version, commit and remote.
- C-2 `TestDevOnlyInHostsOwnClone` (the card): the root's `dev` entry is resolved; a component's own `dev` entry is
  not.
- C-3 `TestOriginFirst`: two owners offer `obs`; `origin`'s wins.
- C-4 `TestNoMarkIsNoComponent`: a release without `component.yaml` is skipped.
- C-5 `TestPinsWithNoCommonRelease`: refused, naming both paths and pins.
- C-6 `TestUnreadableRemoteWarns` and `TestRequiredMissingRefused`, `TestOptionalMissingWarns`.
- C-7 `TestLockMetIsNotResolvedAgain`.

Door suite (`se/internal/io/git/`, fake and `SE_REAL=1` on bare repositories in a temporary folder): `RemoteTags`
and `ShowRemote`.
