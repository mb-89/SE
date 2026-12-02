# Scripts become components: design and plan

Reader: the dispatcher filing the ports, and each worker on one of them. This note owns the
inventory of SE's tracked scripts, the fate of each, the split of `work_tickets.py` by job, the
shared names the new components read and write, the rule that keeps a tracked behaviour script
from growing back, and the order of the ports. [go-core.md](go-core.md) owns the core and the
component contract; [components/README.md](../components/README.md) owns each Go component as
it lands; [components/ports.toml](../components/ports.toml) owns which Python originals a landed
port retires.

The person, on the work issue scripts-become-components:

> Okay, I guess first of all, if we still have ad hoc scripts that are part of our behavior, then
> yeah, they need to become modules. I guess we have to find a better system for that, but yeah,
> they have to.

And on system-commands-move-to-go: "everything that we can move to go we move to go python is for
scripts but when we put stuff in our system it should be it should become go". On
work-tickets-split-to-go (Option C, 27 Nov): everything routes through Go, Go calls Python only
where its own implementation is still missing, and one agent removes the old Python and puts the
Go in place, with no parallel fallback.

## The fates

Each tracked entry directly under `scripts/` has one fate, the first words of its row's last
column in [The inventory](#the-inventory). hygiene's check `scripts` reads the column
([The rule](#the-rule)).

| fate | what happens to it | standing until |
|---|---|---|
| `Go <component>` | its behaviour moves into that Go component of the `se` binary, behind kern's index: its commands are declared once (`index.CommandDecl`) and served by kern's MCP door and the `se` command line; the script is deleted, its callers ask the component (`scripts/go_door.py` while they are Python) | its port lands |
| `Python <component>` | it stays Python, as go-core.md's keep table says (it wraps Python itself), and moves under `components/<component>/` as a Python component on kern | its move lands |
| `ad hoc` | a report run by hand that nothing calls: it leaves the tracked tree, kept by whoever runs it as an ad hoc script or component (`se component add`) | it is untracked |
| `door` | the Python side of a door (git, processes, the shell, the Go components): it stays while a Python caller needs it and goes with its last one | its last Python caller goes |
| `launcher` | a shell or PowerShell script a host, a hook or CI runs before the `se` binary is there, or the Python it hands over to that places the binary; it stays, as thin as it is, and runs the binary where one stands | never: a binary cannot place itself |
| `data` | a table a component reads; it moves with its reader's port into that component's folder | its reader's port lands |

A fate of `Go`, `Python` or `ad hoc` is work still standing: hygiene's check `scripts-standing`
names each such script while it stands.

## The inventory

Each row: the entry, what it reads, what it writes, and its fate. "GitHub" is GitHub's API through
`gh` or the REST door (`gh_rest.py`); "git" is git through `git_door.py`; "processes" are other
programs through `process_door.py`; "disk" is files of the checkout or the machine.

| script | reads | writes | becomes |
|---|---|---|---|
| `scripts/adapter_sync.py` | an adapter's sync contract, the network | one logged write path | Go `integration`: the adapter sync verbs, behind kern's network door |
| `scripts/agent_lint.py` | agent and skill files | findings | Go `checks`: the layout checks, beside `se_plugin.py check` |
| `scripts/api_surface.py` | `scripts/*.py`, git tags | `docs/api-surface.toml` | Go `checks`: the release proof |
| `scripts/bash.ps1` | git's location, PATH | starts bash | launcher: PowerShell's way to SE's shell scripts on Windows |
| `scripts/battery.py` | the files each test reaches, `go test -json`'s events | the battery's progress log, keys and verdicts | Go `integration`: the test budget, beside `suite_runs.py` |
| `scripts/bootstrap.sh` | the machine's tools | uv and Python in the user's home | launcher: the session's start up to an interpreter, which hands over to `se_bootstrap.py` |
| `scripts/build_docs.py` | `docs.md` and the notes it lists, obs | the documentation's HTML | Go `render`: ported (components/render/docs); the deprecated forward to `se render docs` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/checkout_lock.py` | the checkout's git directory, `SE_CHECKOUT_LOCK` | the checkout's lock | door: writes into a checkout outside a commit (rule book tst-006) |
| `scripts/ci_queue.py` | CI's queue of platform legs | its bound | Go `integration`: CI's legs |
| `scripts/ci_reuse.py` | GitHub's check runs of a tree | whether a run reuses a result | Go `integration`: one suite run per tree |
| `scripts/ci_steps.py` | the check job's step variables, git, GitHub, processes | each step's verdict and annotations | Go `integration`: the check job's steps |
| `scripts/ci_trust.py` | git, GitHub's runs | CI's trust verdict | Go `integration`: trusted landings |
| `scripts/claude_settings.py` | a repository's `.claude/settings.json` | its permission rules | Go `start`: the project setup |
| `scripts/cold_run.py` | nothing | a deprecated stub naming where the reader went | ad hoc: left the tree; the stub goes with the next major |
| `scripts/comment_authors.py` | a comment's author and the repository's owner | one flag | Go `delegation`: who wrote a comment, ported (`components/delegation/authors.go`); the original stands for the comment records work_tickets.py still writes (`comment_record`); deliver and field-report read comments in Go |
| `scripts/commit_checks.py` | `se.toml` `[commit_checks]`, the staged tree through git | the commit hook's verdict | Go `checks`: the commit checks, which the hook asks |
| `scripts/component_versions.py` | git, each component's version | the versions assigned at the landing | Go `integration`: component versions |
| `scripts/copilot.py` | git, Copilot's JSON lines | the opt-in install, the smoke verdict | Go `start`: SE under Copilot |
| `scripts/copilot_guards.py` | `se.toml` | the guards that are on | Go `start`: Copilot's request guards |
| `scripts/copilot_smoke.sh` | the pinned Copilot CLI | the smoke run's JSON lines | launcher: CI's smoke test of a real Copilot |
| `scripts/decision_rows.py` | the field reports of a window's landings | their Decisions rows | Go `retro`: the retro's facts |
| `scripts/deck.py` | a decision note, obs | a deck, its answers | Go `render`: ported (components/render/deck); the deprecated forward to `se render deck` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/deck_look.py` | a built page, Chromium through chromedp | its findings at each width and theme | Go `render`: ported (components/render/look); the deprecated forward to `se render look` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/door_report.py` | the se binary | the deprecated forward to `se doors` | Go `checks`: ported (`components/checks/doors.go`); the forward goes with the next major |
| `scripts/doors/` | | | data: the doors' declarations, which `se doors` reads (components/checks) |
| `scripts/enums.py` | the enum notes under `templates/enums/`, the tree's front matter | each field outside its enum | Go `checks`: the enums check |
| `scripts/feedback.py` | the commands' time budgets | progress words | Go `delivery`: the feedback budgets, beside the commands they time |
| `scripts/fleet_settings.py` | `fleet/settings.toml`, the live settings | the differences, SE's GitHub settings applied | Go `fleet`: settings-check and settings-apply |
| `scripts/generated.py` | `generated.yaml`, git, each generator's fresh run | the markers' verdict | Go `checks`: generated files |
| `scripts/gh_rest.py` | GitHub's REST API | gh's porcelain answers | Go `delegation`: through kern's GitHub component, its REST backend ([The order](#the-order), kern's ticket) |
| `scripts/git_door.py` | git | git's answers | door: git's, kern's `kern/git` in Go |
| `scripts/go_door.py` | the `se` binary | the Go components' answers | door: the Go components' |
| `scripts/godmode.py` | git, the owner's lease refs (`refs/godmode/<tree>`) | a lease ref on origin, its consumption at landing | Go `delivery`: the owner's exact-tree lease, beside the landing gates |
| `scripts/host-limits.toml` | | | data: the hosts' documented limits, with `host_size.py` |
| `scripts/host_registrations.py` | each host's configuration | rows for the doctor | Go `start`: the doctor's probe |
| `scripts/host_size.py` | the generated layout, `host-limits.toml` | a report | Go `checks`: the layout's size |
| `scripts/host_validate.py` | the hosts' validators as processes | a report | Python `components`: the hosts' validators the suite beside (`tests/beside_host_validators.py`) runs |
| `scripts/hosts.py` | the environment, a hook payload | the host and the project | Go `start`: the host table, which `hosts.sh` keeps for the shell |
| `scripts/hosts.sh` | the environment, a hook payload | the host and the project | launcher: the host table the hooks source |
| `scripts/hygiene.py` | the se binary | the deprecated forward to `se hygiene` | Go `checks`: ported (`components/checks`); the forward goes with the next major |
| `scripts/impact_selection.py` | git's changed files, the Python import graph, `go list`, se.toml `[tests.selection]` | the test files, suites beside and Go packages a change reaches | Go `delivery`: the suite's selection, beside the suite |
| `scripts/input_log.py` | session transcripts | the person's words, on this machine | Go `retro`: the input log |
| `scripts/interfaces.py` | the interface templates' schemas | the texts sessions pass | Go `template`: the interfaces |
| `scripts/interfaces/` | | | data: the generated interface schemas, with `interfaces.py` |
| `scripts/issue_kinds.py` | | the kinds of issue | Go `delegation`: the issue kinds, ported (`components/delegation/kinds.go`); the original stands for retro.py and overhaul.py until their ports |
| `scripts/kern_names.py` | the core's bus | the names it reads | door: the Python reader of kern's names, which goes with its last caller |
| `scripts/limit_restart.py` | the sessions stopped on a usage limit or waiting for input | their findings | Go `fleet`: the fleet check's session findings |
| `scripts/metrics.py` | the commands' runs | one JSON line per run, the report | Go `integration`: metrics |
| `scripts/outside_text.py` | text from outside the fleet | its envelope | Go `delegation`: outside text as data, ported (`components/delegation/outside.go`); the original stands for retro.py until its port |
| `scripts/overhaul.py` | git, the scripts' AST, GitHub | the overhaul's facts, its check | Python `overhaul`: its facts and its code check read Python's AST |
| `scripts/overhaul_scrutiny.py` | the tests, the doors, the files over the bound | the scrutiny facts | Python `overhaul`: with `overhaul.py` |
| `scripts/pr_issues.py` | the se binary | the deprecated forward to `se delivery pr-issues` | Go `delivery`: the issue rule is ported (`components/delivery`); the forward goes in the next major release |
| `scripts/process_door.py` | | other programs' answers | door: the processes' |
| `scripts/public_check.py` | the se binary | the deprecated forward to `se public-check` | Go `public-check`: the check is ported (`components/public-check`); the forward goes in the next major release |
| `scripts/public_check_door.py` | the `se` binary's `public-check` | the public check's verdict and its text verbs' answers | door: the public check's, `components/public-check` |
| `scripts/python_syntax.py` | Python files | their syntax facts as JSON | door: Python's own parser, which the Go checks ask (components/checks), as Go holds none |
| `scripts/readme.py` | README.md | its verdict, its one command | Go `checks`: the one-page README |
| `scripts/references.py` | the tree's text, the scripts' parsers | dangling references | Go `checks`: dangling references, which `template`'s rule `dangling` already ports |
| `scripts/research_report.py` | a researcher's report fields, the template engine | its deck and HTML file | Go `render`: ported (components/render/report); the deprecated forward to `se render research-report` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/retro.py` | git, GitHub, the transcripts, the review trigger | the retro's facts and its deck's input | Go `retro`: collect, bless, file, outcome and due |
| `scripts/review.py` | a pull request, GitHub | the reviewer's brief, the review comment | Go `review`: brief and file |
| `scripts/review_door.py` | the review trigger's binary | when a retro or an overhaul is due | door: the review trigger's |
| `scripts/review_gate.py` | git, the review comments | whether a risky change lands | Go `review`: the review gate |
| `scripts/rewrite_history.py` | the se binary | the deprecated forward to `se public-check rewrite` | Go `public-check`: the rewrite is ported (`components/public-check` rewrite.go); the forward goes in the next major release |
| `scripts/rule_book.py` | the rule book | its findings | Go `checks`: the rule book |
| `scripts/rule_of_five.py` | the surfaces a person sees | crowded surfaces | Go `checks`: the rule of five |
| `scripts/se.py` | the command modules | | Go `start`: the `se` command, which the binary's verbs replace |
| `scripts/se_bootstrap.py` | the release pin, the hook's payload, the release | `~/.se/bin`, `.se/.runtime` | launcher: the session's start after the shell, which places the `se` binary and runs the start's steps through its verbs |
| `scripts/se_components.py` | `components/*/component.toml`, the scripts' parsers | the Python components' runner | Python `components`: the runner of every Python component, kern's Python SDK beside it |
| `scripts/se_doctor.py` | the box: git, GitHub, the network, processes | one read-only report | Go `start`: the doctor |
| `scripts/se_guidance.py` | the guidance trees | the resolved guidance, the tool files | Go `guidance` |
| `scripts/se_home.py` | origin through git | the home | Go `start`: kern's `kern/home` answers the same |
| `scripts/se_hook.sh` | the host's hook JSON, the binary kern.path names | the `se session-hook` answer, else stop-check's | launcher: every session hook, which it hands to the `se` binary (components/hook) |
| `scripts/se_mcp.ps1` | the release pin | starts `se mcp-launch` | launcher: the MCP door on Windows |
| `scripts/se_mcp.sh` | the release pin | starts `se mcp-launch` | launcher: the MCP door |
| `scripts/se_modules.py` | `se.toml`, `se.lock`, git, the network | the placed modules, the lock | Go `start`: finding and placing components, on the start's path |
| `scripts/se_new.py` | kern's template | a new application | Go `start`: `se new app` |
| `scripts/se_plugin.py` | `src/`, `guidance/` | the plugin's layout | Go `checks`: the plugin build and its check |
| `scripts/se_relay.py` | kern's GitHub relay | the relayed steps | Go `delegation`: kern's GitHub component serves the steps itself |
| `scripts/se_runtimes.py` | a component tree's runtimes, processes | the runtimes' verdict | Go `start`: the runtimes check |
| `scripts/se_script.py` | | the scripts' help and logging | door: the shared part of every Python script, which goes with the last one |
| `scripts/se_setup.py` | git, the se binary, processes | the hooks, the merge driver, the identity, the local list's ignore line | Go `start`: a clone's hook setup |
| `scripts/se_start.py` | the se binary | the deprecated forward to the start's verbs, and the trial-start entrance (`status --offline`) every released SE runs | Go `start`: the steps are ported (`components/start`); the forward goes once no supported SE trial-starts through it |
| `scripts/se_switches.py` | `scripts/switches/` | the switches that are on | Go `start`: the switches |
| `scripts/se_templates.py` | the se binary | the deprecated forward to `se templates` | Go `template`: ported (`components/template`); the forward goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/se_usage.py` | | the use log's shape | Go `retro`: the use log, which kern's core writes |
| `scripts/se_workflows.py` | git, the project's workflows | their generated local copies | Go `start`: the workflows |
| `scripts/session_cost.py` | nothing | a deprecated stub naming where the report went | ad hoc: left the tree; the stub goes with the next major |
| `scripts/setup.ps1` | | | launcher: a clone's setup on Windows, handed to `se_setup.py` |
| `scripts/setup.sh` | | | launcher: a clone's setup, handed to `se_setup.py` |
| `scripts/shell_door.py` | | the shell's answers | door: the shell's |
| `scripts/spawn_guard.py` | the tests' process starts | refused starts | Python `components`: a pytest plugin, which wraps Python itself; it moves beside the tests' fakes |
| `scripts/story_check.py` | a story deck | its findings | Go `render`: ported (components/render/story); the deprecated forward to `se render story-check` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/suite_runs.py` | a suite's output | whether it ran a test | Go `integration`: the test budget |
| `scripts/switches/` | | | data: the switch table, with `se_switches.py` |
| `scripts/template_door.py` | the Go template engine | its answers | door: the template engine's |
| `scripts/template_import.py` | a template's source tool | its Markdown | Go `template`: import adapters |
| `scripts/templates.py` | the se binary | the deprecated forward to `se templates`, `se template scaffold` and `interfaces.py` | Go `template`: ported (`components/template`); the forward goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/timeline.py` | GitHub, kern's names, obs | the Timeline | Go `render`: ported (components/render/timeline); the deprecated forward to `se render timeline` goes in the next major (docs/upgrading.md "SE 25") |
| `scripts/transcript_signals.py` | session transcripts | counts for a retro | Go `retro`: the retro's transcript counts, which `retro.py collect --signals` reads |
| `scripts/upgrade_guide.py` | the upgrade guides | their shape's findings | Go `checks`: the upgrade guides |
| `scripts/verdicts.py` | git's directory | the checks' verdicts on a tree | Go `integration`: the verdicts a push needs |
| `scripts/version_control.py` | the doors' declarations | their block list | Go `delegation`: the version-control door's block list, whose command layer is Go already (`template`) |
| `scripts/work_tickets.py` | GitHub, git, processes, the shell, the network, the Go components | the ticket queue, issues, pull requests, landings | Go `queue`, `delegation`, `delivery`, `integration`, `fleet`: [The split of work_tickets.py](#the-split-of-work_ticketspy) |

## The split of work_tickets.py

`work_tickets.py` already declares its commands by job: each command group is a component
declaration, `components/<group>/component.toml`, which its parser writes and kern serves. The
split follows those groups, each group one Go component; the callers are the roles and hooks that
run them today.

| group | its commands | callers | Go component |
|---|---|---|---|
| `tickets` | `components/tickets/component.toml` | the worker; a landing's close-out (`close`) | `queue`: `status` ported first (below), then `init`, `create`, `move`, `review-note`, `probe`, `close` |
| `issues` | `components/issues/component.toml` | SE (`file`, `route`, `backlog`), the worker (`intake`, `refresh`, `comments-read`), the integrator (`escalate`, `paused`), CI (`unhold`), the hook (`intake`'s beat) | `delegation`, with the work delegation of #1838: it reaches GitHub only through kern's GitHub component |
| `delivery` | `components/delivery/component.toml` | the worker (`field-report`, `sync`, `identity`, `deliver`, `push`), the integrator (`guard`, `pr-body`), the hooks (`verified`, `stop-check`, `beat`), CI (`accept`, `field-report --check`) | `delivery`: `identity`, `verified`, `accept`, `checks`, `pr-body`, `field-report`, `stop-check`, `deliver` and `guard` ported (components/README.md "Delivery in Go"), the Go hook running `stop-check` in its process; `beat` is `delegation`'s, which the Go hook runs in its process too |
| `integration` | `components/integration/component.toml` | the integrator (`integrate`, `release`, `refs`, `start`, `claim`, `ready`, `queue`), SE (`turn-start`, `fleet-check`, `leftovers`, `unclaim`), CI (`suite`, `file-seconds`, `test-seconds`, `dispatch`, `settings-apply`) | `integration`; `start`, `claim`, `unclaim`, `ready`, `capacity`, `dispatch` and `turn-start` go to `delegation`; `fleet-check`, `leftovers`, `settings-check`, `settings-apply` and `parity` to `fleet` |

The other scripts' groups (`review`, `retro`, `overhaul`, `scaffold`, `guidance`) go as their rows in
[The inventory](#the-inventory) say.

### One API, two adapters

A Go component declares each command once, an `index.CommandDecl` with its usage, help, class,
whether it is read-only or writes through its requests, and its `mcp` line. From that one
declaration:

- **MCP:** kern's door serves every read-only command as the tool of its instance and every
  writing one as `<instance>_write`; the core runs it, so a call through the door is the command's
  call (kern's README "The MCP door").
- **CLI:** the `se` binary's verb of the group (`cli.Verb`, `se <group> <command>`) runs the same
  function the declaration names, its flags those of the usage, its exit code the command's.
- **Python callers** ask the verb through `scripts/go_door.py` while they stand, and keep no
  implementation of their own; the script's subcommand stays a thin route until its callers name
  the verb, so no prose names a command that does not answer.

The first port is `work_tickets.py status`, as `queue status` (`components/queue`): its report,
the JSON keys and the text it printed, and the git it judges, through kern's git door. The
command line `se queue status`, the tool `queue` of kern's MCP door and `work_tickets.py status`
(through `go_door.py`) answer one report, which `components/cmd/se/queue_test.go` holds against
the built binary and the real core. The rest of `tickets` followed: `init`, `create`, `move`,
`review-note`, `probe` and `close` are `se queue <command>` (`components/queue/tickets.go`,
`commands.go`), held word for word to the Python original's answers on one fixture checkout,
recorded before it went (`testdata/python-answers.json`, `answers_python_test.go`). intake asks
`se queue init` and a landing's close-out `se queue close --remove`; `work_tickets.py`'s ticket
commands are routes to the verbs through `go_door.py`, which builds the binary from `components/`
where a session's is older, so every prose caller answers. The Python originals went
(`components/ports.toml` `[ports.queue]`).

## The shared names

kern's pooled expectations (kern#8) test a reader's expectation of a name by the name's writer, so
each new component reads and writes names and types with one writer each. The names that stand:

| name | type | writer | readers |
|---|---|---|---|
| `github/issues/<key>`, `github/pulls/<key>`, `github/comments/<key>`, `github/checks/<key>` | `github.issues`, `github.pulls`, `github.comments`, `github.checks` | kern's GitHub component | `fleet`, `retro-due`; then `delegation`, `delivery`, `integration`, `review`, `retro` |
| `github/issue-lists/<key>`, `github/pull-lists/<key>` | the lists' snapshots | kern's GitHub component | `fleet`; then `delegation`, `integration` |
| `origin/branches`, `origin/tracker` | `map[string]time.Time`, `string` | `origin` | `fleet`, `retro-due`; then `delegation`, `delivery` |
| `fleet/findings` | `fleet.findings` | `fleet` | the greeting; then `delegation` (what is stuck before a start) |
| `retro-due/due` | the review trigger's answer | `retro-due` | the greeting; then `retro` |
| `clock/second` | `int` | kern's clock | kern's GitHub component |

The names and types the ports add, each with its one writer:

| name | type | writer | readers |
|---|---|---|---|
| `delegation/ready` | `se.work-issues`: the startable work issues, each parsed once (its requirements, acceptance, blockers, labels) | `delegation` | `integration` (the close-out's starts), the greeting |
| `delegation/claims` | `se.claims`: each claimed issue with its beat | `delegation` | `fleet`, `integration` |
| `delivery/reports/<pull>` | `se.field-report`: a delivered pull request's field report, parsed once | `delivery` | `integration`, `review`, `retro` |
| `integration/queue` | `se.deliveries`: the delivered pull requests in landing order | `integration` | the greeting, `fleet` |
| `integration/verdicts/<tree>` | `se.verdict`: the checks' verdict on a tree (today `verdicts.py`) | `integration` | `delivery` (push), `public-check` |
| `public-check/verdict/<tree>` | `se.verdict` | `public-check` | `delivery`, `integration` |

The requests the ports bind, each to a verb of an I/O component: GitHub's writes to kern's
GitHub component (`github.issue-create`, `github.issue-comment` and `github.step`, the last for a
read or write its typed verbs lack yet); a filled template to `template.fill` and `template.accept`.
A component that reads git asks kern's git door, as `queue` and `origin` do; none reaches GitHub,
git or the disk past its door.

## The rule

What keeps a tracked behaviour script from growing back:

- **The inventory is a check.** hygiene's check `scripts` refuses a tracked entry directly under
  `scripts/` that [The inventory](#the-inventory) does not list, a row of no tracked entry, and a
  row whose fate is none of [The fates](#the-fates). It refuses from the first: every script is
  listed, so a new one fails the commit hook and CI until its row says what it becomes, and a
  script meant to stay ad hoc stays untracked, as AGENTS.md says.
- **What stands is named.** hygiene's check `scripts-standing` names each script whose fate is
  `Go`, `Python` or `ad hoc` while it stands, at the level `SCRIPTS_STANDING_LEVEL`: `warn` while
  the ports land, and the landing that moves the last sets `error`, with no baseline (overhaul
  #1993 finding 23). A port's originals then go by `components/ports.toml` and hygiene's check
  `originals`, as before.
- **A managed file is written by its command.** The `queue` component's guard watches each tool
  call that writes a ticket, a queue record or a generated file and names the command that writes
  it (components/README.md, `queue`): at `level = "error"` in `wiring.toml` it refuses the write
  before it runs, since every ticket command runs in Go (`warn` would tell the agent after it). A
  filled template is the template gate's (docs/templating.md "Templates").
- **Not picked:** making kern's script count read tracked scripts too. The count finds ad hoc
  scripts worth promoting; a tracked script is already in the inventory, whose check is cheaper
  and fails at the commit instead of at the next retro.

## The order

The GitHub-facing ports first, so the private GitHub fakes of SE's tests go with kern#8; then the
hook paths, where an interpreter costs most; then the rest. Each package is one work issue, its
port whole with its tests and its callers moved, its original deleted:

1. **kern: typed GitHub reads and lists** (kern's repository): the GitHub component lists a
   repository's issues and pull requests and reads an issue's comments (kern-lists-on-proxy), so
   no port needs `gh_rest.py`'s porcelain.
2. **kern: expectations of shared names** (kern#8): the pooled expectations for the names of
   [The shared names](#the-shared-names), so each port's readers are tested by the writers.
3. **`queue`, the rest of `tickets`** (landed): `init`, `create`, `move` (with `--evidence` and
   `--checked`), `review-note`, `probe`, `close`; the Python component `tickets` holds routes to
   the verbs only, and goes with the last prose caller that names them.
4. **`delegation`** (work-delegation-module-in-go, #1838): the `issues` group (landed: `se issues
   <command>`, `components/delegation`, held word for word to the Python original's answers,
   `testdata/python-answers/`; it asks `work_tickets.py filing-gate` for the template gate and the
   filing check until their owners' ports) and the starts of
   `integration` (landed: `start`, `claim`, `unclaim`, `ready`, `capacity`, `dispatch`, `turn-start`
   and `message write`, `se starts <command>`, with `dispatch.py`, held to the original's answers
   the same way; they ask `filing-gate` for the checkout's sync, the field report check and the
   fleet check until their owners' ports), with `comment_authors.py`, `issue_kinds.py`, `outside_text.py`, `version_control.py`,
   `se_relay.py` and `gh_rest.py`; SE's tests' private GitHub fakes go with them.
5. **`delivery`:** the `delivery` group, `pr_issues.py` (ported: `se delivery pr-issues`, its
   forward stands one release), `late_push.py`, `feedback.py`; the hooks' `verified`, `stop-check`
   and `beat` run in the binary, with no interpreter on the hook path.
6. **`public-check`:** landed: `public_check.py` and `rewrite_history.py` are
   `components/public-check` (`se public-check`, `se public-check rewrite`), its public list
   `terms.toml` with it; the hooks run it through `.githooks/se-check`. Both scripts stand one
   release as deprecated forwards.
7. **`integration`:** the rest of the `integration` group, `ci_*.py`, `component_versions.py`,
   `metrics.py`, `suite_runs.py`, `verdicts.py`, `adapter_sync.py`; `work_tickets.py` is gone.
8. **`fleet`:** `fleet-check`, `leftovers`, `settings-check`, `settings-apply`, `parity`, `fleet_settings.py`,
   `limit_restart.py` move whole into the component that already computes the findings.
9. **`review` and `retro`:** `review.py`, `review_gate.py`, then `retro.py`, `decision_rows.py`,
   `input_log.py`, `se_usage.py`.
10. **`checks`:** hygiene and every check it runs, the plugin build, `commit_checks.py`.
11. **`start`, `template`, `guidance`:** the rest of `se_start.py`, `se_modules.py`, the doctor and
    the setup scripts' Python, `se_guidance.py`; the template engine is Go's alone (work issue
    go-template-engine-only).
12. **The Python components and the ad hoc reports:** `overhaul` and the runner move under
    `components/`; `render` is ported to Go (components/render, work issue render-to-go); the ad hoc reports leave the tree; the doors go with their last callers,
    and `SCRIPTS_STANDING_LEVEL` becomes `error`.
