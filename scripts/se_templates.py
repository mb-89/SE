#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""SE's side of templates: the templates engine (`templates.py`) with the checks SE's filing commands add, as
the command component `templates` that kern's MCP door serves as its tool `templates` (docs/templating.md "Templates"),
and the template gate SE's PreToolUse hook runs on a write through the GitHub tools or `gh`.

The engine stays free of SE's own scripts; this script joins it to them. Of its four door
commands `list`, `draft` and `check` only read, and `fill` files only through its requests to
SE's template component and kern's GitHub component (`WRITING_COMMANDS`, `REQUESTS`); none calls
GitHub itself or starts a
model. `gate` is the hook's and not the door's; it writes only its count of refusals and its log.

- `se_templates.py list [--tree]` prints what `templates.py list` prints: every template of SE's with its
  actions and, for an adapter, its checker.
- `se_templates.py draft <template> [--markdown] [--worktree DIR] [--session ID] [--page N] [--tree]`
  prints the template's guidance first, then the JSON `templates.py draft --json` prints:
  `template`, `says`, `fields`, `field_says`, `field_shape` and `schema`; `--markdown` the Markdown
  draft `templates.py draft` prints. An unknown template is answered with the list of templates, exit code 2.
- *Guidance first* (`guided`, docs/guidance.md "Delivery"): `draft` and `fill` without fields print
  the notes `--worktree`'s guidance trees resolve for the template, as `se_guidance.py collect
  --template` delivers them, once per session (`--session`) and in pages (`--page` without one);
  the template comes on the last page, under the line `## The template <name>` (TEMPLATE_HEADING).
- `se_templates.py check` takes what `templates.py check` takes: a template, or `--action` with `--repo`,
  `--labels` and `--base` to select one as a write would; the text as one of `--body`,
  `--body-file`, `--fields` and `--fields-json`; `--title`; `--render`; `--tree`. Besides,
  `--worktree` names the project whose local list of private terms is read (default: the
  directory it runs in). It checks the text and the title as a filing command would file them
  (`templates.filled` with `[templates] enforce = "refuse"`, a fields object always rendered):
  - the template's own check (`templates.check`, through `work_tickets.template_findings`, or
    `templates.select`'s refused markers with `--action`);
  - the private terms of `templates.private_findings` for the project's root, as
    `work_tickets.template_findings` runs them: a finding names the field and the list, never the term;
  - the name rule, `work_tickets.name_refusal` (what `checked_name` refuses), where the template's
    title field takes `work_tickets:name_refusal` as its shape (`ticket`, `work`) and a title is
    given; it replaces the template's own warning of that shape;
  - for a template of an issue, the SE commands that do not exist, as `work_tickets.refuse_dangling`
    finds them, where the template's own check named none.

- `se_templates.py fill <template> [--prompt TEXT] [--input FILE | --input-text TEXT] [--fields FILE |
  --fields-json TEXT | --body-file FILE] [--title TEXT] [--worktree DIR] [--session ID] [--page N]
  [--templates DIR] [--tree]`
  is the tool's
  action `fill` (docs/templates.md "Fill"), `templates.py fill` with `check`'s findings:
  - without fields it prints the guidance first (Guidance first, above), then on the last page
    `templates.instructions` as JSON, its `guidance` the notes' names and paths alone, exit 0;
  - with fields it needs the raw input and answers as `check --render` answers, `refused: <n>
    findings` or `passes` then the document (`templates.fill`): `check`'s findings for the title
    and the rendered text, and the `quote` findings against the raw input (`templates.quoted`); a
    refusal's last line names `se_templates.py fill <template>`. `--body-file` gives the whole
    document instead of the fields, as `templates.fill(body=)` takes it; every correction the fill
    made follows the findings, on stderr where it passes (templates.py "Corrections").
  - With `--repo OWNER/REPO` it files what passed instead of printing it (`filing`,
    `file_document`): an issue, `--label` its labels, or with `--number N` a comment on N, where
    the template serves that action and is a whole document (`kern_problems`). It asks the
    request port `fill-template` (FILL_PORT), which `wiring.toml` binds to the template
    component's verb `fill`, for the filled template, then the port `file-issue` or
    `file-comment` (FILE_PORTS), bound to the GitHub component's verbs `issue-create` and
    `issue-comment`, with that filled template, never a body; the GitHub component writes what the
    template component's `accept` answers of it (kern's components/github README "Writes: filled
    templates only"). It answers `passes` and `filed <repo>#<n>: <url>` (`commented on ...`); a
    refusal of either is answered like a finding. Run directly, without kern, it files nothing
    and exits 2 naming kern; `main` routes it through kern as a streamed call, so its relay step
    runs in the background.
  - Without `--repo` it writes nothing: the agent writes the file or files the document it
    answers. `templates.py fill` writes a file template's file itself. `--templates` reads the
    templates from that folder.

**Its answer.** `check` exits 0 whatever it finds, and 2 on a usage error only, as kern's door
answers any other exit code as `command-failed` with a remedy about usage. Its first line is the
verdict, `passes` or `refused: <n> findings` (n the refused ones). A refusal goes on with every
finding as `templates.report` writes it, at most REFUSAL_LINES lines, ending with the line that names
`se_templates.py draft <template>`. A pass goes on with its warnings, one a line, or with `--render` with
the Markdown to file (the warnings then on stderr). Where no template applies to `--action`, it passes
and says `free: no template applies (<action>)` (on stderr with `--render`, the text as given after).

**The gate.** `se_templates.py gate` reads one PreToolUse payload on stdin (Claude Code's, or
Copilot's with `toolName` and `toolArgs`) and answers on stdout one JSON object or nothing; it
exits 0. The session hook (`se session-hook`, components/hook) runs it only for a guarded call (docs/templating.md "Templates"), with
`--no-python-downloads`, and the hook prints its answer as its whole stdout; where it answers
nothing, kern's answer to the same call is the hook's stdout, a guard's deny among them. The file tools are
judged by their own rules (The file tools, below). The command layer comes first: a raw
version-control write the doors' block list refuses is denied before any template is read
(scripts/version_control.py), and this template layer judges only what it lets pass.

- The tool table (GATE_TOOLS): the tool is the last part of the name, after `__` (Claude Code,
  `mcp__<server>__<tool>`, a plugin's `mcp__plugin_<plugin>_<server>__<tool>`), else after `/`
  (VS Code) or `-` (Copilot CLI); the server part, or the payload's `mcp_server.name` where it
  carries one, holds `github`. Each tool maps to an action and to the arguments that hold its
  body, title, labels and base; `issue_write` is `issue.create` with method `create` and
  `issue.edit` otherwise, its `issue_number` the issue edited, `update_issue_comment`'s
  `comment_id` the comment, `merge_pull_request` `pr.merge` with `commit_message` its body,
  `commit_title` its title and `pullNumber` the pull request (Merges, below). A create without a
  body passes, and an edit that changes none of body, title and labels; a merge never passes so.
  The repository is `owner`/`repo`.
- The shell reader (SHELL_KEYS to shell_writes): a call of any other tool whose input holds a
  string `command`, `input` or `script` naming `gh` as a word followed by a space (GH_WORD, the
  filter the session hook runs in-process) is split with shlex at `&&`, `||`, `;`, `|`, `&` and line
  breaks, each part's assignments and prefixes `env`, `command`, `timeout` and `nohup` dropped;
  in a `powershell` tool's command a backslash escapes nothing, so a Windows path is read whole.
  Each part that is one of these writes is judged as the GitHub tools' call of its action:
  - `gh issue` with `create`, `edit` or `comment` (`--edit-last`: `comment.edit`): `issue.create`,
    `issue.edit`, `comment.create`; `gh pr` with `create`, `edit`, `comment`, `review` or `merge`:
    `pr.create`, `pr.edit`, `comment.create`, `pr.merge` (GH_WRITES). Their parts: `--title`/`-t`
    (`gh pr merge`'s `--subject`),
    `--body`/`-b`, `--body-file`/`-F` (`-` reads the part's stdin: a heredoc, a here-string or
    `< <file>`), `--label`/`-l` (repeated or comma-separated), `gh issue edit`'s `--add-label` and
    `--remove-label`, `--base`/`-B`, `-R`/`--repo` or an issue's URL, the number at its end the
    issue edited; without them the repository is the project's origin, and `gh pr create`'s base
    is the integration branch, as gh takes the default branch.
  - `gh api` on GH_API_PATHS (`repos/<owner>/<repo>/issues`, `.../issues/<n>`,
    `.../issues/<n>/comments`, `.../issues/comments/<id>`, `.../pulls`, `.../pulls/<n>`, `{owner}`
    and `{repo}` as origin's) with POST or PATCH, by `-X`/`--method` or, without one, a field:
    `-f`/`-F`/`--field`/`--raw-field` `title=`, `body=`, `labels[]=`, `base=`, `-F body=@<file>`
    read from the file, `--input <file>` read as JSON; `issues/<n>` names the issue edited,
    `issues/comments/<id>` the comment. `.../pulls/<n>/merge` with PUT is `pr.merge`, its
    `commit_message` the body and `commit_title` the title (GH_API_FIELDS). A GET, another endpoint (`issues/<n>/labels` among them),
    `gh api graphql` and every other command pass.
  - A body it cannot read (UNREAD): from `$(...)`, backticks or a variable, a pipe into
    `--body-file -`, an unquoted heredoc holding `$` or a backtick, a file that does not exist yet,
    or one gh writes itself (GH_OWN_BODY: `--fill`, `--fill-first`, `--fill-verbose`, `--template`,
    `--editor`). It is judged as an empty body: where that selects a template, the write is denied
    (with `warn`, told) naming the remedy, `--body-file <file>` (`-F body=@<file>` for `gh api`);
    where none applies, as for an unmarked comment, it passes and logs one line. The reader
    never runs the command or any part of it.
  - A command it cannot split (an unclosed quote) passes and logs. The first deny among the
    command's writes is the answer.
- Merges (MERGE, `merging`): a merge into the integration branch is judged against the template
  `merge-message`, with or without a message, so nothing lands there without stating its release
  kind (the work model's "Release kind"). The pull request it merges is read as it stands
  (`pull_document`: kern's snapshot where a fresh one stands, else one REST read of `pulls/<n>`):
  its base decides whether the template applies; where the call carries no message, its
  description is judged as the message GitHub takes, and where it carries no title, its title with
  ` (#<n>)`. A description's own template marker is then no finding. Where the pull request cannot
  be read, the base is the integration branch and the call is judged as it is, a missing message
  as an empty one, so it is refused, naming the `Release-kind:` line to add.
- Which se.toml decides: the project's (the checkout holding the payload's `cwd`) where its home
  repositories (`templates.home_repositories`) hold the target, else that of the SE this script runs
  from where its home holds it, else the write is free. Its `[templates] gate` (`templates.enforcement`,
  read at `origin/<integration branch>`) is `off` (the default), `warn` or `refuse`;
  `SE_TEMPLATES_GATE=off` in the environment turns it off for the machine whatever se.toml says, and
  `--gate`, for tests only, sets it for the run. The templates are SE's (`templates.load`).
- Which template (docs/templates.md "Which template a write is judged by"): a write's template is
  the one its document names, never a guess from the call.
  - An edit (DOCUMENT_EDITS: `issue.edit`, `comment.edit`) is judged as the document it leaves
    behind (`edited`): the issue or comment as it stands (`current_document`: kern's snapshot of
    the issue where one younger than se_relay's MAX_AGE_SECONDS stands, else one REST read through
    gh, `work_tickets.issue_api`), with the call's body, title and labels in its place and gh's
    `--add-label` and `--remove-label` applied.
  - Its template is the one the new body names (`templates.named_template`: a template marker of a
    template of the action, else a template's own marker), else the one the current document
    names. Where the new body drops the current marker, or the labels left lack the template's,
    each is a refused finding beside the template's own.
  - Where neither names one and a template would take the document as new (`templates.select`'s
    guess), the edit is refused (`unmarked_refusal`), naming `work_tickets.py stamp` with that
    template and the fill; it is judged against none. Where none would, as for an unmarked
    comment, it is free.
  - Where the document cannot be read (no number, gh fails), the new body's marker alone decides
    and an edit without one passes; GATE_LOG names why.
  - A new document, and a pull request's edit, is selected from the call: `templates.select` with
    the call's labels and base; where the call carries no labels or no base, the body's own
    template marker picks among the action's templates without that filter, and an unmarked body
    is selected as if the call had no labels.
- The check is `check`'s: the same `filed` and `findings`, the private terms read from the
  project's local list.
- The answers: with `refuse` and a refused finding, a `deny` whose reason is `templates.report`'s, its
  tail naming the templates tool (`gate=True`); with `warn` and any finding, `additionalContext` with
  the findings; else nothing. Never an `allow`, which would skip the person's prompt.
- The cap and the hold: each refusal is counted (`templates.count_refusal`) under `templates.target`
  (template, repository, action, the issue's number or the title) in the payload's `session_id`. From
  `[templates] refusals` on, the refusal offers the hold; an issue write labelled `off-template` and not
  `ready` then passes. A private term is never held; comments and pull requests have no hold.
- The failure rule: a payload it cannot read, or any error before it knows that the target is at
  home and a template applies, passes and appends one line, the error and never the body, to
  `<project>/.se/.runtime/templates-gate.log` (GATE_LOG). An error after that denies with
  GATE_FAILED, naming the command to use instead and `SE_TEMPLATES_GATE=off`. A run past
  GATE_SECONDS from the gate's start passes and logs, so a stuck git, uv or disk never holds a
  tool call for the host's own hook timeout.

**The file tools.** A path a `file.write` template claims holds only a document of it
(docs/templates.md "Fill"): the gate judges the file a file tool's call (FILE_TOOLS,
GITHUB_FILE_TOOLS) leaves behind, never the edit text, and denies one that breaks its template.
The session hook (components/hook) runs it for one only
where SE's start (`gate --runtime <project>`, scripts/se_bootstrap.py) found a template that claims a
path and left the line `claimed` in `<project>/.se/.runtime/templates-files` (FILES_RUNTIME), then
each glob the templates own, one a line, as `templates.py list --owned` lists them: the hook starts the gate
for Claude Code's file tools only where the path, relative to the project, matches one of them as a
bash pattern, a superset of the engine's match (a `*` there also crosses folders), and the gate decides.

- Claude Code's `Write`, `Edit` and `MultiEdit`, by their whole name: the project is the checkout
  holding `file_path`; a path outside it is free.
- The GitHub tools `push_files` (each of its `files`) and `create_or_update_file`: each path
  relative to the target repository's root, where the target is at home as for a GitHub write
  (Which se.toml decides).
- The file left behind (`left_behind`): `Write`'s content; for `Edit` and `MultiEdit` the file as
  it is with each `old_string` replaced in turn (every one where `replace_all`); for the GitHub
  tools each file's content as committed. Where the tool itself would fail (an `old_string` the file
  lacks, no file to edit) nothing is written and the call passes.
- The templates: those check-files reads (Claimed files). A path no template claims passes; a
  claimed one is parsed as the template that claims it, as the fill parses it, and checked as
  check-files checks it (`refusals`). A result that refuses nothing passes, warnings unsaid; one
  that refuses is denied, naming every refused finding and the fill that writes the file,
  `templates.py fill <template> --path <file>`, whose call without fields answers the template's
  instructions.
  The fill writes the file itself, through no file tool, so the gate never sees it. Each refusal is counted
  (`templates.count_refusal`, its target the template, the repository or project, `file.write` and the
  path); there is no hold for a file. `[templates] gate` does not change it; `SE_TEMPLATES_GATE=off`
  turns it off as it turns the gate off.
- The failure rule and the bound are the gate's: an error before it knows that a template claims the
  file passes and logs, one after it denies with GATE_FAILED.
- For tests only, `--templates` and `--root` set the templates' folder and the project root for the
  run; the hook never passes them.

**The session gate.** A call of the host's tool that starts a session (SESSION_TOOLS,
`create_session` of any server) is judged by its `prompt` (`judge_session`), as the catch-up
skill's sessions start from one template per role (docs/templates.md, Map): the templates whose
action is `session.create`, such as `worker-prompt`.

- A call without a prompt passes. A prompt whose first line no such template's `marker_pattern`
  matches is denied, naming those templates and the fill, `work_tickets.py message write
  <template> --fields-json '<fields>'` (PROMPT_FILL), which refuses a missing field by its name.
- A prompt that starts as one but is not it as a whole (scripts/interfaces.py `read`: a line
  missing, out of order or extra) is denied the same way; a line the starter adds goes in the
  template's `notes` rows.
- Its repository field and the call's `source_url` name one repository (`repository_named`):
  a call without `source_url`, or with another repository, is denied, so no role's session starts
  without its checkout.
- `[templates] gate` does not change it; `SE_TEMPLATES_GATE=off` turns it off as it turns the gate
  off, and the failure rule and the bound are the gate's.

**Claimed files.** `se_templates.py check-files [PATH ...] [--changed REF] [--root DIR] [--templates DIR]`
checks the files a `file.write` template claims by its `[applies] paths`, each as `templates.py check
--path` checks one. It is neither the door's nor the gate's: `work_tickets.py stop-check`, `push`
and CI's `check` job run it (docs/templating.md "Templates").

- Which files: the PATHs given; or, with `--changed REF`, every file that differs between REF's
  merge base with HEAD and the working tree (committed, staged or not) and every untracked file
  git does not ignore, where a template claims its path. A deleted file is not checked; where no
  template claims a path outside `.se/` (LOCAL_STATE, SE's local state, which no project commits:
  SE's own claim, a work issue's body file, is the gate's alone), it says so in one line and reads
  no git. `--root` is the project root the templates' paths are relative to (default: the git checkout holding the
  working directory).
- Which templates: `--templates DIR`'s; else the root's `templates/` (at `origin/<integration branch>` where
  it holds them, `templates.load`); where the root has none, SE's own.
- Its answer: per file that breaks its template, one line a refused finding, `<path> (<template>):
  <field>: <fix>`, at most CHECK_FILES_LINES lines in all with a count of the rest, then the line
  that names `templates.py draft --path`; exit code 1. Where nothing is claimed or nothing refuses, one
  line, exit code 0; a usage error, exit code 2. `changed_refusal` gives stop-check and push the
  same lines.

**The backstop.** `se_templates.py backstop --event-name NAME --event FILE [--backstop off|on]
[--worktree DIR]` reads one GitHub event, as `.github/workflows/templates.yml` hands it over from
`$GITHUB_EVENT_PATH`, and prints one JSON plan, `{"repo", "number", "add_labels", "summary",
"failed"}`; it never calls GitHub and exits 0, 2 on a usage error (docs/templating.md "Templates").

- What it checks (BACKSTOP_EVENTS): `issues` opened (`issue.create`), edited, reopened or labeled
  (`issue.edit`), for an issue whose body carries the fleet marker or whose labels hold `work`,
  its labels from the event; `issue_comment` created or edited (`comment.create`,
  `comment.edit`), for a comment whose body carries a template's marker (`<!-- se:review -->`, a
  `<!-- se:template <repository>/<name> <version> <digest> -->` line), as selection reads it. Every other event, an outside
  reporter's issue and an unmarked comment among them, gives an empty plan.
- The check is `check`'s for the event's repository, through the gate's selection (`gate_template`):
  the template, the private terms of `--worktree`'s local list (default: the directory it runs in;
  a finding names the field and the list, never the term), the name rule and SE's commands.
- The plan: an issue whose text refuses and that lacks `off-template` gets `add_labels: ["off-template"]`;
  its summary is `refusal`'s, at most REFUSAL_LINES lines, and the `unhold` line. A comment whose
  text refuses gets none and `failed: true`, as `unhold` reads the issue's body, never its
  comments. The plan never removes a label and never holds a comment to write.
- The switch: se.toml `[templates] backstop` of `--worktree`'s checkout, `off` (the default) or `on`,
  another value a usage error naming the file; `--backstop`, for tests, sets it for the run.

Standard library only; it imports `templates` and `work_tickets` as the scripts beside it."""

from __future__ import annotations

import argparse
import datetime
import json
import os
import re
import sys
import threading
import time
import tomllib
from pathlib import Path

import se_script

HERE = Path(__file__).resolve().parent
#: The title shape of the templates whose title is a ticket's name (templates/ticket.md, templates/work.md).
NAME_SHAPE = "work_tickets:name_refusal"
NAME_RULE = "name"
DANGLING_RULE = "dangling"
COMMAND = "se_templates.py check"
FILL_COMMAND = "se_templates.py fill"
PASSES = "passes"
#: The request port a fill makes its filled template through: bound in wiring.toml to the verb
#: `fill` of SE's template component (components/README.md "The template engine in Go").
FILL_PORT = "fill-template"
#: The request ports a fill files through, by the action: each bound in wiring.toml to the verb of
#: kern's GitHub component that writes it (kern's components/github README "Writes").
FILE_PORTS = {"issue.create": "file-issue", "comment.create": "file-comment"}
#: The line that opens the template on the last page of a draft's or a fill's answer, after its
#: guidance (`guided`).
TEMPLATE_HEADING = "## The template {name}"
#: The gate's bound on its own run, from its start to its answer: past it, the write passes.
GATE_SECONDS = 10.0
#: The gate's log of the writes it let pass without judging, under the project.
GATE_LOG = Path(".se") / ".runtime" / "templates-gate.log"
#: Where GATE_LOG lies for a call that names no project: SE's own checkout.
LOG_HOME = HERE.parent
#: The machine's switch of the gate (docs/running.md "Machine-local `~/.se/local.toml`").
GATE_SWITCH = "SE_TEMPLATES_GATE"
#: The server part of a guarded tool's name holds this.
GATE_SERVER = "github"
#: The guarded tools: each maps to (action, body, title, labels, base), the arguments that hold
#: them; None where the call has none. `issue_write` is `issue.create` for method `create`.
GATE_TOOLS = {
    "issue_write": ("issue.edit", "body", "title", "labels", None),
    "add_issue_comment": ("comment.create", "body", None, None, None),
    "update_issue_comment": ("comment.edit", "body", None, None, None),
    "create_pull_request": ("pr.create", "body", "title", None, "base"),
    "update_pull_request": ("pr.edit", "body", "title", None, "base"),
    "pull_request_review_write": ("comment.create", "body", None, None, None),
    "add_comment_to_pending_review": ("comment.create", "body", None, None, None),
    "add_reply_to_pull_request_comment": ("comment.create", "body", None, None, None),
    "merge_pull_request": ("pr.merge", "commit_message", "commit_title", None, None),
}
#: A merge (Merges, in the module docstring): judged with or without a message, as the pull request's
#: description where the call carries none.
MERGE = "pr.merge"
#: The edits whose template is the document's own, read from the document they leave behind
#: (Which template, in the module docstring).
DOCUMENT_EDITS = ("issue.edit", "comment.edit")
GATE_FAILED = "SE's template gate failed on this write ({kind}), so it was not sent"
#: The file tools (the module docstring: The file tools), guarded wherever a template claims a
#: path: Claude Code's own, by their whole name, and the GitHub tools that write files.
FILE_TOOLS = ("Write", "Edit", "MultiEdit")
GITHUB_FILE_TOOLS = ("push_files", "create_or_update_file")
#: The host's tool that starts a session (The session gate), of any server.
SESSION_TOOLS = ("create_session",)
#: How `message write` fills a session prompt, as the session gate's refusal names it.
PROMPT_FILL = ("uv run --no-project python {se}/scripts/work_tickets.py message write {template} --fields-json "
               "'<fields>'")
#: The file SE's start writes for the session hook (`gate --runtime`): there only where a template
#: claims a path, its first line FILES_CLAIMED, then each glob a template owns (`templates.owned`).
FILES_RUNTIME = Path(".se") / ".runtime" / "templates-files"
FILES_CLAIMED = "claimed"
#: SE's local state, which no project commits: a claim under it is the gate's alone, as git never
#: carries such a file to check-files --changed (stop-check, push, CI).
LOCAL_STATE = ".se/"
#: The shell reader (the module docstring: The shell reader). The input keys of a shell tool.
SHELL_KEYS = ("command", "input", "script")
#: `gh` as a word followed by a space, as the session hook's filter finds it (components/hook GHWord) (`\n` and `\t` as JSON
#: writes a line break or a tab before it).
GH_WORD = re.compile(r"(?:^|[ ;&|(/\n\t])gh ")
#: The prefixes a command may stand behind, and their options that take a value.
SHELL_PREFIXES = {"env": {"-u", "--unset", "-C", "--chdir", "-S", "--split-string"},
                  "command": set(), "timeout": {"-s", "--signal", "-k", "--kill-after"},
                  "nohup": set()}
#: The gh writes read: group, then command, to the action, as the GitHub tools' table maps them.
GH_WRITES = {"issue": {"create": "issue.create", "edit": "issue.edit", "comment": "comment.create"},
             "pr": {"create": "pr.create", "edit": "pr.edit", "comment": "comment.create",
                    "review": "comment.create", "merge": MERGE}}
#: gh's options that take a value, for `gh issue` and `gh pr`, and for `gh api`.
GH_VALUES = {"-t", "--title", "-b", "--body", "-F", "--body-file", "-l", "--label", "-B", "--base",
             "-R", "--repo", "-a", "--assignee", "-m", "--milestone", "-p", "--project", "-H",
             "--head", "-r", "--reviewer", "-T", "--template", "--add-label", "--remove-label",
             "--add-assignee", "--remove-assignee", "--add-project", "--remove-project",
             "--add-reviewer", "--remove-reviewer", "--recover", "--type", "--subject",
             "--match-head-commit", "-A", "--author-email"}
GH_API_VALUES = {"-X", "--method", "-f", "--raw-field", "-F", "--field", "-H", "--header",
                 "--input", "-q", "--jq", "-t", "--template", "--hostname", "--cache", "-p",
                 "--preview"}
#: The options with which gh writes the body itself, so the gate cannot read it.
GH_OWN_BODY = {"--fill", "--fill-first", "--fill-verbose", "--template", "-T", "--editor", "-e"}
#: `gh api`'s endpoints read, each to its action by method.
GH_API_PATHS = ((re.compile(r"issues"), {"POST": "issue.create"}),
                (re.compile(r"issues/(\d+)"), {"PATCH": "issue.edit"}),
                (re.compile(r"issues/(\d+)/comments"), {"POST": "comment.create"}),
                (re.compile(r"issues/comments/\d+"), {"PATCH": "comment.edit"}),
                (re.compile(r"pulls"), {"POST": "pr.create"}),
                (re.compile(r"pulls/\d+"), {"PATCH": "pr.edit"}),
                (re.compile(r"pulls/\d+/merge"), {"PUT": MERGE}))
#: The fields of a `gh api` write that hold its body and title: a merge's are its commit's.
GH_API_FIELDS = {MERGE: ("commit_message", "commit_title")}
#: In a prepared command, a value the shell computes ($ or a backtick outside single quotes), and
#: a heredoc by its index.
COMPUTED, HEREDOC = "", ""
HEREDOC_OPEN = re.compile(r"<<(-?)[ \t]*(\\|'|\")?([A-Za-z0-9_.-]+)(?(2)['\"]?)")
UNREAD = ("{said}: SE cannot read this body ({why}), so it cannot check it against the {template} "
          "template. Write the body to a file and pass {remedy}.")
COMPUTED_WHY = "the shell computes it: $(...), backticks or a variable"


class Shell(Exception):
    """A command the reader cannot split: the call passes, and the log says why."""


def prepared(text: str, powershell: bool = False) -> tuple[str, list[tuple[bool, str]]]:
    """The command with COMPUTED for each $ and backtick the shell expands, each heredoc's
    operator replaced by HEREDOC and its index, line breaks as `;`, comments and line
    continuations dropped; and the heredocs, each (quoted, body). In PowerShell (`powershell`)
    a backslash is a character as any other, as in a Windows path."""
    out: list[str] = []
    docs: list[tuple[bool, str]] = []
    pending: list[tuple[str, bool, bool]] = []
    quote = None
    i, n = 0, len(text)
    while i < n:
        c = text[i]
        if quote == "'":
            quote = None if c == "'" else quote
            out.append(c)
            i += 1
            continue
        if c == "\\" and i + 1 < n and not powershell:
            following = text[i + 1]
            if following == "\n":
                i += 2
                continue
            out.append(following if quote == '"' and following in "$`" else c + following)
            i += 2
            continue
        if c in "$`":
            out.append(COMPUTED)
            i += 1
            continue
        if quote == '"':
            quote = None if c == '"' else quote
            out.append(c)
            i += 1
            continue
        start = i == 0 or text[i - 1] in " \t\n;&|()"
        if c in "'\"":
            quote = c
        elif c == "#" and start:
            while i < n and text[i] != "\n":
                i += 1
            continue
        elif c.isdigit() and start:
            digits = re.match(r"\d+(?=[<>])", text[i:])
            if digits:
                i += digits.end()
                continue
        elif text.startswith("<<", i) and not text.startswith("<<<", i):
            opened = HEREDOC_OPEN.match(text, i)
            if opened:
                out.append(f" {HEREDOC}{len(docs) + len(pending)} ")
                pending.append((opened.group(3), bool(opened.group(2)), opened.group(1) == "-"))
                i = opened.end()
                continue
        elif c == "\n":
            out.append(" ; ")
            i += 1
            for delimiter, quoted, tabs in pending:
                lines = []
                while i < n:
                    end = text.find("\n", i)
                    end = n if end < 0 else end
                    line = text[i:end]
                    i = end + 1
                    if (line.lstrip("\t") if tabs else line) == delimiter:
                        break
                    lines.append(line.lstrip("\t") if tabs else line)
                docs.append((quoted, "".join(line + "\n" for line in lines)))
            pending = []
            continue
        out.append(c)
        i += 1
    if quote is not None:
        raise Shell(f"an unclosed {quote} quote")
    return "".join(out), docs


def shell_parts(text: str, powershell: bool = False) -> list[tuple[list[str], tuple[str, str] | None]]:
    """The command split at `&&`, `||`, `;`, `|` and `&` with shlex: each part's words and its
    stdin, ("text", <text>), ("file", <path>), ("pipe", ""), ("unread", <why>) or None. In
    PowerShell (`powershell`) a backslash escapes nothing."""
    import shlex
    line, docs = prepared(text, powershell)
    lexer = shlex.shlex(line, posix=True, punctuation_chars=True)
    lexer.whitespace_split, lexer.commenters = True, ""
    if powershell:
        lexer.escape = ""
    try:
        tokens = list(lexer)
    except ValueError as error:
        raise Shell(str(error)) from error
    parts: list[tuple[list[str], tuple[str, str] | None]] = []
    words: list[str] = []
    stdin: tuple[str, str] | None = None
    index = 0
    while index < len(tokens):
        token = tokens[index]
        index += 1
        if token.startswith(HEREDOC) and token[1:].isdigit():
            quoted, body = docs[int(token[1:])] if int(token[1:]) < len(docs) else (True, "")
            stdin = ("text", body) if quoted or not re.search(r"[$`]", body) else (
                "unread", "an unquoted heredoc holding $ or a backtick")
            continue
        if not token or any(c not in "();<>|&" for c in token):
            words.append(token)
            continue
        if "<" in token or ">" in token:
            target = tokens[index] if index < len(tokens) else ""
            index += 1
            if token == "<<<":
                stdin = ("unread", COMPUTED_WHY) if COMPUTED in target else ("text", target + "\n")
            elif token.endswith("<"):
                stdin = ("unread", COMPUTED_WHY) if COMPUTED in target else ("file", target)
            continue
        if words:
            parts.append((words, stdin))
        words, stdin = [], ("pipe", "") if token.endswith("|") or token == "|&" else None
    if words:
        parts.append((words, stdin))
    return parts


def unprefixed(words: list[str]) -> list[str]:
    """The words of one part without its assignments and the prefixes SHELL_PREFIXES names."""
    words = list(words)
    while words:
        if re.match(r"[A-Za-z_][A-Za-z0-9_]*=", words[0]):
            words.pop(0)
            continue
        prefix = words[0]
        if prefix not in SHELL_PREFIXES:
            break
        words.pop(0)
        while words and words[0].startswith("-") and words[0] != "-":
            option = words.pop(0)
            if option in SHELL_PREFIXES[prefix] and words:
                words.pop(0)
        if prefix == "timeout" and words:
            words.pop(0)
    return words


def options(words: list[str], valued: set[str]) -> tuple[list[tuple[str, str | None]], list[str]]:
    """gh's arguments as (option, value) pairs, a flag's value None, and the positionals."""
    found: list[tuple[str, str | None]] = []
    positional: list[str] = []
    index = 0
    while index < len(words):
        word = words[index]
        index += 1
        if word == "--":
            positional += words[index:]
            break
        if word.startswith("--") and "=" in word:
            found.append(tuple(word.split("=", 1)))  # type: ignore[arg-type]
        elif word.startswith("-") and len(word) > 1:
            if word in valued:
                found.append((word, words[index] if index < len(words) else ""))
                index += 1
            elif not word.startswith("--") and word[:2] in valued:
                found.append((word[:2], word[2:]))
            else:
                found.append((word, None))
        else:
            positional.append(word)
    return found, positional


def repository_of(value: str) -> str:
    """`-R`'s `[HOST/]OWNER/REPO`, or a URL's `<owner>/<repo>`, as the gate compares them."""
    url = re.match(r"https?://[^/]+/([^/]+/[^/]+)", value)
    return url.group(1) if url else value.strip().strip("/")


def read_file(path: str, cwd: str, stdin: tuple[str, str] | None) -> tuple[str | None, str | None]:
    """The text of a body file (`-` stdin) as (text, None), else (None, why it cannot be read)."""
    if COMPUTED in path:
        return None, "the shell computes its file's path"
    if path == "-":
        kind, value = stdin or ("unread", "--body-file - with no stdin the gate can see")
        if kind == "text":
            return value, None
        if kind == "pipe":
            return None, "a pipe into --body-file -"
        if kind == "unread":
            return None, value
        path = value
    where = Path(path).expanduser()
    if not where.is_absolute():
        where = Path(cwd or ".") / where
    try:
        return where.read_text(encoding="utf-8"), None
    except FileNotFoundError:
        return None, f"{path} does not exist before the command runs"
    except (OSError, UnicodeError) as error:
        return None, f"{path} cannot be read: {type(error).__name__}"


class ShellWrite:
    """One gh write of a shell call, with the fields the gate reads of a Write."""

    def __init__(self, write: "Write", said: str, action: str, repo: str) -> None:
        self.cwd, self.session = write.cwd, write.session
        self.said, self.action, self.repo = said, action, repo
        self.body: str | None = None
        self.title: str | None = None
        self.labels: list[str] | None = None
        self.base: str | None = None
        self.number: int | None = None
        self.comment: int | None = None
        self.add_labels: list[str] = []
        self.remove_labels: list[str] = []
        self.unread: str | None = None
        self.remedy = "--body-file <file>"
        self.default_base = False

    def text(self, value: str, what: str) -> str | None:
        """A value as given, None (and `unread` set) where the shell computes it."""
        if COMPUTED in value:
            if what == "body":
                self.unread = COMPUTED_WHY
            return None
        return value


def gh_write(write: "Write", words: list[str], stdin, origin: str) -> ShellWrite | None:
    """The write one part's `gh` command makes, None where it makes none the gate reads."""
    if not words or COMPUTED in words[0] or re.split(r"[/\\]", words[0])[-1] not in ("gh",
                                                                                   "gh.exe"):
        return None
    if words[1:2] == ["api"]:
        return gh_api(write, words[2:], stdin, origin)
    found, positional = options(words[1:], GH_VALUES)
    if positional[:2] == ["pr", "review"]:  # its -a and -r are --approve and --request-changes
        found, positional = options(words[1:], GH_VALUES - {"-a", "-r"})
    action = GH_WRITES.get(positional[0], {}).get(positional[1]) if len(positional) > 1 else None
    if action is None:
        return None
    given = dict(found)
    if action == "comment.create" and "--edit-last" in given:
        action = "comment.edit"
    if "--delete-last" in given:
        return None
    target = positional[2] if len(positional) > 2 else ""
    repo = next((value for name, value in found if name in ("-R", "--repo") and value), None)
    repo = repository_of(repo) if repo else (repository_of(target) if "://" in target else origin)
    call = ShellWrite(write, f"gh {positional[0]} {positional[1]}", action, repo)
    number = re.search(r"(\d+)$", target.rstrip("/"))
    call.number = int(number.group(1)) if number and COMPUTED not in target else None
    for name, value in found:
        value = value or ""
        if name in ("-t", "--title", "--subject"):
            call.title = call.text(value, "title")
        elif name in ("-l", "--label"):
            call.labels = (call.labels or []) + [label.strip() for label in value.split(",")
                                                 if label.strip()]
        elif name in ("--add-label", "--remove-label"):
            changed = call.add_labels if name == "--add-label" else call.remove_labels
            changed += [label.strip() for label in value.split(",") if label.strip()]
        elif name in ("-B", "--base"):
            call.base = call.text(value, "base")
        elif name in ("-b", "--body"):
            call.body = call.text(value, "body")
        elif name in ("-F", "--body-file"):
            call.body, call.unread = read_file(value, write.cwd, stdin)
        elif name in GH_OWN_BODY:
            call.unread = f"gh writes it itself ({name})"
    if call.unread:
        call.body = None
    if action == "pr.create" and call.base is None:
        call.default_base = True
    return call


def gh_api(write: "Write", words: list[str], stdin, origin: str) -> ShellWrite | None:
    """The write `gh api` makes on one of GH_API_PATHS, None for a read or another endpoint."""
    found, positional = options(words, GH_API_VALUES)
    if not positional or COMPUTED in positional[0]:
        return None
    owner_repo = origin.split("/")[-2:] if origin.count("/") >= 1 else ["", ""]
    path = positional[0].replace("{owner}", owner_repo[0]).replace("{repo}", owner_repo[1])
    path = path.split("?", 1)[0].strip("/")
    where = re.fullmatch(r"repos/([^/]+/[^/]+)/(.+)", path)
    if where is None:
        return None
    fields = [(name, value or "") for name, value in found
              if name in ("-f", "--raw-field", "-F", "--field")]
    given = [value for name, value in found if name == "--input"]
    method = next((value for name, value in found if name in ("-X", "--method")), None)
    method = (method or ("POST" if fields or given else "GET")).upper()
    action = None
    for pattern, actions in GH_API_PATHS:
        if pattern.fullmatch(where.group(2)):
            action = actions.get(method)
    if action is None:
        return None
    body_key, title_key = GH_API_FIELDS.get(action, ("body", "title"))
    call = ShellWrite(write, f"gh api {positional[0]}", action, where.group(1))
    call.remedy = f"-F {body_key}=@<file>"
    number = re.fullmatch(r"(?:issues|pulls)/(\d+)(?:/merge)?", where.group(2))
    call.number = int(number.group(1)) if number else None
    comment = re.fullmatch(r"issues/comments/(\d+)", where.group(2))
    call.comment = int(comment.group(1)) if comment else None
    for value in given:
        text, call.unread = read_file(value, write.cwd, stdin)
        try:
            data = json.loads(text) if text is not None else {}
        except ValueError:
            data = {}
        data = data if isinstance(data, dict) else {}
        if isinstance(data.get(body_key), str):
            call.body = data[body_key]
        if isinstance(data.get(title_key), str):
            call.title = data[title_key]
        if isinstance(data.get("labels"), list):
            call.labels = [str(item) for item in data["labels"]]
        if isinstance(data.get("base"), str):
            call.base = data["base"]
    for name, field in fields:
        key, _, value = field.partition("=")
        if key == body_key and name in ("-F", "--field") and value.startswith("@"):
            call.body, call.unread = read_file(value[1:], write.cwd, stdin)
        elif key == body_key:
            call.body = call.text(value, "body")
        elif key == title_key:
            call.title = call.text(value, "title")
        elif key == "labels[]":
            call.labels = (call.labels or []) + [value]
        elif key == "base":
            call.base = call.text(value, "base")
    if call.unread:
        call.body = None
    if action == "pr.create" and call.base is None:
        call.default_base = True
    return call


def shell_writes(write: "Write", project: Path | None) -> list[ShellWrite]:
    """The gh writes of a shell call (the module docstring: The shell reader); [] for any other."""
    command = next((write.input[key] for key in SHELL_KEYS
                    if isinstance(write.input.get(key), str)), None)
    if command is None or not GH_WORD.search(command):
        return []
    origin = (sibling("work_tickets").remote_repo(project) or "") if project is not None else ""
    calls = []
    for words, stdin in shell_parts(command, powershell=write.name.casefold() == "powershell"):
        call = gh_write(write, unprefixed(words), stdin, origin)
        if call is not None:
            calls.append(call)
    return calls


CHECK_FILES = "se_templates.py check-files"
#: check-files' refusal: its lines in all, the `draft` line among them.
CHECK_FILES_LINES = 10


sibling = se_script.loader(__file__)


#: se_templates.py's commands as one kern component (docs/start.md "Commands as components"); each command's
#: usage and help come from make_parser.
COMPONENTS = (sibling("se_components").Group(
    "templates", "Templates",
    "SE's templates: list names them, draft gives a template's fields, their instructions and their shape, "
    "check finds everything SE's filing commands would refuse in a text, or gives the Markdown "
    "to file, and fill checks an agent's fields against the raw input and gives the document.",
    ("list", "draft", "check", "fill", "gate", "check-files", "backstop")),)
#: The commands that go through kern where it runs (se_components.routed): list, draft and check only
#: read; fill files only through its requests, and only with --repo.
INTERACTIVE_COMMANDS = frozenset({"list", "draft", "check", "fill"})
#: The commands that change nothing, each with when an agent uses it: kern's MCP door offers them.
READ_ONLY_COMMANDS = {
    "list": "Lists SE's templates with the actions each shapes. Use it to find the template for a text "
            "before writing it.",
    "draft": "Gives a template's guidance first, once per session (--session) and in pages, then on "
             "the last page its fields, what belongs in each (field_says), their shape and a JSON "
             "Schema of them. Use it before writing an issue, a pull request or a report SE "
             "checks.",
    "check": "Checks a text or a fields object against a template as SE's filing commands would: its "
             "first line is passes or refused, then every finding or, with --render, the Markdown "
             "to file. Use it before filing; it files nothing.",
}
#: The commands that write only through their requests, each with when an agent uses it: kern's MCP
#: door offers them in the tool templates_write.
WRITING_COMMANDS = {
    "fill": "Fills a template from the raw input: without fields it gives the template's guidance "
            "first, once per session (--session) and in pages, then its instructions and empty "
            "draft; with fields (or the whole document as --body-file) and the raw input its first "
            "line is passes, then the document, or refused, then every finding with its fix and why; "
            "trivial deviations are corrected and listed. With --repo it files the document it checked through "
            "kern's GitHub component: an issue, or with --number a comment, and answers its link. "
            "Use it to write any text a template shapes, and to file an issue or a comment.",
}
#: The request ports the writing commands ask, each its type, answer and help (se_components
#: `declaration`): kern's GitHub component's write verbs, as its shapes name them.
REQUESTS = {
    FILL_PORT: ("template.fill", "template.filled",
                "Makes the filled template of a fill it checked through SE's template component: "
                "the template's name, the fields and the raw input."),
    FILE_PORTS["issue.create"]: ("github.issue-create", "github.written",
                                 "Files the issue a fill checked through kern's GitHub component: "
                                 "the filled template the template component made, never a body."),
    FILE_PORTS["comment.create"]: ("github.issue-comment", "github.written",
                                   "Comments on an issue or a pull request from a fill it checked, "
                                   "through kern's GitHub component: the filled template the "
                                   "template component made, never a body."),
}


def kern_problems(template) -> list[str]:
    """Why kern's GitHub component cannot file `template`'s document: it files a whole issue or
    comment, which an adapter, a file's, a message or a scoped template does not make; empty where
    it can."""
    if template.is_adapter or template.writes_file or template.message or template.scope:
        what = ("an adapter" if template.is_adapter else "a file's" if template.writes_file
                else "a message" if template.message else "scoped")
        return [f"{template.name} is {what} template, and kern files a whole issue or comment"]
    return []


def make_parser() -> argparse.ArgumentParser:
    top = se_script.parser(prog="se_templates.py", description=__doc__.splitlines()[0])
    commands = top.add_subparsers(dest="command", required=True)
    tree = {"action": "store_true", "help": "read the working tree's templates/ (default: templates/ at "
                                            "origin/<integration branch> where it holds them)"}
    listing = commands.add_parser("list", help="name every template with its actions")
    listing.add_argument("--tree", **tree)
    drafting = commands.add_parser(
        "draft", help="print a template's fields, their instructions, their shape and its schema",
        description="Print the JSON templates.py draft --json prints; --markdown the empty template.")
    drafting.add_argument("template", help="the template, as list names it")
    drafting.add_argument("--markdown", action="store_true", help="print the Markdown draft")
    drafting.add_argument("--worktree", type=Path, default=Path("."),
                          help="the project whose guidance is read (default: .)")
    drafting.add_argument("--tree", **tree)
    checking = commands.add_parser(
        "check", help="check a text against a template as SE's filing commands would",
        description="Check a body or a fields object as a filing command would file it: the "
                    "template's check, the private terms, the name rule and SE's commands. It exits "
                    "0; its first line is passes or refused: <n> findings.")
    checking.add_argument("template", nargs="?", help="the template; without it, --action selects one")
    given = checking.add_mutually_exclusive_group(required=True)
    given.add_argument("--body-file", type=Path, help="the body as a file")
    given.add_argument("--fields", type=Path, help="the field values as a JSON file")
    given.add_argument("--body", help="the body as text")
    given.add_argument("--fields-json", help="the field values as JSON text, as --fields holds")
    checking.add_argument("--title", help="the title it would be filed with")
    checking.add_argument("--render", action="store_true",
                          help="where it passes, the Markdown to file after the first line")
    checking.add_argument("--action", choices=sibling("templates").ACTIONS, metavar="ACTION",
                          help="select the template as a write of this action would: one of "
                               + ", ".join(sibling("templates").ACTIONS))
    checking.add_argument("--repo", help="with --action: the repository written to")
    checking.add_argument("--labels", help="with --action: the labels, comma-separated")
    checking.add_argument("--base", help="with --action: a pull request's base branch")
    checking.add_argument("--worktree", type=Path, default=Path("."),
                          help="the project whose private terms are checked (default: .)")
    checking.add_argument("--tree", **tree)
    filling = commands.add_parser(
        "fill", help="fill a template from the raw input: the instructions, or the checked document",
        description="templates.py fill with the checks check adds: without fields, the template's "
                    "instructions, guidance and empty draft as JSON; with fields and the raw input, "
                    "passes and the document, or refused: <n> findings, exit 0. With --repo it "
                    "files the document through kern's GitHub component instead of printing it.")
    filling.add_argument("template", help="the template, as list names it")
    filling.add_argument("--prompt", help="what the agent was asked to write")
    raws = filling.add_mutually_exclusive_group()
    raws.add_argument("--input", type=Path, help="the raw input the fields come from, as a file")
    raws.add_argument("--input-text", help="the raw input as text")
    values = filling.add_mutually_exclusive_group()
    values.add_argument("--fields", type=Path, help="the field values as a JSON file")
    values.add_argument("--fields-json", help="the field values as JSON text, as --fields holds")
    values.add_argument("--body-file", type=Path, help="the whole document as a file, in place of the "
                        "fields: corrected, then read into them")
    filling.add_argument("--title", help="the title it would be filed with")
    filling.add_argument("--repo", metavar="OWNER/REPO",
                         help="file the document there through kern's GitHub component: an issue, "
                              "or with --number a comment")
    filling.add_argument("--number", type=int,
                         help="with --repo: comment on this issue or pull request")
    filling.add_argument("--label", action="append", default=[],
                         help="with --repo: a label the filed issue carries; repeatable")
    filling.add_argument("--worktree", type=Path, default=Path("."),
                         help="the project whose private terms and guidance are read (default: .)")
    filling.add_argument("--templates", type=Path,
                         help="read the templates from this folder instead of SE's templates/")
    filling.add_argument("--tree", **tree)
    for command in (drafting, filling):
        command.add_argument("--session", help="the session whose record names the guidance notes "
                                               "already printed to it (default: none, every note "
                                               "printed)")
        command.add_argument("--page", type=int, default=1,
                             help="without --session: the page of a longer answer (default: 1)")
    gating = commands.add_parser(
        "gate",
        help="SE's hook: judge one GitHub write's body, or a claimed file's write, against its template",
        description="Read a PreToolUse payload on stdin and answer a deny, the findings, or "
                    "nothing (the module docstring: The gate). It exits 0.")
    gating.add_argument("--gate", choices=sibling("templates").GATE_VALUES,
                        help="for tests only: the switch for this run, whatever se.toml says")
    gating.add_argument("--templates", type=Path,
                        help="for tests only: read the templates that claim files from this folder")
    gating.add_argument("--root", type=Path,
                        help="for tests only: the project root of a file tool's path")
    gating.add_argument("--runtime", type=Path, metavar="ROOT",
                        help="SE's start: write ROOT/.se/.runtime/templates-files, the line claimed and "
                             "each owned glob, where a template claims a path, remove it otherwise; "
                             "reads no payload")
    files = commands.add_parser(
        "check-files", help="check the files a template claims, given or changed since a ref",
        description="Check each claimed file as templates.py check --path does: the PATHs given, or "
                    "with --changed every claimed file changed since REF's merge base, committed "
                    "or not. It exits 1 where one refuses.")
    files.add_argument("paths", nargs="*", type=Path, metavar="PATH", help="a file to check")
    files.add_argument("--changed", metavar="REF",
                       help="check every claimed file changed since REF's merge base with HEAD, "
                            "untracked ones too")
    files.add_argument("--root", type=Path, help="the project root of the templates' paths (default: "
                                                 "the git checkout holding the working directory)")
    files.add_argument("--templates", type=Path, help="read the templates from this folder instead")
    backstop = commands.add_parser(
        "backstop", help="plan the label or failure a GitHub event's off-template text gets",
        description="Read one GitHub issues or issue_comment event and print the JSON plan "
                    "templates.yml applies (the module docstring: The backstop). It never calls "
                    "GitHub and exits 0.")
    backstop.add_argument("--event-name", required=True, help="the event's name, as "
                                                              "$GITHUB_EVENT_NAME holds it")
    backstop.add_argument("--event", type=Path, required=True,
                          help="the event as a JSON file, as $GITHUB_EVENT_PATH names it")
    backstop.add_argument("--backstop", choices=BACKSTOP_VALUES,
                          help="for tests only: the switch for this run, whatever se.toml says")
    backstop.add_argument("--worktree", type=Path, default=Path("."),
                          help="the checkout whose se.toml and private terms are read "
                               "(default: .)")
    for command in (listing, drafting, checking, filling, gating, files, backstop):
        command.set_defaults(run={"list": run_list, "draft": run_draft, "check": run_check,
                                  "fill": run_fill,
                                  "gate": run_gate, "check-files": run_check_files,
                                  "backstop": run_backstop}[command.prog.split()[-1]])
    return top


class Usage(Exception):
    """A usage error: its message is the answer, exit code 2."""


def loaded(options: argparse.Namespace) -> dict:
    templates = sibling("templates")
    try:
        return templates.load(templates.ROOT, tree=options.tree,
                              folder=getattr(options, "templates", None))
    except templates.TemplateError as error:
        raise Usage(str(error)) from error


def named(templates_by_name: dict, name: str, command: str):
    """The template `name`, or a Usage error answering with the list of templates."""
    if name not in templates_by_name:
        raise Usage("\n".join([f"{command}: no template {name!r}; the templates are:",
                               *sibling("templates").list_templates(templates_by_name)]))
    return templates_by_name[name]


def run_list(options: argparse.Namespace) -> int:
    print("\n".join(sibling("templates").list_templates(loaded(options))))
    return 0


def guided(template, options: argparse.Namespace, text: str) -> str:
    """The answer that hands the agent `template` as `text`: the template's guidance first, once
    per session and in pages, the template under TEMPLATE_HEADING on the last page
    (docs/guidance.md "Delivery", se_guidance.py `delivered`)."""
    guidance = sibling("se_guidance")
    root = options.worktree.resolve()
    try:
        chosen = guidance.Template(template.name, frozenset(template.tags), template.path)
        notes = guidance.for_template(guidance.load(root).notes, chosen)
        return guidance.delivered(root, notes, f"Guidance for the template {template.name}",
                                  session=options.session, page=options.page,
                                  tail=f"\n{TEMPLATE_HEADING.format(name=template.name)}\n\n{text}")
    except guidance.Usage as error:
        raise Usage(str(error)) from error


def run_draft(options: argparse.Namespace) -> int:
    templates = sibling("templates")
    template = named(loaded(options), options.template, "se_templates.py draft")
    text = (templates.draft(template) if options.markdown
            else json.dumps(templates.draft_fields(template), indent=2) + "\n")
    print(guided(template, options, text), end="")
    return 0


def given_text(options: argparse.Namespace) -> tuple[str | None, dict | None]:
    """The body or the field values `check` was given, by whichever of its four options."""
    templates = sibling("templates")
    try:
        return templates.given_text(options, COMMAND)
    except templates.TemplateError as error:
        raise Usage(str(error)) from error


def filed(template, body: str | None, values: dict | None, title: str | None) -> tuple[str, str | None]:
    """The body and the title as a filing command files them: fields rendered through the template,
    a body parsed and rendered again as with `[templates] enforce = "refuse"`."""
    templates = sibling("templates")
    if values is None:
        return templates.filled(template, body=body, enforce=templates.REFUSE), title
    values = templates.answer(template, values)
    title_field = next((item.name for item in template.fields if item.source == "title"), None)
    if title_field:
        if title is not None:
            values[title_field] = title
        elif isinstance(values.get(title_field), str):
            title = values[title_field]
    return templates.render(template, values), title


def chosen(templates_by_name: dict, options: argparse.Namespace, body: str):
    """The template `check` checks against (None: free) and the refused markers selection met."""
    templates = sibling("templates")
    if options.template is None and options.action is None:
        raise Usage(f"{COMMAND}: name a template, or give --action to select one as a write would")
    if options.template is not None and options.action is not None:
        raise Usage(f"{COMMAND}: give a template or --action, not both")
    if options.action is None and any(value is not None for value in
                                      (options.repo, options.labels, options.base)):
        raise Usage(f"{COMMAND}: --repo, --labels and --base select a template; give them with "
                    "--action")
    if options.template is not None:
        return named(templates_by_name, options.template, COMMAND), ()
    work_tickets = sibling("work_tickets")
    labels = [label.strip() for label in (options.labels or "").split(",") if label.strip()]
    try:
        where: dict[str, object] = {"labels": labels, "base": options.base,
                                    "integration": work_tickets.integration_branch(templates.ROOT)}
        if options.repo is not None:
            where.update(repo=options.repo, home=templates.home_repositories(templates.ROOT))
        selection = templates.select(templates_by_name, options.action, body, options.title, **where)
    except (templates.TemplateError, work_tickets.QueueError) as error:
        raise Usage(str(error)) from error
    return selection.template, selection.findings


def repository(root: Path, given: str | None) -> str:
    """The repository the text would be filed in: `--repo`, else the project's tracker or origin;
    empty where it has neither, so a bare `scripts/…` path counts as no script of SE's."""
    work_tickets = sibling("work_tickets")
    try:
        return work_tickets.resolve_repo(root, given)
    except work_tickets.QueueError:
        return ""


def findings(template, root: Path, repo: str, title: str | None, body: str) -> list:
    """Every finding a filing command would refuse or warn of for `title` and `body`."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    try:
        _, found = work_tickets.template_findings(root, repo, template, title or "", body)
    except work_tickets.QueueError as error:
        raise Usage(str(error)) from error
    title_field = next((item for item in template.fields if item.source == "title"), None)
    if title is None:  # no title given: the body alone is checked
        found = [item for item in found if title_field is None or item.field != title_field.name]
    elif title_field is not None and title_field.shape == NAME_SHAPE:
        refusal = work_tickets.name_refusal(title)
        if refusal:
            found = [item for item in found if not (item.field == title_field.name
                                                    and item.fix == refusal)]
            found.insert(0, templates.Finding(title_field.name, NAME_RULE, templates.REFUSE, refusal))
    if set(template.actions) & set(templates.ISSUE_ACTIONS) and not any(
            item.rule == DANGLING_RULE for item in found):
        try:
            work_tickets.refuse_dangling(repo, COMMAND, body)
        except work_tickets.QueueError as error:
            found += [templates.Finding("body", DANGLING_RULE, templates.REFUSE,
                                    f"{line.strip()}: correct it, or say in Requirements that "
                                    "this issue adds it")
                      for line in str(error).splitlines()[1:] if line.strip()]
    return sorted(found, key=lambda item: item.severity != templates.REFUSE)


def refusal(template, found: list, command: str = COMMAND) -> list[str]:
    """`templates.report`'s refusal, its last line naming this script's draft (for `fill`, its fill
    without fields, which gives the draft with the instructions)."""
    templates = sibling("templates")
    if template is None:
        return [f"  {item.field}: {item.fix}" for item in found if item.severity == templates.REFUSE]
    lines = templates.report(command, template, found, refused=True).splitlines()
    word = "fill" if command == FILL_COMMAND else "draft"
    lines[-1] = f"The empty template: {se_script.command_line(HERE / 'se_templates.py', word, template.name)}"
    return lines


def run_check(options: argparse.Namespace) -> int:
    templates = sibling("templates")
    templates_by_name = loaded(options)
    body, values = given_text(options)
    template, met = chosen(templates_by_name, options, body or "")
    found = list(met)
    title = options.title
    if template is None:
        rendered = body if body is not None else json.dumps(values)
    else:
        try:
            rendered, title = filed(template, body, values, title)
        except templates.TemplateError as error:
            raise Usage(str(error)) from error
        root = options.worktree.resolve()
        found += findings(template, root, repository(root, options.repo), title, rendered)
    refused = sum(item.severity == templates.REFUSE for item in found)
    if refused:
        print("\n".join([f"refused: {refused} findings", *refusal(template, found)]))
        return 0
    warnings = [str(item) for item in found]
    if len(warnings) > templates.REFUSAL_LINES:
        warnings = warnings[:templates.REFUSAL_LINES - 1] + [
            f"... and {len(warnings) - templates.REFUSAL_LINES + 1} more findings"]
    if template is None:
        warnings.insert(0, f"free: no template applies ({options.action})")
    if options.render:
        if warnings:
            print("\n".join(warnings), file=sys.stderr)
        print(PASSES)
        print(rendered, end="")
        return 0
    print("\n".join([PASSES, *warnings]))
    return 0


def run_fill(options: argparse.Namespace) -> int:
    """`fill`: `templates.instructions` without fields; else `templates.fill`'s document against the
    raw input with `check`'s findings, answered as `check --render` answers, or with `--repo`
    filed through kern (`filing`, `file_document`)."""
    templates = sibling("templates")
    template = named(loaded(options), options.template, FILL_COMMAND)
    root = options.worktree.resolve()
    action = filing(template, options)
    if options.fields is None and options.fields_json is None and options.body_file is None:
        answer = templates.instructions(template, options.prompt or "", root)
        answer["guidance"] = [{key: note[key] for key in ("name", "path")}
                              for note in answer["guidance"]]
        print(guided(template, options, json.dumps(answer, indent=2) + "\n"), end="")
        return 0
    try:
        if options.input is not None:
            try:
                raw = options.input.read_text(encoding="utf-8")
            except OSError as error:
                raise Usage(f"{FILL_COMMAND}: cannot read --input {options.input} ({error})") from error
        elif options.input_text is not None:
            raw = options.input_text
        else:
            raise Usage(f"{FILL_COMMAND}: give the raw input the fields come from: --input FILE or "
                        "--input-text TEXT")
        body = None
        if options.body_file is not None:
            try:
                body = options.body_file.read_text(encoding="utf-8")
            except OSError as error:
                raise Usage(f"{FILL_COMMAND}: cannot read --body-file {options.body_file} ({error})") from error
        values = ({} if body is not None else
                  templates.fields_data(options.fields_json, "--fields-json", FILL_COMMAND)
                  if options.fields is None else templates.fields_file(options.fields, FILL_COMMAND))
        rendered, own, corrections = templates.fill(template, values, raw, title=options.title, body=body)
        if body is not None:
            values = dict(templates.parse(template, rendered).read)
    except templates.TemplateError as error:
        raise Usage(str(error)) from error
    _, title = filed(template, None, values, options.title)
    found = findings(template, root, repository(root, options.repo), title, rendered)
    found += [item for item in own if item.rule == templates.QUOTE_RULE and item not in found]
    found.sort(key=lambda item: item.severity != templates.REFUSE)
    refused = sum(item.severity == templates.REFUSE for item in found)
    if refused:
        print("\n".join([f"refused: {refused} findings", *refusal(template, found, FILL_COMMAND),
                         *map(str, corrections)]))
        return 0
    if found or corrections:
        print("\n".join([*(str(item) for item in found[:templates.REFUSAL_LINES]),
                         *map(str, corrections)]), file=sys.stderr)
    if action is not None:
        return file_document(template, action, values, raw, title, options, root, body)
    print(PASSES)
    print(rendered, end="")
    return 0


def filing(template, options: argparse.Namespace) -> str | None:
    """The action a fill with `--repo` files, `issue.create`, or `comment.create` with `--number`;
    None without `--repo`. A Usage error where the options do not go together, or where the
    template serves no such action or kern cannot file it (`kern_problems`)."""
    templates = sibling("templates")
    if options.repo is None:
        if options.number is not None or options.label:
            raise Usage(f"{FILL_COMMAND}: --number and --label file the document: give --repo "
                        "OWNER/REPO with them")
        return None
    owner, _, name = options.repo.partition("/")
    if not owner or not name or "/" in name:
        raise Usage(f"{FILL_COMMAND}: --repo is OWNER/REPO, not {options.repo!r}")
    if options.number is not None and options.label:
        raise Usage(f"{FILL_COMMAND}: a comment carries no label: give --label without --number")
    action, other = (("comment.create", "issue.create") if options.number is not None
                     else ("issue.create", "comment.create"))
    if action not in template.actions:
        remedy = ("leave out --number to file an issue" if action == "comment.create"
                  else "give --number N to comment on N")
        raise Usage(f"{FILL_COMMAND}: {template.name} serves {', '.join(template.actions) or 'no action'}, "
                    f"not {action}" + (f": {remedy}" if other in template.actions else ""))
    problems = kern_problems(template)
    if problems:
        raise Usage(f"{FILL_COMMAND}: kern cannot file {template.name}: " + "; ".join(problems))
    return action


def file_document(template, action: str, values: dict, raw: str, title: str | None,
                  options: argparse.Namespace, root: Path, body: str | None = None) -> int:
    """File the checked fill through kern (docs/templates.md "Fill"): ask the request port
    FILL_PORT, SE's template component's verb `fill`, for the filled template of `values` (or of the
    whole document `body`, which the verb corrects and reads into them), `raw` and `title`, then the
    request port of `action` (FILE_PORTS) with it, never a body, and answer
    `passes` and the link. A refusal of either files nothing and is answered like a finding. Run
    directly, with no kern to ask (`se_components.requests`), it files nothing and names where it
    runs."""
    components = sibling("se_components")
    ask = components.requests()
    if ask is None:
        raise Usage(f"{FILL_COMMAND}: nothing was filed: a fill files through kern's GitHub component, "
                    f"and no kern runs this call; run it where kern serves {root} (SE's start, "
                    "scripts/bootstrap.sh, starts kern), or through the door's tool templates_write")
    fill: dict[str, object] = ({"template": template.name, "body": body, "raw": raw} if body is not None
                               else {"template": template.name, "fields": values, "raw": raw})
    if title is not None:
        fill["title"] = title
    owner, _, name = options.repo.partition("/")
    request: dict[str, object] = {"owner": owner, "repo": name}
    if action == "comment.create":
        request["number"] = options.number
    elif options.label:
        request["labels"] = list(options.label)
    port = FILL_PORT
    try:
        request["filled"] = ask(FILL_PORT, fill)
        port = FILE_PORTS[action]
        written = ask(port, request)
    except RuntimeError as error:
        print("\n".join(["refused: 1 findings", f"  kern: {error}", f"{port}: nothing was filed"]))
        return 0
    written = written if isinstance(written, dict) else {}
    what = "commented on" if action == "comment.create" else "filed"
    print(PASSES)
    print(f"{what} {written.get('repo', options.repo)}#{written.get('number', options.number)}: "
          f"{written.get('url', '')}")
    return 0


class Write:
    """One guarded GitHub write as the gate reads it from a payload."""

    def __init__(self, payload: dict) -> None:
        self.cwd = str(payload.get("cwd") or "")
        self.session = str(payload.get("session_id") or payload.get("sessionId") or "")
        name = self.name = str(payload.get("tool_name") or payload.get("toolName") or "")
        server = payload.get("mcp_server")
        self.tool, part = tool_parts(name)
        if isinstance(server, dict) and server.get("name"):
            part = str(server["name"])
        self.server = part
        github = GATE_SERVER in part.casefold()
        self.guarded = self.tool in GATE_TOOLS and github
        self.files = name in FILE_TOOLS or (self.tool in GITHUB_FILE_TOOLS and github)
        self.spawns = self.tool in SESSION_TOOLS
        given = payload.get("tool_input")
        if given is None and "toolArgs" in payload:
            given = payload["toolArgs"]
            given = json.loads(given) if isinstance(given, str) else given
        self.input = given if isinstance(given, dict) else {}
        action, body, title, labels, base = GATE_TOOLS.get(self.tool, ("", None, None, None, None))
        if self.tool == "issue_write" and str(self.input.get("method") or "") == "create":
            action = "issue.create"
        self.action = action
        self.body = self.text(body)
        self.title = self.text(title)
        self.labels = self.listed(labels)
        self.base = self.text(base)
        self.repo = "/".join(str(self.input.get(key) or "").strip() for key in ("owner", "repo"))
        self.number = self.whole("pullNumber" if action == MERGE else "issue_number")
        self.comment = self.whole("comment_id") if action == "comment.edit" else None
        self.add_labels: list[str] = []
        self.remove_labels: list[str] = []

    def whole(self, key: str) -> int | None:
        value = self.input.get(key)
        return value if isinstance(value, int) and not isinstance(value, bool) else None

    def text(self, key: str | None) -> str | None:
        value = self.input.get(key) if key else None
        return value if isinstance(value, str) else None

    def listed(self, key: str | None) -> list[str] | None:
        value = self.input.get(key) if key else None
        return [str(item) for item in value] if isinstance(value, list) else None


def tool_parts(name: str) -> tuple[str, str]:
    """A tool's name as (tool, server part): `mcp__<server>__<tool>`, `<server>/<tool>` or
    `<server>-<tool>`; ("", "") for any other name."""
    if name.startswith("mcp__") and "__" in name[5:]:
        server, tool = name[5:].rsplit("__", 1)
        return tool, server
    for separator in ("/", "-"):
        if separator in name:
            server, tool = name.rsplit(separator, 1)
            return tool, server
    return "", ""


def checkout(cwd: str) -> Path | None:
    """The git checkout holding `cwd`, None outside any."""
    if not cwd:
        return None
    here = Path(cwd)
    for folder in (here, *here.parents):
        if (folder / ".git").exists():
            return folder
    return None


class Judged(Exception):
    """An error after the gate knows that the target is at home and a template applies."""

    def __init__(self, error: BaseException, write: Write) -> None:
        super().__init__(str(error))
        self.error = error
        self.write = write


def log_line(where: Path | None, error: BaseException | str) -> None:
    """One line in GATE_LOG of `where` (else of LOG_HOME): the error, never the body."""
    folder = where or LOG_HOME
    if isinstance(error, BaseException):
        first = (str(error).splitlines() or [""])[0][:200]
        error = f"{type(error).__name__}: {first}"
    stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    try:
        path = folder / GATE_LOG
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("a", encoding="utf-8") as log:
            log.write(f"{stamp} passed unjudged: {error}\n")
    except OSError:
        pass


def deny(reason: str) -> str:
    return json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse",
                                              "permissionDecision": "deny",
                                              "permissionDecisionReason": reason}})


def context(text: str) -> str:
    return json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse",
                                              "additionalContext": text}})


def deciding(write: Write, project: Path | None) -> Path | None:
    """The checkout whose se.toml decides for `write`: the project's where its home holds the
    target, else SE's own where its home does; None: the write is free."""
    templates = sibling("templates")
    roots = [project] if project is not None and (project / "se.toml").is_file() else []
    for root in (*roots, HERE.parent):
        if templates._at_home(write.repo, templates.home_repositories(root)):
            return root
    return None


def gate_template(catalog: dict, write: Write, root: Path):
    """The template that shapes `write` (None: free), and the refused markers selection met."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    body = write.body or ""
    integration = work_tickets.integration_branch(root)
    if write.labels is None or write.base is None:
        have = {label.casefold() for label in write.labels or ()}
        for name in dict.fromkeys(templates.TEMPLATE_MARKER_PATTERN.findall(body)):
            template = catalog.get(name)
            if template is None or write.action not in template.actions:
                continue
            if write.labels is not None and not all(label.casefold() in have
                                                    for label in template.labels):
                continue
            if write.base is not None and template.base and write.base != integration:
                continue
            return template, ()
    selection = templates.select(catalog, write.action, body, write.title, labels=write.labels or (),
                             base=write.base, integration=integration)
    return selection.template, selection.findings


def current_document(write, root: Path) -> dict | None:
    """The issue or comment `write` edits as it stands on GitHub (Which template, in the module
    docstring): `body`, and for an issue `title` and `labels`. kern's snapshot of the issue where a
    fresh one stands (`se_relay`, younger than its MAX_AGE_SECONDS), else one REST read through
    gh (`work_tickets.issue_api`); None where the write names no number or neither answers, the
    reason one line in GATE_LOG."""
    work_tickets = sibling("work_tickets")
    comment = getattr(write, "comment", None)
    if write.action == "issue.edit" and write.number is not None:
        found = snapshot_issue(write, root)
        path = f"issues/{write.number}"
    elif write.action == "comment.edit" and comment is not None:
        found, path = None, f"issues/comments/{comment}"
    else:
        return None
    try:
        found = found or work_tickets.issue_api(root, write.repo, path)
    except Exception as error:  # GitHub cannot be read: no document, and the log says why
        log_line(root, f"{write.action} in {write.repo}: the document it edits cannot be read "
                       f"({type(error).__name__}: {(str(error).splitlines() or [''])[0][:160]})")
        return None
    if not isinstance(found, dict) or not isinstance(found.get("body") or "", str):
        return None
    document: dict = {"body": str(found.get("body") or "")}
    if write.action == "issue.edit":
        document["title"] = str(found.get("title") or "")
        document["labels"] = [str(label.get("name") if isinstance(label, dict) else label)
                              for label in found.get("labels") or ()]
    return document


def merging(write, root: Path, project: Path | None) -> bool:
    """Fill a merge call (Merges, in the module docstring) with what GitHub merges by: the pull
    request as it stands (`pull_document`) gives its base, and where the call carries no message
    its description, and no title its title with ` (#<n>)`; where it cannot be read, the base is the
    integration branch and the call is judged as it is. True where the message is the description."""
    pull = pull_document(write, project or root)
    base = pull.get("base") if pull is not None else None
    write.base = (str(base.get("ref") or "") if isinstance(base, dict) else "") \
        or sibling("work_tickets").integration_branch(root)
    if getattr(write, "unread", None):
        return False
    if pull is None:  # judged as it is: a call without a message states nothing
        write.body = write.body if write.body is not None else ""
        return False
    if write.title is None and pull.get("title"):
        write.title = f"{pull['title']} (#{write.number})"
    if write.body is None:
        write.body = str(pull.get("body") or "")
        return True
    return False


def pull_document(write, root: Path) -> dict | None:
    """The pull request a merge call merges as it stands on GitHub: kern's snapshot where a fresh
    one stands, else one REST read through gh (`work_tickets.issue_api`, `pulls/<n>`); None where
    the call names no number or neither answers, the reason one line in GATE_LOG."""
    if write.number is None:
        log_line(root, f"{write.action} in {write.repo}: the call names no pull request number, so "
                       "its pull request is not read")
        return None
    found = snapshot_issue(write, root, "pulls")
    try:
        found = found or sibling("work_tickets").issue_api(root, write.repo, f"pulls/{write.number}")
    except Exception as error:  # GitHub cannot be read: no pull request, and the log says why
        log_line(root, f"{write.action} in {write.repo}: the pull request it merges cannot be read "
                       f"({type(error).__name__}: {(str(error).splitlines() or [''])[0][:160]})")
        return None
    return found if isinstance(found, dict) else None


def snapshot_issue(write, root: Path, kind: str = "issues") -> dict | None:
    """The issue `write` edits (`kind` "pulls": the pull request it merges) as kern's snapshot
    holds it, where one younger than se_relay's MAX_AGE_SECONDS stands; None otherwise, also where
    no kern serves `root`."""
    try:
        relay = sibling("se_relay")
        door = relay.relay(root)
        owner, _, name = write.repo.partition("/")
        found = door.snapshot(kind, owner, name, write.number) if door is not None else None
        if found is None:
            return None
        read = relay.parse_time(found.get("read"))
        age = (door.now() - read).total_seconds() if read else None
        return found["data"] if age is not None and age <= relay.MAX_AGE_SECONDS else None
    except Exception:  # no snapshot: the REST read answers
        return None


def edited(catalog: dict, write, root: Path, project: Path | None):
    """An edit's template, its findings so far and, where the document names no template, the
    refusal that says so (Which template, in the module docstring). `write` becomes the document
    the edit leaves behind: the current one (`current_document`) with the call's body, title and
    labels in place, gh's `--add-label` and `--remove-label` applied."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    current = current_document(write, project or root)
    given = write.body
    named = templates.named_template(catalog, write.action, given) if given is not None else None
    before = templates.named_template(catalog, write.action, current["body"]) if current else None
    if current is not None:
        if write.body is None and not getattr(write, "unread", None):
            write.body = current["body"]
        if write.action == "issue.edit":
            write.title = write.title if write.title is not None else current["title"]
            labels = write.labels if write.labels is not None else current["labels"]
            removed = {label.casefold() for label in write.remove_labels}
            write.labels = [*(label for label in labels if label.casefold() not in removed),
                            *(label for label in write.add_labels
                              if label.casefold() not in {item.casefold() for item in labels})]
    template = named or before
    if template is None:
        if current is None:  # nothing names a template, and the document cannot be read
            return None, [], ""
        guess = templates.select(catalog, write.action, write.body or "", write.title,
                                 labels=write.labels or (),
                                 integration=work_tickets.integration_branch(root)).template
        return None, [], "" if guess is None else unmarked_refusal(write, guess, project or root)
    found = []
    if before is not None and given is not None and named is None:
        found.append(templates.Finding("body", "template", templates.REFUSE,
                                       f"the edit drops the line that names its template ({before.name}); "
                                       f"keep `{templates.marker_of(before, current['body'])}`"))
    have = {label.casefold() for label in write.labels or ()}
    if write.labels is not None and not all(label.casefold() in have for label in template.labels):
        found.append(templates.Finding("labels", "template", templates.REFUSE,
                                       templates._why_not(template, write.action)
                                       + ", and the edit leaves it without them: keep them"))
    return template, found, ""


def unmarked_refusal(write, guess, root: Path) -> str:
    """The refusal of an edit whose document names no template (Which template, in the module
    docstring): it names the stamp, with `guess` the template a new document would get, and the fill."""
    target = (f"#{write.number}" if write.action == "issue.edit"
              else f"comment {getattr(write, 'comment', '')}")
    stamp = (se_script.command_line(HERE / 'work_tickets.py', "stamp", write.number, "--worktree", root,
                                    "--repo", write.repo, "--template", guess.name)
             if write.action == "issue.edit" else "")
    lines = [f"{write.action} in {write.repo}: {target} names no template: its body carries no "
             "`<!-- se:template <repository>/<name> <version> <digest> -->` line, so SE does not know "
             "which template it derives from and judges the edit against none."]
    if stamp:
        lines.append(f"Stamp it with its template once it passes that template's check: {stamp} "
                     f"(the {guess.name} template is what a new document like it would take; name "
                     "another with --template), then send the edit again.")
    lines.append(f"Or {instead(write)}, through the fill, which writes the marker.")
    return "\n".join(lines)


def instead(write) -> str:
    if getattr(write, "files", False):
        return f"write it with {se_script.command_line(HERE / 'templates.py', 'fill <template> --path <file>')}"
    if write.action in sibling("templates").ISSUE_ACTIONS:
        return (f"file it with {se_script.command_line(HERE / 'work_tickets.py', 'file')} (backlog file "
                "for a ticket)")
    return "check it with the se server's templates tool (se_templates.py check) and send it again"


def judge(text: str, switch: str | None, seen: dict,
          given: argparse.Namespace | None = None) -> str:
    """The gate's answer for the payload `text`: a JSON object, or "" (it passes); `seen` gets
    the project, where the log goes. A shell call is judged write by write, its first deny the
    answer. `given` holds the test-only `--templates` and `--root`."""
    project: Path | None = None
    try:
        payload = json.loads(text)
        if not isinstance(payload, dict):
            raise ValueError("the payload is no JSON object")
        write = Write(payload)
        project = seen["project"] = checkout(write.cwd)
        if refused := sibling("version_control").refusal(write):  # the command layer comes first
            return deny(refused)
        if write.spawns:
            return judge_session(write)
        calls = [] if write.files else [write] if write.guarded else shell_writes(write, project)
    except Exception as error:  # it cannot judge: the write passes, and the log says why
        log_line(project, error)
        return ""
    if write.files:
        return judge_files(write, project, given)
    answers = [answer for answer in (judge_one(call, project, switch) for call in calls) if answer]
    return next((answer for answer in answers if '"deny"' in answer), answers[0] if answers else "")


def repository_named(value: str) -> str:
    """`<owner>/<repository>` of a repository's URL or name, lowercased, its `.git` dropped."""
    parts = [part for part in value.strip().rstrip("/").removesuffix(".git").replace(":", "/").split("/")
             if part]
    return "/".join(parts[-2:]).casefold()


def judge_session(write: Write) -> str:
    """The session gate's answer for a create_session call (the module docstring: The session
    gate): a deny, or "" where it passes."""
    prompt = write.input.get("prompt")
    if not isinstance(prompt, str) or not prompt.strip():
        return ""
    engine, interfaces = sibling("templates"), sibling("interfaces")
    prompts = [template for template in engine.load(HERE.parent, tree=True).values()
               if engine.SESSION_ACTION in template.actions]
    first = prompt.strip().split("\n", 1)[0].strip()
    template = next((item for item in prompts
                     if item.marker_pattern and re.fullmatch(item.marker_pattern, first)), None)
    fill = PROMPT_FILL.format(se=HERE.parent.as_posix(), template=template.name if template else "<role>-prompt")
    if template is None:
        return deny("SE's sessions start with a filled session-prompt template, and this prompt is none of "
                    f"{', '.join(sorted(item.name for item in prompts))}: write it with {fill} and start "
                    f"the session with the text it prints; or set {GATE_SWITCH}=off to start it ungated "
                    "on this machine")
    fields = interfaces.read(template.name, prompt.strip())
    if fields is None:
        return deny(f"this prompt starts as the {template.name} template but is not it as a whole (a line "
                    f"is missing, out of order or extra): write it with {fill}, its lines as it prints "
                    "them, notes as its `notes` rows")
    source = write.input.get("source_url")
    if not isinstance(source, str) or not source.strip():
        return deny(f"the session would start without its repository: the prompt names "
                    f"{fields['repository']}, and the call carries no source_url; give source_url "
                    "that repository's URL")
    if repository_named(source) != repository_named(str(fields["repository"])):
        return deny(f"the prompt names the repository {fields['repository']}, and source_url "
                    f"{source} another: start the session with the repository its prompt names")
    return ""


def judge_one(write, project: Path | None, switch: str | None) -> str:
    """The answer for one write, a GitHub tool's or one gh command's of a shell call."""
    templates = sibling("templates")
    unread = getattr(write, "unread", None)
    edit = write.action in DOCUMENT_EDITS
    merge = write.action == MERGE
    changes = (write.body, write.title, write.labels) if edit else (write.body,)
    try:
        if (all(value is None for value in changes) and unread is None and not merge
                and not (edit and (write.add_labels or write.remove_labels))) \
                or write.repo.startswith("/") or write.repo.endswith("/"):
            return ""
        if switch is None and os.environ.get(GATE_SWITCH, "").strip().casefold() == templates.OFF:
            return ""
        root = deciding(write, project)
        if root is None:
            return ""
        gate = templates.enforcement(root)
        switch = switch or gate.gate
        if switch == templates.OFF:
            return ""
        if getattr(write, "default_base", False):  # gh's default base, taken as the integration
            write.base = sibling("work_tickets").integration_branch(root)
        catalog = templates.load(templates.ROOT)
        described = merging(write, root, project) if merge else False
        template, met, unmarked = (edited(catalog, write, root, project) if edit
                                   else (*gate_template(catalog, write, root), ""))
        if described:  # the description GitHub takes: its own template's marker is no finding
            met = ()
        if unmarked:
            return context(unmarked) if switch == templates.WARN else deny(unmarked)
        if template is None:
            if unread:
                log_line(project, f"{write.said} in {write.repo}: SE cannot read its body "
                                  f"({unread}), and no template applies to an empty one")
            return private_answer(write, project or root, sibling("public_check_door").private_findings(
                write.title or "", write.body or "", project or root), switch)
    except Exception as error:  # it cannot judge: the write passes, and the log says why
        log_line(project, error)
        return ""
    if unread:
        said = UNREAD.format(said=write.said, why=unread, template=template.name, remedy=write.remedy)
        return context(said) if switch == templates.WARN else deny(said)
    try:
        return judged(write, template, list(met), project or root, gate, switch)
    except Exception as error:
        raise Judged(error, write) from error


def judged(write: Write, template, found: list, root: Path, gate, switch: str) -> str:
    """The answer for `write` once `template` applies: its findings judged by `switch`."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    rendered, title = filed(template, write.body, None, write.title)
    found += findings(template, root, write.repo, title, rendered)
    terms = [item for item in found if item.rule == templates.PRIVATE_RULE]
    found = [item for item in found if item.rule != templates.PRIVATE_RULE]
    said = private_answer(write, root, [{"field": item.field, "fix": item.fix} for item in terms], switch,
                          template.name)
    if not found or '"deny"' in said:
        return said
    return noted(template_answer(write, template, found, root, gate, switch), said)


def noted(answer: str, said: str) -> str:
    """`answer` with the private check's warning `said` after it, a context of its own where the
    answer is none."""
    if not said:
        return answer
    note = json.loads(said)["hookSpecificOutput"]["additionalContext"]
    if not answer:
        return said
    data = json.loads(answer)
    output = data["hookSpecificOutput"]
    key = "permissionDecisionReason" if "permissionDecisionReason" in output else "additionalContext"
    output[key] = f"{output[key]}\n{note}"
    return json.dumps(data)


def template_answer(write: Write, template, found: list, root: Path, gate, switch: str) -> str:
    """The answer for `write`'s template findings `found`, none of them a private term."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    command = f"{write.action} in {write.repo} ({visibility(write.repo, root)})"
    if switch == templates.WARN:
        return context(templates.report(command, template, found, refused=False, gate=True).replace(
            "([templates] enforce = warn); filed anyway", "([templates] gate = warn); sent anyway"))
    if not any(item.severity == templates.REFUSE for item in found):
        return ""
    environ = {"SE_SESSION": write.session} if write.session else None
    key = templates.target(template.name, write.repo, write.action, number=write.number,
                       title=write.title or "")
    issue = write.action in templates.ISSUE_ACTIONS
    labels = {label.casefold() for label in write.labels or ()}
    held = issue and work_tickets.OFF_TEMPLATE_LABEL in labels and "ready" not in labels
    if held and templates.refusals(key, environ) >= gate.refusals:
        return ""
    count = templates.count_refusal(key, environ)
    offer = work_tickets.OFF_TEMPLATE_LABEL if issue and count >= gate.refusals else ""
    return deny(templates.report(command, template, found, refused=True, hold=offer, gate=True))


#: What the gate knows of a repository's visibility, by `<owner>/<repository>`, for this process.
VISIBILITY: dict[str, str] = {}


def visibility(repo: str, root: Path) -> str:
    """`public` or `private`, as GitHub answers for `repo`; `public` where it cannot tell, so a write
    the gate cannot place is held to the stricter rule."""
    if repo not in VISIBILITY:
        work_tickets = sibling("work_tickets")
        try:
            answer = json.loads(work_tickets.run_gh(root, ["api", f"repos/{work_tickets.api_repo(repo)}"]))
            VISIBILITY[repo] = "private" if answer.get("private") is True else "public"
        except Exception:  # it cannot tell: the stricter rule
            VISIBILITY[repo] = "public"
    return VISIBILITY[repo]


def private_answer(write: Write, root: Path, terms: list[dict], switch: str, template: str = "") -> str:
    """The gate's answer on the private terms of a GitHub write (guidance/project/public-safety.md): a
    refusal where a term of the public check's lists stands in a public repository's text, a
    warning where it stands in a private one's, each naming the target repository, whether it is
    public, the field and the list, never the term; a warning where the checkout keeps no local
    list, which the check cannot read then; "" otherwise."""
    door = sibling("public_check_door")
    target = f"{write.action} in {write.repo} ({visibility(write.repo, root)})"
    unlisted = door.local_text(root) is None
    missing = (f"SE's gate cannot check this write ({target}) against the private list: {root} keeps no "
               f"{door.LOCAL_FILE}, so only the public list was read")
    if not terms:
        return context(missing) if unlisted else ""
    named = "; ".join(f"{item['field']}: {item['fix']}" for item in terms)
    of = f" (the {template} template)" if template else ""
    if visibility(write.repo, root) == "public" and switch != sibling("templates").WARN:
        return deny(f"SE's gate refused this write ({target}){of}: a public repository is publishable at any "
                    f"time, and {named}" + (f". {missing}" if unlisted else ""))
    return context(f"SE's gate let this write ({target}){of} through, as the repository is private: "
                   f"{named}; it is never moved to a public repository as it stands"
                   + (f". {missing}" if unlisted else ""))


def github_files(write: Write) -> list[tuple[str, str]]:
    """The (path, content) pairs a GitHub file tool's call writes, each path relative to the
    target repository's root; those without a string path and content are left out."""
    given = write.input
    listed = given.get("files") if write.tool == "push_files" else [given]
    pairs = []
    for item in listed if isinstance(listed, list) else ():
        if isinstance(item, dict) and isinstance(item.get("path"), str) \
                and isinstance(item.get("content"), str):
            pairs.append((item["path"].strip("/"), item["content"]))
    return pairs


def judge_files(write: Write, project: Path | None, given: argparse.Namespace | None) -> str:
    """The answer for a file tool's call (the module docstring: The file tools)."""
    templates = sibling("templates")
    folder = getattr(given, "templates", None)
    try:
        if os.environ.get(GATE_SWITCH, "").strip().casefold() == templates.OFF:
            return ""
        if write.name in FILE_TOOLS:
            raw = str(write.input.get("file_path") or "")
            if not raw:
                return ""
            path = Path(raw) if Path(raw).is_absolute() else Path(write.cwd) / raw
            root = getattr(given, "root", None) or checkout(str(path.parent))
            if root is None or not path.resolve().is_relative_to(root.resolve()):
                return ""
            paths = [path.resolve().relative_to(root.resolve()).as_posix()]
            what, repo = f"{write.name} of {paths[0]}", str(root)
            results = {paths[0]: left_behind(write, path)}
        else:
            if write.repo.startswith("/") or write.repo.endswith("/"):
                return ""
            root = getattr(given, "root", None) or deciding(write, project)
            if root is None:
                return ""
            results = dict(github_files(write))
            paths = list(results)
            what, repo = f"{write.tool} in {write.repo}", write.repo
        catalog, source = claim_templates(root, folder)
        claims = [(relative, owners) for relative in paths
                  if (owners := [name for name, template in catalog.items()
                                 if template.is_file and template.claims(relative)])]
        if not claims:
            return ""
    except Exception as error:  # it cannot judge: the write passes, and the log says why
        log_line(project, error)
        return ""
    try:
        return judged_write(write, what, repo, root, catalog, claims, results, source)
    except Exception as error:
        raise Judged(error, write) from error


def left_behind(write: Write, path: Path) -> str | None:
    """The file a Write, Edit or MultiEdit of `path` leaves behind (the module docstring: The file
    tools): Write's content; the file with each edit's replacement applied in turn. None where the
    tool itself fails (an old_string the file lacks, no file to edit), so nothing is written."""
    given = write.input
    if write.name == "Write":
        content = given.get("content")
        return content if isinstance(content, str) else None
    try:
        text: str | None = path.read_text(encoding="utf-8")
    except OSError:
        text = None
    edits = given.get("edits") if write.name == "MultiEdit" else [given]
    for edit in edits if isinstance(edits, list) else ():
        old, new = (edit.get("old_string"), edit.get("new_string")) if isinstance(edit, dict) else (None, None)
        if not isinstance(old, str) or not isinstance(new, str):
            return None
        if text is None:
            if old:
                return None
            text = new
        elif not old or old not in text:
            return None
        else:
            text = text.replace(old, new) if edit.get("replace_all") is True else text.replace(old, new, 1)
    return text


def judged_write(write: Write, what: str, repo: str, root: Path, catalog: dict,
                 claims: list[tuple[str, list[str]]], results: dict, source: Path | None) -> str:
    """The answer for a write of the claimed paths `claims` (path, the templates that claim it):
    nothing where each file it leaves behind (`results`) parses as its template, as check-files
    checks it (refusals); else a deny naming every refused finding and each file's fill, each
    refusal counted for the cap."""
    templates = sibling("templates")
    environ = {"SE_SESSION": write.session} if write.session else None
    lines = []
    scaffolded = False
    for relative, owners in claims:
        text = results.get(relative)
        found = [] if text is None else refusals(catalog, root, relative, text)[1]
        if not found:
            continue
        templates.count_refusal(templates.target(owners[0], repo, templates.FILE_ACTION, title=relative),
                                environ)
        lines += [f"  {line}" for line in found]
        code = [name for name in owners if getattr(catalog.get(name), "kind", "") == templates.CODE]
        if code:  # a code template's file is scaffolded, never filled (templates.py: Code templates)
            scaffolded = True
            for name in code:
                lines.append(f"  {relative}: its scaffold ({name}): "
                             f"{sibling('template_door').scaffold_call(name, relative, root)}")
            continue
        name = owners[0] if len(owners) == 1 else "<template>"
        fill = se_script.command_line(HERE / 'templates.py', "fill", name, "--path", root / relative, "--root", root)
        if source is not None:
            fill += f" --templates {source}"
        lines.append(f"  {relative}: its fill: {fill}")
    if not lines:
        return ""
    advice = ("Fix the write so the file keeps its template's shape, or scaffold a new file: the "
              "scaffold writes it with its marker and shape, its slots for the rest, and an edit "
              "that keeps them passes" if scaffolded else
              "Fix the write so the file parses, or fill it: without --fields the fill answers the "
              "template's instructions; with --fields and --input it writes the file")
    return deny("\n".join([f"{what}: the file it leaves breaks the template that claims its path:", *lines,
                           advice]))


def run_runtime(root: Path) -> int:
    """`gate --runtime`: write FILES_RUNTIME under `root` where a template the gate reads for it
    (claim_templates) claims a path, FILES_CLAIMED and then each owned glob, remove it otherwise;
    exit 0, 1 where it fails."""
    templates = sibling("templates")
    path = root / FILES_RUNTIME
    try:
        try:
            globs = sorted({glob for glob, _ in templates.owned(claim_templates(root, None)[0])})
        except templates.TemplateError:
            globs = []
        if globs:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("".join(f"{line}\n" for line in (FILES_CLAIMED, *globs)), encoding="utf-8",
                            newline="\n")
        else:
            path.unlink(missing_ok=True)
    except OSError as error:
        print(f"se_templates.py gate --runtime: {path}: {error}", file=sys.stderr)
        return 1
    return 0


def run_gate(options: argparse.Namespace) -> int:
    """The hook's gate (the module docstring: The gate): its answer, or nothing, exit 0."""
    if options.runtime is not None:
        return run_runtime(options.runtime)
    started = time.monotonic()
    answer: list[str] = []
    seen: dict = {"project": None}

    def work() -> None:
        try:
            answer.append(judge(sys.stdin.read(), options.gate, seen, options))
        except Judged as failed:
            kind = type(failed.error).__name__
            answer.append(deny(f"{GATE_FAILED.format(kind=kind)}: {instead(failed.write)}; or "
                               f"set {GATE_SWITCH}=off to send it ungated on this machine"))
        except BaseException as error:  # never a traceback on the hook's stdout
            answer.append("")
            log_line(seen["project"], error)

    runner = threading.Thread(target=work, daemon=True)
    runner.start()
    runner.join(max(0.0, GATE_SECONDS - (time.monotonic() - started)))
    if runner.is_alive() or not answer:
        log_line(seen["project"], f"slow: no answer within {GATE_SECONDS:g} s")
        return 0
    if answer[0]:
        print(answer[0])
    return 0


def project_root(given: Path | None) -> Path:
    """`--root`, else the git checkout holding the working directory, else that directory."""
    if given is not None:
        return given.resolve()
    here = Path.cwd().resolve()
    return checkout(str(here)) or here


def claims_a_path(catalog: dict) -> bool:
    """Whether a `file.write` template of `catalog` claims a path."""
    return bool(sibling("templates").owned(catalog))


def claims_a_carried_path(catalog: dict) -> bool:
    """Whether a template of `catalog` claims a path git may carry: one outside LOCAL_STATE."""
    return any(not glob.startswith(LOCAL_STATE) for glob, _ in sibling("templates").owned(catalog))


def claim_templates(root: Path, folder: Path | None) -> tuple[dict, Path | None]:
    """The templates check-files checks against and the folder `templates.py draft --templates` reads them
    from (None: SE's own): `folder`'s, else the root's, else SE's where the root has none."""
    templates = sibling("templates")
    if folder is not None:
        return templates.load(root, folder=folder), folder.resolve()
    if root.resolve() == templates.ROOT.resolve():
        return templates.load(templates.ROOT), None
    try:
        catalog = templates.load(root)
    except templates.TemplateError:
        if (root / templates.TEMPLATES).is_dir():
            raise
        return templates.load(templates.ROOT), None
    own = root / templates.TEMPLATES
    return catalog, own if own.is_dir() else None


def changed_files(root: Path, ref: str) -> list[Path]:
    """Every file under `root` that differs between `ref`'s merge base with HEAD and the working
    tree, and every untracked file git does not ignore; a deleted one is not among them."""
    templates, door = sibling("templates"), sibling("git_door")
    base = door.run("merge-base", ref, "HEAD", root=root)
    if base.returncode != 0 or not base.stdout.strip():
        why = (base.stderr.strip().splitlines() or ["no merge base"])[0]
        raise templates.TemplateError(f"{CHECK_FILES}: --changed {ref}: no merge base with HEAD in "
                              f"{root} ({why}); fetch {ref}, or name another ref")
    top = door.run("rev-parse", "--show-toplevel", root=root)
    if top.returncode != 0 or not top.stdout.strip():
        raise templates.TemplateError(f"{CHECK_FILES}: {root} is no git checkout; give --root")
    names: list[str] = []
    committed = door.run("diff", "--name-status", "-z", f"{base.stdout.strip()}..HEAD", root=root)
    status = door.run("status", "--porcelain", "-z", "--untracked-files=all", root=root)
    for done, what in ((committed, "diff"), (status, "status")):
        if done.returncode != 0:
            raise templates.TemplateError(f"{CHECK_FILES}: git {what} failed in {root}: "
                                  f"{(done.stderr.strip().splitlines() or [''])[0]}")
    tokens = [token for token in committed.stdout.split("\0") if token]
    while tokens:
        kind = tokens.pop(0)
        count = 2 if kind[:1] in ("R", "C") else 1
        names += tokens[:count]
        tokens = tokens[count:]
    tokens = [token for token in status.stdout.split("\0") if token]
    while tokens:
        entry = tokens.pop(0)
        names.append(entry[3:])
        if entry[:1] in ("R", "C") and tokens:
            names.append(tokens.pop(0))  # the origin of a rename, gone where it moved
    folder = Path(top.stdout.strip())
    found: list[Path] = []
    for name in dict.fromkeys(names):
        path = folder / name
        if path.is_file() and path.resolve().is_relative_to(root.resolve()):
            found.append(path)
    return found


def file_lines(catalog: dict, root: Path, paths: list[Path], source: Path | None,
               claimed_only: bool = False) -> tuple[list[str], int]:
    """check-files' lines for `paths` and its exit code: the refused findings and the `draft`
    line (1), or the one line that says what passed (0). `claimed_only` skips, before reading
    them, the files no template claims (--changed)."""
    templates = sibling("templates")
    texts: list[tuple[str, str]] = []
    for path in paths:
        relative = templates._relative(path, root, CHECK_FILES)
        if claimed_only and not any(template.is_file and template.claims(relative)
                                    for template in catalog.values()):
            continue
        texts.append((relative, templates._file_text(path, CHECK_FILES)))
    return text_lines(catalog, root, texts, source)


def refusals(catalog: dict, root: Path, relative: str, text: str) -> tuple[bool, list[str]]:
    """Whether a template claims the file at `relative` with the text `text`, and a line for each
    finding that refuses it, `<path> (<template>): <finding>`: the file parsed as its template, as
    the fill parses it."""
    templates = sibling("templates")
    chosen = templates.select(catalog, templates.FILE_ACTION, text, None, path=relative)
    if chosen.template is None and not chosen.findings:
        return False, []
    found = list(chosen.findings)
    if chosen.template is not None:
        found += templates.check(chosen.template, templates.parse(chosen.template, text), root=root)
    return True, [f"{relative} (no template): {item.field}: {item.fix}" if chosen.template is None
                  else f"{relative} ({chosen.template.name}): {templates._line(chosen.template, item)}"
                  for item in found if item.severity == templates.REFUSE]


def text_lines(catalog: dict, root: Path, texts: list[tuple[str, str]], source: Path | None
               ) -> tuple[list[str], int]:
    """file_lines' answer for `texts`, each file's path relative to `root` and its text."""
    refusing: list[str] = []
    checked = 0
    for relative, text in texts:
        claimed, lines = refusals(catalog, root, relative, text)
        checked += claimed
        refusing += lines
    if not refusing:
        if not checked:
            return [f"{CHECK_FILES}: no template claims a file checked"], 0
        passed = "file passes its template" if checked == 1 else "files pass their templates"
        return [f"{CHECK_FILES}: {checked} claimed {passed}"], 0
    room = CHECK_FILES_LINES - 1
    if len(refusing) > room:
        refusing = refusing[:room - 1] + [f"... and {len(refusing) - room + 1} more findings"]
    draft = se_script.command_line(HERE / 'templates.py', "draft --path <file> --root", root)
    if source is not None:
        draft += f" --templates {source}"
    return [*refusing, f"The empty template of each: {draft}"], 1


def changed_refusal(root: Path, ref: str) -> list[str] | None:
    """check-files --changed `ref` for the checkout `root` as stop-check and push run it: its
    lines where a changed claimed file breaks its template; None where no template claims a path
    outside LOCAL_STATE, where `ref` shares no merge base with HEAD (no such ref yet: a checkout
    with nothing published to compare with, whose pull request CI's check job checks against its
    base), or where every such file passes. Errors raise."""
    catalog, source = claim_templates(root, None)
    if not claims_a_carried_path(catalog):
        return None
    base = sibling("git_door").run("merge-base", ref, "HEAD", root=root)
    if base.returncode != 0 or not base.stdout.strip():
        return None
    lines, code = file_lines(catalog, root, changed_files(root, ref), source, claimed_only=True)
    return lines if code else None


def run_check_files(options: argparse.Namespace) -> int:
    """check-files (the module docstring: Claimed files)."""
    templates = sibling("templates")
    if bool(options.paths) == bool(options.changed):
        raise Usage(f"{CHECK_FILES}: give the files to check, or --changed REF, not both")
    root = project_root(options.root)
    try:
        if options.changed:
            catalog, source = claim_templates(root, options.templates)
            if not claims_a_carried_path(catalog):
                print(f"{CHECK_FILES}: no template claims a path outside {LOCAL_STATE}; nothing checked")
                return 0
            paths = changed_files(root, options.changed)
        else:
            catalog, source = claim_templates(root, options.templates)
            paths = [path if path.is_absolute() else Path.cwd() / path for path in options.paths]
        lines, code = file_lines(catalog, root, paths, source, claimed_only=bool(options.changed))
    except templates.TemplateError as error:
        raise Usage(str(error)) from error
    print("\n".join(lines))
    return code


#: The backstop (the module docstring: The backstop): each event's types and their action.
BACKSTOP_EVENTS = {
    "issues": {"opened": "issue.create", "edited": "issue.edit", "reopened": "issue.edit",
               "labeled": "issue.edit"},
    "issue_comment": {"created": "comment.create", "edited": "comment.edit"},
}
BACKSTOP_VALUES = ("off", "on")
BACKSTOP_COMMAND = "se_templates.py backstop"


def backstop_switch(root: Path) -> str:
    """se.toml `[templates] backstop` of the checkout `root`: `off` (the default) or `on`."""
    path = root / "se.toml"
    try:
        table = tomllib.loads(path.read_text(encoding="utf-8")) if path.is_file() else {}
    except (OSError, tomllib.TOMLDecodeError) as error:
        raise Usage(f"{BACKSTOP_COMMAND}: cannot read {path} ({error}); fix it") from error
    section = table.get("templates", {})
    value = section.get("backstop", "off") if isinstance(section, dict) else "off"
    if value not in BACKSTOP_VALUES:
        raise Usage(f"{BACKSTOP_COMMAND}: [templates] backstop = {value!r} in {path} is none of "
                    f"{', '.join(BACKSTOP_VALUES)}; set one of them (docs/templating.md \"Templates\")")
    return value


def backstop_plan(name: str, event: dict, root: Path, switch: str) -> dict:
    """The backstop's plan for the GitHub event `event` of the kind `name` (the module
    docstring: The backstop)."""
    templates, work_tickets = sibling("templates"), sibling("work_tickets")
    repository_of_event = event.get("repository") if isinstance(event.get("repository"), dict) else {}
    issue = event.get("issue") if isinstance(event.get("issue"), dict) else {}
    number = issue.get("number") if isinstance(issue.get("number"), int) else None
    plan = {"repo": str(repository_of_event.get("full_name") or ""), "number": number,
            "add_labels": [], "summary": "", "failed": False}
    action = BACKSTOP_EVENTS.get(name, {}).get(str(event.get("action") or ""))
    if switch == "off" or action is None or number is None or not plan["repo"]:
        return plan
    labels = [str(label.get("name") if isinstance(label, dict) else label)
              for label in issue.get("labels") or ()]
    comment = name == "issue_comment"
    if comment:
        given = event.get("comment") if isinstance(event.get("comment"), dict) else {}
        body = str(given.get("body") or "")
        title, with_labels = None, None
    else:
        body = str(issue.get("body") or "")
        if templates.FLEET_MARKER not in body and "work" not in labels:
            return plan
        title, with_labels = str(issue.get("title") or ""), labels
    write = argparse.Namespace(action=action, body=body, title=title, labels=with_labels,
                               base=None)
    catalog = templates.load(templates.ROOT)
    template, met = gate_template(catalog, write, root)
    if template is None:
        return plan
    if name == "issues" and event.get("action") == "reopened":
        body = templates.renew(template, body)
        plan["renew_template"] = template.name
    rendered, title = filed(template, body, None, title)
    found = [*met, *findings(template, root, plan["repo"], title, rendered)]
    if not any(item.severity == templates.REFUSE for item in found):
        return plan
    where = f"{'a comment on' if comment else 'issue'} #{number} in {plan['repo']}"
    lines = refusal(template, found)
    lines[0] = lines[0].replace(COMMAND, f"{BACKSTOP_COMMAND}, {where}", 1).replace(
        "and run it again:", "on GitHub:")
    if comment:
        plan["failed"] = True
    else:
        if work_tickets.OFF_TEMPLATE_LABEL not in labels:
            plan["add_labels"] = [work_tickets.OFF_TEMPLATE_LABEL]
        lines.append(work_tickets.unhold_hint(number).capitalize())
    plan["summary"] = "\n".join(lines)
    return plan


def run_backstop(options: argparse.Namespace) -> int:
    """The backstop's plan for one event file, printed as JSON (the module docstring)."""
    try:
        event = json.loads(options.event.read_text(encoding="utf-8"))
    except (OSError, ValueError) as error:
        raise Usage(f"{BACKSTOP_COMMAND}: cannot read the event {options.event} ({error})") \
            from error
    if not isinstance(event, dict):
        raise Usage(f"{BACKSTOP_COMMAND}: the event {options.event} is no JSON object")
    root = options.worktree.resolve()
    switch = options.backstop or backstop_switch(root)
    try:
        plan = backstop_plan(options.event_name, event, root, switch)
    except sibling("templates").TemplateError as error:
        raise Usage(f"{BACKSTOP_COMMAND}: {error}") from error
    print(json.dumps(plan, indent=2))
    return 0


def main(argv: list[str] | None = None) -> int:
    args = make_parser().parse_args(argv)
    if args.command == "gate":
        return args.run(args)
    try:
        return se_script.dispatch(__file__, args, argv, INTERACTIVE_COMMANDS,
                                  streamed=args.command == "fill" and getattr(args, "repo", None) is not None)
    except Usage as error:
        print(error)
        return 2


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
