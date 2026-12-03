---
name: without-gh-without-gh
description: 'without-gh: Without gh.'
---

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
  one call, each GitHub step of their plan asked through kern ([Hand-offs through the relay](../../../docs/settings.md#hand-offs-through-the-relay)).
  - Run the command in the background (in Claude Code, Bash's `run_in_background`), so the
    session can run its steps while it waits; each one prints `GitHub step through kern's relay:
    <tool>`.
  - Run each step with exactly the input the hook tells, one at a time; its answer reaches the
    command through the PostToolUse hook. No file is saved and no `--read-back` follows: the
    command finishes on its own and prints its result.
  - After each step, call `uv run --no-project python <se>/scripts/se_relay.py next --root <checkout>` for the
    next one ([Hand-offs through the relay](../../../docs/settings.md#hand-offs-through-the-relay)).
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
  `pr-body`, `docs`, `format`, `metrics`, `parity`, `session-title`, `godmode`, `message` and `field-report
  --check`.
  - `field-report --draft` needs no GitHub either: it drafts from intake's snapshot.
  - `push` makes the clone whole and current first, naming each step: a shallow clone fetches its
    whole history, and a work branch behind origin's integration branch merges it (never a
    rebase); the merge is a new tree, which needs its own verdicts.
  - Where `[tests] ci = false` ([Land without CI](../delivery/01-integration-branch.md#land-without-ci)), `push` and `verified`
    read the integrator's status through gh alone; without it they accept none, and the
    local verdicts decide.
- **Commands that hand off** their GitHub steps: `integrate`, `refs request` and `refs apply`
  do everything local, print their GitHub steps as a plan of tool names and arguments, and
  check the result through git with `--read-back` ([Landing on main](../../../docs/settings.md#landing-on-main)).
  - `fleet-check` prints its reading plan and takes the lists the GitHub tools read as files
    ([Fleet check](../../../docs/fleet.md#fleet-check)).
  - `paused` prints its search as a plan, and `route` prints it before its own
    ([Pause](../scheduling/01-pause.md)).
  - `queue` syncs the checkout and prints its reads as a plan: the pause search, the
    escalations, the open pull requests to the integration branch (delivered where `field-report
    --check` passes on the description) and the ready work issues; the cloud's capacity is
    unlimited unless `[workers] cloud` limits it, and then the plan also lists the workers running.
  - `turn-start` syncs the checkout and prints the queue's plan and the fleet check's, and says
    that the outside issues are read by hand.
  - `start --issue-body <file>`, the issue as `issue_read` (method `get`) answered it, creates
    the worktree and prints the pause search, the label change (`ready` off, `in-progress` on)
    and the `Started:` comment as its plan; through kern's relay it runs them as one call.
  - Where a [worker limit](../../../docs/settings.md#workers) holds, it refuses once that many run. It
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
  - `file`, `backlog file` and `route` print their [dedupe](../02-issues.md) plan: the search, the
    conditions and the filing step. `route` takes the issue as the tools read it, `--issue-title
    <title> --issue-body <file>`.
  - `file --blocked-by` and `block` need gh, as the native link is the one record of a blocker
    and the work template has no Blocked by: file and link where gh is usable.
  - A held issue's text is fixed on the issue; `unhold --issue-body <file>`, the issue as
    `issue_read` answered it, checks it against its template and prints the label change as its plan.
  - `stamp --issue-body <file>` checks an issue filed without a template marker the same way and
    prints the edit that adds the marker as its plan
    ([docs/templates.md](../../../docs/templates.md#stamp-an-issue-filed-without-a-marker)).
  - The session runs each plan's steps in order with its GitHub tools, then the plan's `Then:`
    line.
