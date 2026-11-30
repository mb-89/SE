# Start and update

Reader: the person who starts SE and decides when to update, and whoever changes SE's start. This
page owns SE's start report, the boot that lists what is behind, and the one update the report
names (work issue SE#1719, the person's decisions of 23 Nov 2026). Everything else of the start is
[Start and refresh](start.md#start-and-refresh).

## The start report

SE's first message is its start report: one line where everything is fine, and below it only what
the start's battery found to do (the person, 29 Nov: "it presents findings only if there's
something to do"):

```text
SE 12.0.1 started
- SE release: SE 13.0.0 is out, this session runs 12.0.1. Update now? /se:update
- GitHub access: degraded, no gh on PATH; fallback in use: the work model's Without gh
- hooks hold: degraded, the host registers no PreToolUse hook (SessionStart, Stop); no fallback; fix: reinstall the plugin (docs/install.md "Install")
```

- **Its shape is a template**, `templates/boot-report.md`: a snippet, a message of several lines
  that the template engine writes and checks like any other filled template ([Templates](templating.md#templates)). The `se` binary's `start-status` only fills its fields ([components/start](../components/start/report.go)).
- **A finding** is a new major release of SE with the question whether to update, a degraded
  capability with no fallback and its fix, or a fallback in use. A minor or patch release is none,
  and the report never says that it still checks.

### The battery

Before the report, the start runs every registered probe at once, each within its own limit and
all within two seconds (`Battery` in [components/start](../components/start/probe.go)). A probe
that does not answer in time counts as degraded.

- **A probe is its registration alone**: its name, the capability it measures, its fallback where
  one exists, its time limit and what measures it (`Register`). Nothing in the battery or the
  report names a probe.
- **The probes** ([components/start](../components/start/probes.go)): SE's release (from the
  update check's cache, read at the previous start), the versions' agreement, the hooks, kern's
  core, the template engine, GitHub access through gh, git, uv, go, the network to origin's host,
  and the Obsidian vault.
  - The hooks probe reads the events the host's registration names and posts a raw
    version-control write and a template-bound GitHub write through the real pre-tool path, each
    to be refused; nothing runs.
  - The Obsidian probe compares the vault obs declares (`obsidian.toml` in obs's clone: the
    project's vault folder and the core and community plugins its notes need) with the vault's
    `.obsidian` configuration, and names each plugin missing. It reads files only.
- **The record**: the start keeps every probe's result with its time in
  `<checkout>/.se/.runtime/capabilities.json`, and each start writes it again.
  - A command asks it instead of probing again: `se start-capability --se <se> [--name <probe>]`
    prints a capability as JSON (`CapabilityOf`).

### The details

`se start-status --se <se> --greeting --full` adds the start's details below the header, the
template `templates/boot-details.md`: the documentation's links, a table of every component, the
update line, each part's version and the self-tests.

```text
[3 skills](https://example.com/se/#docs-skills)
[70 rules](https://example.com/se/#docs-rules)
[4 sub-agents](https://example.com/se/#docs-sub-agents)
[Documentation](https://example.com/se/)

| component | loaded | newest |
|---|---|---|
| SE | 12.0.1 | 13.0.0 |
| kern | 2.1.0 | 2.2.0 |

To update: /se:update. The next SE release brings kern 2.2.0.

Versions:
- SE: 12.0.1, from <se>/se.toml
- se binary, running: 2.11.0, from the file name of the binary the start ran, se-2.11.0
- se binary, pinned: 2.11.0, from <se>/components/release.toml
- kern core: 2.1.0, from <se>/se.lock
- host: Claude Code 2.1.42, from the host's CLAUDE_CODE_VERSION
Every version agrees.

Self-tests:
- hooks: pass, core.hooksPath names .githooks, which holds se's 5 hook files
- kern: pass, its core answers running, kern 2.1.0
```

- **The counts** are what the plugin's layout loads, as the documentation's pages list them:
  [Skills](skills.md), guidance notes aside; [Rules](rules.md), every guidance note, the rule book's
  rules among them; [Sub-agents](sub-agents.md), every agent but SE. `se_plugin.py build` writes the three pages
  from the layout it builds.
- **The table** holds SE first, then SE's [required components](#required-components) as they
  answered, then every component of the project's tree that its `se.lock` holds, nested ones
  included, but one a required row already shows.
  - `loaded` is the version in use: for a required component the version that answered at this
    start, never the locked one, and `none` where it did not load; for the project's own, its lock.
  - `newest` is the newest release the last update check read, `unknown` before one has, `local`
    for a local path.
  - Where the project locks a required component at another version than the one SE loaded, the
    session is told in one line.

The last line is computed from the table's rows alone, so it never contradicts them
(`UpdateLine` in [components/start](../components/start/report.go)). A row is behind where its newest release is newer than
its loaded version, or where it loaded `none` from the project's lock; `local`, `unknown` and a
core switched `off` never are. In order, the first that holds:

- `Not loaded: <names>. SE cannot start.` where a required row did not load, as the stop above
  the report says.
- Where rows are behind: `To update: /se:update` for a row SE does not lock, SE's own or the
  project's. For a required row, which SE locks so only the next SE release moves it, `The next
  SE release brings kern 2.2.0 and obs 10.4.0.`, each such row with its newest release. Where
  both hold, the line says both, the update first, as the example above.
- `Newest versions not read yet; the next start shows them.` where a row's newest is `unknown`.
- `Everything is current.` where every row is current.

The project's own lock of a required component has no row, so it changes no last line; where it
differs from the version SE loaded, the session is told in one line. No private path, no command
line but a self-test's remedy and no per-component line appears in the report.

### Versions and self-tests

Below the update line the details name each part SE runs on with its version and where it was
read, then its self-tests (the person, 24 Nov: "we have the versions and then maybe below that two
self tests like do the hooks hold and does kern run"); `Versions`, `HooksTest`, `KernTest` and
`CITest` in [components/start](../components/start/versions.go) fill them, where the start's
greeting runs.

- **The versions**: SE from its `se.toml`; the binary the start ran, from its file name
  (`se-2.11.0`); the binary SE pins, from the `release.toml` its `se.toml` `[binary]` names, or
  kern's pin for a bare kern; kern's core from the lock; the host from the variable it sets
  (`CLAUDE_CODE_VERSION`), `version unknown` where it sets none.
  - A path under SE's root reads `<se>/…`, under the project `<project>/…`, any other only its
    last part.
- **Their agreement**, from the versions alone: `Mismatch:` where the binary that runs is not the
  pinned one, with both versions, the pin's source and the remedy; else `Not read:` naming each of
  SE's parts without a version; else `Every version agrees.`
- **Do the hooks hold**: `pass` where the project's checkout has a `core.hooksPath` whose folder
  holds every file of `<se>/.githooks`, each executable; else `fail` with what is missing and the
  setup command; `not run` outside a git checkout.
- **Does kern run**: `pass` where its core answered running at this start, `fail` with the cause
  the start's stop names, `not run` where the machine switched it off or the start asked none.
- **Does cloud CI run**: the session's CI probe, which the start's background work check runs once
  per session ([Landing without CI](tests.md#landing-without-ci)): `- CI: cloud, <evidence>`, or
  `- CI: none on <host>, landing on the local suite verdict (<evidence>)`; `not run` until a work
  check probed, so the next start shows it.

### What the session gets

- **What the session alone acts on** comes below the report in the start's hand-over, under `For
  the session, not part of the report:`: the bootstrap's notes, kern's state (no pid), the switch
  to a checkout of SE, a check that failed, the project's component listing, a skill the session
  lacks, a retro or overhaul due and the fleet's findings.
- **One SE root**: a start in a checkout of SE itself (its plugin manifest names SE's plugin) uses
  that checkout as SE's root for every call it makes, so the checkout's code never runs with the
  installed SE's scripts (`SECheckout` in [components/start](../components/start/report.go)).
  The session is told one `SE root:` line, and why the host's plugin can be older.
- **The handover**, where the project's checkout holds `.se/handover.md`, is one line of it: the
  previous SE session on this machine wrote it
  ([catch-up's Close](../guidance/se/catch-up/02-procedure.md)).
- **The person sees the report alone**, a stop of the start (`SE cannot start`) above it.
- **SE's first message shows it, live, after every start**: a host may show the person no hook
  output (a Claude Code cloud session does not), so the hand-over never says the report was shown
  (`ReportRequest` in [components/start](../components/start/report.go)).
  - The hook runs on every start, restart and compaction, and each time asks SE to open its first
    message with the report it runs then, `se start-status --se <se> --greeting`.
  - Never the hand-over's copy or an earlier start's.

## Required components

SE cannot work without kern, obs and obs-html (the person, 24 Nov 2026), so they are SE's required
components: every component SE's own `se.toml` declares and does not mark `optional`, each locked
in SE's `se.lock`, apart from any project's tree.

- **Every start loads each from SE's root**, wherever the session starts: inside a project, in
  SE's own checkout, or in a folder that is no repository, as a cloud session's `/home/user`. The
  start hook does it, and `se start-status --se <se> --greeting` by hand the same.
  - **SE's tree** is placed at its lock first, from what is placed, as
    [docs/components.md](components.md#required-and-optional-at-start) places a project's.
  - **kern** is installed at its pin and running: the start (`bootstrap.sh`, then `se_bootstrap.py`) fetches or builds the binary,
    starts the core and hands it the session's start, for the project where it lies inside a git
    checkout, else for SE's root ([Kern](start.md#kern)).
    - A first fetch or build runs in the background, and the start waits for it up to
      `SE_KERN_WAIT` seconds, 45 by default.
    - The core answers `status`; its row is the kern version the running binary is built on.
  - **obs** answers by importing in its own environment, from its clone; its row is the version of
    the obs that imported.
  - **Every other** is a component obs installs (obs-html, its adapter): where obs has none or
    another version, `obs-components install <name> <version>` installs SE's locked one, and an
    adapter then runs its command with `--help`. Its row is the version obs has installed.
    - obs installs them in SE's own folder, `<se>/.se/obs-local`, unless the machine names one
      (`OBS_LOCAL_FOLDER`); SE's builds use the same folder. One machine folder shared by two SEs
      that lock different releases had each start reinstall the other's, 30 to 119 s a start
      (SE#1991).
- **One that does not load stops the start**: one line each above the report, naming the component
  and the cause, `SE cannot start: the required component <name> did not load: <cause>`, and its row
  says `none`. A tree that cannot be placed is one line naming every required component.
- **A core switched off** on the machine (`SE_HOOK_CORE=off`, or `[hooks] core = "off"`) is the
  person's choice, no failure: kern's row says `off`, and the session is told.

## The boot

`se boot --se <se>` gets a checkout up to speed, like `npm outdated` in one command, and lists what
is behind. It runs its steps in order, each decided from versions alone, and reports once:

1. **The checkout current.** It fetches origin and brings the checkout to the newest tip of its
   branch: `origin/<branch>`, and on a branch other than the integration branch
   `origin/<integration branch>` too, by a fast-forward where it can, else by a merge.
   - A detached HEAD moves to the integration branch's tip where that tip leads on from it; else
     it stays, named.
   - It never discards local work: a merge over local changes is not started, and one that
     conflicts is aborted. Either, or a fetch that fails, is one `Checkout:` line, and the boot
     stops there with exit code 1.
2. **The dependencies listed.** SE itself, with its installed and newest version, and every pin of
   the project's component tree, nested ones included, as `se_modules.py breaking` reads them: one
   row each, `<holder> pins <name> <pin>, locked <version>, newest <version>`, and its verdict.
   - The verdict: `current`, or `the upgrade takes <version>`, the newest release the pin admits;
     a local path is never touched.
   - A release beyond a pin is listed as `breaking` or `newer`, with what moving the pin needs.
     The boot never takes it; the update does.
3. **The upgrade**, with `--upgrade` only: SE and every lock moved within the pins, as `refresh`
   moves them, trial start included; a development checkout stays. `se.lock` is a local cache,
   never committed ([The lock](modules.md#the-lock)).
4. **The report**: the rows, then `Moved: <n> items` after an upgrade, else the items there are to
   take, and `Left: <n> releases beyond a pin` where there are.

It exits 0 where every step ran, and 1 where the boot stopped, a listing failed or a move failed,
each named in its line.

## The update

`/se:update`, the skill `update`, is the one command that takes everything: it runs
`se update --se <se>` and then follows what that prints. Each step is decided from versions alone:

1. **The checkout current**, as the boot's first step; a stop ends the update there.
2. **SE to its newest release**, across a major too, as `refresh` moves it, trial start included;
   a project holds no se pin, so nothing in it moves with SE. A development checkout stays.
   - Once SE moved, the binary its pins name for the session's checkout is placed first, by
     `bootstrap.sh --release-binary` where missing, and `~/.se/bin/<name>`, the `se` the
     session's shells run, then names it, as the start's core step links it; one that cannot be
     placed fails the update, naming why, and no core restarts.
   - Then each core that stands for the project or SE's root is stopped with the binary
     it runs and started with the one the moved pins name, `~/.se/bin/<name>-<version>`, placed by
     `bootstrap.sh --release-binary` where missing.
   - Never the installed `se` nor the binary an earlier start named. The core is handed the
     session's start, so no component answers with the code it loaded before.
   - One line each; a core that does not come back fails the update, and one whose pinned binary
     cannot be placed keeps running, named.
3. **The session's components at their locks**: each placed as the local cache `se.lock` records
   it where its pin still admits that release (`se_modules.py sync`; no repository commits the
   cache, [The lock](modules.md#the-lock)).
   - The update changes the session, never the branch: it leaves every tracked file as it is.
   - It names each pin whose newest release lies beyond it and each lock below the newest release
     its pin admits, with the command that moves them.
   - A pin moves only through the issue that owns it, so no worker's branch carries a move another
     issue owns.
4. **With `--pins`, the issue that owns a pin, every pin the newest releases need.**
   - Each of the project's own pins whose newest release lies beyond it moves to that release: a
     range to `^<newest>` in `se.toml`, a go pin's require in its `go.mod`.
   - Every lock moves to the newest release its pin admits, in the local cache `se.lock`; commit
     `se.toml` and `go.mod`.
   - A component's own pin is a ticket for its repository; a commit pin is named with the command
     that moves it.
5. **The upgrade guide's steps between the versions**: the sections of `docs/upgrading.md` from the
   version left to the version taken, SE's from the new SE's guide, each component's from its own
   guide or else SE's, in order. The skill follows each, every step and then its check.

It exits 0 where every step ran, and 1 where it stopped or a move failed. Run again, it moves
nothing and prints `the update is done`. Every session's start runs it before the agent gets
control, `se start-update` ([Start and refresh](start.md#start-and-refresh)); by hand it runs where
the start's lines say it stopped or failed, or on the person's `/se:update`.
