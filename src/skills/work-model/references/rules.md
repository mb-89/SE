# Rule book

Reader: whoever designs, reviews or judges a change to se or a project that uses it, and every
place that cites a rule.

Every rule lives here once, cited by its id. Other places name the id and link here; they never
restate the rule. `uv run --no-project python <se>/scripts/rule_book.py` checks the book, and the suite runs it.

## Ids

An id is `<area>-<number>` for a cross-cutting rule and `p-<project>-<number>` for a project's
rule, lowercase, the number with at least three digits: `gen-001`, `p-se-001`. A number may grow
past 999.

The areas; no area starts with `p-`:

| Area | What it covers |
|---|---|
| `gen` | everything we do |
| `des` | software design |
| `tst` | testing and quality |
| `doc` | documentation and surfaces |
| `wrk` | work and fleet |
| `dec` | decisions |
| `pub` | publishing and security |

- **Projects:** each project has its own section, `p-` and its short name in lowercase letters and
  digits: `p-se`, `p-obs`, `p-go` for the frozen Go line. Any number of projects can be added.
- **Never reused:** a retired rule keeps its id and says why it was retired.
- **Assigned by integrators:** a worker that needs a new rule proposes it with a placeholder name
  in its field report; the integrator gives it the next free number of its section.

## The shape of a rule

Each section is a `## <prefix>: <title>` heading, and each rule a `### <id> <name>` heading in its
section, followed by these fields:

| Field | What it holds |
|---|---|
| the rule's sentence | one sentence stating the rule |
| **Why:** | the reason |
| **Without it:** | what we lose if the rule is dropped |
| **Prevents:** | the kinds of defects it prevents, named as defect classes, not single incidents |
| **Implementations:** | one item per language or project, each linking the check, script or skill passage that does it, or saying "by judgment"; an item labelled `Go line (frozen):` records how the frozen Go line did it and does not count as a live implementation |
| **Related:** | the ids of related rules, or "none" |
| **Retired:** | only on a retired rule, the reason |

The check refuses a malformed id, a project id without `p-`, a duplicate or reused retired id, a
rule outside its section and a rule missing any of these fields; it lists, without failing, every
rule whose only implementation is "by judgment".

## gen: everything we do

### gen-001 Mechanize first

Every step that can be a deterministic, tested command is one, written ad hoc as a script or an ad
hoc component while it serves one agent and promoted to a tracked component once the whole system
needs it, and agents keep only judgment.

- **Why:** a command does the same thing every time and its tests say so; an agent following prose
  does it a little differently each time; and an ad hoc solution left untracked never becomes a
  lasting cost until it has earned its place.
- **Without it:** repeated procedures stay prose, and each run of them is a new chance to skip a
  step; or every quick fix is tracked and tested at once, so none is quick.
- **Prevents:** a step skipped or done differently by hand; a procedure whose prose and practice
  drift apart; an ad hoc script committed before it was worth keeping.
- **Implementations:**
  - se: the work model's [Mechanical first](../SKILL.md#rules-for-all-roles), the commands of
    [`<se>/scripts/work_tickets.py`](../../../../scripts/work_tickets.py) with their tests.
  - se, ad hoc: an ad hoc solution stays untracked — a script, or a component
    [`se component add`](../../../../docs/applications.md#ad-hoc-components) scaffolds under `.se/components/`,
    whose uses kern counts so [`retro.py collect`](../../../../scripts/retro.py) names what to
    promote to a tracked `components/` (`docs/go-core.md` weighs Python against a port to Go).
  - Go line (frozen): the retro counted `by-hand` answers and the scripts in the Go line's
    src/scripts/ directory.
- **Related:** gen-002, wrk-006

### gen-002 Single point of truth

Every fact or decision has one owner that computes it, and everything else calls it, links to it
or is generated from it.

- **Why:** a fact written twice drifts, and nobody can tell which copy is right.
- **Without it:** every change to a fact must find all its copies, and the ones it misses
  contradict it.
- **Prevents:** drift between two copies; a change applied in one place and missed in another.
- **Implementations:**
  - se: [`AGENTS.md`](../../../../AGENTS.md) ("SPOT everywhere");
    [`<se>/scripts/se_plugin.py`](../../../../scripts/se_plugin.py) generates both hosts' agents and
    their shared skills from `src/`, every pytest run builds them first (`tests/conftest.py`), and
    `tests/test_se_plugin.py` checks they match.
  - se: [`<se>/scripts/hygiene.py`](../../../../scripts/hygiene.py)'s check `spot` refuses a
    second computation of a known fact (`KNOWN_FACTS`, each with its owner function).
  - se: a newly declared fact warns first, while its second computations move to its owner;
    otherwise by judgment in review, which declares each fact it finds computed twice.
  - Go line (frozen): `se overhaul read` listed duplicates and near-duplicates.
- **Related:** des-005, doc-001, gen-005

### gen-003 Fail open for advice, closed for enforcement

Logging and help never block, and a check that guards something refuses when it cannot decide.

- **Why:** advice that blocks stops work for nothing, and a guard that passes when unsure guards
  nothing.
- **Without it:** a broken log stops a release, or a gate that could not see the commits lets them
  through.
- **Prevents:** a gate that passes what it could not check; work blocked by an optional helper.
- **Implementations:**
  - se: [`<se>/scripts/public_check.py`](../../../../scripts/public_check.py) exits 2 on a setup
    error, on a shallow clone that hides commits and on a running se off its pin
    ([Public safety](../../../../AGENTS.md#public-safety)); `field-report --check` refuses a report
    it cannot match to the issue.
- **Related:** pub-001, pub-007, wrk-006

### gen-004 Blameless

Fix what produced a bad outcome (a rule, a tool, a prompt), never just the outcome.

- **Why:** an outcome fixed by hand comes back; the rule or tool that produced it is still there.
- **Without it:** the same defect recurs with every package that meets the same cause.
- **Prevents:** a recurring defect whose cause is never fixed; blame in place of a fix.
- **Implementations:**
  - se: the field report's Retro, whose proposed improvement names a target file and the change
    ([pull request template](../../../../.github/pull_request_template.md)); otherwise by judgment.
- **Related:** gen-001, gen-005

### gen-005 Consistency

The system agrees with itself: every part fits the parts that rely on it, and no prose describes
behaviour other than what the code does.

- **Why:** a reader trusts what they read; a part that disagrees with another misleads whoever
  reads it.
- **Without it:** documentation, generated files and code drift apart until none of them can be
  trusted.
- **Prevents:** prose that describes behaviour the code does not have; a generated file out of date
  with its source; a link to an anchor that no longer exists.
- **Implementations:**
  - se: the suite builds the generated layout before its tests (`tests/conftest.py`), and
    `tests/test_se_plugin.py` checks they match their source; `tests/test_agent_definitions.py`
    (every link and anchor resolves), [this book's check](../../../../scripts/rule_book.py); the
    reviewer, by judgment, for its change.
  - Go line (frozen): the battery's mechanical checks and generated manifests; the retro and the
    overhaul.
- **Related:** gen-002, doc-001

### gen-006 Frozen inputs

Every piece of work records its template version and effective rules during its input phase
and is checked against them through processing and output until closure, adopting newer inputs
only by explicit opt-in or on reopening.

- **Why:** moving acceptance criteria make work endless.
- **Without it:** an answered draft is refused for a form introduced after it was answered.
- **Prevents:** mid-work template drift; new required sections imposed on completed answers.
- **Implementations:**
  - se: [`templates.py`](../../../../scripts/templates.py) records effective template inputs,
    nested templates and rules, and every parsed document carries them into its checks.

    `templates.py renew <template> --body-file <file>` starts a new input phase, on reopen or
    by explicit choice; raising the marker's version to the current version also opts in.
    New and reopened work take the newest inputs; older work may choose to adopt them too.

    [`retro.py`](../../../../scripts/retro.py) records these inputs at collection, and filing
    checks in [`work_tickets.py`](../../../../scripts/work_tickets.py) use the same engine.
  - Other changes to acceptance criteria during processing: by judgment, only by explicit opt-in.
- **Related:** gen-002, gen-005

## des: software design

### des-001 Locality

One change happens in one place, and the system picks it up everywhere by registration, never by
hand-kept lists.

- **Why:** understanding or making a change should mean reading one place.
- **Without it:** every addition needs edits in several lists, and a missed list is a silent bug.
- **Prevents:** shotgun surgery; a hand-kept list that misses a new entry.
- **Implementations:**
  - se: [`<se>/scripts/se_plugin.py`](../../../../scripts/se_plugin.py) finds every agent and skill
    under `src/` by itself; otherwise by judgment.
  - Go line (frozen): `se overhaul read` counted files touched per change.
- **Related:** des-002, des-008

### des-002 Modularity

Behaviour lives in modules with a small contract, so a change to one module needs only that
module and its contract.

- **Why:** a contract is smaller than the whole system; an agent that needs only it works faster
  and breaks less.
- **Without it:** every change needs the whole system in the head of whoever makes it.
- **Prevents:** a change that breaks a far part of the system; a framework that depends on an
  application.
- **Implementations:**
  - se: projects use se and obs as pinned modules ([docs/modules.md "Modules"](../../../../docs/modules.md#modules));
    framework and application repositories are kept apart
    ([Rules for all roles](../SKILL.md#rules-for-all-roles)).
  - Go line (frozen): v5's index and modules registering with a small core.
- **Related:** des-001, des-003

### des-003 Thin adapters

The logic lives in one place, and each host adapter is thin and generated from it.

- **Why:** a host is a way in, not a second implementation; logic in an adapter is logic written
  twice.
- **Without it:** each host behaves a little differently, and fixes reach only one of them.
- **Prevents:** drift between hosts; behaviour that exists only on one host.
- **Implementations:**
  - se: one source in `src/`, generated into Claude Code's and Copilot's agents and their shared skills by
    [`<se>/scripts/se_plugin.py`](../../../../scripts/se_plugin.py); the
    [adapter sync contract](project.md#adapter-sync-contract).
  - Go line (frozen): the Go program owned the logic; the plugin, the CLI and the generated UI were
    thin.
- **Related:** gen-002, des-002

### des-004 One door per outside thing

Each outside thing (git, GitHub, processes, disk, the network, the clock) is reached through one
door, and a run reads its inputs once, computes, then writes its outputs.

- **Why:** one door is one place to fake, to measure and to fix; inputs read at different times
  disagree, and reading again what a run already has is slow.
- **Without it:** outside calls spread through the code, tests need the real world, and a run acts
  on a mix of old and new state.
- **Prevents:** a test that needs a real service; a run that acts on inputs read at different
  times; one call per item where one batched read would do.
- **Implementations:**
  - se: git only through [`<se>/scripts/git_door.py`](../../../../scripts/git_door.py), which
    [`<se>/scripts/hygiene.py`](../../../../scripts/hygiene.py) checks in CI's `check` job, with no
    other git subprocess allowed.
    - Every door declares its block list in `<se>/scripts/doors/`, and
      [`<se>/scripts/door_report.py`](../../../../scripts/door_report.py) refuses each reach
      outside one at its door's level in the `check` job and the commit hook.
    - A door is at `warn` from the day it is declared while its reaches move, then at `error`;
      there is no baseline.
    - [`<se>/scripts/work_tickets.py`](../../../../scripts/work_tickets.py) reaches GitHub only
      through its `run_gh` functions, and without `gh` a role uses the host's GitHub tools
      ([Without gh](without-gh.md#without-gh)); otherwise by judgment.
  - kern: git only through its Go door, `kern/git`, which kern's own repository holds to the same
    rule in its CI.
  - Go line (frozen): the battery's `io-module` and `programs` rules (`proc.Programs`; GitHub
    through its own HTTP client, never `gh`); a box's take, local work and land.
- **Related:** tst-001, des-009, des-017, des-018

### des-005 Once and only once

Generalize repeated code into one helper each place calls: a block of six lines or more is written
once, while a shorter copy is better than a little dependency.

- **Why:** a fact in code has one owner like any other, but a premature abstraction costs more than
  the copy it removes.
- **Without it:** either copies drift, or every pair of similar lines grows a shared helper nobody
  can change.
- **Prevents:** duplicated and near-duplicated code; an abstraction with one real user.
- **Implementations:**
  - se: [`se overhaul check`](../../../../docs/work-commands.md#work-commands) refuses a block of six
    lines or more written twice in SE's code (its scripts and its Go files), in the commit hook and `<se>/scripts/hygiene.py`'s
    check `code`; the reviewer judges a near-duplicate for its change; an overhaul reads the helpers to
    make and the near-duplicate functions `se overhaul facts` lists.
  - Go line (frozen): `se overhaul read` listed duplicates and near-duplicates.
- **Related:** gen-002, des-006

### des-006 KISS and YAGNI

Build nothing for a second user or a case that does not exist yet.

- **Why:** speculative generality is code to read, test and keep that serves nobody.
- **Without it:** the code grows options and layers whose only effect is to slow every change.
- **Prevents:** speculative generality; unused surfaces; a one-user abstraction.
- **Implementations:**
  - se: by judgment, the reviewer for its change; an overhaul reads the script commands no
    authored text names, which [`se overhaul facts`](../../../../docs/work-commands.md#work-commands) lists.
  - Go line (frozen): `se overhaul read` listed one-user abstractions and unused surfaces.
- **Related:** des-005, des-015

### des-007 Single responsibility

Each function and module does one thing, keeps its concerns apart and either answers a question or
changes state, not both.

- **Why:** a part that does one thing can be named, tested and replaced on its own.
- **Without it:** parts grow until a change to one concern breaks another.
- **Prevents:** long functions and large modules; divergent change; a query with a side effect.
- **Implementations:**
  - se: by judgment, the reviewer for its change; an overhaul reads the longest functions, files
    and parameter lists [`se overhaul facts`](../../../../docs/work-commands.md#work-commands) lists,
    and asks of each file over 1,000 lines which jobs it does.
  - se: a tracked file over 1,000 lines states why in se.toml `[long_files]`; `hygiene.py`'s check
    `long-files` refuses one without a reason ([AGENTS.md "Tests"](../../../../AGENTS.md#tests)).
  - Go line (frozen): `se overhaul read` listed the longest functions and files.
- **Related:** des-008, des-014

### des-008 Open for extension by registration

New behaviour is added by registering it, I/O stays behind small interfaces, and an interface is
as small as its users need.

- **Why:** registration keeps a change in one place, and a small interface is a strong abstraction.
- **Without it:** each extension edits the core, and wide interfaces tie every user to every
  method.
- **Prevents:** a core edited for every extension; an interface whose users each need a different
  part of it.
- **Implementations:**
  - se: by judgment, the reviewer for its change.
  - Go line (frozen): the battery's `io-module` rule.
- **Related:** des-001, des-004

### des-009 Functional core, imperative shell

The computing between reading inputs and writing outputs is pure and works on what was read.

- **Why:** pure code is tested without fakes, and its result depends only on its inputs.
- **Without it:** logic and I/O mix, and every test of the logic needs the outside world.
- **Prevents:** logic that can be tested only against a real service; results that depend on when
  they were computed.
- **Implementations:**
  - se: by judgment, the reviewer for its change.
- **Related:** des-004, tst-002

### des-010 Fail fast

Wrong input is refused at the edge, with where it came from and the remedy.

- **Why:** an error found where it enters is cheap to explain; found later, it hides its cause.
- **Without it:** bad input travels inward and fails far from where it came in.
- **Prevents:** an error reported far from its cause; a message that names neither source nor
  remedy.
- **Implementations:**
  - se: every error message names its source and, where possible, the remedy
    ([Rules for all roles](../SKILL.md#rules-for-all-roles)); otherwise by judgment.
- **Related:** gen-003

### des-011 Clear is better than clever

Write the code a reader understands at first reading.

- **Why:** code is read far more often than it is written, mostly by someone else.
- **Without it:** every change starts with deciphering, and the cleverness hides bugs.
- **Prevents:** code that only its author understands; bugs hidden in a compact trick.
- **Implementations:**
  - se: by judgment, the reviewer for its change.
- **Related:** doc-002

### des-012 Reuse before you write

Before building a check, a skill or an agent, look for one that exists and integrate it.

- **Why:** a maintained tool is tested by its other users; a rewrite starts with none.
- **Without it:** se grows its own copies of tools others maintain better.
- **Prevents:** a home-grown copy of a published tool; maintenance spent on solved problems.
- **Implementations:**
  - se: by judgment, the reviewer for its change.
  - Go line (frozen): the overhaul's `looked_at.outside`.
- **Related:** des-006

### des-013 Patterns where they fit

Use a known pattern where the code has its shape: strategy, table-driven code, template method,
registry, adapter, command and state machine.

- **Why:** a known pattern is a shape the reader already understands.
- **Without it:** the same problems are solved in new ways each time, each one to learn.
- **Prevents:** a switch on a kind repeated across the code; a lifecycle kept in scattered flags.
- **Implementations:**
  - se: by judgment, the reviewer for its change.
  - Go line (frozen): `se overhaul read` listed switches on a kind.
- **Related:** des-003, des-008

### des-014 Find the smells

Find and remove the known smells: shotgun surgery, divergent change, duplicated code, long function,
large module, long parameter list, data clumps, primitive obsession, feature envy and switch on a
kind.

- **Why:** a smell is a cheap sign of a design problem, visible before it causes a defect.
- **Without it:** design problems are found only when a change breaks on them.
- **Prevents:** the design defects each smell signals, found late.
- **Implementations:**
  - se: by judgment, the reviewer for its change; an overhaul reads the sizes, duplicates and
    longest pieces [`se overhaul facts`](../../../../docs/work-commands.md#work-commands) lists.
  - Go line (frozen): `se overhaul read` listed files touched per change, duplicates, longest
    functions, files and parameter lists, sizes and switches on a kind.
- **Related:** des-001, des-005, des-007

### des-015 The less code, the less to maintain

Remove code nothing reaches, code for a state that no longer occurs and code that restates what
another place holds.

- **Why:** every line is read, tested and kept; a line that does nothing still costs that.
- **Without it:** dead code accumulates and misleads readers about what the system does.
- **Prevents:** dead code; code for a retired state; a second copy of a fact in code.
- **Implementations:**
  - se: "No backwards compatibility unless asked" ([`AGENTS.md`](../../../../AGENTS.md));
    [`se overhaul check`](../../../../docs/work-commands.md#work-commands) refuses a definition in
    SE's code (its scripts and its Go files) that nothing reaches, not even a test, in the commit hook and
    `<se>/scripts/hygiene.py`;
    otherwise by judgment, from what `se overhaul facts` finds only tests reach.
  - Go line (frozen): the battery's `deadcode -test`; `se overhaul read`'s pruning facts.
- **Related:** des-006, gen-002

### des-016 Every tool has a README and a RUNME

Every tool's root holds a README.md, which opens with what the tool is and whose first section,
`## Getting it running`, says how to get it running, and the same RUNME.sh and RUNME.ps1 as every
other tool, which install what the tool's RUNME.conf declares and then hand every argument to the
tool, with no option, no help and no service of their own.

- **Why:** one door per tool that a person and an agent both know; the tool's own help is the
  only description of its command line, so the RUNMEs cannot drift from it or from each other.
- **Without it:** each tool invents its install steps and its entry point, and a second help in
  the launcher drifts from the tool's.
- **Prevents:** setup that only prose knows; install steps or help written twice, once per
  shell; a launcher that grows into a program; arguments rewritten on the way.
- **Implementations:**
  - se: the pair at its root reads each project's RUNME.conf; `tests/test_runme.py` holds kern's
    template's copies byte-identical and the pair free of project names; kern's template gives
    every new application the pair.
  - obs: the same pair at its root from obs 4.0.0, reading obs's RUNME.conf; obs's gate job holds
    the pair byte-identical to se's at obs's se pin.
  - Pieces shipped on their own inside a repository: by judgment.
- **Related:** doc-001, des-003, des-005, gen-002

### des-017 Time is an I/O module

No module keeps a timer or reads the system time of its own: time is an I/O module, the clock,
whose counters a module reads to act on time.

- **Why:** a timer hidden in a module is an outside thing reached past its door, so its time can
  be neither seen in the index nor moved by a test; one clock is one place to fake it.
- **Without it:** every module keeps its own timers, a test of time waits on the wall clock, and
  modules act on clocks that disagree.
- **Prevents:** a test that waits out a real interval; a module whose schedule a test cannot
  move; a module whose idea of now differs from the others'.
- **Implementations:**
  - kern: the clock, `components/clock`, writes `time` and the counters `second`, `minute` and
    `hour`, which a component reads, keeping its interval with a relay over its count; every
    wait for an answer measures its limit against the host's clock, which a test moves itself
    (kern's README "The host", "Time is an I/O module").
  - kern's checks: the clock's forbid list refuses a component that reads or waits on the system
    time ([des-018](#des-018-every-io-module-declares-its-forbid-list)), and the timers check
    holds every file of kern to starting no timer outside the clock and the host's clock.
  - se: its Go components under `components/`, by judgment until SE pins a kern with the clock
    (kern 1.0.0) and a commit check runs its forbid list.
- **Related:** des-004, des-018, tst-002

### des-018 Every I/O module declares its forbid list

Every I/O module declares a forbid list of what it replaces, the calls, imports, commands and
hosts only its own code may use, and every other module that uses an entry is refused before it
is committed.

- **Why:** a module that reaches past its I/O module is hidden from the index and cannot be faked
  in tests; a list the module declares makes [des-004](#des-004-one-door-per-outside-thing) a
  check instead of a judgment.
- **Without it:** a second door to an outside thing grows unnoticed, and a test that should use
  the fake needs the real service.
- **Prevents:** an outside call past its door; a test that needs a real service because one
  module bypasses the fake; a door that only review holds.
- **Implementations:**
  - kern: `[forbids]` in a declared component's `component.toml`, `index.Forbids` in Go, refused
    on a component without the I/O flag; the scan `kern forbids` (`<name> forbids` of an
    application), which kern's own `go test ./...` runs over its tree (kern's README "Forbid
    lists").
  - se: a project runs its forbid scan before each commit as a commit check, `se.toml`
    `[commit_checks]` ([Commit checks](../../../../docs/settings.md#commit-checks)); SE's own tree, once
    SE pins a kern with forbid lists (kern 1.3.0) and names its scan there.
- **Related:** des-004, des-017, tst-001, tst-004

### des-019 Event-driven targeted observation

Observation uses events wherever possible, and unavoidable polling is narrowly scoped, bounded
and justified in the report.

- **Why:** repeatedly scanning unchanged state wastes time and calls while hiding missing tools.
- **Without it:** a wait becomes a loop over every object, with no deadline or useful new evidence.
- **Prevents:** unnecessary polling; full-universe scans for one result; unreported waiting costs.
- **Implementations:**
  - se: [Friction and observation](../SKILL.md#friction-and-observation), followed by every role;
    doors expose targeted, filtered or incremental reads where sensible, and callers prefer
    callbacks, subscriptions and notifications.
- **Related:** des-004, des-017, des-020, tst-003, wrk-010

### des-020 Narrow each read, then read it whole

Every GitHub read narrows what it pulls with the query where that makes sense, reads every page
of what is left, and reports a read that fails or stops early as unknown, never as a finding.

- **Why:** an unfiltered read pulls far more than it uses, and its first page alone can lack the
  one item the caller needs; a judgment on part of an answer is a guess.
- **Without it:** a retro reports a checked landing as unchecked because its passing run sat on
  page 2 of 138 (retro #1961), and every read costs more calls than it needs.
- **Prevents:** false violations from truncated reads; unbounded reads where the API offers a
  filter; a failed read taken for an empty answer.
- **Implementations:**
  - se: [`<se>/scripts/retro.py`](../../../../scripts/retro.py) `GhDoor.checks` asks for the
    completed runs of `check` alone and reads every page, and collect reports an incomplete read
    as unknown (`Unread`); otherwise by judgment.
- **Related:** des-004, des-019

## tst: testing and quality

### tst-001 Fakes that behave

Each door has a fake held to one contract suite that runs against both the fake and the real thing,
every other test uses the fake, and the real thing is called only in that suite and once for each
affected command at delivery.

- **Why:** a fake that does not behave like the service tests the fake; only the real call shows
  what the service refuses; a test on the real thing depends on the machine it runs on.
- **Without it:** tests pass on fakes while the real service refuses the same call, and a test that
  passes locally fails on a runner whose configuration differs.
- **Prevents:** a change that passes on fakes and fails against the real service; a test that
  depends on the machine's configuration of an outside thing.
- **Implementations:**
  - se: the work model's [Tests](../SKILL.md#tests); git's contract, `tests/test_git_door.py`,
    against real git and its fake `tests/fake_git.py`; the worker runs the affected real command
    once against the real service ([worker procedure](../../../agents/worker.md#procedure)).
  - Go line (frozen): the battery's `fake-contract` rule ran one contract suite against fake and
    real.
- **Related:** des-004, tst-002

### tst-002 Fast tests

Test a behaviour once, at the outermost interface, on fakes, in parallel, with no wall clock and no
sleeping: a test waits on an event, and a deadline stays only as the bound of a wait that fails.

- **Why:** a fast suite runs on every change; a slow one is skipped.
- **Without it:** the suite grows slow and flaky until people stop running it.
- **Prevents:** a flaky test that depends on timing; a behaviour tested many times at many levels; a
  suite too slow to run on every change.
- **Implementations:**
  - se: the work model's [Tests](../SKILL.md#tests); the suite runs in parallel
    (`pyproject.toml`); `tests/test_no_sleep.py` refuses a `time.sleep` in a test module or
    fixture, naming its line; each overhaul measures the coverage of every test and prunes those
    that add no line of their own
    ([`se overhaul coverage`](../../../../docs/work-commands.md#work-commands)).
  - Go line (frozen): the battery's `fast-test` rule; `se overhaul read`'s test ratio, test code
    at or under code size.
- **Related:** tst-001, tst-003

### tst-003 Measured performance, no blind waits

Durations are measured against declared budgets and recorded, never refused, and anything a person
waits on gives feedback within one second.

- **Why:** what is not measured grows unnoticed, and a person who waits blind cannot tell slow from
  stuck.
- **Without it:** the suite and the commands slow down a little with each change, and nobody sees it
  until it hurts.
- **Prevents:** a slow regression nobody notices; a command that leaves a person waiting with no
  feedback.
- **Implementations:**
  - se: the suite's budget in `se.toml` `[tests]` ([Test budget](../../../../docs/tests.md#test-budget)),
    measured by `integrate`, CI's `check` and `work_tickets.py suite --compare`. A run over it, a
    suite beside over its own and a test's own measurement over its budget pass and are recorded
    (the metrics line); the overhaul's facts collect them and turn the slowest into work.
  - se: failures and warnings still refuse. No test asserts a duration
    (`tests/test_no_clock_assertions.py`); the per-test time bound is a hang guard. Feedback within
    a second, by judgment.
  - Go line (frozen): `spec/budgets.yaml`, interactive and batch command classes, and answers from
    the daemon's snapshot.
- **Related:** tst-002

### tst-004 Every mechanical rule is a check

A rule that can be checked mechanically is a check in the suite, and nothing reaches the
integration branch past a failing one.

- **Why:** a check holds a rule on every change; prose holds it only when someone remembers.
- **Without it:** rules are followed until they are forgotten.
- **Prevents:** a rule broken because nobody remembered it; a change that passes locally and fails
  in CI.
- **Implementations:**
  - se: the suite (`uv run pytest -q`) that `integrate` runs before each integration push, the
    [public check](../../../../AGENTS.md#public-safety) on every push, and this book's check.
  - se: each overhaul scrutinizes the tests with the questions of `templates/overhaul-questions.md`,
    each answered from a fact [`se overhaul facts`](../../../../docs/work-commands.md#work-commands)
    computes: the doors and their reaches, the spawn marks, the repeated and over-broad tests and
    the slowest files.
  - Go line (frozen): the battery, with SE's own rules as checks.
- **Related:** gen-001, wrk-006

### tst-005 Counts are queries

A count that is not fixed by its nature, such as how many checks, rules or commands there are, is
read from its source wherever a test or a check needs it, never written down as a number.

- **Why:** a list that has four entries today has five tomorrow, and a number written beside it
  breaks the next change that adds one.
- **Without it:** every addition fails a test that only counted, and another round fixes a number.
- **Prevents:** a test pinned to a registry's current size; a count that drifts from its source.
- **Implementations:**
  - se: [`<se>/scripts/hygiene.py`](../../../../scripts/hygiene.py)'s check `fixed-count` refuses
    a comparison of a registry's length (`len(<UPPER_CASE constant>)`) with a whole-number literal
    in scripts and tests; its checks are one registry, `CHECKS`, that its tests count.
  - A count written in prose or in a string: by judgment.
- **Related:** gen-002, tst-004

### tst-006 A suite never mutates its checkout

A suite run leaves the checkout it tests as it found it: nothing it writes, its setup's included,
goes into version control or a check, except the record of the last suite run.

- **Why:** a verdict holds for the tree the run started with; a run that changes it, or a landing
  that changes it during the run, tests a tree nobody committed.
- **Without it:** two runs in one checkout, or a run during a landing there, fail or pass on files
  that change mid-run, and a run's leftovers reach the next commit.
- **Prevents:** a flaky verdict from a tree that moved under the run; a test's output committed by
  accident.
- **Implementations:**
  - se: `work_tickets.py suite` compares the checkout's `git status` and each changed file's
    content before and after its run and refuses a run that changed it, naming each file; its
    verdict is kept in git's directory, outside the tree.
  - se: the setup's writes into the checkout (the plugin layout, kern's clone, obs, the `se`
    binary) go through one door, [`<se>/scripts/checkout_lock.py`](../../../../scripts/checkout_lock.py),
    whose lock `suite` and `integrate` hold for their whole run, so neither changes the tree the
    other reads; a test writes into its own temporary folder.
- **Related:** tst-002, tst-004

### tst-007 No grandfathering

A new rule fires from the day it lands: as a warning while one agent fixes every existing
violation, then as an error, with no baseline, no allow list of old cases and no shrink-only
ratchet.

- **Why:** a baseline keeps the old cases forever and teaches that a rule binds only new code;
  a warning that ends in an error fixes the class, and once none is left there is nothing to
  keep.
- **Without it:** every rule carries a list of the cases it does not apply to, and a warning
  level stays after its last case, so the next violation lands as a warning too.
- **Prevents:** old violations kept by a baseline; a check left at its warning level after its
  cases are fixed.
- **Implementations:**
  - se: [`<se>/scripts/hygiene.py`](../../../../scripts/hygiene.py) refuses a check of its own
    left at "warn" with no finding, and a fact left at "warn" with no second computation, naming
    the step to "error" (`warn_left_behind`).
  - se: `<se>/scripts/door_report.py` refuses a door's `baseline` key and a door at warn with no
    reach left; `<se>/scripts/rule_of_five.py` refuses a warn level with no crowded surface left.
  - se: the spawn guard, `<se>/scripts/spawn_guard.py`, fails a complete run at warn with no
    refused start left.
- **Related:** tst-004, gen-003

## doc: documentation and surfaces

### doc-001 Talk only about what you own

Each element either owns content and talks only about itself, or is a generated map that points at
owners.

- **Why:** a hand-written description of what something else owns drifts from it.
- **Without it:** a reader finds two descriptions of one thing that disagree.
- **Prevents:** drift between two copies; prose that restates a rule it does not own.
- **Implementations:**
  - se: generated files name their source
    ([`<se>/scripts/se_plugin.py`](../../../../scripts/se_plugin.py)); every place that names a rule
    links to it in this book; otherwise by judgment in review.
  - Go line (frozen): manifests regenerated identically, and every command, path and link named in
    prose existed (`se help manifest`).
- **Related:** gen-002, doc-002

### doc-002 Write for your reader

Before writing prose, name who reads it and what they need, put the bottom line first and give
detail further down, only as far as that reader needs.

- **Why:** prose serves a reader; prose for nobody in particular serves nobody.
- **Without it:** documents grow detail their readers do not need and bury what they do.
- **Prevents:** the key line buried under detail; prose that serves no named reader; explanation
  that repeats what another place owns.
- **Implementations:**
  - se: a `Reader:` line under the title of a skill or reference, by judgment.
  - Go line (frozen): the battery checked each prose file's `Reader:` line.
- **Related:** doc-001, doc-003

### doc-003 No inside baseball for readers

Text a person reads (a page, a deck, a timeline, an issue or message to the owner) says what that
reader needs in their words and never how it was made or how the fleet works inside: no build or
script notes, no setting or label names as explanations, no internal ids or field names.

- **Why:** the reader came for the content; machinery text costs their attention and reads as
  noise. Text written for the fleet itself (field reports, routing sections, code comments, this
  book) is not reader-facing in this sense and keeps its detail.
- **Without it:** pages and messages fill with notes meant for the builders.
- **Prevents:** build notes on reader pages; internal names shown as if they were content;
  explanations of the fleet's mechanics where the owner only needs the result.
- **Implementations:**
  - se: by judgment in review, and in each role's output to the owner.
- **Related:** doc-002

### doc-004 A table, not a long list

Where a table makes sense, use a table, not a long list: items that share the same parts are its
rows and those parts its columns, and each row stays one line where that is reasonably possible,
its long text in the row's expansion where the table opens its rows and after its short columns
where it cannot.

- **Why:** a reader compares items across a row and finds one down a column at a glance; the same
  facts in a long list must be read item by item; a row of one line keeps the whole table in
  view, on a phone too.
- **Without it:** pages grow long lists whose items repeat the same labels, and a reader reads all
  of them to compare two or to find one; a column of prose wraps every row into a block of text,
  and the table reads like a long list again.
- **Prevents:** a table in disguise, a list whose items each repeat the same labelled parts; a long
  list read in full to find or compare one item; an item that silently lacks a part its
  neighbours have; a row many lines tall because one column holds prose; a table wider than the
  screen.
- **Implementations:**
  - se: the rule book's table in the documentation
    ([`<se>/scripts/rule_book.py`](../../../../scripts/rule_book.py)): a row per rule, its id and
    name, its sentence and fields in the row's expansion; `tests/test_docs.py` measures each row
    at 390 px.
  - se: by judgment in review, in documentation, decks, issues and messages to the owner.
- **Related:** doc-002, doc-003

### doc-005 A tool's documentation opens with its README and its command line

Where a tool publishes documentation, it opens with its abstract, then its README as the first
chapter, then its command line as the second, generated at each build from `RUNME --help`.

- **Why:** the reader meets the tool as its root presents it: what it is, how to get it running,
  then every command, from the help the tool itself owns.
- **Without it:** each tool orders its documentation its own way, and a command reference
  written by hand drifts from the tool's help.
- **Prevents:** a command-line chapter that disagrees with the tool; a README buried behind
  design notes.
- **Implementations:**
  - se: docs.md's first two chapters and the command fence of docs/command-line.md, held by
    `tests/test_docs.py`.
  - Other repositories: by judgment.
- **Related:** des-016, doc-001, doc-002

### doc-006 The rule of five

A surface a person sees (the root, `spec/` and `src/`) holds at most five visible files and five
visible folders.

- **Why:** a person looking at the project sees what is there for them, not the tools it is built
  with.
- **Without it:** the surface fills with build files and the person cannot find their way in.
- **Prevents:** a surface cluttered with tooling; a cluttered root that only grows.
- **Implementations:**
  - se: [`<se>/scripts/rule_of_five.py`](../../../../scripts/rule_of_five.py), run at commit
    (`se.toml` `[commit_checks]`) and by `hygiene.py` (its check `rule-of-five`), at the level
    `se.toml` `[rule_of_five]` sets ([Rule of five](../../../../docs/settings.md#rule-of-five)),
    with no baseline.
  - Go line (frozen): the battery's `rule-of-five` rule, configured in
    the Go line's src/internal/rules/five.yaml, with an allowlist that only shrinks.
- **Related:** doc-002, tst-004

### doc-007 A skill fits one read

No skill, agent or guidance note holds more than 500 lines of body; what a role needs only at one
moment is a reference file one level below it, read when the role reaches that moment.

- **Why:** a file every role loads whole costs every session its length, and a long one is skimmed
  where it matters.
- **Without it:** the shared file grows with every rule until a weak model skips the part its work
  needs.
- **Prevents:** a skill too long to read in one answer; references nested so deep that a role never
  reaches them.
- **Implementations:**
  - se: `hygiene.py`'s check `skill-lines` ([`<se>/scripts/hygiene.py`](../../../../scripts/hygiene.py)),
    with no baseline; the work model's core and its reference files
    ([Work model](../SKILL.md#work-model)).
- **Related:** doc-006, des-015

## wrk: work and fleet

### wrk-001 GitHub is the only shared state

What a later session needs lives on GitHub, never only in a session or on a machine.

- **Why:** sessions and containers end; GitHub stays.
- **Without it:** work, decisions and reports die with the session that made them.
- **Prevents:** a decision or report lost with its session; a later session that cannot see what an
  earlier one did.
- **Implementations:**
  - se: work issues, and pull requests whose descriptions are the field reports
    ([Roles and flow](../SKILL.md#roles-and-flow)); local tickets only as a worker's scratch
    ([Local tickets and notes](worktrees.md#local-tickets-and-notes)).
- **Related:** wrk-002

### wrk-002 One work system

Work is a GitHub issue and an issue is always work, while reports, questions and findings travel in
their own outputs.

- **Why:** one queue can be counted, ordered and closed; an issue that is not work clogs it.
- **Without it:** work hides in messages and the queue fills with reports that change nothing.
- **Prevents:** work lost in a message; an issue that asks or reports instead of naming work.
- **Implementations:**
  - se: the work issue template and `work_tickets.py` (`file`, `route`, `intake`)
    ([Issues](../SKILL.md#issues)); the field report is the pull request's description, never an
    issue; a worker acts on its work issue and its comments, not on messages
    ([the box](../../../agents/worker.md#the-box)).
  - Go line (frozen): issues created only through `se issue new`; the retro's rule checks.
- **Related:** wrk-001, dec-011

### wrk-003 Every session starts at the newest integration branch

Both the code being worked on and the se that runs the session start at the newest integration
branch, or at the pin the project sets.

- **Why:** work on an old base meets conflicts and rules that have already changed.
- **Without it:** sessions act on stale code and stale rules, and their results conflict.
- **Prevents:** work done on a stale base; a check run by another se version than the project pins.
- **Implementations:**
  - se: every session's start runs the update before its agent gets control, the checkout brought
    to the newest integration branch and SE to its newest release (`se start-update`,
    [docs/start.md](../../../../docs/start.md#start-and-refresh));
    `work_tickets.py sync` merges the newest integration branch before intake and every ticket;
    the public check refuses an se off the project's pin
    ([Public safety](../../../../AGENTS.md#public-safety)).
- **Related:** pub-007, wrk-001

### wrk-004 The fleet works, sessions discuss

An interactive session with a person is for deciding what to build and how, and clear work goes
to the fleet as a work issue.

- **Why:** the person's time goes to what only they can decide; work that is clear needs no person.
- **Without it:** the conversation stalls while the session does work the fleet could do.
- **Prevents:** a person waiting on work an agent could do alone; work done outside the queue.
- **Implementations:**
  - se: SE dispatches through integrators and never starts workers directly
    ([catch-up](../../catch-up/SKILL.md)); a very small change SE makes itself still lands
    through an integrator, and stops while the person asks SE to stay available
    ([SE](../../../agents/se.md#boundaries)); otherwise by judgment.
- **Related:** dec-011, wrk-002

### wrk-005 Steer before, check at the push

What an agent gets is settled before it starts, and what must hold is checked when the work is
pushed, with nothing steering it in between.

- **Why:** an agent works best on a complete brief, and a check at the push sees the whole change.
- **Without it:** agents are interrupted mid-work by refusals that see only part of the change.
- **Prevents:** a brief completed piecemeal during the work; a rule enforced on half a change.
- **Implementations:**
  - se: the session prompt names the agent and its work issue, and the agent reads its definition
    and `AGENTS.md`; the hooks, `work_tickets.py push` and `integrate` check at the push
    ([Public safety](../../../../AGENTS.md#public-safety)).
  - Go line (frozen): `se issue pull --take` handed the issue's skills over; `se issue land`.
- **Related:** wrk-006, tst-004

### wrk-006 Gates at the push are commands

Every push goes through a command that runs its gates, and a gate is never bypassed.

- **Why:** a gate that can be skipped by hand is skipped when it is inconvenient.
- **Without it:** a push that the hooks would refuse reaches the integration branch.
- **Prevents:** a change that passes locally and fails in CI; a hook bypassed with `--no-verify`.
- **Implementations:**
  - se: `work_tickets.py push` (never `git push` by hand) and `deliver`
    ([worker procedure](../../../agents/worker.md#procedure)); pre-push hooks and CI
    ([Public safety](../../../../AGENTS.md#public-safety)); the PreToolUse hook refuses a
    hand-typed `git push`, `--no-verify` or raw GitHub write by the doors' block list
    ([templating.md "Templates"](../../../../docs/templating.md#templates)).
- **Related:** wrk-005, pub-006

### wrk-007 One piece of work, one issue; no command files issues on its own

Each piece of work has exactly one issue, a review, retro, overhaul or check writes one report on
the issue or pull request it concerns, and only the `se` role files new issues, after reading such
a report.

- **Why:** an issue is chosen work; a finding becomes work only when someone weighs it against the
  rest, and related findings are one package, not one issue each.
- **Without it:** the old fleet minted an issue per finding and flooded the queue: every review,
  retro and check filed its own, and the queue held more reports than work.
- **Prevents:** issue spam; twins of one piece of work; work nobody chose.
- **Implementations:**
  - se: `work_tickets.py file`, `backlog file` and `route` are the only paths to the issue-create
    door, which `tests/test_issue_creation.py` checks.
  - se: the one exception is the integrator's work issue for a red integration branch, filed with
    `work_tickets.py file`, the person's decision of 24 Nov 2026
    ([integrator](../../../agents/integrator.md)).
  - se: `review.py file` posts one comment on the reviewed pull request and files no issue
    ([Work commands](../../../../docs/work-commands.md#work-commands)).
  - se: `retro.py file` and `retro.py overhaul-file` post one report on their own issue and close it,
    filing no issue; an overhaul's rule changes are marked for the owner's decision list
    ([Work commands](../../../../docs/work-commands.md#work-commands)).
  - se: SE, reading a report, bundles related findings into one work issue and sends rule or
    principle changes to the owner's decision list, never as separate issues
    ([Issues](../SKILL.md#issues)).
- **Related:** wrk-002, dec-011

### wrk-008 Neutral by construction

A change names no host, owner or path of the repository it lives in, and is neutral when it is
written.

- **Why:** the same tree may live on more than one host; a name written in is wrong on the next.
- **Without it:** every change needs a later pass to neutralize it, and a second remote breaks.
- **Prevents:** a host, owner or repository path in a tracked file; a workflow call bound to one
  host's owner.
- **Implementations:**
  - se: the owner's rule as landed, [Neutral by construction](other-repositories.md#neutral-by-construction),
    its workflows, [Neutral workflows](other-repositories.md#neutral-workflows), and a checkout with more
    than one remote, [More than one remote](other-repositories.md#more-than-one-remote); `<se>/scripts/hygiene.py`'s
    check `neutral-home` ([Neutral home](../../../../AGENTS.md#neutral-home)).
- **Related:** pub-001, pub-005, gen-001

### wrk-009 Visible sessions

Work runs only in independent sessions the person can see in the host's session list, and the
role that starts them never blocks on them.

- **Why:** the person sees what runs, and an interruption of the starting session cancels nothing.
- **Without it:** work hides in in-chat sub-agents that the person cannot see and that die with the
  turn.
- **Prevents:** invisible in-chat work; a starting role stuck in a blocking wait or polling loop.
- **Implementations:**
  - se: the owner's rule as landed, [Visible sessions](sessions.md#visible-sessions); by
    judgment.
- **Related:** wrk-004, wrk-001, dec-011

### wrk-010 Report all friction

Every agent records all friction with its evidence, impact and outcome in its field report or
equivalent final report, saying None only when there truly was none.

- **Why:** a successful workaround can hide the waste that the next run will repeat.
- **Without it:** waiting, limited tools and retries disappear from the evidence used to improve work.
- **Prevents:** false friction-free reports; repeated workarounds; costs with no recorded outcome.
- **Implementations:**
  - se: [Friction and observation](../SKILL.md#friction-and-observation), the existing standing
    question in [`templates/standing-questions.md`](../../../../templates/standing-questions.md),
    and the field report's Retro instructions in
    [the pull request template](../../../../.github/pull_request_template.md).
- **Related:** gen-003, gen-006, des-019, wrk-009

### wrk-011 Small merge conflicts are the integrator's

A small merge conflict at landing, one that is mechanical, keeps both sides or is in a regenerated
file, is resolved by the integrator, and only a conflict that changes behaviour goes back to the
worker.

- **Why:** the integrator merges for a living; a round back to the worker for a mechanical
  conflict costs a session and lands later than the fix it holds.
- **Without it:** every parallel landing that touches the same lines sends a worker another round.
- **Prevents:** rounds spent on mechanical conflicts; a pull request sent back for a regenerated
  file.
- **Implementations:**
  - se: `integrate` takes the integration branch's side of a regenerated file and regenerates it,
    and merges component versions past their claims (`<se>/scripts/component_versions.py`);
    `deliver` merges the newest integration branch first, so the worker sees its conflicts before
    it pushes ([Integration branch](delivery.md#integration-branch)).
  - se: the integrator resolves any other small conflict by hand, by judgment
    ([the integrator's procedure](../../../agents/integrator.md)).
- **Related:** wrk-005, gen-002

### wrk-012 Fix small things where you find them

Any role that finds a small, obvious, uncontroversial fix (a doc or guidance line, a link, a
config key, a typo, a stale generated file) makes it on the branch it is already working on and
names it in its report, filing no issue and escalating nothing for it.

- **Why:** a small fix costs a whole issue, a worker and a landing when it travels the normal way,
  and waits days; made where it is found, it costs minutes.
- **Without it:** obvious fixes pile up as issues and escalations, and stale lines stay until a
  worker is started for each.
- **Prevents:** an issue and a worker spent on a one-line fix; a known stale line left standing.
- **Implementations:**
  - se: the worker's box allows it and its field report's Learnings names it
    ([worker](../../../agents/worker.md)); the integrator's landing carries one
    ([integrator](../../../agents/integrator.md)); SE sends an uncontroversial process improvement
    as an addition to a running worker's work issue, and a controversial one to the person's
    decision deck ([SE](../../../agents/se.md)). By judgment.
  - A large, risky or decision-bearing fix, or one in another repository, goes the normal way. A
    small fix needs no issue at all, which [wrk-007](#wrk-007-one-piece-of-work-one-issue-no-command-files-issues-on-its-own)
    leaves untouched: a finding that is work still goes to SE.
- **Related:** wrk-007, wrk-013, dec-011

### wrk-013 Every mistake becomes a learning

Before a role ends its run, everything that went wrong in it that teaches something becomes a
learning in the repository it works in: a rule or a guidance note of at most three sentences,
right against wrong.

- **Why:** a mistake reported and left for a retro repeats in the runs that start before the
  retro; turned into a learning while the run knows it, it is gone from the next.
- **Without it:** one run needs three deliveries for what an earlier run's learning would have
  prevented.
- **Prevents:** the same mistake in consecutive runs; a lesson that lives only in a field report.
- **Implementations:**
  - se: the worker's step "Learn from the run" before delivery, and the field report's
    Learnings section ([worker](../../../agents/worker.md),
    [the pull request template](../../../../.github/pull_request_template.md)); the integrator and
    SE do the same for their side ([integrator](../../../agents/integrator.md),
    [SE](../../../agents/se.md)). A learning for another repository goes under "Tickets for other
    repositories". By judgment.
- **Related:** wrk-010, wrk-012, gen-004

## dec: decisions

Rules `dec-001` to `dec-009` are the decision skill's [checklist](../../decision/SKILL.md#the-checklist),
in its order: every decision note answers each of them as one checklist entry in its `pugh` fence.

### dec-001 Class or case

Where a case is one instance of a general mechanism, decide the mechanism and let the case be its
example.

- **Why:** an answer about the mechanism settles every later case of the class; an answer about the
  instance settles only this one.
- **Without it:** the same kind of question comes back case by case, and the answers disagree.
- **Prevents:** inconsistent answers to cases of one class; the same decision taken again and again.
- **Implementations:**
  - se: checklist item 1 and [One level up](../../decision/SKILL.md#one-level-up) in the decision
    skill.
- **Related:** dec-009

### dec-002 Is the problem real

A decision names what shows its problem exists (a failure, a measurement or the person's words)
and what at least two outside tools, products or conventions do about the same problem.

- **Why:** a decision about an imagined problem spends effort and adds rules for nothing; one that
  ignores how others solve it builds again what exists.
- **Without it:** rules and features grow for problems nobody had, and SE reinvents what a known
  tool or convention already does.
- **Prevents:** speculative fixes; rules for a problem that never occurred; a home-grown copy of an
  outside solution.
- **Implementations:**
  - se: checklist item 2 and the note's `## The problem` and `## What others do` sections, which
    `deck.py build` requires ([decision note](../../decision/SKILL.md#the-decision-note)).
- **Related:** des-006

### dec-003 Keep what we have

Where something exists, keeping it is an option, and the datum every option is marked against is
what exists today, never an option not yet built; only where nothing exists is it the strongest
rival.

- **Why:** what exists is the one option whose marks are known, so a new option must beat it; a
  datum on an option not yet built marks everything against a guess, and against a weak datum
  every option looks good.
- **Without it:** decisions replace what works with what merely sounds better, and a matrix
  measured from an unbuilt option favours whatever is closest to it.
- **Prevents:** churn that replaces a working solution; a matrix rigged by its datum.
- **Implementations:**
  - se: checklist item 3 of the [decision skill](../../decision/SKILL.md#the-checklist).
- **Related:** dec-004

### dec-004 A named loser

Each losing option names the reason it lost.

- **Why:** a reader who sees why an option lost does not propose it again.
- **Without it:** rejected options come back, and nobody remembers why they were dropped.
- **Prevents:** a rejected option proposed again without new facts.
- **Implementations:**
  - se: checklist item 4 of the [decision skill](../../decision/SKILL.md#the-checklist).
- **Related:** dec-003

### dec-005 Fair criteria

Criteria are weighted before any option is marked, each names the benefit it stands for, and none
is counted twice.

- **Why:** weights set after marking follow the preferred option, and a benefit counted twice
  decides alone.
- **Without it:** the matrix confirms whatever the decider already wanted.
- **Prevents:** a matrix fitted to its answer; one benefit, usually effort, counted under several
  names.
- **Implementations:**
  - se: checklist item 5 of the [decision skill](../../decision/SKILL.md#the-checklist).
- **Related:** dec-006

### dec-006 Right before cheap

Being right and consistent outweighs effort: effort to build or move is a criterion only where it
is exceptional, and effort never decides alone.

- **Why:** effort is paid once, and a wrong or inconsistent choice is paid for on every later use;
  weighing ordinary effort makes a matrix favour saving work over the better system.
- **Without it:** the cheapest option wins, and its inconsistencies are paid for again and again.
- **Prevents:** a shortcut that leaves the system inconsistent; a decision won on effort alone; a
  cost to move that keeps a worse system in place.
- **Implementations:**
  - se: checklist item 6 of the [decision skill](../../decision/SKILL.md#the-checklist).
- **Related:** dec-005, gen-005

### dec-007 What if

For each other option, name the weights under which it wins, and give a world that could happen a
tripwire and a fallback.

- **Why:** a decision that holds only under some weights should say which, so a change in the world
  is noticed.
- **Without it:** a decision outlives the conditions it was right under, and nobody sees it turn
  wrong.
- **Prevents:** a decision kept after its conditions changed; no fallback when a risk comes true.
- **Implementations:**
  - se: checklist item 7 and [Your own decisions](../../decision/SKILL.md#your-own-decisions) in
    the decision skill.
- **Related:** dec-005

### dec-008 Undo cost

A one-way decision goes to the person.

- **Why:** what can be reversed may be decided and corrected later; what cannot needs the authority
  of the person who bears it.
- **Without it:** agents take irreversible decisions that only the person may take.
- **Prevents:** an irreversible change made without the person.
- **Implementations:**
  - se: checklist item 8 of the [decision skill](../../decision/SKILL.md#the-checklist); the
    [escalation ladder](../SKILL.md#escalation-ladder).
- **Related:** dec-011

### dec-009 Consistency

A decision names the rule or earlier decision it contradicts and the one it replaces.

- **Why:** a decision that silently contradicts a rule leaves two answers to one question.
- **Without it:** rules and decisions contradict each other, and each reader picks one.
- **Prevents:** a decision that contradicts a rule unnoticed; two live answers to one question.
- **Implementations:**
  - se: checklist item 9 of the [decision skill](../../decision/SKILL.md#the-checklist); SE checks
    every outside issue against this book ([SE](../../../agents/se.md#outside-issues)).
- **Related:** gen-005, dec-001

### dec-010 A success criterion

Every option says what marks it successful once it is done.

- **Why:** without a criterion, nobody can tell later whether the decision worked.
- **Without it:** decisions are never checked against their outcome, and bad ones stay.
- **Prevents:** a decision whose outcome is never checked; an option chosen without knowing what it
  should achieve.
- **Implementations:**
  - se: each option's `success` field ([decision note](../../decision/SKILL.md#the-decision-note)),
    which `deck.py build` warns of when missing.
- **Related:** dec-007

### dec-011 Persons decide, agents execute

Anything controversial goes to a person, and everything else flows without one.

- **Why:** a person's time is the scarce resource; spending it on what an agent may decide wastes
  it, and an agent taking a person's decision takes their authority.
- **Without it:** either every step waits on a person, or agents decide what only the person may.
- **Prevents:** a one-way decision taken without the person; a person asked about what an agent
  could decide.
- **Implementations:**
  - se: the [escalation ladder](../SKILL.md#escalation-ladder); decisions reach the person as
    decision notes in a deck ([decision skill](../../decision/SKILL.md)), never as issues
    and never in a question dialog.
  - se: a release is no person's decision, the person's decision of 24 Nov 2026 that ended the
    earlier rule of a yes per release. It [follows the work](../SKILL.md#roles-and-flow), SE's
    call to the integrator.
    - The person: "If by working on them you release something, then you release it. I don't
      want the work stopped for something like this."
    - Each repository's `.claude/settings.json` allows the command
      (`<se>/scripts/claude_settings.py`); `tests/test_agent_definitions.py` holds the agents and
      skills to it.
  - Go line (frozen): the retro counted `se-person` answers.
- **Related:** wrk-004, dec-012

### dec-012 Only SE asks the person

Every question and approval for the person goes through SE or SE's retro agent, and no other
role's procedure has a step that needs the person in its session.

- **Why:** the person talks to one session, and a host counts an approval only in the session it
  was given; a step another role needs approved must therefore run in SE's session. The retro
  agent is SE's for this rule: it runs a retro or an overhaul with the person in a session SE
  starts for that (docs/fleet.md "Retro due").
- **Without it:** the person is sent into integrator and worker sessions they do not monitor, and
  a step waits there for a yes, or runs under a relayed one.
- **Prevents:** a person asked outside SE's session; a one-way step stuck on an approval no one
  gives; a one-way step run on an approval given elsewhere.
- **Implementations:**
  - se: [Steps only the person approves](../SKILL.md#steps-only-the-person-approves) in the work
    model; `work_tickets.py refs request` and `refs apply`; `tests/test_agent_definitions.py`
    refuses an agent or skill file other than SE's and the retro agent's that has the person act
    outside SE's session.
- **Related:** dec-008, dec-011

## pub: publishing and security

The public check enforces these rules on tracked files, commit messages and identities; its
behaviour, lists and hooks are owned by [Public safety](../../../../AGENTS.md#public-safety).

### pub-001 Publishable at any time

Nothing in a public repository identifies an employer, a work project, a person, a machine, an
account or an internal host.

- **Why:** a public repository is copied and indexed the moment it is pushed; nothing can be taken
  back.
- **Without it:** private names leak into public history, where removing them means rewriting it.
- **Prevents:** a leaked name, path, address or host; work content in a framework repository.
- **Implementations:**
  - se: [`<se>/scripts/public_check.py`](../../../../scripts/public_check.py) with the public and the
    local list, run by the hooks, by `work_tickets.py push` and in CI
    ([Public safety](../../../../AGENTS.md#public-safety)); work-specific content lives in separate
    repositories that use se as a module.
- **Related:** pub-002, pub-005, gen-003

### pub-002 A generic commit identity

Every commit carries the machine's `public_identity`, else the project's `identity` (`mb <mb>` for
se), and never a real e-mail address.

- **Why:** a commit's author and committer are published with it and outlive every rewrite of the
  files.
- **Without it:** each commit publishes whoever made it and their address.
- **Prevents:** a personal e-mail address in public history; commits by an identity the project does
  not use.
- **Implementations:**
  - se: `work_tickets.py sync` writes the identity into the checkout
    ([Commit identity and public check](project.md#what-the-project-provides)); the public check's
    commit gates refuse another identity ([Public safety](../../../../AGENTS.md#public-safety)).
- **Related:** pub-001, pub-003

### pub-003 No attribution trailers

Commit messages carry no `Co-Authored-By:` or `Claude-Session:` line and no e-mail address, whatever
a host's attribution reminder says.

- **Why:** the owner's rule takes precedence over a host's reminder, and a trailer publishes an
  address or a session.
- **Without it:** every commit made by an agent publishes the host's attribution.
- **Prevents:** an address or session link in public history; a host's default overriding the
  owner's rule.
- **Implementations:**
  - se: the public check's commit gates ([Public safety](../../../../AGENTS.md#public-safety));
    `commit_trailer` is the one trailer a machine may set
    ([What the project provides](project.md#what-the-project-provides)).
- **Related:** pub-002

### pub-004 No tracker references in commit messages

Commit messages carry no tracker reference (`#<n>`, `<repo>#<n>`, `<owner>/<repo>#<n>`, `GH-<n>`,
an issue or pull request URL).

- **Why:** a commit outlives its tracker, and a reference names a tracker that may be private.
- **Without it:** history fills with references that point nowhere or reveal a private tracker.
- **Prevents:** a dangling reference in history; a private tracker named in a public repository.
- **Implementations:**
  - se: the public check's commit gates ([Public safety](../../../../AGENTS.md#public-safety));
    `integrate` writes its merge messages without them
    ([What the project provides](project.md#what-the-project-provides)).
- **Related:** pub-001

### pub-005 Private terms stay local

The terms a source keeps private live in its untracked `.public-check.local`, never in a tracked
file.

- **Why:** a list of private terms checked in publishes exactly what it protects.
- **Without it:** the private list leaks, or the check runs without it.
- **Prevents:** a private term published by the list that guards it.
- **Implementations:**
  - se: the public check refuses to run while git tracks the local list; `<se>/scripts/setup.sh` and
    `setup.ps1` add it to `.gitignore` ([Public safety](../../../../AGENTS.md#public-safety)).
- **Related:** pub-001

### pub-006 Never bypass the hooks

A finding is fixed by removing the content or by a reasoned allow entry, never by `--no-verify`.

- **Why:** a bypassed hook checks nothing, and a reasoned entry records why a finding is harmless.
- **Without it:** a hit is waved through once and every later one with it.
- **Prevents:** a leak pushed past a hook; a false positive silenced without a reason.
- **Implementations:**
  - se: `.public-check-allow`, whose header owns its format; CI runs the commit gates on every push
    to `main` ([Public safety](../../../../AGENTS.md#public-safety)).
- **Related:** wrk-006, pub-001

### pub-007 One se version per check

Every verdict names the se commit that ran it, and a project holds no se pin: the se that runs is
the one that checks it.

- **Why:** two se versions apply two sets of rules; a verdict must say which one it used, and a pin
  would make the project choose the version of the method an agent works on it with.
- **Without it:** a check passes under one se and fails under another, and nobody can tell which
  is right; a project pinned to an old se never meets a newer check.
- **Prevents:** a verdict that names no version; a project drifting on an old major of se.
- **Implementations:**
  - se: the public check names the se commit in every verdict and compares no pin; `se_modules.py`
    refuses `[components.se]` or `[modules.se]` in a project, naming its removal
    ([Public safety](../../../../AGENTS.md#public-safety), docs/method.md "The pin").
- **Related:** wrk-003, gen-003

### pub-008 Roles, not personal names

Decision documents and all tracked or public output (commits, issues, pull requests, comments and
decks) name people only by role, never by name, and personal names live only as private scan terms
in the ignored, local-only `.public-check.local`, never in a tracked or public term list or other
VCS content.

- **Why:** names are private data, and publishing a name in a scan list leaks the same data.
- **Without it:** a decision, report or privacy list identifies the person it should protect.
- **Prevents:** personal names in public output, including examples and the lists that check it.
- **Implementations:**
  - se: the decision skill's [note shape](../../decision/SKILL.md#the-decision-note) uses roles;
    the public check applies private scan terms from the local list and names only locations
    and labels in refusals ([Public safety](../../../../AGENTS.md#public-safety)).
- **Related:** pub-001, pub-005

## p-go: the Go line on main (frozen)

### p-go-001 The rule of five

A surface a person sees (the root, `spec/` and `src/`) holds at most five visible files and five
visible folders.

- **Why:** a person looking at the project sees what is there for them, not the tools it is built
  with.
- **Without it:** the surface fills with build files and the person cannot find their way in.
- **Prevents:** a surface cluttered with tooling; a cluttered root that only grows.
- **Implementations:**
  - Go line (frozen): the battery's `rule-of-five` rule, configured in
    the Go line's src/internal/rules/five.yaml, with an allowlist that only shrinks.
- **Related:** doc-006
- **Retired:** moved to the live rule doc-006, which a check holds.

## Old principle numbers

The 22 design principles that came over from `main` and the rules they became.

| Principle | Rule | Name |
|---|---|---|
| 1 | gen-001 | Mechanize first |
| 2 | gen-002 | Single point of truth |
| 3 | des-001 | Locality |
| 4 | des-002 | Modularity |
| 5 | des-003 | Thin adapters |
| 6 | des-004 | One door per outside thing |
| 7 | tst-001 | Fakes that behave |
| 8 | tst-002 | Fast tests |
| 9 | tst-003 | Measured performance, no blind waits |
| 10 | tst-004 | Every mechanical rule is a check |
| 11 | wrk-001 | GitHub is the only shared state |
| 12 | wrk-002 | One work system |
| 13 | wrk-003 | Every session starts at the newest integration branch |
| 14 | gen-003 | Fail open for advice, closed for enforcement |
| 15 | dec-011 | Persons decide, agents execute |
| 16 | gen-004 | Blameless |
| 17 | gen-005 | Consistency |
| 18 | doc-001 | Talk only about what you own |
| 19 | doc-002 | Write for your reader |
| 20 | wrk-004 | The fleet works, sessions discuss |
| 21 | doc-006 | The rule of five |
| 22 | wrk-005 | Steer before, check at the push |

The principles file's "How code is written" became `des-005` to `des-015`.
