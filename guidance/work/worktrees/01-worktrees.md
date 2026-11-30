---
name: worktrees-worktrees
description: 'worktrees: Worktrees.'
---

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
    ([Atomic issues, batched boxes](../scheduling/04-atomic-issues-batched-boxes.md));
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
