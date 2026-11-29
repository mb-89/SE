# Worktrees and tickets

Where a package is worked and how its local tickets and notes are kept. Part of the [work model](../SKILL.md).

## Worktrees

- **The claim**: a work issue is claimed by its `Started:` comment, before any worktree or label;
  a claim pushes no branch, and the worker's first push is its delivery, so an undone or
  abandoned claim leaves nothing behind.
  - The comment names the branch and the newest `main` it starts from. The claim posts it, then
    reads the comments back: it holds only where its comment is the oldest live one, those after
    the last `Claim undone:` answer, so of two starts the first to comment holds it.
  - A refused claim names the comment that holds the issue and changes nothing else; a loser's
    own comment stays, outranked.
  - It is also refused where the branch already holds commits on the remote that hosts the
    issue's repository, a worker's. That remote is found from the issue, not from `origin`: the
    checkout's remote whose URL names the issue's repository, `origin` first, else that
    repository's URL on its host.
  - An unused claim is no claim: of an issue not labelled `in-progress`, a `Started:` comment made
    at an older `main`, or a branch there with no commit beyond `main` and behind it. `ready`
    lists its issue, and `claim` and `start` take it with a comment of their own. A comment at the
    newest `main` is a start's claim in flight and stays refused.
  - Without gh or kern's relay, the claim is the first step of the plan the session runs: it
    posts the comment and reads the comments back, as above.
  - A claim no worker took, such as one a landing made before it started nothing in the cloud,
    is undone with `work_tickets.py unclaim`, for one or more issues: the beat line removed,
    `ready` set where `in-progress` is, and the `Started:` comment answered with one line, which
    releases the claim. It refuses an issue whose branch holds commits beyond `main`, a worker's.
- One worktree per local worker, created when its work starts, from the newest `main`, by
  `work_tickets.py start <issue> --worktree <main checkout>`:
  - it refuses an issue that is not startable (including open blockers, an existing branch that
    is no unused claim, a part a running worker touches unless `--separate "<reason>"` records why
    it stands alone, or exhausted capacity, the worker limit among it);
  - it claims the issue, then runs
    `git worktree add -b <branch> <worktree-root>/<branch-with-slashes-replaced> <claimed commit>`
    and changes the issue's `ready` label to `in-progress`;
  - it prints the worker launch line with the exact created path.
  - In a cloud runner, pass `--cloud-agent <login>` (or set `SE_CLOUD_AGENT`) to claim, assign the
    worker and change the labels without creating a local worktree.
  - A worker started with the session tool (`create_session`) is claimed first with
    `work_tickets.py claim <issue>`, which records the claim in the checkout
    (`.se/claims/<issue>`).
    - `start` of that issue in the same checkout takes it as its own claim while its `Started:`
      comment still holds the issue, and runs its worktree and label steps.
    - A start in another checkout is refused, as the claim is not its own.
- Copilot CLI offers a platform-enforced alternative, not the local-worker launch path:
  `copilot --agent worker --no-ask-user --allow-all-tools --prompt "<worker prompt>"`. Keep
  agent-host `create_session` workers as the default until a separate decision changes that path.
  - A live `worker`-profile run declared its `execute`, `read`, `edit`, `search`, and
    `send_message` allowlist and exposed no `ask_user`; however, the unprofiled CLI prompt-mode
    control also exposed no `ask_user`, so this does not prove that absence is profile-specific
    (and `set_workspace` is not a CLI tool).
  - This alternative creates no UI session, so there is no user visibility, steering or review
    return by message, or delivery notification; additionally, `--allow-all-tools` approves every
    tool in the profile without prompts.
- A project whose packages need more than one plain worktree (paired checkouts, a test environment
  file, linked dependency folders) provides its own creation and removal scripts and names them in
  its `AGENTS.md`; it creates the worktree from the newest `main` with its script.
  - Then `start --no-create` verifies the linked worktree for the issue's branch, claims the
    issue at that branch's commit, merges `main` into it, then changes `ready` to `in-progress` and prints
    the launch line; without a worktree it refuses.
- Removal happens only after integration, with `work_tickets.py close --remove
  --integration-target main --worktree <worktree>` or the project's removal script, never
  `git worktree remove --force` (it follows links into other checkouts). Removal refuses while
  tickets remain in `todo/` or `held/` or notes are unresolved.

## Local tickets and notes

A worker splits its work issue into local tickets in its worktree:

```text
.se/work/{todo,held,done,notes}/
```

- `.se/` is ignored, worktree-local state and never merges. `work_tickets.py` moves the same
  ticket file between `todo/`, `held/` (in progress) and `done/`; there is no second task list.
  A ticket goes from `todo/` to `done/` in one move, with the same checks; `held/` is optional.
- `intake` names each ticket by its work issue's and requirement's number,
  `<issue>-r<n>-<words>` and `<issue>-delivery`, so the tickets of several work issues taken by
  one worker never collide.
- A work issue labelled `discovery` is a read-only research package: its acceptance is evidence
  (findings, proposed tickets or probe results), not test-command wording. Its intake creates the
  ignored `.se/work/probe/evidence.md` index. `intake --discovery` also creates that index for an
  existing standard issue.
  - A project that needs another ignored root declares it in its worker command with
    `--probe-root <relative-path>`.
  - `work_tickets.py probe --command <command> --output <path>` appends the command and its output
    to the index; where no intake ran ([Without gh](without-gh.md#without-gh)), the first probe creates the
    default index. `field-report --draft` links that index in Delivered.
  - A discovery package that changes no file still delivers a branch: it commits its report as a
    doc under `docs/` on its branch (the findings and evidence a reader needs, never its notes), so the pull
    request has a commit to carry its field report. After landing, the integrator removes that
    doc in its next integration where nothing links it and no work issue names it as input.
- Test-driven: regression first, then the change, then focused checks and the affected real
  command. Check an acceptance item only with evidence; move a ticket to `done/` only when every
  item is satisfied. A ticket that cannot be finished stays in `held/` with the attempts and
  failure evidence, and the field report states it as not delivered with exact next steps.
- One command writes a ticket: `create` makes it, and `move` writes its evidence and checks its
  items on the way (`--evidence <line>`, `--checked <n>`, each repeatable).
  - A direct write to a ticket, a queue record or a generated file meets the queue's guard
    (components/queue, docs/scripts-become-components.md "The rule"): it warns after the write
    and, from the landing that raises its level, refuses it, naming the command to use.
- An acceptance item of the form "`git grep X` finds nothing" excludes the history records
  `docs/retro-*`, which quote what was true when they were written.
- A partial-delivery blocker is only work outside the worker's box: another package's file, a
  user decision, or missing access. Tests of the package's own code are never blockers, including
  failure paths exercised with the doors' fakes.
- **Workers never open issues.** A worker keeps its findings in local notes, puts them into its
  field report (future work as a ticket under "Tickets for other repositories", or under "Not
  delivered"), and messages one level up, its integrator; SE alone files issues from them.
  - Notes are scratch: never committed. A note is resolved by a local `Disposition:` line stating
    the decision. Only unresolved notes block worktree removal.
- Rebuilds use the latest integrated state through the project's build command; every integrated
  package that changes output includes a fresh build and a check of the affected output.
