---
name: se-public-check-lists
description: 'The public check''s lists of terms, its false positives, its hooks and the history rewrite. Read it before you add a term, an allow entry or a hook to SE''s public check.'
---

# The public check's lists and hooks

- Two layers, and no third: the public list is committed and holds every term that may be
  public; the local list is never committed, holds what is private and may switch a public entry
  off. Nothing committed refers to the local list's content, since knowing it says what is meant
  to stay hidden; in doubt, a term stays local. No setting, variable or secret holds terms.

| List | Where it lives | What it holds |
|---|---|---|
| The public list | `components/public-check/terms.toml`, built into the se binary that runs the check | the generic patterns every source is checked against: user profile paths (`X:\Users\<name>`, `/home/<name>`, `/Users/<name>`), e-mail addresses other than `*@users.noreply.github.com` and `example.*`, enterprise GitHub hosts (GitHub Enterprise Cloud subdomains), machine names in UNC paths |
| The local list | `.public-check.local` at the root of each source (a repository or a vault); a linked git worktree without one uses its main checkout's | terms that must never be written down here |
| The machine-level list (retired) | `~/.se/private-terms.txt`, `SE_PRIVATE_TERMS` | while one is configured, the check stops and names where its terms go, `<source>/.public-check.local` |

- The public list: the fixed addresses services write into commits themselves, `noreply` at
  `github.com` and at `anthropic.com`, name no person and pass.
- The local list: without it the check warns and runs the public list only, as on a public CI
  host. `#` starts a comment line; every other line is one of
  - a case-insensitive regex, a term this source keeps private; hits name only its line number;
  - `remote:<remote name> <regex>`, a term only of a push to that remote;
    - the pre-push hook and `work_tickets.py push` name the destination
      (`se public-check --remote`), and its gate is every commit that remote does not hold yet,
      so a commit fetched from another remote is checked on its way there;
    - a check for another remote than origin records no verdict, as its terms are not origin's;
    - a line naming no remote of the checkout is warned about, by its line;
  - `off:<label>  # reason`, which switches the public entries of that label off for this source;
  - `allow:<path> local-term:<n>  # reason`, which allows this list's term of line `<n>` in that
    file, on any line, as no committed entry may say where a private term sits.
  - It is never checked in ([pub-005](../rules/pub/pub-005.md)): the check refuses to run while git tracks it, naming `git rm --cached`;
    `<se>/scripts/setup.sh` and `setup.ps1` ignore it in the checkout's `info/exclude`, local
    configuration the project never commits, where no `.gitignore` of it does (SE's own does).
- One se version per check ([pub-007](../rules/pub/pub-007.md)): every verdict names the se commit that ran it; a project holds no se
  pin, so the se that runs checks it ([docs/method.md "The pin"](../../docs/method.md#the-pin)), and
  `<se>/scripts/se_modules.py` refuses `[components.se]` or `[modules.se]` in a project, naming its
  removal.
- False positives, each with its reason:
  - an entry in `.public-check-allow`, whose header owns their format and rules, for one harmless
    finding: a line, a file, a commit, or a text keyed by its digest,
    `<path> <label> sha256:<digest>`, which `--digests` prints;
  - an `allow:<path> local-term:<n>` line in the local list, for one of its own terms;
  - an `off:` line in the local list, for a public entry this source never treats as private.
- Hooks: run `<se>/scripts/setup.ps1` or `<se>/scripts/setup.sh` once per clone. They set `core.hooksPath` to
  `.githooks`: pre-commit checks the staged content and then runs the project's own
  [commit checks](../../docs/settings.md#commit-checks) on the staged tree, commit-msg the message and
  identity, pre-push every pushed commit the destination remote does not hold yet.
  - pre-commit and pre-push also run the windows-parity check in every repository they serve, on
    the files the commit or the pushed commits change: a finding there refuses until it is fixed
    or names its reason, a `.gitattributes` left alone only warns, and each finding is kept as the
    session's local note (`se note --list`), which its report carries to the retro.
  - Each hands its steps to `<se>/scripts/se_setup.py`, whose docstring owns them.
  - They also set the merge driver of generated files, and post-merge regenerates them after a
    merge (the guidance note generated-files-are-marked, "The merge").
  - A project SE works on runs `<se>/scripts/setup.ps1 -Repo <path>` (or `<se>/scripts/setup.sh <path>`)
    and so runs se's check without copying it; SE's `work_tickets.py sync` also checks the tree
    it starts from there and stops on a hit ([docs/method.md "What CI still checks"](../../docs/method.md#what-ci-still-checks)).
  - A commit already published, such as main's merged into a branch, was gated where it was
    pushed and by CI's gate, so a push gates only its own.
  - They also set the clone's commit identity as `work_tickets.py sync` does
    (`work_tickets.py identity`), so its first commit already carries it.
  - A session's start (`<se>/scripts/bootstrap.sh --hook`, whose steps `<se>/scripts/se_bootstrap.py` runs) sets `core.hooksPath` the same way where it
    is unset, so a fresh clone's first commit already runs the check; a set one stays
    (`se start-hooks`, the `se` binary's, components/start).
- Pushes of the integration branch: pre-push and `work_tickets.py push` also need the verdicts the
  [work model](../work/delivery/01-integration-branch.md) names.
- By hand: `se public-check --repo <path>` (`se help public-check` for the options); the hooks run
  it through `.githooks/se-check`, which builds it from se's `components/` where no binary carries
  it, and SE's scripts through `<se>/scripts/public_check_door.py`.
- History already pushed that the commit gates refuse is rewritten once, on a fresh clone, by
  `se public-check rewrite --repo <clone>`, whose source (`components/public-check/rewrite.go`)
  owns what it changes; it pushes nothing.

Never bypass the hooks: [pub-006](../rules/pub/pub-006.md).
