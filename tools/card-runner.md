# The card runner

The card runner is one agent that works one work package on API credits, with no session. A GitHub Actions
workflow starts it each hour: `.github/workflows/card-runner.yml` runs `tools/card_runner.py`.

It began as a spike. Real runs have written design inputs and built one card to its pull request. The tests
cover the claim and the hand-in against a GitHub in memory. The card RUN1 holds the rules that are still to build: the trivial mark,
the runner's second setting, and the cockpit's part.

## For an integrator or an SE agent

The runner picks and claims cards by itself. No session starts it, and no session can send it a message. It
is in no session list. All it says is on the issue.

- **The mark `se:for-runner`.** The person puts this label on a card to give it to the runner. Only the runner
  works a marked card. Do not start a worker for it, in either phase, and do not remove the mark. The mark stays
  for the card's whole life, so the runner does the design input and later the build.
- **What it takes.** One card at a time: a marked, open `se:package` issue with no open blocker and without
  `se:parked`. A blessed design input (`se:input-blessed`) goes first, then a card with no state. Each goes in
  issue order. It does not take an `se:sent-back` card.
- **Cards without the mark are yours.** The runner does not take them. It takes them only where the person set
  the variable `SE_RUNNER_TAKES` to `all`; then it takes the marked cards first.
- **How you see it.** The card has the label `se:runner` beside its state (`se:design` or `se:build`). A comment
  starts "Claimed by the cloud runner" and links the run. The comments come from `github-actions[bot]`.
- **Leave its card alone.** Do not start a worker for a card with `se:runner`. Do not change its labels. Do not
  push to its branch, `work/<package id>`. The card counts against the worker limit.
- **Before you start a card yourself,** read its labels again in the same step.
- **To keep a card from the runner,** leave it unmarked. Where the runner takes all cards, claim the card first
  with its state label, or park it.

Each run ends with one comment on the card. Its first words say what you do next.

| The comment starts | The card then | What you do |
|---|---|---|
| "Handed in by the cloud runner" | Waits for the person (`se:wait-input` or `se:wait-output`). The body holds the package file. After a build it names the branch, and the comment links the pull request. | Nothing until the person answers. After a blessed output, merge the pull request. The merge deletes the branch. |
| "Stopped by the cloud runner" | Has its earlier state again, and the mark is gone. The branch can hold partial work. | Take it over with a session. The runner does not take this card again. |
| "Released by the cloud runner" | Has its earlier state again, and keeps its mark. | Nothing. The credits or the sign-in ended the run, and a later run takes the card. |

The hand-in comment is the worker's report: the bottom line, "For the person", the open points and the cost.

## How a run goes

1. **Claim.** The run takes the first startable card that has the mark. Only a card that the repository's owner or a member wrote
   counts. Before the claim, the run sends one small request to the API. Without credits it claims nothing.
   A blessed input is built only where the bless fits the body as it stands (the hash in the answer comment).
2. **Work.** The agent is the Claude Agent SDK. It works in a checkout of `main` on the branch `work/<package
   id>`. It follows the worker brief for one phase: the design input, or the build with its design output. Its step
   has no GitHub token. It commits and does not push.
3. **Hand-in.** The run writes the package file into the issue body, with one more version row. It sets
   `se:wait-input` or `se:wait-output`. It comments the agent's report and the cost in dollars. The run's summary
   links the issue.

A design input leaves no branch. The issue body holds it, and the build starts from the body: the run commits the
blessed text as the first commit of `work/<package id>`. Only a build pushes that branch, and the body then names
it. Two cases keep a branch earlier: a design input that is too long for an issue body, and a stopped run with
commits.

A build ends in a pull request from `work/<package id>` to `main`. The hand-in comment and the run's summary link
it. The run starts the workflow `check` on the branch, because a pull request that a workflow opens starts no
workflow by itself. The integrator merges the pull request after the person blesses the output. GitHub deletes the
branch at the merge.

A run that does not finish gives the card its earlier state and says why. "Stopped" means the ceiling was
reached, the agent failed, or the package file is not in shape. "Released" means the credits ran out or the API
refused the sign-in.

The repository is public, so anyone can comment. The agent gets the card and the comments of the owner, the
members and the runner. The other comments are left out and counted.

## Set it up

Only the person does these steps. Without a sign-in to the Claude API, every run is a dry run: it names the card
it would claim and writes nothing.

1. In claude.ai, open Settings, Billing, "API credits". Link the plan to a Console organization. The plan's
   monthly API credits arrive there. They expire each month, and they are never charged to the plan.
2. In the Console of that organization, open "Get API key". Choose "CI pipeline", then GitHub Actions. The
   Console then trusts GitHub's identity token, so no key is stored.
   - Give the owner of the repository, and the repository where only one is to sign in.
   - Allow the events `schedule` and `workflow_dispatch`. A rule for push events only refuses the hourly run and
     the run by hand.
3. In the repository, open Settings, "Secrets and variables", Actions, tab Variables. Add the values that the
   Console names. `ANTHROPIC_FEDERATION_RULE_ID` and `ANTHROPIC_ORGANIZATION_ID` are necessary. Add
   `ANTHROPIC_SERVICE_ACCOUNT_ID` and `ANTHROPIC_WORKSPACE_ID` if the Console gives them. These are identifiers,
   not secrets. Repository secrets of the same names work too.
   - The other way is a key: choose "Somewhere else" in the Console and add the repository secret
     `ANTHROPIC_API_KEY`. Where both are set, the workflow uses the identity token.
4. In the repository's Actions tab, choose `card-runner` and "Run workflow" with `dry_run` ticked. The run's
   summary says "the API answers", or why the API does not.
5. To work one card, start a run by hand with `dry_run` unticked. Give an issue number to choose the card; a card
   named by hand needs no mark. This works one card and starts nothing more.
6. For the pull requests, open Settings, Actions, General in the repository. Under "Workflow permissions", tick
   "Allow GitHub Actions to create and approve pull requests". Without it, a build is still handed in, and its
   comment says that no pull request was opened.
7. To start the hourly cycle, add the repository variable `SE_CARD_RUNNER` with the value `on`. Each hour, one
   run then works one card. To stop the cycle, give the variable another value.
8. Put the label `se:for-runner` on each card that the runner is to work.

| Repository variable | Default | What it sets |
|---|---|---|
| `SE_CARD_RUNNER` | not set: only a run by hand works a card | `on`: the hourly run works a card |
| `SE_RUNNER_TAKES` | `marked`: only cards with `se:for-runner` | `all`: every startable card, the marked ones first. A run by hand can choose this for itself. |
| `SE_RUNNER_BUDGET_USD` | 100 | A ceiling against a run that does not end, not a price or a target. A run costs what it uses. The agent is not told the number. |
| `SE_RUNNER_MODEL` | `claude-opus-5-5` | The agent's model |
| `SE_RUNNER_EFFORT` | the model's own | The agent's effort |
| `SE_RUNNER_BASE` | `main` | The integration branch |
| `SE_RUNNER_SE` | on | `off`: the agent runs without SE's plugin |

To switch it off, set `SE_CARD_RUNNER` to another value, remove the sign-in's variables or secret, or disable the
workflow.

## What the spike showed, and what is open

- The agent signs in with GitHub's identity token. Shown for a run of minutes; open for a run of hours. The API
  takes each identity token once, so the workflow renews the file every 15 seconds.
- The Console counts the Agent SDK's requests against the plan's API credits. The person reads this in the Console.
- What a design input and a build cost in dollars. The hand-in comments say it. Design inputs cost under one
  dollar each. The first build, of a card with an estimate of 60 minutes, cost a little over one dollar.
- SE's plugin loads in the agent. Shown: the workflow installs Claude Code as a program first, because SE's
  installer registers the plugin only for a harness that it finds. Each report says whether the plugin was loaded.
- SE's guard lets the agent write only inside the repository. So the agent's work folder is `.card-runner` in
  the checkout, and Git leaves it out.
- The Actions token can push the card's branch and open the pull request, and the run starts the check. Shown.

Known limits:

- The cycle works one card each hour, and no more.
- The runner's machine has no Playwright. An agent that needs it for the cockpit's tests installs it in its run.
- An `se:sent-back` card is not taken.
- The design phase always ends at the person's review, also with nothing for the person.
- A job ends after six hours at most.
- The runner does not merge. The integrator merges the pull request of a blessed output.
