# Components and modules

## Modules

A repository pulls the parts it builds with (kern, obs, styles, other repositories) as
**components**, each found by its name on the checkout's remotes and pinned to a commit or a
semantic version range ([docs/components.md](components.md) owns the design).
`scripts/se_modules.py` implements this section; its invocation is in [Commands](running.md#commands).

### `se.toml`

The host, the repository that uses them, lists its components in `se.toml` at its root, by name,
under `[components]` (se 6 renamed it from `[modules]`, which is refused naming the rename):

```toml
[components.obs]
ref = "<40-hex commit SHA>"                  # the pin
path = "skills"                              # optional: the part of the component that is used

[components.style]
version = "^1.4"                             # in place of ref: a semver range of its release tags
optional = true                              # the host works without it; absent: required

[components.kern]
go = "components/go.mod"                     # in place of ref: the version that go.mod requires
```

| Key | Meaning |
|---|---|
| `ref` | the pin, a full commit SHA. Any commit on the component's `main` can be pinned, not only releases; `update` moves it. |
| `version` | in place of `ref`, a semantic version range of the component's release tags `vMAJOR.MINOR.PATCH` ([Project settings](settings.md#project-settings) says how a component releases): `^1.4` (1.4.0 up to 2.0.0), `~1.4.2` (up to 1.5.0), `1.4` (any 1.4.x), `1.4.2` (exactly), or `>=1.2,<2` as `pyproject.toml` declares one (1.2.0 up to 2.0.0). An entry pins one of `ref`, `version` and `go`. |
| `go` | in place of `ref` and `version`, for a Go module: `true` (the root's `go.mod`) or a relative path to a `go.mod`. The pin is the exact version that `go.mod` requires of the module path `<name>` (`require kern v0.14.1`), resolved to the tag `v<version>` and cached in `se.lock` as a range is; a `go.mod` without that require, or a version no owner tags, is refused. `update <name>` refuses and names the `go.mod` line to change instead (`update --all` leaves it as it is). A local checkout's version is its `release.toml` `version`. |
| `optional` | `true` marks a component the host works without: `sync` names one no owner offers in one line and goes on. An entry without it is required, and a required one missing fails, naming its path from the root, the remotes read and the remedy. SE's own `se.toml` declares kern, obs and obs-html so, which every start loads from SE's root ([required components](boot.md#required-components)). |
| `path` | optional relative directory inside the component; without it the whole component is used. |
| `url` | refused: an entry names no address, since a component is found by its name. A machine that needs another place says so in the machine-local file below. |
| `se.lock` | next to `se.toml`, it records, as `[components.<name>]`, the release each `version` range and `go` pin of the tree chose, with its version and commit; `sync` and `update` write it. A local cache, never committed ([The lock](#the-lock)). |
| Component names | the name of the component's repository, compared without case: 1 to 32 letters, digits and `-`, starting with a letter or digit. Other keys are errors. |
| The component `se` | refused: a project holds no se pin, as se works on every project at the se version that runs ([docs/method.md "The pin"](method.md#the-pin)). `[components.se]`, or the old `[modules.se]`, fails naming its removal with its `se.lock` entry; the start's quiet `sync` says so in one line and goes on. |

A common repository lists only components that are public. Work-only components on private hosts
are listed the same way, in a work repository that uses the common ones; a common repository never
names them.

#### Finding a component

`sync` and `update` find each name as [docs/components.md "Finding a component"](components.md#finding-a-component)
says, reading only the checkout's own Git configuration:

- The remotes: `origin` first, then the others in the order Git lists them; each remote's host
  and owner come from its address (`scripts/se_home.py`); a local path offers nothing.
- The mark: on `github.com` the owner's repositories with the topic `component` are listed once
  per run, with the login of `GH_TOKEN` or `GITHUB_TOKEN` where one is set. The repository named
  like the component is reached as its remote is, with its name in place of the remote's.
- An owner the host cannot list is one line, and finding goes on with the next owner. On a host
  SE lists nothing of, or where the listing cannot be read, the repository beside the remote is
  read directly, its mark unchecked, in one line. `SE_COMPONENT_LISTING=off` does so everywhere.
- The releases: its `v` tags, read without fetching objects (`git ls-remote --tags`); the first
  owner that offers a release the pin admits wins, and its highest admitted release is taken.

A clone already at its cached commit is used without asking any remote, except by `sync --fresh`.
A found release whose tag points to another commit than `se.lock` records is refused, naming both
commits and `se_modules.py update <name>`, so a stand-in never replaces a cached component silently.

Another owner's components join by adding any one of that owner's repositories as a remote; a fork
named like a component under such an owner stands in for it where the pin admits its release.

#### The lock

No repository commits a lock file: `se.lock` and `uv.lock` are ignored local caches. A declared range
and its major say what is compatible; every suite run takes the newest release each admits and tests
with it, and a failure after a move says what to look at.

- Every suite run resolves again before its setup (`work_tickets.py suite`, `resolve_dependencies`):
  `se_modules.py sync --fresh` places each range at the newest release it admits, whatever the cache
  records, and `uv lock --upgrade` does so for a `pyproject.toml`'s packages.
- Third-party Python releases are resolved once they are 7 days old: `pyproject.toml` `[tool.uv]`
  `exclude-newer = "7 days"`. A release of our own repositories is resolved at once: a component by
  its tag, a Python package of ours by its entry `false` in `exclude-newer-package`.
- The suite's verdict is keyed by the resolved versions beside the tree hash (`scripts/verdicts.py`),
  so a dependency that moved on the same tree finds no verdict, and no push stands on a stale one.
- A failed run names each dependency that moved since the last passing run on the integration
  branch, with both versions, or says where none is recorded.
- The commit hook refuses a commit whose tree holds either file, naming `git rm --cached`
  (`scripts/commit_checks.py`), and SE's hygiene a tracked one (its check `lock-files`).
- `go.sum` stays committed: it holds checksums, not choices, and the Go tools need it.
- CI and the docs build sync so (`.github/workflows/check.yml`, `docs.yml`); obs's adapter `obs-html`
  and the components it requires install at the versions the cache holds, requirements first
  (components/render/obs `LockedComponents`).

#### Candidates before the tag

A component's release proves its consumers still pass before it tags: for each consumer it runs,
in that consumer's checkout, `se_modules.py candidate <name> <tag|branch|commit> [-- <command>]`.

- It places the component of the consumer's tree at the candidate, runs the command (default
  `se.toml` `[tests] command`), and places it back at the commit `se.lock` caches.
- The candidate's identity reaches the command's setup; a check that moves the candidate is refused,
  even if the command passes. SE's suite keeps kern at that candidate while it runs.
- `se.toml` and `se.lock` stay as they are; the exit code is the command's, and one line names
  the consumer, the candidate, the verdict and the command.
- A red consumer blocks a release that is not breaking; a breaking release instead files a
  migration issue in each red consumer, beside its section of the upgrade guide.

#### SE's own surface

Sessions and tools call SE's scripts at the se that runs, on every project at once, so each
script's commands and options are SE's public surface; `scripts/api_surface.py` owns how it is read and checked.

- `docs/api-surface.toml` lists them, generated from the scripts' code (`api_surface.py
  write`); an entry whose help starts with "Deprecated" is marked deprecated there.
- Deprecate before removing: the proof diffs it against the integration branch and refuses a
  removed entry the base did not mark deprecated. `deliver` and `integrate` run it before their
  suites, and CI's field-report step on the pull request, so a delivery learns it first.
- An honest version: it also refuses a removal the field report names on no `**Breaking:**` line,
  which makes the release major ([Release kind](../guidance/work/delivery/02-release-kind.md)).

#### The tree

Resolving is recursive: each placed component's own `se.toml` `[components]`, read from its
release (a local checkout's working tree), is resolved the same way, and every component of the
tree is placed in the root's `.se/modules/<name>`. A release whose `se.toml` lists no
`[components]` lists none.

- One version per name: a name the tree reaches twice is one component, and each host's pin must
  admit its release; where they admit a common one the newest is taken, else `sync` fails naming
  both paths and both pins.
- A name already on the path is that component: an entry that names a host above it on the path,
  the root included, is that host itself, and its pin is checked against that host's version, not
  resolved again.
- The runtimes: each component's `se.toml` `[runtimes]` names the runtimes it needs with a range of
  their versions (`python = "^3.12"`). `sync` and the start collect them over the tree, get what the
  machine lacks through the root's `se.toml` `[runme]` and stop before any component runs where one
  is still missing ([docs/components.md "Runtimes"](components.md#runtimes)).
