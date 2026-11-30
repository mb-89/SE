---
name: se-repository-hygiene
description: 'What SE''s repository hygiene and its dangling-reference check refuse, and the one command that writes the fixes. Read it before you add a file, a script or a link to SE.'
---

# Repository hygiene

- Repository hygiene:
  - It fails on a tracked binary file, a tracked file over 200 KB, or a `TODO`/`FIXME` in
    `<se>/scripts/` or `tests/` naming no issue; a file that must break the first two goes in its allow
    list there, with its reason.
  - It also fails on a tracked text file over 1,000 lines whose reason se.toml `[long_files]` does
    not state (its check `long-files`, rule book des-007), and on an entry there that names no such
    file; a generated file is left out, as its source states the reason.
  - It also fails on a git subprocess outside `<se>/scripts/git_door.py`, git's one door, in scripts,
    tests, kern and the components; a test that needs git uses the door's fake (`fake_git_door`
    fixture, `tests/fake_git.py`), which `tests/test_git_door.py` holds to real git. Its allow
    list of other git subprocesses is empty.
  - A shell script runs git through the door as a command, `git_door.py <git arguments>`, such as
    the hooks. The check reads no shell.
  - A shell script and a workflow step stay as lean as they can: `<se>/scripts/setup.sh` and
    `setup.ps1` hand every argument to `<se>/scripts/se_setup.py`, and each step of the `check` job is
    one line of `<se>/scripts/ci_steps.py`, both tested in-process.
  - Each shell script keeps its one entry-point test (`@pytest.mark.spawns("entry: <script>")`).
    RUNME's logic stays shell, as it runs before Python is there
    ([docs/running.md "Workflows"](../../docs/running.md#workflows)).
  - A test whose scripts or kern binaries run as child processes takes `shared_fake_git`: the
    fake behind a state file that `SE_GIT_DOOR=fake:<file>` names to both doors
    (`<se>/scripts/git_door.py`, kern's Go door `kern/git` in kern's repository).
  - A test that starts none takes `fake_git_door`, in memory: `shared_fake_git` fails one that
    ran git through it and started no child, unless `tests/conftest.py` `IN_PROCESS_STATE_FILE`
    names its file.
  - Behind the door, `tests/conftest.py` refuses real git to every test outside its `REAL_GIT`
    list, and to the child processes it starts: only the contract suite, `tests/test_git_door.py`.
    A test that reaches real git without the fake fails, naming the command.
  - It also fails where a file a program writes is not marked, a marked file is not declared in
    `generated.yaml`, or a generator's fresh run differs (`<se>/scripts/generated.py`, the guidance
    note `generated-files-are-marked`); the commit hook runs the same check without the fresh runs
    (`se.toml` `[commit_checks]`).
  - It also fails where README.md is not one page with its one command first (`<se>/scripts/readme.py`,
    the guidance note [readme-is-one-page](../readme-is-one-page.md)); the commit hook runs the
    same check, and the `check` job's `showcase` runs that command on a fresh runner.
  - It also fails on an import of a Python template engine (`templates`, `se_templates`, now
    deprecated forwards to `se templates`) in a script or a component (its check
    `template-engine`) or a test (its check `template-engine-tests`): the Go engine is the only
    one, which a script asks through `<se>/scripts/template_door.py`.
  - It also fails where SE's checkout fails its public check, with SE's own line of history
    ([Public safety](public-safety.md)).
  - It also fails on a reach outside a declared door (`se doors`, `components/checks/doors.go`,
    which owns what a reach and a level are; the declarations are `<se>/scripts/doors/*.toml`); the commit hook
    runs the same check (`se.toml` `[commit_checks]`).
    - A door at `error` refuses each reach; one at `warn` prints one warning line while its
      reaches move behind it, and is refused once none is left, naming the step to `error`.
    - No door keeps a baseline.
  - It also fails on a block of six lines or more written twice in `<se>/scripts/`, and on a
    definition there that nothing reaches, not even a test (`<se>/scripts/overhaul.py check`, which
    owns what each is; its check `code`); the commit hook runs the same check (`se.toml`
    `[commit_checks]`).
    - Each class has its level in `se.toml` `[overhaul]`, `duplicate_blocks` and `dead_code`,
      `error` built in, with no baseline.
    - A repeated block becomes one helper, such as `<se>/scripts/se_script.py`'s, which every
      script's loader and `main` call.
  - It also fails on a tracked entry directly under `<se>/scripts/` that the inventory of
    [docs/scripts-become-components.md](../../docs/scripts-become-components.md) does not list, or whose
    row names no fate (its check `scripts`), from the first; its check `scripts-standing` warns at
    each script whose fate is still work (`SCRIPTS_STANDING_LEVEL`), until the landing that moves
    the last sets `error`.
  - It also fails where a skill, an agent or a guidance note holds more than 500 lines of body
    (its check `skill-lines`, rule book
    [doc-007](../rules/doc/doc-007.md)): the core
    stays one read and each part read at one moment is a reference file one level below it.
  - It also fails where an enum under `templates/enums/` is off its templates' shape, or a front
    matter field named like an enum holds none of its entries (`<se>/scripts/enums.py`, its check
    `enums`).
  - It also fails where a tracked text runs one of SE's scripts by a path outside SE's root with
    `uv run python`, which syncs the project of the working directory and writes its `uv.lock` and
    `.venv` there: SE's scripts run as `uv run --no-project python <se>/scripts/<name>.py`, the
    form `<se>/scripts/se_script.py` `RUN` owns (its check `run-form`).
  - It also fails where a surface a person sees holds more than five visible files or five visible
    folders, at the level `se.toml` `[rule_of_five]` sets (`<se>/scripts/rule_of_five.py`, rule book
    [doc-006](../rules/doc/doc-006.md)); at `warn` it
    prints one line per crowded surface; the commit hook runs the same check (`se.toml`
    `[commit_checks]`).
  - It also fails on a mistake that passes on Linux and fails on Windows (`se windows-parity`,
    `components/checks/windows.go`, which owns its rules; its check `windows-parity`).
    - Its rules: a `.gitattributes` without `* text=auto eol=lf` (`*.cmd` and `*.bat` kept CRLF),
      a C-style escape or a `$` that starts no variable in a PowerShell string, and a test that
      joins a path by text or strips `\r`.
    - A line the rule is wrong about names its reason in a comment, `windows-parity: <why>`, on it
      or the line above.
- Dangling references:
  - A section reference, `<page>.md "<section>"` or `README "<section>"`, in any tracked text file
    whose page holds no such heading (the check `sections`).
  - A link to a missing file, a missing repository path in code (`<se>/scripts/…`, `src/…`, `tests/…`,
    `.github/…`), or a script subcommand its argument parser does not define.
  - `<se>/scripts/references.py` owns what counts; the issue-filing commands call it too
    ([Issues](../work/02-issues.md)).
- Fixes: `uv run --no-project python <se>/scripts/work_tickets.py format` writes what the `check` job's generated
  checks refuse; SE runs no code formatter or linter, and its other checks have no fix to apply.
  - the layout (`se_plugin.py check`);
  - the interface templates' generated schemas (`interfaces.py check`, held by
    `tests/test_interfaces.py`);
  - the command reference (`docs/work-commands.md`) with its components' declarations (`work_tickets.py docs
    --check`).
  - Right: after `format`, `cd components && go test ./cmd/se -run TestTheCommittedToolListIsTheLiveOne
    -golden` rewrites `components/cmd/se/testdata/tools.json` from the declarations it wrote. Wrong:
    editing a command's help or MCP line after `format`, which leaves both stale.
  - A new `work_tickets.py` command changes each recorded answer that lists its subcommands, such
    as `components/delegation/testdata/python-answers/filing.json`: run `go test ./...` in
    `components` in the focused step, and add the name there in its sorted place.
