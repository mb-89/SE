# Without gh

How each step runs where the host offers no `gh`. Part of the [work model](../SKILL.md).

## Without gh

Where the host offers no `gh`, a role still follows its procedure; this section owns what
changes, and which path each GitHub step takes. SE's `gh` door decides once per command, in this
order:

1. **Signed in**: `gh auth status` passes; every command runs as with `gh` everywhere.
2. **Over REST**: the sign-in fails but `gh api rate_limit` answers (Claude Code's cloud, whose
   proxy signs REST calls and refuses GraphQL). This counts as `gh`: every command runs its `gh`
   path and prints its result in one call, with no plan and no relay step.
   - `<se>/scripts/gh_rest.py` answers the `gh issue`, `gh pr` and `gh label` calls with REST
     calls, and `intake --outside` reads each repository over REST; GraphQL is never called.
   - The proxy also refuses GitHub's Git Data API writes (`git/commits`, `git/refs`) and a git
     push to any ref outside `refs/heads/` (HTTP 403): a ref SE writes is a branch, pushed with
     git. Right: the part lease branch `claims/part/<name>`. Wrong: a ref `refs/claims/<name>`.
3. **Through kern's relay**, where neither answers and kern serves the checkout (below).
4. **A plan or files**, where none of these does: the rest of this section.

A `gh` that is installed but neither signed in nor answered over REST counts as no `gh`.

- **GitHub through the host's tools**: issues, comments and pull requests (their descriptions
  carrying the field reports) are read and written with the host's GitHub tools (in Claude's cloud, its GitHub MCP tools), with the same
  titles, labels, bodies and footers the commands would write.
- **A tool's answer as a file**: where a command takes what the tools read, the session writes
  the tool's JSON answer, unchanged, to a file it names (with its file-writing tool, in its
  scratchpad), and passes that file; a command never takes a summary or a hand-made copy.
  - The tools' answers differ from the REST API's: labels are strings, not objects; an issue
    names its comments only as their count; `list_issues` names no close time and no pull
    request read names its merge commit.
  - The commands that read such files accept both shapes, the tools' and the REST API's; where
    the tools name nothing, the command says what it falls back to, as `retro.py` does.
- **Through kern's relay, no file retyped**: where kern serves the checkout with its GitHub
  component on the relay backend (a cloud session, no token), a command reads GitHub from kern
  instead of from a file the session retypes.
  - Every GitHub tool answer the session receives lands in kern's snapshot (`github/issues/<key>`,
    `github/pulls/<key>`, `github/comments/<key>`), so `intake`, `refresh`, `field-report
    --check`, `deliver` and `integrate` (its pull request, its work issue from the tracker, and
    its landing description) read it from there.
  - Where a snapshot is missing or stale the command names the exact GitHub tool call to run and
    stops; the session runs it (the hook, telling it the waiting calls, points the same way), its
    answer reaches kern through the PostToolUse hook, and the command runs again.
  - `integrate`'s read-back then needs no `--landing-description`: it reads the landing pull
    request from the relay. `SE_KERN=off`, no kern or a token backend keeps the file-based path
    above, the fallback; `<se>/scripts/se_relay.py` owns which path a command takes.
- **One call through kern**: there `integrate`, `refs request`, `refs apply`, `file`, `route`,
  `fleet-check`, `start`, and a worker's `intake`, `refresh`, `field-report` and `deliver` run as
  one call, each GitHub step of their plan asked through kern ([Hand-offs through the relay](../../../../docs/settings.md#hand-offs-through-the-relay)).
  - Run the command in the background (in Claude Code, Bash's `run_in_background`), so the
    session can run its steps while it waits; each one prints `GitHub step through kern's relay:
    <tool>`.
  - Run each step with exactly the input the hook tells, one at a time; its answer reaches the
    command through the PostToolUse hook. No file is saved and no `--read-back` follows: the
    command finishes on its own and prints its result.
  - After each step, call `uv run --no-project python <se>/scripts/se_relay.py next --root <checkout>` for the
    next one ([Hand-offs through the relay](../../../../docs/settings.md#hand-offs-through-the-relay)).
- **Kern in the cloud, always**: in a cloud session, integrators and workers run SE's commands
  with kern, never with `SE_KERN=off`; the fallback works but bypasses kern, which SE requires
  for everything mechanical.
  - A command through kern's relay runs in the background, as the point above says, never in the
    foreground, where it waits for a step the session cannot run until the command ends.
  - A command that still blocks that way is a defect: report it with the command and the step it
    waited for (a worker in its field report, an integrator in its report to SE), and set no
    `SE_KERN=off`.
- **Commands that still run** (they need no GitHub): `init`, `create`, `move`, `status`,
  `review-note`, `probe`, `sync`, `identity`, `suite`, `guard`, `config`,
  `close`, `push`, `verified`, `accept`, `comments-read`, `body-read --body-file`, `release-trailer`, `major-guide-gate`,
  `pr-body`, `docs`, `format`, `metrics`, `parity`, `session-title`, `message` and `field-report
  --check`.
  - `field-report --draft` needs no GitHub either: it drafts from intake's snapshot.
  - `push` makes the clone whole and current first, naming each step: a shallow clone fetches its
    whole history, and a work branch behind origin's integration branch merges it (never a
    rebase); the merge is a new tree, which needs its own verdicts.
  - Where `[tests] ci = false` ([Land without CI](delivery.md#land-without-ci)), `push` and `verified`
    read the integrator's status through gh alone; without it they accept none, and the
    local verdicts decide.
- **Commands that hand off** their GitHub steps: `integrate`, `refs request` and `refs apply`
  do everything local, print their GitHub steps as a plan of tool names and arguments, and
  check the result through git with `--read-back` ([Landing on main](../../../../docs/settings.md#landing-on-main)).
  - `fleet-check` prints its reading plan and takes the lists the GitHub tools read as files
    ([Fleet check](../../../../docs/fleet.md#fleet-check)).
  - `paused` prints its search as a plan, and `route` prints it before its own
    ([Pause](scheduling.md#pause)).
  - `queue` syncs the checkout and prints its reads as a plan: the pause search, the
    escalations, the open pull requests to the integration branch (delivered where `field-report
    --check` passes on the description) and the ready work issues; the cloud's capacity is
    unlimited unless `[workers] cloud` limits it, and then the plan also lists the workers running.
  - `turn-start` syncs the checkout and prints the queue's plan and the fleet check's, and says
    that the outside issues are read by hand.
  - `start --issue-body <file>`, the issue as `issue_read` (method `get`) answered it, creates
    the worktree and prints the pause search, the label change (`ready` off, `in-progress` on)
    and the `Started:` comment as its plan; through kern's relay it runs them as one call.
  - Where a [worker limit](../../../../docs/settings.md#workers) holds, it refuses once that many run. It
    reads them through kern's relay, else from `--running <file>`, their `list_issues` answer.
  - It refuses, as `claim` does, while more delivered pull requests wait than `[workers]
    queue_limit`. It reads the open pull requests through kern's relay, else from `--delivered
    <file>`, their `list_pull_requests` answer, and refuses until it has them.
  - It refuses while a blocker holds the issue: a link its answer counts, or an issue a routed
    issue's Blocked by names. It reads those through kern's relay, else from `--blockers <file>`,
    their `issue_read` (method `get`) answers saved as one JSON list, and refuses until it knows
    them.
  - It takes no part's lease, which needs gh: the box's `se box start` and `se queue pull` run
    where gh is usable, as a cloud session's REST access through its proxy is.
  - `file`, `backlog file` and `route` print their [dedupe](../SKILL.md#issues) plan: the search, the
    conditions and the filing step. `route` takes the issue as the tools read it, `--issue-title
    <title> --issue-body <file>`.
  - `file --blocked-by` and `block` need gh, as the native link is the one record of a blocker
    and the work template has no Blocked by: file and link where gh is usable.
  - A held issue's text is fixed on the issue; `unhold --issue-body <file>`, the issue as
    `issue_read` answered it, checks it against its template and prints the label change as its plan.
  - `stamp --issue-body <file>` checks an issue filed without a template marker the same way and
    prints the edit that adds the marker as its plan
    ([docs/templates.md](../../../../docs/templates.md#stamp-an-issue-filed-without-a-marker)).
  - The session runs each plan's steps in order with its GitHub tools, then the plan's `Then:`
    line.
- **Every other command** fails, naming itself, the missing `gh` and this section.

Every other step is done by hand, as that command's `--help` and its role's procedure document it,
for example:

| Step | By hand |
|---|---|
| `intake` | `intake --issue-body <file> --comments-file <file>`, the issue (`issue_read`, method `get`) and its comments (method `get_comments`) as the tools answered them; it writes the tickets, the snapshot and both read records as `intake --issue` does. Where kern's relay serves the checkout, `intake --issue <n>` reads both from the relay instead (no file). |
| `refresh` | read the issue and its comments; apply what changed to the tickets; record the comments read with `comments-read --count <n> --newest <id>` and the body read with `body-read --body-file <file>`, from what the GitHub tools read. Where kern's relay serves the checkout, `refresh` reads the issue and its comments from the relay instead. |
| `intake --outside` | read each `[outside]` repository's open issues and their comments, and keep those [Outside issues](other-repositories.md#outside-issues) leaves. |
| `deliver` | `deliver` (`se delivery deliver`) refuses before it pushes, as it opens the pull request through gh alone. By hand: `sync`; `push`; open the pull request to the integration branch, titled like the work issue, with the description `pr-body --issue-body <file> --issue-url <url> --field-report .se/work/field-report.md` prints; for an authorized issue-free fix, use the report's explicit `Work issue: none, authorized fix` declaration and omit issue arguments; record it for the Stop hook with `stop-check --pull <number> --pr-description <file>`; send the notification. No issue is filed. |
| `start` | start the worker session with the host's session tool, on an outcome branch named like the work issue and based on the integration branch, titled by `session-title` (the `title=` of `start`'s `Launch worker:` line) and tagged `SE` ([Visible sessions](sessions.md#visible-sessions)). |
| `integrate`, `refs request` and `refs apply` | [Land](#land). |

- `intake`: the first move out of `todo/` after it reads the issue again: `move --issue-body
  <file>`, the issue as the tools answer it then. An `updated_at` later than intake's with a
  changed body refuses the move until `intake` has read the new answer; with the body unchanged it
  passes, naming the update. A body edited after the session started is caught before any work.
- `deliver`:
  - Once the pull request is open or updated by hand, `stop-check --pull <number>
    --pr-description <file>` (its description as the GitHub tools read it) records it for the Stop hook
    ([docs/fleet.md "Stop hook"](../../../../docs/fleet.md#stop-hook)), which judges without gh by that record.
  - The field report comes from `field-report.md`, which `field-report --draft
    .se/work/field-report.md --worktree <worktree> --issue-body <file>` writes from the issue as
    the tools answered it (or from `intake`'s snapshot without `--issue-body`); an authorized
    issue-free fix uses `--authorized-fix` instead; it refuses
    without `--worktree`.
  - It passes `field-report --check .se/work/field-report.md --worktree <worktree> --issue-body
    <file> --comment-count <n> --newest-comment <id>` (the work issue's body, or the issue as
    the tools answered it, saved to `<file>`, its comments as the GitHub tools read them now).
  - That check runs after `sync` and before `push`: it fills the report's Branch tip from the
    branch.
  - Its warning on platform code (the guidance note
    [`platform-code-legs`](../../../../guidance/pull-request/field-report/platform-code-legs.md))
    reads the work pull request's check runs from kern's relay, for the pull request `stop-check
    --pull` recorded, or from `--check-runs <file>`, the answer of `pull_request_read`
    `get_check_runs`.
  - A commit after delivery changes the tip: run the check again and update the pull request's
    description in place.
  - A refused report is fixed and checked again, never delivered.

- **Never `add_repo`**: the host's tool that attaches a repository stops the session at an
  approval prompt no one answers; a role works with the repositories its session started with.
- **Commit trailers**: the project's [`commit_trailer`](project.md#what-the-project-provides) wins over a
  host's attribution reminder; with none set, commits carry no trailer.
- **Other process files**: where a host loads other instructions (an old plugin, another
  branch's `CLAUDE.md`), the role files and the project's `AGENTS.md` on the integration branch
  are the rules.
- **Retries after a server error**: after a 5xx from GitHub, read before retrying any write, not
  only a create (the object may exist); where closing with a state reason fails, close without
  one (GitHub's default reason is completed).
- **Delivery fallback**: where the pull request cannot be opened with the report as its
  description after those retries, open it with the closing line alone, then write the full
  description (`pr-body`'s output) by editing the pull request; the delivery notice names the pull
  request.
- **The session prompt carries only** the agent, the work issue, the repository, the branch (the
  session's outcome branch, which replaces the worktree) and the integrator session to notify, an
  explicit authorized-fix request standing in for the work issue; everything else is in the role
  files, this skill and the project's `AGENTS.md`.
  - It is the template `templates/worker-prompt.md` filled with `place` `branch`, as
    `work_tickets.py message write worker-prompt --fields-json '<fields>'` prints it, and the
    session starts with that repository as its `source_url`.

### Land

The hand-off steps that land a pull request, by hand:

- `integrate`: the hand-off, the cloud path of [Landing on main](../../../../docs/settings.md#landing-on-main).
  - Save the pull request's description and its work issue's body to files, then run
    `integrate <pull request> --pr-description <file> --issue-body <file> --branch <its head
    branch>`. Where kern's relay serves the checkout, run `integrate <pull request>` alone: it
    reads the pull request and its work issue from the relay, no file.
  - It checks the report, merges on `land/<branch>`, runs the complete suite, the checks and
    the public check, releases, pushes `land/<branch>` and prints the landing plan.
  - Its refusals (late commits, a failed check) are those with `gh`; `--include-late <reason>`
    states why late commits are included.
  - Run the plan's steps; anything but a passed `check` merges nothing.
  - A landing pull request is never merged on GitHub outside its plan's own step: a squash landing
    merges through the plan's `merge_pull_request`; with fast-forward landing the plan ends at the
    check, and `--read-back` pushes main to the landing commit, which marks it merged. GitHub's
    merge would write GitHub's identities into main's history.
  - A fix commit pushed onto `land/<branch>` after this (a lock move) is recorded with
    `integrate --record-fix <branch>`: it refuses one that is not the project identity's or
    whose message holds an e-mail address, tests the new head and prints the plan at it. An
    unrecorded one is refused at the read-back.
  - Then `integrate --read-back <branch> --landing-pull <number> --check-run <url>
    --landing-description <file>`, the landing pull request's description saved once the plan's
    last step passed; through the relay, run it without `--landing-description` and it reads that
    description from the relay too. Where the relay holds no snapshot of it, the refusal names the
    GitHub tool call that takes one.
  - It refuses a description without the plan's `Metrics:` line, reads the landing back through
    git, fast-forwards the checkout, cleans up and prints the close-out plan; run its steps. It starts no session: start what is unblocked as `start`
    above says.
- `refs request` and `refs apply`: the same hand-off. `refs apply` takes the issue's comments
  as the GitHub tools read them, saved as a JSON list, with `--comments-file <file>`.
