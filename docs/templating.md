# Templating

## Templates

[docs/templates.md](templates.md) owns the template system: its names, the template, the
document and the packages that build it. This section holds the commands of the engine as it runs
today.

One Markdown note per template under `templates/`, its front matter the fields and its body the
skeleton with an instruction per section, is read by one engine, the Go component `template`.
Its package doc owns the note's format, the field kinds, the selection order, the two severities
and the marker a rendered document carries,
`<!-- se:template <repository>/<name> <version> <digest> -->`.

The engine's commands are the se binary's `se templates <command>`. The Python scripts
`scripts/templates.py` and `scripts/se_templates.py` are deprecated forwards to `se templates`
(`scaffold` to `se template scaffold`, `interfaces` to `interfaces.py`) that go in the next major
([docs/upgrading.md "SE 25"](upgrading.md#se-25)).

The templates own the shape of issues; the GitHub issue templates in `.github/ISSUE_TEMPLATE/`
are advice beside them.

The texts `overhaul.py` and `retro.py` file pass the work template as they stand, and the GitHub
issue template `work.md` has a section for every part the work template requires; the tests check
both.

| Template | What it shapes |
|---|---|
| `templates/decision.md` | A decision note: the situation, the problem and what others do, then the options' pugh fence. |
| `templates/boot-report.md` | SE's start report: its version, then only what the start's battery found to do: a new major release with the question whether to update, a degraded capability, a fallback in use; nothing more where everything is fine. |
| `templates/boot-details.md` | The details of SE's start: what it loaded with links into the documentation, each component's loaded and newest version, the one update command, each part's version with its source and whether they agree, and the self-tests of the hooks and kern. |
| `templates/claim-undone.md` | The answer to a Started comment whose claim was undone: that comment and the branch the next start takes. |
| `templates/delivery-notice.md` | A worker's delivery: the pull request whose description is its field report, and its branch. |
| `templates/session-report.md` | A session's field report on an issue: its kind, its session, its date and what it brings to the retro, one row each. |
| `templates/report-request.md` | A retro's request to a live session: write a field report now and keep working. |
| `templates/enum.md` | An enum note: type enum, its name and description, and the query that lists its entry notes by referring to itself. |
| `templates/enum-entry.md` | An enum's entry note: type enum-entry, the link to its enum, the enum's property set to its own name, and its description. |
| `templates/escalation.md` | An escalation to SE: the escalated issue and its question, the options, the recommendation, and who decides: the person, whom SE brings it to, or SE. |
| `templates/generated-marker.md` | A generated file's marker words. |
| `templates/field-report.md` | A work pull request's description: the field report between its markers. |
| `templates/finding-ref.md` | A finding's reference in a work issue: the run's kind and number and the finding's number in its report. |
| `templates/go-module.md` | A Go module: its go.mod, its package with the entry Run, a test, and slots for its own content. |
| `templates/go-package.md` | A Go package under components/: its file with the package doc, its test, and slots for its own content. |
| `templates/handover.md` | Where the work stands for the next session on this machine: state, open work, branches, parked decisions, how to resume. |
| `templates/housekeeping.md` | The owner's housekeeping pull request: no field report, only its release kind. |
| `templates/integrator-prompt.md` | An integrator session's prompt: its agent file, the repository, the main checkout it owns, SE's session for escalations, and an optional scope. |
| `templates/landing.md` | A landing pull request: it names the work issue, the work pull request and its report, and states its release kind. |
| `templates/landing-report.md` | A landing's report to SE: the issue, the landing commit, the check, the suite, the release kind, the issue's state, the metrics line, what was started, and what is left for SE. |
| `templates/limit-restart.md` | A restart after a usage limit: the worker session the integrator resumed. |
| `templates/merge-message.md` | A merge into the integration branch: `Integrate <branch>` (a release's `Release v<version>`) and one Release-kind trailer. |
| `templates/overhaul.md` | An overhaul's report: verdicts, both question blocks, the findings and the judged block the next one reads. |
| `templates/overhaul-judgment.md` | An overhaul's judged block: a verdict on every rule, what it looked at, the findings and what went well, as JSON under its marker. |
| `templates/overhaul-questions.md` | The questions an overhaul asks beside the standing questions, one section each. |
| `templates/planned-split.md` | A planned split of a filed work issue: the pieces, each with its issue, its branch and what it takes, in the order they land. |
| `templates/pugh.md` | A Pugh matrix in obs's `pugh` fence: weighted criteria and at least two options. |
| `templates/python-component.md` | A Python component: its component.toml with one command, and its __init__.py answering it. |
| `templates/python-module.md` | A Python module other scripts import: its template marker, its docstring, and a slot for its code. |
| `templates/python-script.md` | A Python script: the uv entry, argparse help and logging through se_script, and slots for its own part. |
| `templates/python-test.md` | A Python test file: its template marker, its docstring naming what it holds, and a test that calls its code in-process. |
| `templates/raid-entry.md` | One RAID entry: a risk, an assumption, an issue or a dependency, with its owner and status. |
| `templates/raid-register.md` | A RAID register: its risks, assumptions, issues and dependencies, one raid-entry each. |
| `templates/re-scope.md` | A re-scope of a work issue: what landed, what moved to which issue, and what is dropped and why. |
| `templates/release-trailer.md` | An integration merge's release kind, its one trailer. |
| `templates/reopen.md` | A reopened work issue: the one follow-up it is reopened for, and when it closes. |
| `templates/requirement.md` | One requirement: one checkable statement, how it is checked and where it comes from. |
| `templates/research-done.md` | A researcher's relay to SE: the question's topic, the report's link, and what SE brings to the person. |
| `templates/research-report.md` | A research report: the question, the sources read, the findings, the recommendation as a decision note, and the drafted work issue where one follows. |
| `templates/researcher-prompt.md` | A researcher session's prompt: its agent file, the one question, the repository, SE's session, and an optional scope. |
| `templates/retro-judgment.md` | A retro's judged block: the findings, the classes and what went well, as JSON under its marker. |
| `templates/retro-deck.md` | Every decision chapter is a decision note; a retro's deck ends with Anything else? and Nothing else as its single selectable default. |
| `templates/retro-doc.md` | A retro report's link to its committed retro doc: the commit and the doc's path in the checkout. |
| `templates/retro-due.md` | The retro and overhaul countdowns: per kind what it counted since where it starts, the days, and whether it is due or open. |
| `templates/retro-part.md` | The label a part of a split retro report ends in: which part of how many, of which retro's report. |
| `templates/retro-prompt.md` | A retro session's prompt, for a retro or an overhaul: its agent file, the run's issue, the repository, the main checkout, SE's session, and an optional scope. |
| `templates/retro.md` | A retro's report and its draft: the five steps, the standing questions nested in step 3. |
| `templates/review.md` | A cold review's one comment: what a person reads, then the JSON block the retro reads. |
| `templates/review-declined.md` | A declined review's comment on the work issue: the pull request the review declined and its link. |
| `templates/review-done.md` | A cold review's end: the reviewed pull request, the verdict and the review comment's link. |
| `templates/reviewer-prompt.md` | A cold reviewer session's prompt: its agent file, the pull request, the repository, SE's session, and an optional scope. |
| `templates/routed.md` | The routing block SE appends to an outside issue: where it came from and what it lacks. |
| `templates/rules-page.md` | The page `docs/rules.md`. |
| `templates/run-closed.md` | A retro's or an overhaul's hand-back, a report: the run's kind and issue number, its report's link on the issue, and what it waits for. |
| `templates/scope-change.md` | A scope change of a filed work issue: the person's words with their date, the requirements added or replaced by number, and the acceptance added. |
| `templates/scope-order.md` | SE's scope order to an integrator: the order, the issues added and removed, the file ownership, the person's words with their date, and how the person still reviews the change. |
| `templates/section-moved.md` | A release's notice on an open major pull request: the release moved the next major's upgrade section, which the pull request's head lacks. |
| `templates/skills-page.md` | The page `docs/skills.md`. |
| `templates/software.md` | What every repository SE serves holds: its agent guide, documentation, ignore list, release, branch cleanup and GitHub settings. |
| `templates/software-python-library.md` | A Python library: its README, se.toml, package with its command line, tests, check and hot workflows, and its templates folder. |
| `templates/software-go-library.md` | A Go library: its README, se.toml, Go module with one package and its test, check and hot workflows, and its templates folder. |
| `templates/software-templates.md` | A template repository: its README, se.toml, templates folder with the test of its shape, and its check and hot workflows. |
| `templates/standing-questions.md` | The standing questions every retro, overhaul and field report answers, one section each. |
| `templates/started-comment.md` | A work issue's Started comment, its claim: the branch its worker works on and the main commit it starts from. |
| `templates/stop-report.md` | A stop's report to SE: the issue, the step that stopped, the cause, what was undone, the next step and what is needed. |
| `templates/sub-agents-page.md` | The page `docs/sub-agents.md`. |
| `templates/terms.toml`, the term list and no template | Inside terms and the plain words to use instead. They only warn. |
| `templates/ticket.md` | An issue the owner reads: what is, what is wrong, what should be, how, and how we know. |
| `templates/work.md` | One package for one worker: the ticket's why, then numbered requirements and acceptance. |
| `templates/work-file.md` | A work issue's body file, `.se/issues/<name>.md`. |
| `templates/work-queue.md` | The person's one page of the work queue. What to do next: the head item and its step first, then the ordered queue, then the read it stands on. |
| `templates/worker-prompt.md` | A worker session's prompt: its agent file, the work issue, the repository, its worktree or branch, the integrator session to notify, the person's request to push the work branch and open the pull request, and an optional scope. |

Templates nest ([docs/templates.md "Nesting"](templates.md#nesting)):

- a field `node: <template>@<version>` is a part another template checks, such as the decision's
  options, the `pugh` block;
- a field `entries: <template>@<version>` is a register whose every entry that template checks,
  such as the RAID register's raid-entry;
- a finding of a part names its field, and of an entry also the entry's heading.

`check` refuses a missing, empty or placeholder field, a choice outside its set, an Approach
without its alternative, the same text in two fields and an SE command that does not exist; the
writing rules (word counts, actors, one sentence per step, bare issue numbers, board lines, inside
terms, unnamed blockers, the title's shape) only warn.

`se templates check <template> --body-file <file>` (or `--fields <file>`, the JSON `draft --json` prints)
prints at most ten findings and exits 1 where one refuses; `se templates draft <template>` prints the empty
template and `se templates list` names every template with its actions. They read `templates/` at `origin/main`
where it holds them, else the working tree (`--tree` always).

`draft --json` also gives each field's shape (its kind, heading, whether it is required, its
choices) and the template's JSON Schema, which a model's strict tool use takes as it stands;
`se templates schema <template>` prints that schema alone, generated from the template.

The interface templates (`kind: interface` in their front matter) shape the texts SE shows,
writes and its sessions pass to each other.

No code sends `review-done` and `run-closed`, the reviewer's and the retro's end messages: their
agents name them.

`interfaces.py write` writes each one's schema beside the code that uses it,
`scripts/interfaces/<name>.json`, from the data the Go template engine answers, and `interfaces.py
check` names a file that differs from its template.

Through `scripts/interfaces.py`:

- `work_tickets.py deliver` and `escalate` write their messages, `start` its Started comment,
  `unclaim` its answer to it and `release-trailer` every merge's Release-kind trailer;
- `se_plugin.py build` the three layout pages, and `generated.py` every generated file's marker;
- `review.py file` the decline comment on a declined pull request's work issue;
- `work_tickets.py fleet-check` the restart comment its remedy names for a session stopped on a
  usage limit (`limit_restart.py`);
- `retro.py due` its two countdown lines, `retro.py file` its report's link to the retro doc and the
  label of each part of a split report, and both reports the finding reference work issues name.

A `file.write` template claims files by its `applies.paths` globs, such as a milestone's steps.
`se templates list --owned` names each owned glob.

`se templates check --path <file>` checks one against the template its front matter's
`derived_from` names or the conditions pick, refuses one none picks and leaves unclaimed files free.

The front matter and `#` title stay as they are, but for `derived_from`, `overlay` and
`se_inputs_<template>`, which record the template version and its effective fields and rules.

A document is checked against its recorded inputs, not changing acceptance criteria. Reopening
adopts the newest inputs; an explicit `se templates renew <template> --body-file <file>` opts in
earlier ([docs/templates.md "The document"](templates.md#the-document)).

`--templates <folder>` reads the templates from another folder.

A claimed file that breaks its template cannot be written by a file tool
([docs/templates.md "Fill"](templates.md#fill)), end a turn, be pushed or pass CI; each
refusal names the file, the template and each finding.

- `se templates check-files` with `--changed` and a ref checks every claimed file changed
  since that ref's merge base, committed or not, untracked ones too; components/template's package doc owns the answer.
- `work_tickets.py stop-check` and `push` run it against `origin/<integration branch>`, CI's
  `check` job against the pull request's base. Where no template claims a path outside `.se/`, it
  checks nothing.
- Under Copilot the Stop hook only advises.
- SE's template gate parses the file each file tool's write leaves, never the edit text, and
  denies one that breaks its template, naming each finding and `se templates fill <template> --path`.
  - SE's start writes `.se/.runtime/templates-files` where a template claims a path, `claimed`
    and each owned glob, so the session hook (`components/hook`) picks in-process only calls on a path a glob
    matches; a template added during a session is guarded from the next session's start. components/template's package doc (The
    file tools) owns the rest.

An agent asks for a template through the MCP door's tool `templates` (`se templates`): `list`
names the templates, `draft <template>` gives `draft --json`'s answer, and `check` finds all the filing
commands below would refuse (private terms, the name rule, SE's commands too) or gives the
Markdown to file.

It only reads; `check`'s first line is `passes` or `refused: <n> findings`.

- `draft` and `fill` give the template's guidance first, as
  [docs/guidance.md "Delivery"](guidance.md#delivery) states: once per session (`--session`),
  in pages of kern's page limit, the template on the last page.

`fill` is one step from raw input to document ([docs/templates.md "Fill"](templates.md#fill)):
it takes the template, the prompt, the raw input and the agent's fields.

- Without fields it answers the template's instructions, its guidance and the empty draft.
- With them it checks the document against the template and the raw input. Every field takes
  `Not in input` where the input does not say, and a field with `quote: true` refuses a quote the
  raw input does not hold word for word.
- `se templates fill` writes a claimed file to its `--path`, or the document to `--out` or stdout;
  a refusal names every finding and writes nothing. The tool's `fill` answers as `check --render`
  and writes nothing; filing stays the filing commands' and the GitHub tools'.
- `se templates` resolves a name for the project `--root` names, else the checkout holding
  `--path`: its own `templates/`, the template repositories its se.toml pins, then SE's
  ([docs/templates.md "Template repositories"](templates.md#template-repositories)).
- A template overlay, `templates/<name>.overlay.md` beside its template, adds instructions,
  fields, tags and rules or makes a rule stricter; one that loosens its template does not load.
- Before each fill, `se templates fill` brings every template a `templates/imports.yaml` imports up
  to date from its source tool, then the overlay applies (`scripts/template_import.py`; its
  `refresh` does the same alone).

The commands that file issues check with them where se.toml `[templates] enforce` says so: `file`
against `work`, `backlog file` against `ticket` and `route` against `routed`. Each takes
`--body-file` (for `route`, `--routing-file`) or `--fields <file>`, the JSON `draft --json` prints,
always rendered through the template.

- `enforce` is `off` (the default: a `--body-file` body is filed byte for byte as before), `warn`
  (the findings go to stderr and the issue is filed) or `refuse` (nothing is printed, asked or
  written; the refusal lists every finding in at most ten lines). With `warn` or `refuse` a
  `--body-file` body is parsed and rendered again, its unknown sections kept.
- They read `[templates]` from `se.toml` at `origin/<integration branch>`, the working tree's only
  where that ref does not exist, so a branch cannot switch its own check off.
- `refusals` (default 2) caps the retries: refusals are counted per session, template and issue in
  `~/.se/templates/`. From that count on each refusal names `--hold`, which files the text as given,
  labelled `off-template` and not `ready`; `ready` and `start` take no such issue. Before that count
  `--hold` is refused.
  - The way back: fix the title or body on the issue itself, since filing it again only comments
    on it, then run `work_tickets.py unhold` with its number, which checks it against its template
    and lifts the hold where it passes.
- The check also runs the two layers of the public check (`components/public-check`) over the
  title and the body ([Public safety](../guidance/project/public-safety.md)): the committed public list, and
  the checkout's private `.public-check.local`, which nothing committed refers to, where it holds
  one.
  - A hit names the field and the list, never the term: stop and ask the owner. `--hold` never
    files such a text.
  - The gate checks every GitHub write's text so, an issue, a comment or a pull request with or
    without a template (`se_templates.py` `private_answer`).
  - A hit refuses a write to a public repository and warns of one to a private repository, which
    is never moved to a public one as it stands.
  - The answer names the target repository and whether it is public; a repository whose
    visibility GitHub does not answer is taken as public.
  - Where the checkout keeps no private list, the gate warns that it cannot check against it.
  - Examples in public text name nothing real (the guidance note `neutral-example-names`).

Before anything else, for every tool call, the session hook runs the command layer, which refuses
what a door owns and names what to use instead:

- a test runner (`pytest`, `go test`, also as `python -m pytest`, `uv run pytest` or `uvx
  pytest`): `work_tickets.py suite` is the one test command;
- a hand-typed `git push`, `--no-verify`, `git stash` or a `git config` of the identity, and
  `gh pr create`, `gh pr merge`, `gh pr update-branch` or `gh issue create`;
- a `gh api` write to refs, merges, pull requests or issues, and the GitHub tools SE has a command for;
- any of these inside a shell the shell door declares (`pwsh -Command`, `cmd /c`, `bash -c`), and
  inline Python (`python -c`, a heredoc) that uses a call or an import an `error` door owns, such
  as `subprocess.run`, naming that door.

The doors' block list holds them (`[[refused]]` in `scripts/doors/*.toml`), and
`scripts/version_control.py` owns its keys; a new entry is enforced as soon as it is declared.
`SE_TEMPLATES_GATE=off` leaves this layer on. The hook answers every event within its bound (15 s
for a tool call, a minute for any other); the command layer's refusal is decided before it.

SE's template gate holds the writes an agent sends through the GitHub MCP tools (`issue_write`,
`add_issue_comment`, `create_pull_request` and the other five of the gate's table)
to the same checks, where se.toml `[templates] gate` says so.

The gate is `off` (the default), `warn` (the agent gets the findings) or `refuse` (the call is
denied, naming the template, every finding and the templates tool).

- The session hook, the `se` binary's `session-hook` (`components/hook`), picks the guarded calls
  in-process by the lists of `components/hook/triggers.toml` and runs the template gate
  (`template.Gate`) for them alone in its own process, whose package doc owns the table, the answers and the failure rule.
- A shell call that names `gh` is guarded too: the gate reads each `gh issue`, `gh pr` and `gh api`
  write in it as the same write through the GitHub tools; its package doc owns the commands it reads.
  - A body it cannot read, such as one from `$(...)` or `--fill`, is refused where a template applies,
    naming `--body-file`.
  - It does not see `gh api graphql`, `curl` or another program that calls GitHub's API.
- It reads `[templates] gate` as `enforce` is read, from the se.toml of the project whose home holds
  the target, else of SE itself; a write elsewhere, without a body or that no template covers runs as
  before. `SE_TEMPLATES_GATE=off` turns it off for a machine.
- From `refusals` on, a refused issue write may be sent again labelled `off-template` and without
  `ready`, the hold `--hold` files; a private term is never held.
- It fails open when it is slow: past 10 s, or where the host cancels it, the call runs.
  It fails open where it cannot judge (no Python 3.11, a payload it cannot read), and logs it in
  `.se/.runtime/templates-gate.log`; it fails closed only on a crash once it knows a template applies.

SE's templates backstop marks what reaches GitHub past every hook, where se.toml `[templates] backstop` is
`on` (default `off`): a person's write on github.com, a session without SE's hooks, a label change.

The workflow `.github/workflows/templates.yml` runs on each issue and comment event and hands the event
to `se templates backstop`, whose package doc owns what it checks and its plan.

- A fleet issue (the fleet marker, or labelled `work`) whose text breaks its template gets the label
  `off-template`, and the run's summary lists the findings and the `unhold` line; a marked comment that
  breaks its template gets a failed run, as `unhold` reads the issue's body alone.
- Outside reporters' issues, unmarked comments and passing text are left alone. The workflow never
  comments and never removes a label; `work_tickets.py unhold` stays the way back.
- SE's own se.toml leaves it `off`: open issues SE's commands filed from an older template would be
  labelled.
