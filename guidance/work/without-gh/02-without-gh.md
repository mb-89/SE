---
name: without-gh-without-gh-2
description: 'without-gh: Without gh.'
---

- **Every other command** fails, naming itself, the missing `gh` and this section.

Every other step is done by hand, as that command's `--help` and its role's procedure document it,
for example:

| Step | By hand |
|---|---|
| `intake` | `intake --issue-body <file> --comments-file <file>`, the issue (`issue_read`, method `get`) and its comments (method `get_comments`) as the tools answered them; it writes the tickets, the snapshot and both read records as `intake --issue` does. Where kern's relay serves the checkout, `intake --issue <n>` reads both from the relay instead (no file). |
| `refresh` | read the issue and its comments; apply what changed to the tickets; record the comments read with `comments-read --count <n> --newest <id>` and the body read with `body-read --body-file <file>`, from what the GitHub tools read. Where kern's relay serves the checkout, `refresh` reads the issue and its comments from the relay instead. |
| `intake --outside` | read each `[outside]` repository's open issues and their comments, and keep those [Outside issues](../other-repositories/01-outside-issues.md) leaves. |
| `deliver` | where kern's relay serves the checkout, `deliver` runs as one call through it: it opens or updates the pull request as relay steps and records it for the Stop hook, with no hand-written GitHub call. Otherwise: `sync`; `push`; open the pull request to the integration branch, titled like the work issue, with the description `pr-body --issue-body <file> --issue-url <url> --field-report .se/work/field-report.md` prints; for an authorized issue-free fix, use the report's explicit `Work issue: none, authorized fix` declaration and omit issue arguments; send the notification. No issue is filed. |
| `start` | start the worker session with the host's session tool, on an outcome branch named like the work issue and based on the integration branch, titled by `session-title` (the `title=` of `start`'s `Launch worker:` line) and tagged `SE` ([Visible sessions](../sessions/02-visible-sessions.md)). |
| `integrate`, `refs request` and `refs apply` | [Land](03-land.md). |

- `intake`: the first move out of `todo/` after it reads the issue again: `move --issue-body
  <file>`, the issue as the tools answer it then. An `updated_at` later than intake's with a
  changed body refuses the move until `intake` has read the new answer; with the body unchanged it
  passes, naming the update. A body edited after the session started is caught before any work.
- `deliver`:
  - Once the pull request is open or updated by hand, `stop-check --pull <number>
    --pr-description <file>` (its description as the GitHub tools read it) records it for the Stop hook
    ([docs/fleet.md "Stop hook"](../../../docs/fleet.md#stop-hook)), which judges without gh by that record.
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
    [`platform-code-legs`](../../pull-request/field-report/platform-code-legs.md))
    reads the work pull request's check runs from kern's relay, for the pull request `stop-check
    --pull` recorded, or from `--check-runs <file>`, the answer of `pull_request_read`
    `get_check_runs`.
  - A commit after delivery changes the tip: run the check again and update the pull request's
    description in place.
  - A refused report is fixed and checked again, never delivered.

- **Never `add_repo`**: the host's tool that attaches a repository stops the session at an
  approval prompt no one answers; a role works with the repositories its session started with.
- **Commit trailers**: the project's [`commit_trailer`](../provides/01-what-the-project-provides.md) wins over a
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
