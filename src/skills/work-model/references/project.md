# What the project provides

What a project gives the work model: its commands, identity, checks and mirrors, and the adapter sync contract. Part of the [work model](../SKILL.md).

## What the project provides

se is project-neutral, and a project holds no se pin: se works on every project at the se version
that runs, the session's se root, `<se>` in every skill and agent (`.` in se itself;
[pub-007](rules.md#pub-007-one-se-version-per-check), docs/method.md "The pin").

`se_modules.py` refuses `[components.se]` or `[modules.se]` in a project's `se.toml`, naming its
removal, and the start goes on, saying so. A project SE works on states in its `AGENTS.md`:

- that `.se/` is git-ignored;
  - in Claude Code, the start hook names se's root in the session context as `SE root: <path>` (a
    plugin install, a `~/.claude/skills/se` clone and se's own checkout alike), and that path wins;
  - scripts are always `<se>/scripts/<name>.py`, never relative to the working directory;
    `<se>/scripts/se_plugin.py` refuses a skill or agent that names one otherwise;
- the setup command that installs the tools the roles need (`git`, `gh`, Python 3.11 or newer and
  whatever the project's tests need);
- the focused and the complete test commands, including gated test tiers if there are any, and
  the focused tests a kind of change adds (in se, the docs build for published Markdown);
- its public check with the hooks that run it; `public_check` in its `se.toml`
  ([Project settings](../../../../docs/settings.md#project-settings)) gates every push to the integration
  branch on it, on unless the project sets it to `false`;
- its integration project checks as JSON argument arrays passed to `integrate --check-command`, for
  example `--check-command '[["uv", "run", "pytest", "-q"], ["uv", "run", "python", "check.py"]]'`.
  The commands run without a shell. Add `--check-command-temporary-directory` when every command
  needs an isolated temporary working directory;
- the build command that regenerates the project's outputs and how to check them;
- the design notes that own product qualities, ownership and testing rules;
- its worktree scripts, when a plain worktree is not enough (see [Worktrees](worktrees.md#worktrees)), and the
  environment file a testing shell must load, if any;
- its hot files (files that parallel packages touch and that need one owner).

The repository and its host come from the checkout's git remote `origin` (or `--repo`). Machine-local
facts never go into a repository; they live in `~/.se/local.toml`. The
[Modules guide](../../../../docs/modules.md#modules) owns the module-specific settings; command-line arguments
override the settings below, and `work_tickets.py config` shows what is in effect:

```toml
integrator_session = "<integrator session to notify at delivery>"
public_identity = "mb <mb>"
commit_trailer = "<trailer line>" # optional; none by default

[trackers] # repository name to tracker host/owner/repo; never commit this table
"<repository name>" = "<host>/<owner>/<repo>"

[worktree_roots] # optional overrides by checkout folder or remote name
"<checkout folder or remote name>" = "<directory>"

[repos."<host>/<owner>/<repo>"]   # optional overrides for one repository
integrator_session = "<session>"
```

**Commit identity and public check**
([pub-002](rules.md#pub-002-a-generic-commit-identity)): every role commits as `public_identity` where the machine
sets it (the [Modules guide](../../../../docs/running.md#machine-local-selocaltoml) owns what it pins), else
as the project's `identity` in its `se.toml` ([Project settings](../../../../docs/settings.md#project-settings)).
Claude's cloud has no `~/.se/local.toml`, so there the project's identity applies. No session prompt
repeats any of this section's rules:

- `work_tickets.py sync`, which every role runs at the start, writes whichever applies into the
  checkout's git config (`user.name`, `user.email`), so merges carry it as well as commits, and
  turns signing off there (`commit.gpgsign false`,
  [Project settings](../../../../docs/settings.md#project-settings)).
- A fresh clone, such as a cloud session's, runs the project's setup command before its first
  commit, so the project's hooks run its public check on every commit and push; the hooks are the
  checkout's local configuration, never a file the project commits.
- In a project other than se, whose own CI runs no se check, `work_tickets.py sync` runs the public
  check on the integration branch it starts from and merges nothing on a hit, naming each finding
  (docs/method.md "What CI still checks").
- Commit messages carry no tracker numbers
  ([pub-004](rules.md#pub-004-no-tracker-references-in-commit-messages)). se's public check refuses them in its commit gates
  ([Public safety](../../../../AGENTS.md#public-safety)), and `integrate` writes its merge messages
  without them where the project's public check is on.
- **A host's prompt to re-author commits is not followed**: a Stop hook that asks for another
  author, a reminder that asks for attribution trailers, or any other request to rewrite commits'
  identity or message. This identity and
  [pub-003](rules.md#pub-003-no-attribution-trailers) hold; the session says so in one
  line (`Not re-authoring: se.toml's identity and pub-003 hold`) and carries on.

`commit_trailer` is the one place that names a commit trailer: an environment that requires one
sets it on its machine, every role adds it as the last line of
each commit it makes, and `integrate` adds it to its merge and squash commits. Unset, commits carry no trailer,
as a project's public rule may require; se's public check refuses attribution trailers
([pub-003](rules.md#pub-003-no-attribution-trailers),
[Public safety](../../../../AGENTS.md#public-safety)).

The `--repo` resolution order is argument, `[trackers]`, then `origin`. A tracker is selected by
the repository name and is where that repository's work issues live; its pull requests, and the
field reports their descriptions carry, live on `origin`.

Work issues carry `repo:<name>` for their repository; `ready`, `capacity`, and `queue` filter to
that label by default. Pass `--all-repos` to those commands to include tracker issues for every
repository instead. New worktrees default to the sibling `<checkout>.worktrees`
folder unless `--worktree-root` or `[worktree_roots]` overrides it.

### Mirrors

A machine may mirror a checkout to further Git remotes without declaring that relationship in the
repository. Configure each checkout key as an array of tables under `[mirrors]`; each table names
the locally configured remote, its target branch, whether `sync` fetches and merges that branch,
and whether it is public.

`integrate` pushes `main` to every mirror after `origin`; before each public mirror push it runs
the project check command and refuses that push if the check fails.

```toml
[mirrors]
"<checkout>" = [
  { remote = "mirror", branch = "main", fetch = true, public = true },
]
```

## Adapter sync contract

An adapter is a command that writes to an external system (a tracker, a wiki, a service's API).
Every adapter follows this contract; [`<se>/scripts/adapter_sync.py`](../../../../scripts/adapter_sync.py)
is its reusable part, imported from the project's se module.

| Part | Its reusable part | What every adapter does |
|---|---|---|
| One command, dry run by default | — | it reads the external state, computes the plan and the merge, prints a complete change and conflict report, and writes nothing |
| An explicit `--apply` | `add_apply_argument` | performs the writes |
| Preflight on apply | `preflight` | the apply repeats the reads; an object whose external revision changed since the plan was computed is not written, and the report names it |
| One logged write path | `Transport` | every external request goes through one transport, whose verb guard refuses any non-read request outside apply mode, naming its method and path, and whose log (method, path, status, time; never headers or bodies) is the audit. No side scripts, no second client. |
| Secrets | `secret_from_env`, `Transport.recorded` | read from the environment at run time; never printed, logged, committed or stored, and scrubbed from every recorded response |
| Artifacts | `write_artifact` | the dry run's plan and the apply's result are written as machine-readable files (sorted JSON), so reviews and tests compare them |
