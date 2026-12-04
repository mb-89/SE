# SE's components

SE's own components on kern (kern's README), the application's, not kern's:
the rules they compute are SE's work model. Two kinds live here, one folder each:

- **Python, declared** by their `component.toml` and placed by the checkout's `wiring.toml`:
  tickets, issues, delivery, integration, review, retro, overhaul and scaffold, SE's
  script commands (["Commands as components"](../docs/start.md#commands-as-components)).
- **Go, compiled into the `se` binary**: fleet, retro-due, origin, template, queue, render, wrapup and
  delivery, and the issues group's commands and the starts (delegation, [The issues group in Go](#the-issues-group-in-go),
  [The starts in Go](#the-starts-in-go)), SE's Go module
  `se/components` (`go.mod` here: it requires kern at the version `se.toml` `[components.kern]` pins
  and replaces it by the clone `se_modules.py sync kern` places in `../.se/modules/kern`).
  Beside them the binary carries kern's GitHub component and kern's clock, whose `clock/second`
  the GitHub refresh counts (`wiring.toml` binds `"github.second" = "clock/second"`).

## The Go components

| component | reads | writes |
|---|---|---|
| `fleet` | `github/issues`, `github/pulls`, `github/checks`, `github/issue-lists`, `github/pull-lists`, `github/open-lists` whole; `origin/branches`; config `lease-hours`, `repository`, `base` | `fleet/findings`: each stuck or stray piece of work with its remedy, as `fleet-check --json` lists it, with when it was computed, how many issues, pull requests and branches it read, whether that was a complete read of the open issue and pull-request lists (`complete`) and since when (`since`); only a complete read is `healthy`; each finding names the `role` whose step its remedy is (`Remedier`) |
| `retro-due` | `github/issues`, `github/pulls` whole; `origin/tracker`; config `due-after` (20), `failure-weight` (5), `days` (7), `budget` (7), `overhaul-after` (3), `overhaul-days` (30), `overhaul-budget` (3), `base` | `retro-due/due`: SE's one review trigger (`review-due` below) over the names: what came back since the newest retro started (landed, failed, their weighted `count`), whether a retro is due, why, or what its min gap holds (`held`, `min_gap_days`), the retros open; the retros closed since the newest overhaul started, the same for the overhaul; the issues and pull requests read |
| `origin` | the checkout's git: `refs/remotes/origin` and origin's URL, at start and after SessionStart, UserPromptSubmit, Stop, SubagentStop and each Bash PostToolUse | `origin/branches`: each branch with the committer time of its tip; `origin/tracker`: `<owner>/<repository>` of the home origin names (kern's `kern/home`), `""` where it names none |
| `work-root` | the host's folders (`CLAUDE_PROJECT_DIR`, `CLAUDE_ADDITIONAL_DIRECTORIES`, a cloud session's sources beside the project), the checkout's `se.toml` and its worktrees through kern's git door, at start and after SessionStart, UserPromptSubmit, Stop and SubagentStop; its command `work-root read` asks `github.open-list` of each repository of the work root | `work-root/roots`: the work root with each source, the checkout's repository and the worker limit; `work-root/local`: each worktree's held and todo tickets and notes |
| `work-queue` | `github/open-lists`, `github/issue-lists`, `github/pull-lists`, `github/issues`, `github/pulls`, `github/comments` whole; `fleet/findings`, `origin/branches`, `retro-due/due`, `work-root/roots`, `work-root/local`; config `base` | `work-queue/queue`, served as `se work-queue` and the door's tool `work_queue`: every role's items in order, each issue's Timeline lane and hold ([The work queue](#the-work-queue)) |
| `queue` | at each call, the ticket queue under the worktree `--worktree` names (`<worktree>/.se/work`) and its git, through kern's git door; on each host event, the tool call's payload; config `level` (`warn` built in, `error` in SE's wiring), `root` | the ticket queue, by its commands only: `queue status` answers the queue's report, which kern's MCP door serves as the tool `queue` and the command line as `se queue status`; `se queue init`, `create`, `move`, `review-note`, `probe` and `close` write the queue and close the worktree (`tickets.go`); its guard refuses a direct write to a file a command manages (a ticket, a queue record, a generated file), naming the command, and at `warn` tells the agent after it ([docs/scripts-become-components.md](../docs/scripts-become-components.md)) |
| `wrapup` | at each call, the session's folder `.se/sessions/<session>/` under the checkout `--root` names (its notes and its record, which the session hook, `hook`, writes at each PostToolUse through `wrapup.HookEvent`); SE's templates `session-report` and `report-request`; the public check and a worker's `deliver` through the process door; git through kern's git door; gh where it is usable | nothing on the bus: its verbs answer. `se note` keeps a local note, `se report` posts the session's field report, `se report request` prints a retro's requests for them, `se cleanup` (which the session hook runs at SessionEnd) is the session's destructor (the work model's [Notes, reports and cleanup](../guidance/work/05-friction-and-observation.md#notes-reports-and-cleanup)) |
| `render` | at each call, the files and folders its command names, SE's checkout its `--se` names (templates, host table, lock, module finder), obs through its one door (`render/obs`), GitHub's GraphQL API (`timeline`) and Chromium (`look`) | the page or deck its command names, and nothing beside it: `se render docs`, `deck build`, `deck answers`, `research-report build`, `run-deck`, `finding-note`, `story-check`, `look` and `timeline` (components/render/render.go); SE's Python asks `run-deck` and `finding-note` through scripts/go_door.py |
| `template` | at each call, the templates a name resolves to for the checkout its config `root` names, as `catalog` reads them ([The template engine in Go](#the-template-engine-in-go)); SE's scripts and templates in the checkout its config `se` names | nothing: its verbs answer. `fill` makes a filled template ([The template engine in Go](#the-template-engine-in-go)); `accept` is a templated target's gate across the bus; `check` gives a text's findings |

- **The review trigger.** `review-due/` is SE's one review trigger, a package with the standard
  library only, not a component on the bus: when a retro or an overhaul is due, its min gap and its
  control loop ([docs/fleet.md "Retro due"](../docs/fleet.md#retro-due)). The retro-due component
  asks it for the greeting; SE's Python asks it through `scripts/review_door.py`, by the binary's
  verb `se review-due` or, from an older binary, its own command `cmd/review-due`.
- **The filing stage.** The same package's `filing.go` is the review's filing stage, shared by
  both kinds: a run's state from its comments, the writes of its report, an outcome and a
  blessing, and the filing check's verdict. SE's Python reads and writes GitHub and asks each
  decision through the same door, by the verb `se review-filing` or its command
  `cmd/review-filing`.
- **Whole families.** fleet and retro-due count across issues, so each reads a GitHub family whole: an
  input of type `map[string]T` bound to a family of `T` reads every key standing, and the
  derivation runs once per change at any key (kern's index, kern's README "Types").
- **What the names hold.** They hold only what was read: every GitHub tool answer a session receives
  lands, and the token backend refreshes what it holds, but nothing lists a repository's issues. So
  each output names how many issues it read, and a reader takes it only where that is above 0.
- **No comments.** The names carry no issue comments, so the lease of in-progress work without a
  branch is never counted from its `Started:` comment: it is `no branch` at once, as `se fleet
  check` answers where its caller read none ([docs/fleet.md "Fleet check"](../docs/fleet.md#fleet-check)).
- **The binary.** `cmd/se` is the `se` binary: kern's command line carrying kern's GitHub
  component and these three, and SE's start, `se agent`: it starts the SE agent in the caller's
  folder with SE loaded from its clone, Claude Code's directory marketplace `se` (`--host copilot`:
  Copilot CLI with `--plugin-dir`, for that run only). A bare `se` is `se agent` at a terminal and
  prints the help with no terminal, inside Claude Code or on a cloud box; `se help` lists every
  verb. `bootstrap.sh` builds or fetches
  it for SE's checkout (SE's [docs/go-core.md](../docs/go-core.md) "How the binary arrives"), so the
  checkout's root `wiring.toml` names these components beside SE's four Python command groups, and
  the core starts them. [`release.toml`](release.toml) owns the binary's version and its release,
  `se-v<version>`.

## The work queue

`work-queue/` is the one answer to what is open and what each role does next (docs/fleet.md
["Work queue"](../docs/fleet.md#work-queue)): `Build` over what was read, pure, with fixed keys and
no weights. `places.go` is the table of places, each with its step, guidance and templates;
`Hold` is the eligibility, `Startable` (labels and assignees) and `Blocked` its parts, which the Go
starts ask directly (`delegation/queue.go`); `LaneRules` the Timeline's lanes, which its build and
its live read both apply. `roots.go` derives the work root, `local.go` reads the local work.

- **On the core.** `work-root` reads the work root and the local work; `work-queue` builds the
  queue again whenever a name it reads changes (`index.Reacts`) and commits its one served output.
  `se work-queue` reads it as it stands: complete where the core holds each repository's open
  issues and pull requests whole (its open list, or an open issue list asking no label and an open
  pull list, as the fleet counts them), else partial, saying how much and since when.
- **Its own read.** Where the queue is partial, `se work-queue` runs `work-root read`, which asks
  each repository's open list (`github.open-list`), and reads the queue again until it is complete
  or `--wait` has passed; on the relay the session answers the read's steps after the call, so the
  next ask finds it complete.
- **For a caller.** `se work-queue answer` builds the queue from what a caller read, its request's
  JSON on stdin (`Request`). Go's starts and turn-start call `Startable`, `Blocked` and `Answer` in
  their own process (`delegation/queue.go`, `delegation/turnstart.go`).
- **The person's page.** At a terminal, `se work-queue` for the person fills the template
  `work-queue` with the queue (`PageFields`) through the Go template engine and builds one page
  with obs-html through render's obs door, as the Timeline does (`cmd/se/page.go`), under the
  system's temporary folder; `--text` and `--json` write no page.
- **No writes.** An ask writes nothing on GitHub, in git or in a file, claims nothing and opens no
  branch: the tests hold git to one `worktree list` and the checkout unchanged.

## The ports

Each Go package here is a port of SE's Python or names why it is none, and
[ports.toml](ports.toml) owns which Python originals each one retires. A port routes its callers
through Go, which calls out to Python only where its own implementation is still missing, such as
the GitHub list reads kern's GitHub component cannot make yet (kern-lists-on-proxy); the original
goes when the port takes over, with no parallel fallback (work issue go-port-replaces-original).

- **The rule.** hygiene's check `ports` refuses a Go package `ports.toml` does not declare, and
  its check `originals` refuses each original still standing, at `error` since the last one went
  (`checks/hygiene.go` `OriginalsLevel`).
- **The way in.** A Python caller asks a component's verb of the `se` binary through
  [scripts/go_door.py](../scripts/go_door.py), the request's JSON on stdin and the answer's on
  stdout: `se template <verb>` ([The template engine in Go](#the-template-engine-in-go)) and
  `se fleet check` (`fleet/cli.go`), which `work_tickets.py fleet-check` and the greeting ask, and
  `se queue <command>` (`queue/component.go`), which `work_tickets.py`'s ticket commands, intake and
  a landing's close-out ask, its flags on the command line and its answer on stdout; the
  review trigger has its own door, `scripts/review_door.py` (`se review-due`).
- **In tests.** No test starts the binary: the process door's fake answers a verb from the
  component's recording, `<component>/testdata/answers.json`, which the component's Go test
  answers again word for word (`fleet/answers_test.go`); `tests/go_answers.py` owns how a
  request is recorded. `se queue` reads and writes the worktree's disk, which no request names, so it
  has no recording: a Python test that stands on its report answers `status` and `close` with
  `tests/fake_processes.py` `queue_status`, and `init` with its `queue_init`, and the queue's Go
  tests own what each command does, its answers held to the Python original's
  (`queue/testdata/python-answers.json`).

## The issues group in Go

`delegation/` is SE's issues group in Go, `se issues <command>`: intake, refresh, comments-read,
body-read, escalate, mark, file, file-drafts, route, backlog file and list, block, stamp, unhold
and paused, a package the binary's verb calls, not a component on the bus. `work_tickets.py`
keeps each command as a route to the verb (`issues_command`), so every prose caller's words still
answer; `overhaul.py` and `retro.py` file their runs through `se issues file --no-gate
--not-ready`.

- **GitHub.** Every read and write but a ref's goes over GitHub's REST API through `gh api`
  (`github.go`), the calls work_tickets.py made on its REST path, so a signed-in gh and a cloud
  session's proxy answer alike and nothing reaches GraphQL; a ref (a claim, a box's branch, a part
  lease) is written by git push, as a cloud session's proxy refuses GitHub's Git Data API writes.
  A path ends without a slash, `git/matching-refs/heads/claims/part`,
  never `.../part/`, which GitHub refuses (HTTP 400): a new path runs once against GitHub itself,
  as its fake answers whatever it is asked. Without gh a command reads the files the session's GitHub
  tools' answers were saved to and prints its writes as a plan (`plan.go`).
- **What Go still asks Python.** The template gate (a filing's body and check, the template parts
  of stamp and unhold, a routed body from fields) and the filing check and a finding's outcome,
  whose owners' Go ports are the template engine's cut-over and retro.py's: `work_tickets.py
  filing-gate <step>`, its request's JSON on stdin (`gate.go`).
- **In tests.** `testdata/python-answers/` holds what the Python original printed, wrote and
  asked GitHub and the gate, step by step on fixture checkouts, recorded once before it went;
  `answers_python_test.go` holds every Go command to it word for word, and `difflib_test.go` the
  port of Python's difflib that refresh's diff stands on. A Python test that stands on intake's
  records answers `se issues intake`, `comments-read` and `body-read` with `tests/fake_processes.py`.

## The starts in Go

The same package holds the starts, `se starts <command>` (`starts.go`): start, claim, unclaim,
ready, capacity, dispatch (the dispatcher, docs/fleet.md "Dispatcher", which retired
`scripts/dispatch.py`), turn-start, queue-plan (the queue's GitHub reads as a plan, which
`work_tickets.py queue` prints without gh) and message write (an interface template's text).

- **Boxes.** It holds the boxes too, the work model's "Atomic issues, batched boxes": `se box
  start|end|sweep` (`box.go`) and `se queue pull --box <branch>` (`pull.go`), which `se queue`
  routes here beside the ticket queue's commands.
- **Leases.** A box owns a part, a label `part:<name>` (`parts.go`), while it holds its lease, the ref
  `claims/part/<name>`, written by git push through kern's git door under a lease on the ref,
  which refuses a take where one stands (`lease.go`); the branch sweep and the leftover report
  leave the branches below `claims/part/` alone.

`work_tickets.py` keeps each command as a route to the verb (`starts_command`); its `queue` and a
landing's close-out (`startable_issues`, which starts nothing itself) read `ready --json` and
`capacity --json`.

- **Doors.** GitHub over REST through the issues group's door (`github.go`), git through kern's git
  door, the scheduled task's fire over HTTPS (`dispatch.go`), the host table through `hosts/`.
- **What Go still asks Python.** Through the same gate: the checkout's sync (`sync`), the field
  report check of the delivered pull requests (`delivered`) and the fleet check's findings and plan
  (`fleet`, `fleet-plan`), whose owners' ports are the delivery group's and the fleet check's.
- **In tests.** `testdata/python-answers/starts-*.json` holds what the Python original printed,
  wrote, asked GitHub, git and the gate and fired, step by step on fixture checkouts over a fake
  GitHub and the fake git, recorded once before it went; `starts_python_test.go` holds every Go start
  to it word for word, its reads matched in any order as the starts read at once, and
  `starts_test.go` what only Go does (the JSON answers, the fire over HTTPS).

## The start in Go

`start/` is SE's session start in Go, which retired `scripts/se_start.py` whole (docs/start.md
"Start and refresh"): a package the binary's verbs call, not a component on the bus. Its verbs, in
`cmd/se/start.go`, are the start's steps, `se start-update`, `start-hooks`, `start-components` and
`start-status` (bootstrap.sh at a session's start), `se stopped-hooks` (setup.sh and setup.ps1),
and the checks and moves, `se start-check` (which `start-status` starts in the background),
`refresh`, `boot` and `update`. `start.Update` is the update as a function, which `start-update` runs for
the session's start. Where Go lacks an implementation of its own, the package asks SE's Python through
the process door: the finder (`se_modules.py`), the work check (`work_tickets.py work-check`) and
the upgrade guide (`upgrade_guide.py show --json`).

## The session hook in Go

`hook/` is the decision of every session hook but SessionStart, the binary's verb `se session-hook
<event> --scripts DIR` (`cmd/se/hook.go`): `scripts/se_hook.sh`, the launcher, finds the binary and
execs it, and `hook.Serve` decides in-process, as its docstring says, then posts the event to the
core with kern's own `hook` verb in the same process. What it runs and starts (the gate,
`stop-check`, a late checkout's `bootstrap.sh --hook`, the claim's `beat`) goes through its `World`,
which the Go tests answer in-process; `triggers.toml` holds the template gate's lists, which
`template`'s tests hold to its command layer and SE's Python tests to the doors' block list. `hosts/` reads the host table,
`scripts/hosts.sh`, as `scripts/hosts.py` does, for the hook and `se agent`.

## Delivery in Go

`delivery/` is a worker's delivery, the binary's verb `se delivery <command>` (`delivery.go`): a
package the binary's main hands the verb to before kern's dispatch, as each command takes flags of
its own, not a component on the bus. Each command keeps the flags and the words of the
`work_tickets.py` command it ports, which routes to it through `scripts/go_door.py` `route` with
the caller's streams.

- **Its commands.** `identity` (`identity.go`), `verified`, the pre-push hook's guard, with the late
  push (`verified.go`, `latepush.go`), `accept` and the one acceptance (`acceptance.go`), `checks`
  (`checks.go`), `pr-body` (`prbody.go`), `field-report` (`fieldreport.go`), `stop-check`
  (`stopcheck.go`), `deliver` (`deliver.go`) and `guard` (`guard.go`).
  - `guard` is the landing's guard: each test and authored sentence the branch removes, named in
    the field report's Removed behaviour or held at a moved folder's destination. `field-report
    --check`, `stop-check` and `deliver` run it in their process; push's field report check and
    `integrate` ask the command (`work_tickets.py` `landing_guard`).
  - `field-report` drafts and checks the field report. The template's structure is the template
    engine's check (`template.FieldReportProblems`); the work issue's evidence rows and owner steps
    are checked here, against the issue read again through gh or kern's relay (`issueread.go`,
    `relay.go`).
  - In the head branch's checkout it also runs the landing's guard (`guard.go`) and the platform
    legs' warning (`platform.go`).
  - `stop-check` is the Stop hook's check ([docs/fleet.md "Stop hook"](../docs/fleet.md#stop-hook)):
    the open pull request's field report by the same check and guard, the claimed files by the
    template engine (`template.ChangedFiles`). The session hook runs it in its own process
    (`StopCheck`, `hook.World.Stop`).
  - `deliver` merges current main (`work_tickets.py sync`, a process), checks the field report as
    `field-report --check` does, warns of a piece left without a home, runs the API-surface proof
    (`scripts/api_surface.py`, a process), the issue rule on the description it posts and the one
    acceptance, then pushes (`work_tickets.py push`, a process) and opens or updates the pull
    request, the delivered tip recorded around that step.
  - It writes the pull request through kern's GitHub component alone, gh or none: it calls the
    core that serves the checkout over kern's bus, the templates component's `templates fill
    --repo --head --base` (components/template), whose request ports ask the GitHub component's
    `pull-create` or `pull-update` with the field report as the filled `field-report` template.
    Where no core serves the checkout it starts one, as `se start` does, with the binary it runs in,
    and holds a session's lease while it writes; it refuses before it pushes only where none comes
    up.
  - The rest of the group, `sync` and `push` among it, stays in `work_tickets.py` until its port
    ([docs/scripts-become-components.md "The order"](../docs/scripts-become-components.md#the-order)).
- **Its doors.** git through kern's git door; the programs it runs (gh, SE's own scripts: the
  suite, the public check, `ci_trust.py accepts`) through `Program` and its `Runner`; GitHub's REST
  API through gh (`github.go`), but for the pull request, which it writes through kern's core
  (`Core`). Its tests answer each in-process: git by a sim of their own
  (`gitsim_test.go`, as kern's fake answers no fetch, merge or push yet), every program by a fake
  runner.

## The template engine in Go

`template/` is SE's template engine, the only one (SE#1683, work issue go-template-engine-only):
template notes and template manifests (`manifest.go`), their checks and answers; its package doc
(`doc.go`) owns the format.
`Load` reads the notes, and `Parse`, `Render`, `Check`, `Select`, `Draft`, `Schema` and
`FillDocument` answer for them; `Reasons` (`reasons.go`) holds each rule's why, and
`corrections.go` the correction pass (`Correct`, `CorrectBody`, `RecordCorrections`).
`Fill` and `FillBody`, by the fields or by the whole document, are the one constructor of a filled
template, which carries the fill's corrections; the verb `fill` takes either.

- **Its tests.** The package's Go tests hold every rule on fixtures of their own
  (`fixtures_test.go`, `testdata/`), and SE's Python tests ask the same engine through
  `cmd/engine-host`, one long-lived process per test process, so the engine has one set of answers.
- **Code a template names.** A template names Python as `<module>:<NAME>`; Go holds its port of
  each name SE's templates use in `References` (`references.go`), `Checkers` and `Extractors`
  (`checkers.go`, `judgment.go`). A name Go holds no port of does
  not load; an adapter whose checker or reading Go does not hold fails its check, naming it.
- **Where a name resolves.** `CatalogAt` (`repositories.go`) is `catalog`'s resolution: the
  checkout's own `templates/` at origin's integration branch (se.toml `[project]
  integration_branch`, through kern's git door), else in its working tree; then each template
  repository se.toml `[templates] repositories` lists, a component pinned by `ref`, `version`
  (with `se.lock`) or `go` and placed at its pin, or the machine's `~/.se/local.toml` `[paths]`
  checkout; then SE's own. SE's own folder is never the served root of a project: `home.go` is the
  one resolver (`SEFor`): the root where it is a checkout of SE, else the se that runs (`SE_ROOT`,
  else the SE checkout holding the working directory, else the home a core was served from,
  `serve --home`). A field report follows the checkout's own `.github/pull_request_template.md`
  where it keeps one, else SE's (`PullTemplateHome`); with `--templates`, the checkout holding that
  folder's, so SE's templates bring SE's. A folder `--templates` names is read in
  place of every catalog. A repository that does not resolve refuses the catalog with
  `se_modules.py`'s words; `overlays.go` applies each `<name>.overlay.md` and refuses one that
  loosens its template. The tests hold checkouts with every kind of pin and refusal, their git
  answered by a fake (`testdata/repositories.json`), and overlays that load and do not. A TOML
  file that does not parse names go-toml's error.
- **The rule `dangling`.** An SE command or script a text names that does not exist
  (`dangling.go`, the port of `scripts/references.py` `dangling`): Go reads each script's
  subcommands from its source (`commands.go`: the parser `main` parses, its `add_parser` calls, a
  positional's `choices`, work_tickets.py's registry), where Python runs its argparse parser.
  The config `se` names SE's checkout whose scripts it reads. `agreement/` holds the Go reading
  to Python's tree for every script of SE's checkout, and the tests hold texts naming what exists,
  what does not and what a Requirement creates.
- **The adapters' checkers.** `checkers.go` ports each of SE's: the field report's structure
  (`work_tickets:field_report_problems`, against SE's `.github/pull_request_template.md` with the
  standing questions nested in its Retro section, without the work issue), the squash commit's
  trailer (`work_tickets:merge_release_kind`), the review report (`review:checked_report`) and
  the Pugh fence (`deck:pugh_problems`), called as `adapter_findings` calls them: `extract`,
  `json_after` (read as Python's `json.loads` reads it, its error text included, `pyjson.go`),
  `drop`, `missing`, `with`, `none`, `text_as`, `title_as` and `result`. An adapter written wrong
  for its checker fails the check, naming the error.
- **The command line's door.** `se template <verb>` (`cli.go`, `verbs.go`, `scaffold.go`) answers
  one verb: the request's JSON on stdin, its answer's JSON on stdout. The verbs are `cli.go`
  `Verbs`: fill and check as on the bus, parse, render, show (a template's fields and sections),
  stamp, answers (a fielded template's answered fields), front (the YAML subset) and scaffold (a
  code template's files). `--tree` reads the checkout's own templates from its working tree, `--at`
  as they stood at a commit.
  - A Python script asks the Go engine through [scripts/template_door.py](../scripts/template_door.py)
    and keeps no engine of its own; where the session's binary is older than the verb, the door
    runs it with `go run` from `components/`. `accept` stays on the bus, as a filled template's
    seal holds only in the process that made it.
  - It is the only template engine (work issue go-template-engine-only): hygiene's checks
    `template-engine` and `template-engine-tests` refuse an import of a Python engine
    (`templates`, `se_templates`) in a script, a component or a test. A test asks the engine in its
    host process: `cmd/engine-host` runs it behind a pipe, which the process door's fake starts once
    per test process (`tests/fake_processes.py` `se_template`, built by `tests/se_binary.py`).
- **Where Go answers otherwise.** Python keeps a lone surrogate of a JSON string, Go reads it as
  U+FFFD.

## Who reads them

[scripts/kern_names.py](../scripts/kern_names.py) reads `fleet/findings` and `retro-due/due` (the retro and the overhaul part) from the core
running in a checkout, over its bus as the client user, within 0.3 s each; where no core carries
them it answers nothing, and a reader reads GitHub itself and asks the same component what the
reads hold: the countdowns through `se review-due`, the fleet check through `se fleet check`
(`fleet/cli.go`), with the Started comments, the blockers read one by one and the usage-limit
sessions it read beside the lists.

- **The greeting**, the se binary's `start-status`, reads the same names in Go
  ([components/start](start/live.go) `CoreWork`) and takes each part over the cached work check,
  saying so: `live from kern`; the fleet part only from a complete read.
- **`fleet-check`**, which the integrator runs, answers from `fleet/findings` where its read is
  complete, naming how much the core has read and since when; otherwise it says how much the core
  has seen, reads GitHub and asks `se fleet check`.

## Tests

```sh
cd components && go vet ./... && go test ./...
```

Each component is tested against kern's Go fake core. `agreement/` feeds the Go components and SE's
Python paths one snapshot (`agreement/testdata/snapshot.json`, in the REST and the tool shape): the
fleet finds every kind on it, and the greeting, `retro.py due` and `retro.py collect` give the same
count from the same start, Python asking the trigger through its real door. The fleet's recording
(`fleet/testdata/answers.json`) holds the answers SE's Python tests stand on to the component
([The ports](#the-ports)).

The names SE's components share are held to their writers (the Expectations section of kern's
docs/tests.md):

- **What a reader states.** Each SE component the wiring has read a name or ask a verb of another
  instance keeps `expect.toml` beside it, stating what it relies on; a writer's file claims the
  names it writes. A Go reader's own test is answered from its file (`kerntest.Expecting`), the
  templates group's by kern's Python fake.
- **The check.** `cmd/se/shared_test.go` runs `kerntest.CheckShared` over the root `wiring.toml`
  and every component it names, the readers and the shared names derived from them; kern's GitHub
  module (kern's `githubtest`) and SE's origin and template modules meet each expectation under
  its given. A name only a kern component reads is kern's own file's to state, and the check
  fails once kern states it, so its filter goes.

`cmd/se` starts the real core
with the checkout's root `wiring.toml` (its Go instances), lands GitHub tool answers through
PostToolUse and reads both names as a client. `se.toml` `[tests.beside.go-components]` runs them
after the suite; `[tests.beside.se-components]` (`tests/beside_se_components.py`) builds the `se`
binary and serves SE's checkout, where `se status` lists these components beside the Python groups.

The suite runs with the network cut, as kern's does (kern's README "Tests"): each folder with
tests holds an `offline_test.go` that imports `kern/offline`, which drops the tokens and the
cloud session's mark, points the proxy at a closed port and refuses every host name's lookup at
the test binary's init. `offline_test.go` at this module's root refuses a folder that lacks it.
