# Worktrees and tickets

Where a package is worked and how its local tickets and notes are kept. Part of the [work model](../SKILL.md).

## Worktrees

- **The claim**: the branch is the claim. A work issue is claimed by pushing its branch at the
  newest `main`, before any worktree or label, to the remote that hosts the issue's repository;
  creating a branch is atomic, so of two starts the host lets the first create it and refuses the
  second.
  - The person, 29 Nov: "I don't get how you can have a claim that others see if you don't push a
    branch. I think you need to push the branch. And then you just need to have a cleanup."
  - That remote is found from the issue, not from `origin`: the checkout's remote whose URL names
    the issue's repository, `origin` first, else that repository's URL on its host.
  - The claim then posts its `Started:` comment, which names the branch and the `main` it starts
    from; a refused claim posts none and changes nothing.
  - The branch publishes no commit of its own, so the pre-push guard lets it through without a
    verdict: a commit the integration branch on a remote already holds passed its landing.
  - An unused claim is no claim: of an issue not labelled `in-progress`, a branch with no commit
    beyond `main` and behind it. `ready` lists its issue, and `claim` and `start` move that branch
    to the newest `main` with a lease on its tip. A branch at the newest `main` is a start's claim
    in flight and stays refused.
  - The branch-cleanup sweep deletes a claim's branch whose claim is stale, its beat older than
    `[workers] claim_timeout_hours`, and that holds no commit beyond `main`: nothing is lost.
  - Without gh or kern's relay, the claim's comment is the first step of the plan the session
    runs; the branch is pushed already.
  - A claim no worker took, such as one a landing made before it started nothing in the cloud,
    is undone with `work_tickets.py unclaim`, for one or more issues: the beat line removed,
    `ready` set where `in-progress` is, and the `Started:` comment answered with one line, which
    releases the claim. It refuses an issue whose branch holds commits beyond `main`, a worker's.
- One worktree per local worker, created when its work starts, from the newest `main`, by
  `work_tickets.py start <issue> --worktree <main checkout>`:
  - it refuses an issue that is not startable (including open blockers, an existing branch that
    is no unused claim, a part another box leases, naming that box, or exhausted capacity, the
    worker limit among it); on a part it leases the part for the issue's branch
    ([Atomic issues, batched boxes](scheduling.md#atomic-issues-batched-boxes));
  - it claims the issue, then runs
    `git worktree add -b <branch> <worktree-root>/<branch-with-slashes-replaced> <claimed commit>`
    and changes the issue's `ready` label to `in-progress`;
  - it prints the worker launch line with the exact created path.
  - In a cloud runner, pass `--cloud-agent <login>` (or set `SE_CLOUD_AGENT`) to claim, assign the
    worker and change the labels without creating a local worktree.
  - A worker started with the session tool (`create_session`) is claimed first with
    `work_tickets.py claim <issue>`, which records the claim in the checkout
    (`.se/claims/<issue>`).
    - The claim is the one place the branch is named: `claim --branch <name>` for a session
      created with its own outcome branch, else the issue's title. `start` here, the Started
      comment and the push gate (`push`, `deliver`) all take that branch.
    - A cloud session pushes only to the branch it was created with. So related issues are
      grouped on one branch when the worker starts (its prompt's `Scope:` rows), other work gets
      a fresh session per branch, and a live worker is never moved onto a new branch.
    - `start` of that issue in the same checkout takes it as its own claim while its branch on
      the issue's remote still holds the claimed commit, and runs its worktree and label steps.
      The own open claim counts whenever it was made: the issue needs no `ready` label for it.
    - In a cloud session, or with `--no-create`, `start` creates no worktree for its own claim
      and changes only the labels: the worker's session starts on the claimed branch in a
      container of its own.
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
    the launch line; without a worktree it refuses, unless the checkout's own claim holds the
    issue (above).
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
- A piece is left only where something outside the worker's box blocks it
  ([Every piece is the worker's](#every-piece-is-the-workers)).
- **Workers never open issues.** A worker keeps its findings in local notes, puts them into its
  field report (future work as a ticket under "Tickets for other repositories", or under "Not
  delivered"), and messages one level up, its integrator; SE alone files issues from them.
  - Notes are scratch: never committed. A note is resolved by a local `Disposition:` line stating
    the decision. Only unresolved notes block worktree removal.
- Rebuilds use the latest integrated state through the project's build command; every integrated
  package that changes output includes a fresh build and a check of the affected output.

## Every piece is the worker's

A worker may split its work into pieces as it likes, and delivers every piece itself: its own
split never leaves a piece for another box.

The person, 29 Nov: "A worker itself can organize its work however it wants. If it wants to split
work into 7 pieces, it can do that. But it still has to do all of them itself. It does not split
work into 7 pieces and then only do one of them. That's illegal."

- A piece is left only where something outside the worker's issues blocks it: another open
  issue's work, a user decision, or missing access. Size, convenience, a planned order and tests
  of the package's own code (failure paths through the doors' fakes included) never block one.
- The worker names such a piece under "Not delivered" with its outside blocker. SE files the
  issue that holds the piece's work, natively linked as blocked by that blocker, and names it in
  that piece of the description ([Unblock others first](scheduling.md#unblock-others-first)).
- That issue is the piece's one home: open, other than the work issue and the issues its pull
  request closes, and natively blocked by an open issue outside them. An issue the work issue
  blocks, its parent, an issue its body names, a closed issue, a comment and a label are no home.
- The description says `Fixes` all the same (`work_tickets.py pr-body`), so the landing closes
  the work issue; `integrate` refuses, before the merge, a partial delivery whose piece left has
  no home, and the next retro counts each partial landing as a failure.
