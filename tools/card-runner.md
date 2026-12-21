# The card runner

The card runner is one agent that works one work package on API credits, with no session. A GitHub Actions
workflow starts it on a schedule, and each run that hands a card in starts the next:
`.github/workflows/card-runner.yml` runs `tools/card_runner.py`.

It began as a spike. Real runs have written design inputs and built one card to its pull request. The tests
cover the claim and the hand-in against a GitHub in memory. RUN1 built pulling by box, `se:with-person`, the
chain, the trivial path and the merge of a blessed output.

## For an integrator or an SE agent

Agents pull their own cards (RUN1, 20 Dec). The runner is the API box. A cloud session is the cloud box, and it
takes its card with the same rule: `python3 tools/card_runner.py take --box cloud --session <its address>`. The
runner is in no session list, and no session can send it a message. All it says is on the issue.

- **What either box takes.** One card at a time: an open `se:package` issue with no open blocker and without
  `se:parked`. A blessed design input (`se:input-blessed`) goes first, then a card with no state. Each goes in
  issue order. Neither takes an `se:sent-back` card.
- **A design is written only on a card in the template** (PS2.10): a card with the chapter `## Overview`. A
  card in the old form waits for the sweep (RUN3). A blessed design input is built in either form. A card
  named by hand is taken in either form.
- **`se:with-person` keeps a card from the runner.** The card's next phase needs the person while it runs. A cloud
  session may take it; the runner does not. The label is used sparingly: most cards have no tag and go to either
  box. At each hand-in the runner sets it for the next phase in two cases. A line of the chapter is red, or more
  than a third of its lines are not green. Or the agent writes `with-person: yes`. Otherwise it removes the label.
- **How you see a runner's card.** The card has the label `se:runner` beside its state (`se:design` or
  `se:build`). A comment starts "Claimed by the cloud runner" and links the run. The comments come from
  `github-actions[bot]`. A card a session took has its state label and a comment "Claimed by a cloud session".
- **Leave a claimed card alone.** Do not start a worker for a card with `se:runner` or with a working state. Do not
  change its labels. Do not push to its branch, `work/<package id>`. The card counts against the worker limit.
- **Take a card only through `take`,** so the claim and the check happen in one step.
- **The trivial path.** The run flags `design_trivial` and `implementation_trivial` in the card's front matter
  are the trivial mark of each phase. Only the person raises one: in the plan, or at the bless of a design
  input whose front matter raises `implementation_trivial`. The runner never raises one. A phase whose flag was
  true before the run, and that passes every gate, needs no review: the runner blesses it ("Blessed by the cloud
  runner") and the next phase starts. A trivial build's pull request merges itself when its check is green.
  The gates: the agent keeps the flag; the run raises no flag; every line of the phase's chapters is green; D2
  is `no`; and for a build, no deviation, no file outside `where`, and auto-merge allowed where the base
  requires the check `check`. One gate that fails drops the mark for this phase, and the phase goes to the person.
  The hand-in comment then says "Trivial mark dropped by the cloud runner" and why.

Each run ends with one comment on the card. Its first words say what you do next.

| The comment starts | The card then | What you do |
|---|---|---|
| "Handed in by the cloud runner" | Waits for the person (`se:wait-input` or `se:wait-output`). The body holds the package file. After a build it names the branch, and the comment links the pull request. | Nothing until the person answers. The pull request merges itself at the person's bless. |
| "Blessed by the cloud runner" | A trivial phase passed every gate: `se:input-blessed`, or `se:output-blessed` with auto-merge on. Its machine line holds the hash of the part it blessed, so an edit of that part stops the next phase. | Nothing. The cockpit counts it as a bless. |
| "Merging by the cloud runner" | The output is blessed: its pull request merges itself when its check is green, or is merged. The merge closes the issue and deletes the branch. | Nothing. Where the check stays red, fix the branch. |
| "Stopped by the cloud runner" | Has its earlier state again and the label `se:with-person`. The branch can hold partial work. | Take it over with a session. The runner does not take this card again. |
| "Released by the cloud runner" | Has its earlier state again. | Nothing. The credits or the sign-in ended the run, and a later run or a session takes the card. |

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

A build ends in a pull request from `work/<package id>` to `main`, with "Closes #N". The hand-in comment and the
run's summary link it. The run starts the workflow `check` on the branch, because a pull request that a workflow
opens starts no workflow by itself. The pull request merges itself once the output is blessed (RUN1): at once for
a trivial build, else at the person's bless. The bless sets `se:output-blessed`; that label event starts the job
`merge`, which turns on GitHub's auto-merge, and the watchdog does the same for each blessed output it finds.
Where `main` requires the check `check`, GitHub merges when it is green. Where `main` requires no check,
auto-merge would not wait for one, so the merge step of a later run merges the pull request once its `check` is
green. The merge closes the issue and deletes the branch. A merge GitHub refuses is in the run's summary, and the
integrator merges by hand. The person reviews on the issue, never on GitHub.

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
   - Allow the events `schedule` and `workflow_dispatch`. A rule for push events only refuses the scheduled run and
     the run by hand.
3. In the repository, open Settings, "Secrets and variables", Actions, tab Variables. Add the values that the
   Console names. `ANTHROPIC_FEDERATION_RULE_ID` and `ANTHROPIC_ORGANIZATION_ID` are necessary. Add
   `ANTHROPIC_SERVICE_ACCOUNT_ID` and `ANTHROPIC_WORKSPACE_ID` if the Console gives them. These are identifiers,
   not secrets. Repository secrets of the same names work too.
   - The other way is a key: choose "Somewhere else" in the Console and add the repository secret
     `ANTHROPIC_API_KEY`. Where both are set, the workflow uses the identity token.
4. In the repository's Actions tab, choose `card-runner` and "Run workflow" with `dry_run` ticked. The run's
   summary says "the API answers", or why the API does not.
5. To work one card, start a run by hand (`dry_run` is unticked by default). Give an issue number to choose the
   card; a card named by hand is taken even with `se:with-person`. A run that hands a card in starts the next run.
6. For the pull requests, open Settings, Actions, General in the repository. Under "Workflow permissions", tick
   "Allow GitHub Actions to create and approve pull requests". Without it, a build is still handed in, and its
   comment says that no pull request was opened. In Settings, General, tick "Allow auto-merge". A ruleset of
   `main` that requires the check `check` makes the merge wait for it at once; without one, the routine run
   merges a blessed pull request whose check is green.
7. To start the cycle, add the repository variable `SE_CARD_RUNNER` with the value `on`. The scheduled run then
   starts the chain. Each run that hands a card in starts the next one, until no card is left for the runner.
   GitHub starts the scheduled run every few hours, not each hour. To stop the cycle, give the variable another
   value.
8. Put the label `se:with-person` on a card whose next phase needs you while it runs. Leave it off otherwise.

A claim is a lease (20 Dec). Every scheduled run first marks each card the runner holds `se:suspect`, even
while the cycle is off. The job that works the card clears the mark every five minutes while it lives, and
keeps one heartbeat comment on the card with the agent's last steps. A card still suspect at the next
scheduled run was left by a dead job: it goes back to its queue, and its branch may hold partial work. The
second time on the same card, it gets `se:with-person`. A run claims a card only once it is set up, right
before the agent starts, and an older card branch gets the base merged in first. A run whose job died
still starts the next one; after three failed runs in a row the chain stops until the next scheduled run.

| Repository variable | Default | What it sets |
|---|---|---|
| `SE_CARD_RUNNER` | not set: only a run by hand works a card | `on`: the scheduled run works a card |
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

- The runner works one card at a time. The chain starts the next card at once.
- The runner's machine has no Playwright. An agent that needs it for the cockpit's tests installs it in its run.
- An `se:sent-back` card is taken again for the phase the person sent back. After the second send-back in a
  phase it gets `se:with-person`: a session or the integrator takes it, else the person.
- A job ends after six hours at most.
- The runner never merges by itself: GitHub's auto-merge does, once the required check is green.
