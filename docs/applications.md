# Applications

## New application

`se.py new app` ([its usage](work-commands.md#scaffold)) creates an application on kern, the core SE builds on
([docs/go-core.md "A bare application, and `se new app`"](go-core.md#a-bare-application-and-se-new-app)),
in the new or empty folder its `--path` names: kern's template at SE's kern pin, the name filled in,
and git's first commit on `main` as the [project identity](settings.md#project-settings).

- **The pin:** the version SE's `[components.kern]` reads from `components/go.mod` and its tag
  `v<version>`, which the pinned clone's `release.toml` names, read by `se_modules.py`'s
  `kern_pin`, and the commit SE's `se.lock` locks for it. The template comes from that clone at the
  tag.
  - A clone without the tag, or a lock that is missing, names another version or another commit
    than the tag's, is refused, naming `se_modules.py sync kern`.
- **kern beside it:** kern's module path names no host, so it cannot be fetched; the application
  pins it as SE does and carries no copy of it, only the template.
  - Its `go.mod` requires `kern v<version>` and replaces the module by `./.se/modules/kern`; its
    `se.lock` locks the commit SE's does; its `.gitignore` ignores `.se/modules/`.
  - Its `se.toml` pins kern as `[components.kern]` with `go = true`; a template that still writes
    `[modules.kern]` with its `url` gets that table in its place.
  - `se new app` copies SE's clone there at that commit, so the application vets and tests before
    it has an origin, and nothing under `.se/` is in its first commit. `se_modules.py sync kern`
    there keeps that clone while it holds the locked commit; once the pin moves, it finds kern by
    its name under the owners of the application's remotes ([Modules](modules.md#modules)).
  - Its CI places kern at that commit with the action `kern-at-pin` before the battery vets and
    tests it, and before its release builds ([Workflows](running.md#workflows)).
- **What it holds:** the template's (kern's template README): its wiring,
  where `enabled = false` switches a component off, CI through kern's battery (its copy from the SE
  that made it, [Workflows](running.md#workflows)), the `[tests]` budget and the `[components.kern]` pin.
- **Its own binary:** a bare application runs the bare kern. To build its own (the core plus its Go
  components), it adds a `release.toml` naming its `binary`, `package` and download, `[binary]
  release = "release.toml"` in `se.toml`, and a release workflow calling kern's reusable
  `kern-release.yml` with its folder — the way SE builds `se` (`components/release.toml`,
  `se-release.yml`).
  - It calls that workflow's copy, which `se_workflows.py write` adds ([Workflows](running.md#workflows)).
- **Its guidance:** the application's guidance lives in its own `guidance/` tree, never in its
  `AGENTS.md`, which keeps only the setup command and the line that the guidance command comes
  first ([Moving SE's guidance into notes](guidance.md#moving-ses-guidance-into-notes)).
  - What is its repository's own (its commands, its tests) goes in `guidance/project/`, which a
    project that uses it as a module does not read.
  - `se component add` makes an ad hoc component's empty `guidance/` too.
- **GitHub stays the owner's:** the last line names the owner's step, creating the repository with
  its ruleset and the first push. The command does nothing on GitHub.

## New repository

`se.py new repo <owner>/<name> --kind <kind>` ([its usage](work-commands.md#scaffold)) fills an
existing, empty GitHub repository the way SE's repositories are set up, and applies SE's GitHub
settings, so a new repository takes no hand work. Its kinds are `python-library`, `go-library`,
`templates` and `app`; `--says` gives the one line its README opens with.

- **The files:** the code template `software` (`templates/software.md`) and the kind's own,
  `software-<kind>`, scaffolded by the Go engine
  ([Code templates](templates.md#code-templates)); RUNME.sh, RUNME.ps1, LICENSE and the issue
  templates are copied from SE's root, their one owner.
  - `software` holds what every kind has: AGENTS.md, `docs/` with `docs/upgrading.md`,
    `release.toml` with the release and branch cleanup workflows.
  - Each kind adds its README, `se.toml` with RUNME's entries, code and tests, and its `check` and
    `hot` workflows; a library's kind adds an empty `templates/` for its language's templates.
  - An application gets kern's template as `se new app` writes it, and `software` adds only the
    files it lacks.
- **The first run:** where the repository has no `main`, the command commits every file as the
  [project identity](settings.md#project-settings), runs SE's public check on the clone and pushes
  `main`.
  - It then applies through SE's GitHub door each setting every repository that works with SE
    needs, as SE's `fleet/settings.toml` records it ([Repository settings](fleet.md#repository-settings)):
    the merge settings, the labels SE's commands use, `main`'s ruleset, which requires `check`,
    and the workflows' token permissions.
- **Every later run:** where `main` exists, it changes nothing. It names each file of the
  templates `main` lacks and each setting GitHub holds differently from SE's, each as one
  `differs:` line, and exits 1 where any differs.
- **What the door cannot reach:** a setting whose call the door is refused, such as the Actions
  permissions behind a cloud session's proxy, is one `Owner's step:` line naming where the owner
  sets it.

## Host validators

`uv run python scripts/host_validate.py` runs each host's own validator over the built layout
(`claude plugin validate --strict` on both manifests, `skills-ref validate` on each skill folder) and
reports; SE's own lint in the build stays the first line. Exit codes: 0 passed, 1 a host refused a
layout, 2 a validator could not run; `--skips-pass` answers 0 where only a tool is absent.

It is off by default, and nothing runs it. Adding `[tests.beside.host-validators]` to `se.toml`,
running `tests/beside_host_validators.py`, puts the hosts' validators into every integration: that
step is the owner's.

## Decision rows

`uv run python scripts/decision_rows.py list --since DATE [--until DATE] [--json]` lists every row
of the Decisions table in the field reports of the pull requests merged into the integration branch
in the window, grouped by pull request, newest first, each with its work issue and the report's
Result. A landing without a Decisions section or without a field report is named as such.

It reads GitHub as `retro.py collect` does (without gh, from the answers saved into `--answers DIR`),
writes and files nothing, and nothing runs it.

## Ad hoc components

`se component add <name> [--root <checkout>] [--se <se>]`, the se binary's verb, scaffolds an ad
hoc component in the checkout: a Python component over NATS under the ignored
`.se/components/<name>/` (its `component.toml` and `__init__.py`).

It places it in the ad hoc wiring overlay `.se/wiring.toml` that the core reads after
`wiring.toml`. Restart the core to run it, about 30 ms; it is never tracked.

An ad hoc solution stays untracked until it earns its place
([gen-001](../guidance/rules/gen/gen-001.md)).

The core counts each call of an ad hoc component and each run of an untracked script into
`.se/usage/adhoc.jsonl`, and `work_tickets.py`'s retro ([Retro due](fleet.md#retro-due)) lists a component
used in three or more sessions and a script run three or more times since the last retro as
candidates to promote to a tracked `components/<name>/` ([docs/go-core.md](go-core.md#scripts-are-ad-hoc-components-are-long-term)).
