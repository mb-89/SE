---
name: se-public-safety
description: 'The check that keeps SE publishable: its commit gates, the project identity and CI''s gate. Read it before you commit, push or change the public check.'
---

# Public safety


The rules are the rule book's [`pub` section](../rules/pub/rules-pub.md); this
section owns the check that enforces them.

- Publishable at any time: [pub-001](../rules/pub/pub-001.md). Use generic names
  (`<name>`, `alice`, `example.com`).
- A generic commit identity: [pub-002](../rules/pub/pub-002.md).

The public check, SE's Go component `components/public-check` (`se public-check`), enforces the rule
on tracked file names and contents (binary files as bytes),
commit messages and author and committer identities. It prints locations and pattern labels, never the
matched text; exit code 0 passed, 1 hits, 2 setup error.

The commit gates are `--message-file` and the commits of a `--range`, as the hooks and `integrate`
pass it; they refuse:

| Check | Rule | What it refuses | Remedy | History already pushed |
|---|---|---|---|---|
| Tracker references in commit messages | [pub-004](../rules/pub/pub-004.md) | a tracker reference; as it names nothing private, the gate prints the reference | printed with the reference | a full check leaves it alone; a commit already published passes by its reasoned message entry in `.public-check-allow` |
| Attribution trailers in commit messages | [pub-003](../rules/pub/pub-003.md) | a `Co-Authored-By:` or `Claude-Session:` line in any case, naming the commit and the remedy | reword before pushing | a full check leaves it alone |
| E-mail addresses in commit messages | — | a message line that holds one, whatever the address (a service's `noreply`, `example.*` included), naming the commit and the line, never the address | reword before pushing | a full check leaves it alone |
| The project identity, in the commit gates of a `--range` only | [pub-002](../rules/pub/pub-002.md) | where the project sets an `identity` (or the machine a `public_identity`, which wins), a commit whose author or committer differs, naming the commit, the identity found (redacted) and the remedy | named in the refusal | a full check leaves it alone; a commit already published passes by its reasoned commit entry in `.public-check-allow` |

- Attribution trailers: every author is refused, the owner included; a co-author line's hit also
  names the editor setting that writes it ([docs/install.md "Install"](../../docs/install.md#install)).
- The project identity:
  - Where `se.toml` `[integrate] landing` is `"fast-forward"`, the gate is strict: a commit
    GitHub made is foreign like any other, its web-flow committer (`GitHub`, `noreply` at
    `github.com`) and a squash merge's account author alike, as every landing is the
    integrator's own commit ([docs/settings.md "Landing on main"](../../docs/settings.md#landing-on-main)).
  - While it is `"squash"`, the built-in, GitHub's web-flow identity passes as committer, never
    as author. On such a commit the author may be the account that owns `origin` on
    `github.com`, by its `users.noreply.github.com` address: the squash merge of a pull request
    into `main`. Every other account stays foreign.
- CI: the job `check` of `.github/workflows/check.yml` runs the commit gates of a `--range` over
  the commits of every pull request and of every push to `main`, so a push the hooks did not see
  fails there; `check` is the check `main`'s ruleset requires.
  - A pull request's gate scans the checked-out merge of its head into its base, the tree its
    landing lands, by that tree's allow list (`--rev HEAD`); its range is the commits its head
    holds and its base does not.
  - A push's range is `se public-check --push`'s, by branch. To the integration branch: the
    commits after its old tip, or where that tip is unknown those no other branch holds, gated
    whole.
  - To a work branch, where the integration branch is the default branch and origin's ref for it
    exists: the commits after its old tip, or all its commits where that tip is unknown, without
    those the integration branch holds, which are not gated again; otherwise as to the
    integration branch.
  - The same job runs every other check an integration runs: `se_plugin.py check`,
    `work_tickets.py docs --check`, `se hygiene`, `field-report --check` of a pull request's
    description against its work issue where it carries a report (a landing pull request's, from
    the work pull request it links, [Landing on main](../../docs/settings.md#landing-on-main)), and
    `work_tickets.py suite` in budget.
  - On a pull request it also runs `se delivery pr-issues` (components/delivery), the work model's
    rule that the description names an open work issue
    ([Integration branch](../work/delivery/01-integration-branch.md)).
  - On a pull request it also runs the action `release-kind` (`se delivery pr-issues
    --release-kind`), the work model's rule that the description states its release kind
    ([Release kind](../work/delivery/02-release-kind.md)).
- A `--range` on a shallow clone that reaches beyond the fetched history is refused with exit code
  2, naming `git fetch --unshallow`, so a gate never passes over commits it cannot see.
