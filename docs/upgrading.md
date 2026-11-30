# Upgrading across breaking releases

This guide brings a checkout that ran an older SE, and the projects it serves, to the current
release. It holds one section per breaking release of SE, headed `SE <major>`, and, until each
component keeps its own, one per breaking release of the components SE ships with. Every step is
mechanical, and every check is a command or a grep whose output says whether the step is done.

Placeholders, used throughout:

- `<se>`: the SE the session runs, the folder SE's start greeting names as `SE root:`.
- `<obs>`: obs's placed clone, `uv run --no-project python <se>/scripts/se_modules.py path obs`.
- `<machine>`: obs's machine folder: `$OBS_LOCAL_FOLDER` where set, else `obs` in the user's
  configuration folder (`~/.config/obs` on Linux, `~/Library/Application Support/obs` on macOS,
  `%APPDATA%\obs` on Windows); installed components live in `<machine>/components/<name>/`.
- `<go.mod>`: the `go.mod` that `[components.kern] go` names (`go = true`: the root's).

## Following the guide

An SE that has the update (`se update` from SE 24 on, `se_start.py update` from SE 13.1) runs
steps 1 to 4 by itself: `/se:update` ([docs/boot.md "The update"](boot.md#the-update)). An older
one follows them by hand.

1. **Install the newest SE.** The start's refresh moves SE only within its major, so a newer major
   is an install again, as [Install](install.md#install) says: for a clone,
   `git -C <se> fetch --tags` and `git -C <se> checkout v<newest>`; for the cloud, the
   environment's setup script ([docs/install.md "Cloud sessions"](install.md#cloud-sessions)).
   - Then run `bash <se>/scripts/setup.sh <project>` once, so the project's hooks are the new SE's.
   - Check: `grep -m1 '^version' <se>/se.toml` prints the newest version, and
     `git -C <project> config core.hooksPath` names `<se>/.githooks`.
2. **Take what the pins admit, then list what lies beyond them.** `se boot --se <se> --upgrade`
   (`se_start.py boot --upgrade` before SE 24) brings the checkout current and moves SE and every
   lock to the newest release its pin admits ([docs/boot.md "The boot"](boot.md#the-boot)); its
   rows name each release beyond a pin, `breaking` or `newer`, whose sections this guide holds.
   - A `se.toml` that still holds `[modules]` is refused from SE 8 on: there, run it after the
     [SE 8](#se-8) section.
3. **List the sections to follow.** The start greeting names them on the line
   `SE: <newest> is outside SE's major <n>`. They print, oldest first, with
   `uv run --no-project python <se>/scripts/upgrade_guide.py show --name SE --from <in use> --to <newest>`.
   - `<in use>` is the `[project] version` of the old SE, or the project's locked `se` in
     `se.lock`.
4. **Follow each section in order**, every step and then its check, in the project's checkout.
   Commit after each section. A section points to the component sections at the step where SE
   moved a component, so each component moves only once SE can read it.
5. **Finish.** Each of these prints what it names:
   - `uv run --no-project python <se>/scripts/se_modules.py sync` exits 0;
   - `uv run --no-project python <se>/scripts/se_modules.py breaking` prints `no breaking release beyond a pin`;
   - `se boot --se <se>; echo $?` prints no `Left:` line and `0` last;
   - `se public-check --repo .; echo $?` prints `0` or `1`, never `2`;
   - `se start-status --se <se> --root . --greeting` prints no line with
     `is outside` and none opening `SE cannot start`.

For a component, the same reader prints its sections from the guide it keeps, `show --guide
<clone>/docs/upgrading.md --name <component> --from <locked> --to <newest>`, where `<clone>` is
`uv run --no-project python <se>/scripts/se_modules.py path <component>`.

## How the guide is kept

- **One section per breaking release.** Headed `## <name> <version>`: the repository's name and
  the release's major, below 1.0 its major and minor (`obs-html 0.5`). A minor whose consumers
  must act may add its own section (`kern 2.1`). [scripts/upgrade_guide.py](../scripts/upgrade_guide.py)
  owns the shape and reads it.
- **In the landing that makes the change.** A landing whose release kind is major adds its change
  to the section of the next major, with its steps and its check.
- **Refused where it is missing.** While `docs/upgrading.md` has no section for it, naming the
  heading to add, `work_tickets.py deliver` refuses such a delivery on its merge of current main
  before it pushes, `integrate` such a landing, and `release` a major release, below 1.0 a
  breaking minor.
- **One heading once.** `deliver` and `integrate` also refuse a guide that holds a section
  heading twice, whatever the release kind, naming each line: two branches that each opened the
  next major's section join theirs into one.
- **A release tells the open pull requests.** A release that moves the next major's section, such
  as v24.0.0 from `## SE 24` to `## SE 25`, comments on each open pull request whose field report
  states a major release kind and whose head lacks the new section
  ([templates/section-moved.md](../templates/section-moved.md)), so its steps move before it
  reaches the landing.
- **Each component keeps its own.** obs, obs-html and kern each keep a `docs/upgrading.md` in this
  shape, and this guide links it rather than copying it. Until a component's own guide lands, its
  sections stand at the end of this guide under its name, and move out when it does.
- **Any two versions.** The boot reads the sections between the running and the newest version of
  SE and of every component, through `upgrade_guide.py show`. The sections from SE 6 to SE 12 were
  the first entries.

## SE 6

The forms engine is the template engine, with no alias: nothing reads the old names, and most are
ignored without a word, so the checks catch them.

### `[forms]` is `[templates]`

- **Change:** the `se.toml` table `[forms]` (`enforce`, `gate`, `files`) is `[templates]`; a
  `[forms]` table is ignored, so the filing commands and the gate run with their defaults.
- **Steps:** rename the header `[forms]` to `[templates]`, keeping its keys.
- **Check:** `grep -nE '^\[forms\]' se.toml` prints nothing.

### `forms/` is `templates/`

- **Change:** a project's own definitions live in `templates/`.
- **Steps:** `git mv forms templates`; SE 9 converts the files.
- **Check:** `test ! -e forms && echo done` prints `done`.

### `form:` is `template:`

- **Change:** a claimed file's front matter `form: <name>` is `template: <name>`; the old key
  selects nothing.
- **Steps:** in every file a project template claims, replace the line `form: <name>` by
  `template: <name>`.
- **Check:** `git grep -nE '^form: ' -- '*.md'` prints nothing.

### Commands, tool, switch and label

- **Change:** `scripts/forms.py` is `scripts/templates.py`, `scripts/se_forms.py` is
  `scripts/se_templates.py`, `--forms` is `--templates`, the MCP tool `forms` is `templates`
  (`mcp__plugin_se_se__templates`), `SE_FORMS_GATE` is `SE_TEMPLATES_GATE`, the label `off-form`
  is `off-template`, and the marker `<!-- se:form <name> -->` selects nothing.
- **Steps:** rewrite these names wherever the project's files name them (`AGENTS.md`, docs,
  scripts, `.claude/settings*.json`); relabel each open issue `off-form` as `off-template`.
- **Check:** `git grep -nE 'se_forms\.py|(^|[^_a-z])forms\.py|--forms\b|plugin_se_se__forms\b|SE_FORMS_GATE|off-form\b|se:form '`
  prints nothing.

### Runtime leftovers

- **Change:** `.se/.runtime/forms-files`, `.se/.runtime/forms-gate.log` and `~/.se/forms/` are
  `templates-files`, `templates-gate.log` and `~/.se/templates/`.
- **Steps:** `rm -rf .se/.runtime/forms-files .se/.runtime/forms-gate.log ~/.se/forms`.
- **Check:** `ls -d .se/.runtime/forms-* ~/.se/forms 2>/dev/null | wc -l` prints `0`.

## SE 7

### Every decision note says what others do

- **Change:** `deck.py build` refuses a decision note (a note with a `pugh` fence) unless it has
  `## Current situation`, `## The problem` and `## What others do`, in that order, before the
  fence ([decision skill](../guidance/decision/00-decision.md)).
- **Steps:** in each decision note, add `## What others do` between `## The problem` and the
  fence: at least two outside tools or conventions, each with what it does and an example.
- **Check:** this prints nothing:

  ```sh
  git grep -l '^```pugh' -- '*.md' | while read -r f; do
    awk '/^```pugh/{exit} /^## What others do$/{o=1} END{exit !o}' "$f" || echo "$f"; done
  ```

## SE 8

Components are found by name under the owners of the checkout's remotes
([docs/components.md](components.md#finding-a-component)).

### `[modules]` is `[components]`, without `url`

- **Change:** a `[modules]` table is refused (`[modules] is [components] since se 8`), and so is a
  `url` key: a machine that needs another place sets `[paths]` or `[urls]` in `~/.se/local.toml`.
  The keys are `ref`, `version`, `go`, `optional` and `path`.
- **Steps:** rename every `[modules.<name>]` to `[components.<name>]`, delete each `url = ...`
  line, and set `[components.se] version` to the newest SE's major, `"^<major>.0"`, where the
  project pins se.
  - One version per name holds over the tree: where the project also pins a component the newest
    SE pins (`grep -A2 '^\[components\.' <se>/se.toml`), set its range to admit SE's now, such as
    obs `"^10.3"`; its content steps follow at [SE 11](#se-11).
  - Then `uv run --no-project python <se>/scripts/se_modules.py sync`, and commit `se.toml` and `se.lock`.
- **Check:** `grep -nE '^\[modules(\.|\])|^url *=' se.toml` and `grep -c '^\[modules\.' se.lock`
  print nothing and `0`.

### Component names

- **Change:** a component's name is its repository's: 1 to 32 letters, digits and `-`.
- **Steps:** rename each entry to its repository's name.
- **Check:** this prints nothing:
  `grep -oE '^\[components\.[^]]+\]' se.toml | grep -vE '^\[components\.[A-Za-z0-9][A-Za-z0-9-]{0,31}\]$'`.

### Where a component is found

- **Change:** each name is found under the owners of the checkout's remotes, origin first; on
  GitHub only a repository with the topic `component` is offered. A required component missing
  anywhere in the tree stops the session's start, opening `SE cannot start:`.
- **Steps:** give each component the project's owner publishes the topic `component`; for a
  component of another owner, `git remote add <name> <any repository of that owner>`; mark a
  component the project works without `optional = true`.
  - Where the repository SE lives in lacks the topic, `sync` names `marks no repository se as a
    component`: until its owner adds it, a machine sets `se = "<se>"` under `[paths]` in
    `~/.se/local.toml`.
- **Check:** `se start-components --se <se> --root . 2>&1 | grep -c 'SE cannot start'`
  prints `0`.

### Project prose

- **Steps:** replace `[modules` in the project's `AGENTS.md` and docs.
- **Check:** `git grep -n '\[modules' -- ':!se.lock'` prints nothing.

## SE 9

### A template is one Markdown note

- **Change:** `templates/<name>.toml` no longer loads; a template is `templates/<name>.md`, front
  matter plus a skeleton of one `## <heading>` per field. Only `templates/terms.toml` stays TOML.
  `version`, `kind` and `tags` are required in every template. No converter ships.
- **Steps:** for each `templates/<name>.toml` but `terms.toml`, write `templates/<name>.md` in the
  shape [scripts/templates.py](../scripts/templates.py) "Template files" owns, with
  `<se>/templates/ticket.md` as the model, `version: 1.0.0`; then delete the TOML file.
- **Check:** `ls templates/*.toml 2>/dev/null | grep -v '/terms\.toml$'` prints nothing, and
  `uv run --no-project python <se>/scripts/templates.py check --tree --root . --path se.toml; echo $?` prints
  `0` last (`2` names a note that does not load).

## SE 10

### Only the fill writes a claimed path

- **Change:** `[templates] files` is gone, and the file gate is always on: a path a template
  claims (`applies.paths`) is written only by `se templates fill`; a direct write of it is denied,
  naming the fill command.
- **Steps:** delete the `files = ...` line from `[templates]`; write each claimed file through
  `uv run --no-project python <se>/scripts/templates.py fill <template> --path <file> --root .`; change any
  project script that writes a claimed file to call the fill.
- **Check:** `awk '/^\[templates\]/{t=1;next} /^\[/{t=0} t&&/^files[[:space:]]*=/' se.toml`
  prints nothing, and `uv run --no-project python <se>/scripts/se_templates.py check-files --root . $(git ls-files); echo $?`
  prints `0` last.

### The project's templates win over SE's

- **Change:** from 10.8 a template name resolves from the project's own `templates/` first, then
  its template repositories, then SE's, so a project file named like an SE template replaces it.
- **Steps:** delete each copy of an SE template the project does not mean to override.
- **Check:** with each override the project keeps named as `templates/<file>` in its `AGENTS.md`,
  this prints nothing:
  `comm -12 <(ls templates | sort) <(ls <se>/templates | sort) | grep -vxF terms.toml | while read -r f; do grep -qF "templates/$f" AGENTS.md || echo "$f"; done`.

### `[workers]` admits three keys

- **Change:** from 10.7 `[workers]` holds `local` (default 4), `cloud` and `claim_timeout_hours`;
  another key is refused.
- **Check:** this prints nothing:
  `awk '/^\[workers\]/{t=1;next} /^\[/{t=0} t&&NF&&!/^#/&&!/^(local|cloud|claim_timeout_hours)[[:space:]]*=/' se.toml`.

## SE 11

### A release only when SE asks

- **Change:** `work_tickets.py push` and `integrate` no longer raise `[project] version` or push a
  tag; `integrate` records the release kind, and `work_tickets.py release` raises the version when
  SE asks ([docs/settings.md "Project settings"](settings.md#project-settings)).
- **Steps:** remove any project automation or instruction that expects a tag per landing.
- **Check:** `git grep -nE 'tag (per|each) landing|push(es)? (the|a) tag'` prints nothing.

### SE's own pins moved: obs 10, kern 1

- **Change:** 11.1 moved SE's obs to `^10.0` and kern to 1.5.0. One version per name holds over the
  tree, so a project that pins se and also obs or kern must admit a release both accept; else
  `sync` fails, naming both pins. A project that pins se moved such a pin at [SE 8](#se-8).
- **Steps:** follow the component sections [obs 6](#obs-6) to [obs 10.3](#obs-103), then
  [obs-html 0.2](#obs-html-02) to [obs-html 0.5](#obs-html-05), then [kern 1](#kern-1).
- **Check:** `uv run --no-project python <se>/scripts/se_modules.py sync 2>&1 | grep -c 'admits both'` prints `0`.

## SE 12

### Copies of SE's workflows carry the generated marker

- **Change:** `se_workflows.py write` marks its copies `# Code generated by se_workflows.py write
  ...`; a copy with the old header `# se-workflows:` is no longer held, so nothing regenerates it.
- **Steps:** `uv run --no-project python <se>/scripts/se_workflows.py write $(git grep -l '^# se-workflows:')`,
  then commit.
- **Check:** `git grep -l '^# se-workflows:'` prints nothing, and
  `uv run --no-project python <se>/scripts/se_workflows.py check` exits 0.

### Field reports answer the 13 standing questions

- **Change:** a field report's `## Retro` holds the 13 questions of `<se>/templates/standing-questions.md`,
  one `### <question>` each, every one answered ("None" where it does not apply), in place of the
  bullets `**Went well:**`, `**Cost time:**` and `**Proposed improvement:**`. `templates/retro.md`
  and `templates/overhaul.md` are 2.0.0.
- **Steps:** in each open work pull request's description, replace the three bullets by the 13
  questions and their answers; collect an open retro draft again with `retro.py collect`.
- **Check:** for each open pull request's description saved to a file, `uv run python
  <se>/scripts/work_tickets.py field-report --check <file>` exits 0.

### One plugin layout

- **Change:** SE ships no `.github/agents/<name>.agent.md` and no `.github/skills/`; both hosts
  read `agents/<name>.md` and `skills/`.
- **Steps:** rewrite every prompt that names `<se>/.github/agents/<name>.agent.md`, in the project's
  files, its scheduled tasks and its cloud environments, to `<se>/agents/<name>.md`; update each
  host's install as [Install](install.md#install) says.
- **Check:** `git grep -nE '\.github/agents/[a-z-]+\.agent\.md|\.github/skills/'` prints nothing.

### The guidance comes first; `fill` is a writing tool

- **Change:** `se_templates.py draft` prints the template's guidance before the JSON, which follows
  the line `## The template <name>`. The MCP door's `fill` moved from the tool `templates` to
  `templates_write` (`mcp__plugin_se_se__templates_write`).
- **Steps:** a project script that reads `se_templates.py draft` as JSON calls
  `se templates draft <name> --json` instead; a `.claude/settings*.json` that allows the tool
  `templates` for fills also allows `templates_write`.
- **Check:** `git grep -nE 'se_templates\.py (draft|fill).*\| *(jq|python)'` and
  `git grep -l 'plugin_se_se__templates\b' -- '.claude/*.json' | xargs -r grep -L templates_write`
  print nothing.

### GitHub writes take a filled template; kern 2

- **Change:** the door's `github_write` (`github issue-create`, `github issue-comment`) takes
  `--filled`, the answer of a template fill, in place of `--template` and `--fields`. SE builds on
  kern 2.1.0, written `require kern v2.1.0+incompatible`, which an SE before 12 cannot read.
- **Steps:** replace each call with `--template`/`--fields` by `se templates fill <template>
  --repo <owner>/<repository> ...`; remove `.se/templates/*.json`; then follow [kern 2](#kern-2)
  and [kern 2.1](#kern-21).
- **Check:** `git grep -nE 'github (issue-create|issue-comment).*--(template|fields)\b'` prints
  nothing, and `ls .se/templates/*.json 2>/dev/null | wc -l` prints `0`.

### The spawn guard has no baseline (12.0.1)

- **Change:** a project that loads SE's spawn guard (`<se>/scripts/spawn_guard.py`) gets no
  baseline: `--spawn-baseline`, the `spawn_baseline` setting and `tests/spawn-baseline.yaml` are
  gone, and only `contract: <door>` and `entry: <script>` reasons let a test start a process
  (guidance note [tests-spawn-no-processes](../guidance/pull-request/field-report/tests-spawn-no-processes.md)).
- **Steps:** delete `tests/spawn-baseline.yaml` and every `spawn_baseline` line; set
  `spawn_guard = "warn"` under `[tool.pytest.ini_options]` until every test is converted, then
  `"error"`; mark each test that starts a process with a `contract:` or `entry:` reason only.
- **Check:** `ls tests/spawn-baseline.yaml 2>/dev/null; git grep -nE 'spawn.baseline|spawns\("(tool|shell):'`
  prints nothing.

## SE 13

On main, released as 13.0.0 at the next release.

### A breaking release needs its upgrade section

- **Change:** `work_tickets.py release` refuses a major release, below 1.0 a breaking minor, while
  the project's `docs/upgrading.md` has no section `## <repository> <version>` for it, naming the
  heading to add ([How the guide is kept](#how-the-guide-is-kept)).
- **Steps:** before the project's next breaking release, add its section to `docs/upgrading.md`:
  the heading `## <repository> <version>`, then each change since the last release with its
  change, steps and check.
- **Check:** `uv run --no-project python <se>/scripts/upgrade_guide.py show --guide docs/upgrading.md --name <repository> --from <released> --to <next>`
  names the section.

## SE 14

On main, released as 14.0.0 at the next release.

### A file records its template in `derived_from`

- **Change:** a file a template writes records its template as obs reads a filled document,
  `derived_from: {template: <name>, version: "<version>"}`, beside `overlay:`; the lines
  `template: <name>` and `version: <version>` select nothing and record no version
  ([docs/templates.md "The document"](templates.md#the-document)).
- **Steps:** in every file a project template claims, replace the two lines `template: <name>` and
  `version: <version>` by the one line `derived_from: {template: <name>, version: "<version>"}`, or
  fill the file again with `se templates fill --path <file>`.
- **Check:** `git grep -nE '^template: ' -- '*.md'` prints no file a project template claims.

## SE 15

On main, released as 15.0.0 at the next release.

### Scripts and Go modules carry their code template

- **Change:** SE's code templates claim every project's `scripts/*.py` and `go.mod`
  ([docs/templates.md "Code templates"](templates.md#code-templates)); a changed one without its
  template's marker and shape is refused by SE's gate, stop-check, push and CI's check.
  - A script opens `#!/usr/bin/env -S uv run python` and `# se:template se/python-script 1.0.0`,
    imports `se_script`, builds its parser with `se_script.parser(...)` and ends
    `raise SystemExit(se_script.run(main))`.
  - A module other scripts import opens `# se:template se/python-module 1.0.0` and its docstring;
    a `go.mod` opens `// se:template se/go-module 1.0.0`.
- **Steps:** bring each script and `go.mod` onto its template before it next changes.
  - Add the marker line; for a script also the uv first line, `import se_script` (on the script's
    path), the parser from `se_script.parser` and the entry through `se_script.run`.
  - Write a new one with `echo '{"template": "<template>", "path": "<file>", "says": "<what it
    does>"}' | se template scaffold --root .`.
- **Check:** `uv run --no-project python <se>/scripts/se_templates.py check-files $(git ls-files 'scripts/*.py' go.mod '**/go.mod')`
  passes.

## SE 16

On main, released as 16.0.0 at the next release.

### `start` and `claim` without gh read the landing queue

- **Change:** no worker starts while more than `[workers] queue_limit` (default 10) delivered pull
  requests wait ([docs/settings.md "Workers"](settings.md#workers)). Without gh and off kern's relay,
  `work_tickets.py start` and `claim` refuse until `--delivered <file>` gives them the open pull
  requests to the integration branch, as the GitHub tools' `list_pull_requests` answered them.
- **Steps:** in every script or prompt of the project that runs `start` or `claim` with
  `--issue-body` and no relay, save that answer and pass `--delivered <file>`.
- **Check:** `git grep -nE 'work_tickets\.py (start|claim) .*--issue-body' | grep -v -- '--delivered'`
  prints nothing.

### SE's own kern pin moved: kern 3

- **Change:** SE builds on kern 3.0.0. One version per name holds over the tree, so a project that
  pins se and also kern must admit a kern 3 release; else `sync` fails, naming both pins.
- **Steps:** follow the component section [kern 3](#kern-3).
- **Check:** `uv run --no-project python <se>/scripts/se_modules.py sync 2>&1 | grep -c 'admits both'` prints `0`.

## SE 17

On main, released as 17.0.0 at the next release.

### Every pull request into the integration branch states its release kind

- **Change:** CI's release-kind gate refuses a pull request into the integration branch whose
  description states no release kind: a field report's `**Release kind:** <kind> — <reason>`, or a
  line `Release-kind: <patch|minor|major>` ([Release kind](../guidance/work/delivery/02-release-kind.md)).
  - The owner's housekeeping pull request is not exempt.
  - SE ships the gate as the action `release-kind`, which every project holds:
    `se_workflows.py check` fails while a project holding SE's copies lacks it.
  - SE's hook refuses a merge call whose message, or the description GitHub takes, states none.
- **Steps:**
  - Run `uv run --no-project python <se>/scripts/se_workflows.py write`, which adds the action's copy.
  - Add to the project's required check job, after its checkout, a step that runs on pull
    requests (`if: github.event_name == 'pull_request'`) with `uses: ./.github/actions/release-kind`.
  - State the kind in every pull request into the integration branch: a worker's field report
    already does; write a `Release-kind: <kind>` line into every other open one, housekeeping
    included.
- **Check:** `uv run --no-project python <se>/scripts/se_workflows.py check` passes,
  `grep -n 'uses: ./.github/actions/release-kind' .github/workflows/*.yml` names the check job, and
  each open pull request's `check` run passes its step "The pull request states its release kind".

### A major landing writes its upgrade section

- **Change:** `work_tickets.py integrate` refuses a landing whose kind is major, below 1.0 a
  breaking minor, while its tree has no section `## <repository> <version>` for the next release,
  naming the heading to add; `release` refuses the same.
- **Steps:** a branch whose release kind is major adds its change to the next major's section of
  `docs/upgrading.md`, with its steps and its check, before it is delivered.
- **Check:** `uv run --no-project python <se>/scripts/upgrade_guide.py show --guide docs/upgrading.md --name <repository> --from <released> --to <next>`
  names the section.

## SE 18

### Session titles put the issue or pull request number before the name

- **Change:** `work_tickets.py session-title` requires `--number` for workers, reviewers and
  retros, printing `SE/<project>/<role>/<number>/<name>`. A reviewer's name is its PR branch.
  SE and integrator titles are unchanged.
- **Steps:** add `--number <issue>` to worker and retro launch commands. For reviewers, pass the
  PR branch as the topic and `--number <pr>`; rename live sessions to the printed titles.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py session-title worker SE example-ticket --number 35`
  prints `SE/SE/worker/35/example-ticket`.

### Retros no longer wait for field feedback

- **Change:** The retro no longer asks for field feedback, and its deck cover is `<name>: Retro #<n>`
  and `Retro report`; the deck ends with `Anything else?` and `Nothing else`.
- **Steps:** For an open retro, regenerate its draft and deck with the updated `retro.py collect`
  and `retro.py deck`. Carry forward the judgment block, and leave the person's decisions to the
  deck; do not ask for field feedback.
- **Check:** `uv run pytest -q <se>/tests/test_retro.py <se>/tests/test_retro_deck.py` passes.

## SE 19

### `[plugin] draft_skills` is gone

- **Change:** the plugin build includes no draft skills: `se.toml` `[plugin] draft_skills` is
  refused as an unknown key, and `drafts/skills/` is read by nothing.
- **Steps:** remove `draft_skills` from the project's `se.toml` `[plugin]` table; move a draft
  the project still wants into `src/skills/` as a skill, or file it as work.
- **Check:** `uv run --no-project python <se>/scripts/se_plugin.py build` exits 0.

## SE 20

### Standalone decision decks

- **Change:** SE no longer serves decision decks or posts their answers to a local server.
- **Steps:** stop any old deck-serving process by its recorded process ID, and remove local
  serving steps from deck workflows.
  - Build with `uv run --no-project python <se>/scripts/deck.py build <notes> --destination <deck>.html
    --host <host>` and send a clickable Markdown link to the absolute HTML path.
  - Local Send offers answers to copy into chat; do not claim it saves a file.
  - The Claude App artifact workflow and `answers --record` are unchanged.
- **Check:** `uv run --no-project python <se>/scripts/deck.py --help` lists only `build` and `answers`.
  Open the HTML directly, without a server; local Send names its host and offers answers to copy.

### Field reports answer three tooling questions

- **Change:** the standing questions (`templates/standing-questions.md` 2.0.0) add three that
  every role answers in every field report: what took the longest and why; what tool you wished
  was present; and the tooling starfish (start, stop, keep, more, less). `field-report --check`
  refuses an empty answer or `None.`, naming the question.
- **Steps:** answer the three questions in the `## Retro` section of every open pull request's
  field report before its next check. Answered retro drafts keep the block they were answered in.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py field-report --check <report.md>` passes
  for each open report.

## SE 21

### Overhauls scrutinize the tests and the long files

- **Change:** the overhaul's own questions (`templates/overhaul-questions.md` 1.1.0) add five
  required ones: enough doors and reaches around them, each door tested once, superfluous,
  duplicated and over-broad tests, the slowest test files, and every file over 1,000 lines.
  `overhaul.py file` refuses a draft that leaves one unanswered.
- **Steps:** run `uv run --no-project python <se>/scripts/overhaul.py read <issue> --out <draft>` again for an
  open overhaul, so its draft holds the new sections, and answer each from the facts its section
  of the draft's facts names.
- **Check:** `uv run --no-project python <se>/scripts/overhaul.py facts` exits 0 and prints
  `## The questions and the facts behind them`.

### A file over 1,000 lines states why

- **Change:** SE's hygiene (`se hygiene`) refuses a tracked text file over 1,000 lines whose reason se.toml
  `[long_files]` does not state (check `long-files`). It holds SE's own checkout; a project that
  runs SE's hygiene on its own checkout (`se hygiene --repo <project>`) is held the same way.
- **Steps:** for each file `se hygiene --repo <project>` names, split it by job, or add
  `"<path>" = "<its jobs and why they stay together>"` under `[long_files]` in the project's
  `se.toml`; remove each entry the check names as naming no such file.
- **Check:** `se hygiene --repo <project> --se <se>` prints no `long-files:` line.

### `[tests] over_limit` is gone

- **Change:** no time budget refuses a suite: `se.toml` `[tests] over_limit` is read by nothing,
  and a run over its target or its limit passes and prints a `Slow, recorded:` line
  ([Test budget](tests.md#test-budget)).
- **Steps:** remove `over_limit` from the project's `se.toml` `[tests]` table.
- **Check:** `grep -c over_limit se.toml` prints 0.

### `suite` and `suite-time` no longer exit with code 3

- **Change:** `work_tickets.py suite` and `suite-time` exit 0 for a passing suite whatever its
  time, and 1 for failed tests; exit code 3 is gone.
- **Steps:** remove every handling of exit code 3 from the project's workflows and scripts, and
  read a slow run from its `Slow, recorded:` line or its `::notice` annotation instead.
- **Check:** `grep -rnE "exit code 3|== 3|-eq 3" .github` prints no line about the suite.

### One review trigger, and the retro's hand-back names what it waits for

- **Change:** SE's one review trigger, `components/review-due`, decides when a retro or an
  overhaul is due; `retro.py due`, `retro.py collect`, `overhaul.py read` and the filing check ask
  it through `scripts/review_door.py` (`se review-due`, else `go run` of its own command).
  - Each kind counts from its own newest run's start, so an overhaul no longer resets the retro's
    count, and `retro.py collect --retro <n>` starts where retro `<n>` started.
  - A min gap holds a run back: `[retro]` and `[overhaul]` `budget`, 7 and 3 percent, together at
    most 10.
  - The hand-back message `run-closed` 1.1.0 adds the required `waiting`.
- **Steps:** where the machine has neither an `se` binary with the verb `review-due` nor Go, install
  Go or update the binary; a project whose `se.toml` sets `[retro]` or `[overhaul]` budgets keeps
  them at 10 or less together. A retro agent's hand-back ends `; <what it waits for>`.
- **Check:** `uv run --no-project python <se>/scripts/retro.py due --json --worktree .` prints both
  countdowns, each with its `min_gap_days`.

## SE 22

### `[copilot] start_sessions` is gone

- **Change:** SE starts every worker, integrator, reviewer and retro session itself under Copilot
  too, and no setting turns that off: `se.toml` `[copilot] start_sessions` is read by nothing
  ([docs/copilot.md "What a session costs"](copilot.md#what-a-session-costs)).
- **Steps:** remove `start_sessions` from the project's `se.toml` `[copilot]` table, and the table
  where it holds nothing else.
- **Check:** `grep -c start_sessions se.toml` prints 0.

### A retro's matrix is filled before it is judged

- **Change:** a retro draft's block holds a `matrix`, one cell per standing question and chapter,
  each with an `answer`; every finding names the cells it rests on in `cells`
  (`<question>/<chapter>`). `retro.py file`, `deck` and `bless` refuse a blank cell and a finding
  without `cells`.
- **Steps:** collect each open retro's draft again with `retro.py collect <retro issue>`, fill
  each `needs-reading` cell's `answer` from the pull requests, comments and transcripts its `read`
  names, and add `cells` to each finding.
- **Check:** for each open retro's draft `<draft>`, `uv run python -c "import sys;
  sys.path.insert(0, '<se>/scripts'); import retro;
  print(retro.judgment_problems(retro.read_block(open('<draft>').read())))"` prints `[]`.

## SE 23

### A session starts with its role's prompt template

- **Change:** every session SE's roles start takes its prompt from its role's template,
  `templates/<role>-prompt.md`; the template gate denies a `create_session` call whose prompt is
  no such template filled, or whose `source_url` names another repository than the prompt's
  `Repository:` line. The catch-up skill's `references/integrator-prompt.md` is gone.
- **Steps:** write each prompt with `uv run --no-project python <se>/scripts/work_tickets.py message write
  <role>-prompt --fields-json '<fields>'` and start the session with the text it prints and the
  repository as its `source_url`; a line added for one session goes in the `notes` field.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py message write worker-prompt
  --fields-json '{}'` refuses, naming `repository is required`.

### An escalation names its options

- **Change:** the escalation message (`templates/escalation.md` 2.0.0) carries the options, the
  recommendation and who decides; `work_tickets.py escalate` requires `--option` (repeated) and
  `--recommend`, and takes `--decides person|se`.
- **Steps:** add one `--option` per option and `--recommend` to each scripted `escalate` call.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py escalate --help` lists `--option`,
  `--recommend` and `--decides`.

### The MCP tool `tickets` is `queue`

- **Change:** the ticket queue's status is the Go component `queue` (components/queue): kern's
  MCP door serves it as the tool `queue`, its command `queue status`; the tool `tickets` and its
  command `work_tickets.py status` are gone from the door. `work_tickets.py status` still answers
  on the command line, through `se queue status`.
- **Steps:** in each prompt, agent file, permission rule or host configuration of the project that
  names the tool `tickets` (`se/tickets`, `mcp__se__tickets`), name `queue` (`se/queue`,
  `mcp__se__queue`) and its command `queue status` instead.
- **Check:** `git grep -nE "se/tickets|mcp__se__tickets"` prints nothing, and
  `se queue status --worktree .` prints the queue's report.

## SE 24

### A project holds no SE pin

- **Change:** SE works on every project at the SE version that runs ([docs/method.md "The
  pin"](method.md#the-pin)): `se_modules.py` refuses `[components.se]` and the old `[modules.se]`
  in a project, naming their removal, and the start says so in one line and goes on.
  - The public check compares no pin, `deliver` refuses no SE outside one, `sync` moves no
    `.se/modules/se` clone, and `copilot.py install` pins none (its `--no-sync` is a deprecated no-op
    until the next major).
- **Steps:** remove `[components.se]` (or `[modules.se]`) from the project's `se.toml` and the
  `se` entry from its `se.lock`, then `rm -rf .se/modules/se`; the project's own package of
  [docs/method.md "The packages"](method.md#the-packages) does it.
- **Check:** `grep -cE '^\[(components|modules)\.se\]' se.toml se.lock` prints `0` for each, and
  `uv run --no-project python <se>/scripts/se_modules.py sync` exits 0.

### Workflows are copied once, and SE ships no CI machinery

- **Change:** `se_workflows.py write <path>...` copies a workflow into a project once, as a plain
  file with no generated header, and leaves a file the project holds as it is
  ([Workflows](running.md#workflows)).
  - The regeneration at `se_modules.py update se` is gone; `se_workflows.py check`, its `--ref`,
    `--repository` and `--source` are deprecated no-ops until the next major removes them.
  - SE ships no `integrator-pass`, `suite-shard`, `suite-time` or `release-kind` action, and
    `work_tickets.py suite-shard` and `suite-time` are gone.
- **Steps:** in each copy of SE's workflows the project holds, delete the first line `# Code
  generated by se_workflows.py write ...` (the line after `#!` in `RUNME.sh`), and the step or
  job that checked out SE (`.se/ci/se`).
  - Remove each call of `se_workflows.py check` and of the actions `suite-shard`, `suite-time`,
    `release-kind` and `integrator-pass`, and those actions' folders, so the project's CI runs
    its own tests its own way.
- **Check:** `git grep -nE 'se_workflows.py (write|check)|suite-shard|suite-time|integrator-pass|release-kind|\.se/ci/se' -- .github RUNME.sh RUNME.ps1`
  prints nothing.

### Trusted landings are gone

- **Change:** a project's CI trusts no record of the integrator's: `se-pass-record.yml`, the
  action `integrator-pass` and the battery's job `trust` are gone, `ci_trust.py`'s commands are
  deprecated no-ops until the next major, and
  `se.toml` `[tests] trust_integrator` and `full_every` are read by nothing.
  - SE's own `check` names its decision job `reuse` (`ci_reuse.py decide`'s `--trusted` is a deprecated
    no-op until the next major).
- **Steps:** remove `trust_integrator` and `full_every` from the project's `se.toml` `[tests]`,
  delete its `se-pass-record.yml`, and the `checks: write` and `actions: read` permissions its CI
  granted only for them.
- **Check:** `grep -cE 'trust_integrator|full_every' se.toml` prints 0, and `git ls-files
  .github | grep -c se-pass-record` prints 0.

### integrate runs the method's checks and writes their verdict line

- **Change:** `integrate` runs CI's issue rule (`pr_issues.py`) and the field report's check on
  the work pull request itself, and writes the line `SE checks: se <commit> on tree <tree>: ...`
  into the landing description ([Landing on main](settings.md#landing-on-main)).
  - `--read-back` refuses a landing description without it or naming another tree.
  - The landing waits for the check `se.toml` `[integrate] check` names, `check` built in.
- **Steps:** where the project's required check is not named `check`, set `check = "<its name>"`
  under `[integrate]` in its `se.toml`; a landing handed off before this release is integrated
  again, as its plan's body carries no verdict line.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py config --worktree .` exits 0, and an
  `integrate` prints `Phase: the issue rule on the work pull request`.

### The start's checks and moves are the `se` binary's verbs

- **Change:** `scripts/se_start.py`'s `check`, `refresh`, `boot` and `update` are the `se`
  binary's `start-check`, `refresh`, `boot` and `update` ([docs/start.md "Start and refresh"](start.md#start-and-refresh)).
  - The script stands for this release as a deprecated forward to them and goes in the next
    major. Each verb takes `--se <se>` with the `--root`, `--local` and `--cache` the script took.
  - Its `status` stays, deprecated, while a released SE trial-starts a new release through it
    (`se_start.py --cache <file> [--root <project>] status --offline`); the greeting is `se start-status`.
- **Steps:** wherever the project's files name `se_start.py` (scripts, docs, `AGENTS.md`, CI),
  replace `uv run --no-project python <se>/scripts/se_start.py [--root <r>] <command>` by
  `se <verb> --se <se> [--root <r>]`, `check` as `start-check`; an se binary older than SE 24's has
  none of them, so update it first (a new session's start places it).
- **Check:** `git grep -n se_start.py` prints no line but the trial start's `status`, and
  `se boot --se <se>; echo $?` prints `0` last.

### The hygiene and the door check are the `se` binary's verbs

- **Change:** `scripts/hygiene.py` and `scripts/door_report.py` are the se binary's verbs (components/checks);
  each script stands for this release as a deprecated forward to its verb and goes in the next major.
  - The hygiene is `se hygiene --repo <project> --se <se>`, the door check
    `se doors --root <project> --se <se>`, with the same checks, findings and exit codes.
  - A command line that names no binary runs them as
    `uv run --no-project python <se>/scripts/go_door.py hygiene --repo <project>`.
  - The ad hoc reports `scripts/cold_run.py` and `scripts/session_cost.py`, which nothing
    called, left the tree; each stands for this release as a deprecated stub.
- **Steps:** wherever the project's files name `hygiene.py` or `door_report.py` (its `se.toml`,
  scripts, docs, CI), run the verb in its place.
  - `uv run --no-project python <se>/scripts/hygiene.py [--repo <r>]` becomes `se hygiene --repo <r> --se <se>`.
  - `uv run --no-project python <se>/scripts/door_report.py [--root <r>] [--list]` becomes
    `se doors --root <r> [--list] --se <se>`.
  - An se binary older than SE 24's has neither: update it first (a new session's start places it).
- **Check:** `git grep -nE "hygiene\.py|door_report\.py"` prints no call of them, and
  `se hygiene --repo . --se <se>; echo $?` prints `0` last.

### Every start runs the update

- **Change:** every session's start runs the update before its agent gets control, `se
  start-update` ([docs/start.md "Start and refresh"](start.md#start-and-refresh)): the checkout
  current, SE to its newest release across a major too, the pins and locks moved.
  - Its lines open `Update at start:`, and the guide's sections are in
    `.se/.runtime/start-update.md`.
  - The refresh within a major, `se start-refresh`, is gone, and so is any step that asks an
    agent to run `/se:update` first.
- **Steps:** remove from the project's agent files, session prompts and instructions every step
  that runs `/se:update` or `se_start.py update` at a session's start; keep `/se:update` for a
  start whose lines say the update stopped or failed.
- **Check:** `git grep -nE "se:update.{0,40}first|first.{0,40}se:update|start-refresh"` prints
  nothing.

### A code template is scaffolded by `se template scaffold`

- **Change:** the se binary's `se template scaffold` writes a code template's files from its
  request on stdin (`{"template", "path", "says"}`), and the hook's and the check's refusal of a
  claimed file without its marker names that call
  ([docs/templates.md "Code templates"](templates.md#code-templates)). `templates.py scaffold` is
  deprecated: it forwards to `se template scaffold` and goes with the next major release.
- **Steps:** replace each `templates.py scaffold <template> --path <path> --says <line>` the
  project's scripts, notes or prompts run with `echo '{"template": "<template>", "path": "<path>",
  "says": "<line>"}' | se template scaffold --root <project>`.
- **Check:** `git grep -n "templates.py scaffold"` prints nothing.

### An ad hoc component is scaffolded by `se component add`

- **Change:** the se binary's `se component add <name> [--root <checkout>] [--se <se>]` scaffolds an
  ad hoc component ([docs/applications.md "Ad hoc components"](applications.md#ad-hoc-components)).
  `se.py component add` is deprecated: it forwards to it and goes with the next major release.
- **Steps:** replace each command that runs `<se>/scripts/se.py component add <name>` in the
  project's scripts, notes or prompts with `se component add <name> --se <se>`.
- **Check:** `git grep -n "se.py component add"` prints nothing.

## SE 25

### No repository commits a lock file

- **Change:** `se.lock` and `uv.lock` are ignored local caches that every suite run resolves again
  ([docs/modules.md "The lock"](modules.md#the-lock)): the commit hook refuses a commit whose tree
  holds either, `se_modules.py sync --frozen` is a deprecated no-op until the next major and
  `sync --fresh` takes its place, and
  `kern-at-pin` checks kern out at the tag the `go.mod` requires.
  - Third-party Python releases resolve once they are 7 days old (`[tool.uv] exclude-newer`).
  - The suite's verdict is keyed by the resolved versions beside the tree hash.
- **Steps:** `git rm --cached se.lock uv.lock` (each the project tracks, at any depth), add both
  names to `.gitignore`, and set `exclude-newer = "7 days"` under `[tool.uv]` in each
  `pyproject.toml`; replace `sync --frozen` by `sync --fresh` in the project's CI and scripts.
- **Check:** `git ls-files | grep -cE '(^|/)(se|uv)\.lock$'` prints `0`, and `git grep -n -- 'sync
  --frozen'` prints nothing.

### SE's render scripts are gone: `se render`

- **Change:** the documentation, decision decks and their answers, the research report's deck, story
  checks, a page's look and the Timeline are the `se` binary's render component
  ([components/render](../components/render/render.go)), each a lead of `se render` taking
  `--se <se>`, SE's checkout. A retro's and an overhaul's deck is `se render run-deck`, which
  `retro.py deck` and `overhaul.py deck` ask.
  - `build_docs.py`, `deck.py`, `research_report.py`, `story_check.py`, `deck_look.py` and
    `timeline.py` stood through SE 24's minor releases as deprecated forwards to their verbs and
    are gone in this release; `retro_deck.py`, which had no command line, went with the port.
  - A page's look runs Chromium through chromedp, no longer node's Playwright: `SE_CHROMIUM` names
    the browser where none is found.
- **Steps:** wherever the project's files name one of the scripts (scripts, docs, `AGENTS.md`,
  CI), replace `uv run [--no-project] python <se>/scripts/<script>.py [<command>] <arguments>` by
  `se render <lead> --se <se> <arguments>`; an se binary older than the SE 24 minor that
  ported them has no `render`, so update it first.
  - `build_docs.py` is `docs`, `deck.py build` and `answers` are `deck build` and `deck answers`,
    `research_report.py build` is `research-report build`.
  - `story_check.py` is `story-check`, `deck_look.py look` is `look` and `timeline.py` is
    `timeline`.
- **Check:** `git grep -nE '(build_docs|deck|research_report|story_check|deck_look|timeline)\.py'`
  prints no command line, and `se render story-check --se <se> <se>/components/render/story/copilot-install/deck.md`
  prints `problems: none` last.

### SE's Python template engine is gone: `se templates`

- **Change:** the template engine is the `se` binary's alone (components/template, whose package
  doc owns the template format); its commands are `se templates <command>` and its verbs
  `se template <verb>`.
  - `templates.py` and `se_templates.py` stood through SE 24's minor releases as deprecated
    forwards to `se templates` and are gone in this release.
  - `se_templates.py draft`, `check` and `fill` are `se templates draft --guidance`,
    `check --filing` and `fill --filing`.
  - `templates.py scaffold` is `se template scaffold`, and `templates.py interfaces` is
    `interfaces.py write` (`--check`: `interfaces.py check`).
  - A code template may claim new files only (`applies.new`): `python-test`, `go-package` and
    `python-component` refuse a new test file, Go package or component written without its
    marker, naming the scaffold call.
- **Steps:** wherever the project's files name one of the two scripts (scripts, docs,
  `AGENTS.md`, CI), replace the script's command line by `se templates <command> <arguments>`.
  - A `draft` of `se_templates.py` takes `--guidance`, its `check` and `fill` take `--filing`.
  - An se binary older than the SE 24 minor that made the engine Go's alone cannot load the new
    templates, so update it first.
- **Check:** `git grep -nE '(se_)?templates\.py'` prints no command line, and
  `se templates list --owned` names `tests/test_*.py: python-test`.

### The work root is `[work] repositories`

- **Change:** `se work-queue` and the Timeline read the repositories from the host's folders, else,
  as on CI, from `se.toml` `[work] repositories`; `[timeline] repositories` is gone.
- **Steps:** rename `[timeline] repositories` to `[work] repositories`; `[timeline] ages` stays.
- **Check:** `se work-queue --roots` prints each repository with its source.

### A landing starts no worker, and keeps the integrator's scope

- **Change:** `integrate`'s close-out claims and starts nothing itself, on a local device as in
  the cloud: it lists the startable issues within capacity for the integrator to start, each with
  `start` (in the cloud `claim`, then `start`) and its worker session at once, those that wait,
  and those the scope left out.
  - `integrate` and `start` take `--scope <n>[,<n>...]`, the issues the integrator was given;
    `start` refuses another.
- **Steps:** wherever the project's scripts read `Started: <count>` from `integrate`'s output,
  read its line `Start each with ...: #<n>, ...` instead, and run `start` for each issue it names;
  an integrator prompt with `Scope:` rows passes them as `--scope`.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py integrate --help` lists `--scope`.

### Every landing records its report's release kind

- **Change:** the field report's `**Re-integration kind:**` and its `patch` default are gone: a
  second round of a branch records the `**Release kind:**` its report states, as a first one
  does ([docs/settings.md "Project settings"](settings.md#project-settings)). A report that still
  carries the old line passes, and the line decides nothing.
- **Steps:** remove `**Re-integration kind:** ...` from the project's pull request template, and
  state each re-delivered branch's kind in its report's Release kind.
- **Check:** `git grep -n "Re-integration kind" -- .github` prints nothing.

### The public check is the se binary's

- **Change:** the public check and the one-time history rewrite are Go, `se public-check` and
  `se public-check rewrite` (components/public-check, [guidance/project/public-safety.md](../guidance/project/public-safety.md)); the public list is the binary's own.
  - `scripts/public_check.py` and `scripts/rewrite_history.py` stand as deprecated forwards to
    them until the next major removes them; `scripts/public-check-terms.toml` is gone.
  - SE's hooks run the check through `.githooks/se-check`, which builds the binary from SE's
    `components/` where no placed binary carries the verb.
- **Steps:** replace each call of `public_check.py` and `rewrite_history.py` in the project's own
  scripts and workflows by `se public-check` and `se public-check rewrite`, with the same options.
- **Check:** `git grep -nE 'public_check\.py|rewrite_history\.py' -- . ':!*.md'` prints nothing,
  and `se public-check --repo .; echo $?` prints `0` or `1`, never `2`.

### RUNME reads its entries from se.toml: RUNME.conf is gone

- **Change:** `RUNME.sh` and `RUNME.ps1` read the project's entries from `se.toml` `[runme]
  lines`, one TOML string each, and read no `RUNME.conf` (`RUNME.sh`'s header owns the format).
  - Each entry keeps the meaning its `RUNME.conf` line had: `path`, `need`, `get` and `run`.
  - RUNME reads a 'literal' string, or a "basic" one with no escape but `\"` and `\\`, each on
    one line; another refuses, naming its line.
- **Steps:** copy SE's `RUNME.sh` and `RUNME.ps1` into the project, then move each line of its
  `RUNME.conf` but the comments, in order and unchanged, into `se.toml` as a literal string of
  `[runme] lines`, such as `lines = ['need git command git', 'run <tool>']`.
  - Delete `RUNME.conf`, and its line in `.gitattributes`.
- **Check:** `git ls-files RUNME.conf` prints nothing, and `./RUNME.sh --help` prints the tool's
  help.

### The issue rule is the se binary's

- **Change:** CI's issue rule and its release-kind gate are Go, `se delivery pr-issues` and
  `se delivery pr-issues --release-kind` (components/delivery), with the same options, lines and
  exit codes.
  - `scripts/pr_issues.py` stands as a deprecated forward to it until the next major removes it.
  - The action `release-kind` runs the se binary its input `se` names, else places the released
    one of its SE checkout (`scripts/bootstrap.sh --release-binary`).
- **Steps:** replace each call of `pr_issues.py` in the project's own scripts and workflows by
  `se delivery pr-issues`, with the same options.
- **Check:** `git grep -n 'pr_issues\.py' -- . ':!*.md'` prints nothing.

### The rules, the work model and SE's AGENTS.md are guidance notes

- **Change:** every rule is the note `guidance/rules/<section>/<id>.md`, and the rule book file
  `src/skills/work-model/references/rules.md` is gone ([Moving SE's guidance into
  notes](guidance.md#moving-ses-guidance-into-notes)).
  - The work model, catch-up and decision skills are notes under `guidance/work/`,
    `guidance/se/catch-up/` and `guidance/decision/`; each skill keeps its name, as the note
    that opens its parts. The agents keep their box; their procedures are notes too.
  - `rule_book.py --book` is a deprecated alias until the next major; `--tree` checks the notes.
  - The rules page counts one rule per guidance note: the interface template `rules-page` 2.0.0
    takes `count` and `rows` alone.
- **Steps:** in the project, rewrite each link into SE's rule book or work model to the note that
  holds its text now: a rule's anchor `rules.md#<id>-<name>` to `guidance/rules/<section>/<id>.md`
  of the se root, a work-model section to its note under `guidance/work/`.
  - Move the guidance of the project's `AGENTS.md` into its own `guidance/project/` notes, and keep
    in `AGENTS.md` the setup command and the line that the guidance command comes first.
- **Check:** `git grep -nE 'references/rules\.md|work-model/SKILL\.md|work-model/references/'`
  prints nothing, and `uv run --no-project python <se>/scripts/se_guidance.py check` exits 0.

## obs 6

obs's sections stand here until obs keeps its own guide. A project moves obs once:
`[components.obs] version = "^10.3"`, `uv run --no-project python <se>/scripts/se_modules.py update obs`, then
these sections in order. Check: `uv run --no-project python <se>/scripts/se_modules.py status obs` ends
`at pin`.

### Every Document records its components

- **Change:** a Document carries a required top-level `components` list, each entry's name, kind,
  version and commit.
- **Steps:** regenerate each Document the project commits as a recorded output, masking each
  entry's `version` and `commit`.
- **Check:** for each committed Document `<f>`, `python3 -c "import json,sys;sys.exit('components' not in json.load(open('<f>')))"`
  exits 0.

## obs 7

### `obs.style` names an installed style component

- **Change:** `obs.style: <name>` names a style component installed on the machine; the address
  form, a mapping `{url, ref, path}`, fails the build, and obs-html no longer fetches styles.
- **Steps:** for each style the project's notes address: make it a component repository with
  `style.css` at its root, release it, install it with
  `uv run --project <obs> obs-components install <name>`, and write `style: <name>` under the
  note's `obs:` front matter.
- **Check:** each `obs-document` build the project runs exits 0, and
  `test -f <machine>/components/<name>/style.css` for each `<name>` the notes declare.

## obs 8

### `key:: value` lines are block fields

- **Change:** a whole paragraph line `key:: value` is a block field, no longer text; one that
  attaches to no block fails the build (`attaches to no block`).
- **Steps:** list the lines with
  `grep -rnE '^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*::( |$)' --include='*.md' <vault>`; put
  each that is prose in a code span, and move each that is a field right after its block.
- **Check:** each `obs-document` build exits 0 and prints no `attaches to no block`.

## obs 9

### Components are found by the topic `component` and `v` tags

- **Change:** `obs-components` finds component repositories by the topic `component` (was
  `obs-component`), names each by its repository's name, and reads releases from `v<x.y.z>` tags
  (was `obs-component/<kind>/<name>/v<version>`). The HTML adapter is `obs-html`.
- **Steps:** for each adapter or style the project publishes: name the repository as the
  component, set the topic `component`, tag each release `v<x.y.z>`, and reinstall it with
  `uv run --project <obs> obs-components install <name>`.
- **Check:** `uv run --project <obs> obs-components 2>&1 | grep -c 'not a component of obs'`
  prints `0`.

## obs 10

### The HTML adapter is the component `obs-html`

- **Change:** obs keeps no adapter in its tree: `--adapter html` and `obs-components install html`
  fail. The adapter is the component `obs-html`, and its specification moved with it.
- **Steps:** replace `--adapter html` by `--adapter obs-html` and `obs-components install html` by
  `obs-components install obs-html` in scripts, workflows and docs; rewrite `adapters/html/spec/`
  references to obs-html's `spec/`; install it on every machine and runner before its first build.
- **Check:** `git grep -nE -- '--adapter[ =]html\b|obs-components install html\b|adapters/html'`
  prints nothing, and `test -f <machine>/components/obs-html/adapter.json`.

## obs 10.2

### Installing a component installs what it requires

- **Change:** `obs-components install <name>` also installs the components `<name>` requires;
  `update` on a newest component installs none. obs-html 0.5 needs it.
- **Steps:** install with `install`, never `update`:
  `uv run --project <obs> obs-components install obs-html`.
- **Check:** `uv run --project <obs> python -c "from obs.components import requirements"` exits 0.

## obs 10.3

### The listing reads each remote's host

- **Change:** the component listing searches each remote's host the same way; a host other than
  the public one takes its own login.
- **Steps:** on a machine whose obs clone has a remote on such a host, sign that host's login in
  (`gh auth login --hostname <host>`).
- **Check:** `uv run --project <obs> obs-components 2>&1 | grep -c 'cannot list owner'` prints `0`.

## obs-html 0.2

obs-html's sections stand here until it keeps its own guide. A machine holds one installed
obs-html, `uv run --project <obs> obs-components install obs-html`; move it after obs 10.2.

### The adapter is named `obs-html`

- **Change:** `adapter.json` names the adapter `obs-html` (0.1 called it `html`).
- **Steps:** as [obs 10](#obs-10).
- **Check:** `grep -c '"name": *"obs-html"' <machine>/components/obs-html/adapter.json` prints `1`.

## obs-html 0.3

### Comment cards in document order

- **Change:** the Comments bar sorts its cards by where each target sits in the Document, and each
  card shows its target's path; nothing else changes.
- **Steps:** update tests that read the cards' order or text.
- **Check:** the project's suite passes.

## obs-html 0.4

### The front matter chevron is gone

- **Change:** front matter shows as a metadata card in the Comments bar; the page drops
  `[data-frontmatter-toggle]`, `[data-frontmatter-panel]`, `[data-frontmatter-body]`,
  `[data-frontmatter-field]` and the classes `.frontmatter-toggle`, `.frontmatter-panel` and
  `.comment-target`.
- **Steps:** rewrite CSS snippets, styles and browser tests that target them.
- **Check:** `git grep -nE 'data-frontmatter-(toggle|panel|body|field)|\.frontmatter-(toggle|panel)|\.comment-target'`
  prints nothing.

## obs-html 0.5

### The default style is the component `obs-html-style-generic`

- **Change:** obs-html builds no style in; its default style is the required component
  `obs-html-style-generic`, and a build without `--style` or `obs.style` fails where it is not
  installed, naming `obs-components install obs-html-style-generic`.
- **Steps:** on obs 10.2 or later, `uv run --project <obs> obs-components install obs-html` on
  every machine and runner; code that checks the adapter is installed also checks its requirements
  (`obs.components.requirements`).
- **Check:** `test -f <machine>/components/obs-html-style-generic/style.css`.

## kern 1

kern's sections stand here until kern keeps its own guide. kern is pinned by `<go.mod>`'s
`require kern` line: change it, then `uv run --no-project python <se>/scripts/se_modules.py sync kern`, and
commit `<go.mod>`, `go.sum` and `se.lock`.

### Time is the clock component's

- **Change:** no component keeps a timer: time is the clock component's names, the GitHub
  component counts `github.second`, and `host.AskStop` takes a clock first.
- **Steps:** blank-import `kern/components/clock` in the binary's `main.go`; add
  `[instances.clock] component = "clock"` and the wires `"clock.second" = "clock/second"` and
  `"github.second" = "clock/second"` to `wiring.toml`; write `host.AskStop(host.Wall{}, root)`.
- **Check:** `grep -c '"github.second"' wiring.toml` prints `1`, and `git grep -n 'AskStop(root)'`
  prints nothing.

## kern 2

### GitHub writes take only a filled template

- **Change:** `github issue-create` and `github issue-comment` take `--filled`, the application's
  template component's fill, and refuse `--template` and `--fields`. Before writing they ask the
  port `template-accept`; unbound, every write is refused. The GitHub instance's `templates` key
  and kern's template rendering are gone.
- **Steps:** have a template component that serves `template.accept` and `template.fill`
  (SE's `components/template`); bind `"github.template-accept" = "<template instance>.accept"` in
  `wiring.toml`; remove `templates = ...` from `[instances.github]`; send `filled` in every
  `component.toml` request that files.
- **Check:** `grep -c '"github.template-accept"' wiring.toml` prints `1`, and
  `git grep -nE 'form\.LoadTemplate|github\.(LoadTemplate|ParseTemplate)|--template [^ ]+ --fields'`
  prints nothing.

### The pin reads `+incompatible`

- **Change:** kern's module path stays `kern` at every major, so Go accepts a 2.x pin only as
  `require kern v2.<minor>.<patch>+incompatible`; an SE before 12 cannot read it.
- **Steps:** write `require kern v2.1.0+incompatible` in `<go.mod>`, then `go mod tidy`.
- **Check:** `grep -cE 'kern v2\.[0-9]+\.[0-9]+\+incompatible' <go.mod>` prints `1`.

## kern 2.1

### Generated files are marked

- **Change:** kern's checker adds the rule `generated`: every file a program writes carries the
  marker `Code generated by <generator> from <source>. DO NOT EDIT.` and is declared in
  `generated.yaml`; a finding has a severity, and a notice fails nothing.
- **Steps:** `go mod tidy`; mark each generated file and declare it in `generated.yaml` (guidance
  note [generated-files-are-marked](../guidance/generated-files-are-marked.md));
  tests that assert on all findings assert on `lint.Errors(...)`.
- **Check:** `uv run --no-project python <se>/scripts/generated.py --root . check --no-rerun` exits 0, and
  `grep -c 'gopkg.in/yaml.v3' <go.mod>` prints `1`.

## kern 3

### An I/O module's zero value does no I/O

- **Change:** `github.Options`, `clock.Options`, `files.Options` and `session.Options` reach
  nothing where a field is unset: no token, no proxy, no cloud session, no watcher, and a clock no
  one moves (`host.Still`). Each package's `Environment()` names the environment, and the
  `Component` its blank import registers is built from it, so a binary that blank-imports them
  reaches the environment as before.
- **Steps:** write `require kern v3.0.0+incompatible` in `<go.mod>`, then `go mod tidy`; where
  code outside a test builds one with `New(<package>.Options{...})`, start from
  `<package>.Environment()` and set the fields on it; a test keeps the zero value.
- **Check:** `grep -cE 'kern v3\.[0-9]+\.[0-9]+\+incompatible' <go.mod>` prints `1`, and
  `git grep -nE '(clock|files|github|session)\.New\(' -- '*.go' ':!*_test.go'` prints nothing.

### A port and a verb of one name are refused

- **Change:** the catalog check refuses a component that declares a port (a request port, an
  input or an output) and a verb of one name, naming both: a wire to that name would bind the
  port, never the verb. The core does not start.
- **Steps:** rename the port, as SE's templates component names `file-issue` for the verb
  `issue-create`, in its declaration and its wire in `wiring.toml`.
- **Check:** `<binary> lint --root . 2>&1 | grep -c 'of one name'` prints `0`, `<binary>` the
  application's core (`kern` for a bare application).

## kern 4

kern keeps its own guide from kern 4 on: follow its section "kern 4" (`show --guide <kern>/docs/upgrading.md
--name kern --from 3.0.0 --to 4.0.0`, `<kern>` being `uv run --no-project python <se>/scripts/se_modules.py
path kern`). SE took it in SE 22: `components/go.mod` requires `kern/v4 v4.0.0` and every import of
kern names `kern/v4/`.

### Issues are atomic on one part each, and boxes run batches

- **Change:** every work issue is on exactly one part, a label `part:<name>` with a description
  (`work_tickets.py part add|list`), and a box owns parts through leases, refs
  `refs/claims/part/<name>` ([Atomic issues, batched boxes](../guidance/work/scheduling/04-atomic-issues-batched-boxes.md)).
  - `work_tickets.py file` requires `--part` (but with `--not-ready`), takes `--fix`, and has no
    `--attach` or `--separate`; each draft of `file-drafts` names its `part`; `start` has no
    `--separate`.
  - The work template is 2.0.0 without its Blocked by: a blocker is GitHub's native link alone,
    and `file` refuses a body with a `## Blocked by` section.
  - `work_tickets.py box start`, `se queue pull --box <branch>`, `box end` and `box sweep` start,
    feed, end and sweep a box; a box's session title names every issue, `<n>+<m>`.
- **Steps:** add the project's parts with `work_tickets.py part add <name> --says "<text>"`;
  give each `file` and each draft its `--part` (and `--fix` for a bug fix), drop `--attach`,
  `--separate` and a body's `## Blocked by` from the project's scripts and drafts, and pass each
  blocker as `--blocked-by <n>`.
- **Check:** `uv run --no-project python <se>/scripts/work_tickets.py part list --worktree .`
  lists the project's parts, and `git grep -nE -- '--attach|--separate|^## Blocked by' -- .se/issues scripts`
  prints nothing.
