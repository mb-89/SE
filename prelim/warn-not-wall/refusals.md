# Where SE refuses an agent, and what comes in its place

**Corrected on 28 December, 11:44 UTC:** main is dev. The person, as the dispatcher quotes them: "You can push anything on main because main is dev, except if it has errors or criticals. And only what goes on release has to be cleaned up." So R5, R6 and R16 look at open findings alone, and not at who pushes or whether a yes is there.

Bottom line: 20 places keep refusing, because something would go into the outside world or would count as the yes of the person. 32 places warn from now on. All other refusals are no judgement: SE cannot do what was asked.

Read in the code at `33c1ed365` (the package `provisional/all-decided`), on 28 December. Nothing was run. The base is the word of the person of 28 December, 11:20 UTC, as the integrator passed it on: "We don't really block. [...] usually the only place we block is when something goes into the outside world. Everywhere else we just warn."

**How to read it.** Each place has an ID for the builder. "Outside" says whether the place guards the outside world: a push, a release, a write to GitHub, a secret or a private word that goes out, money for a paid run. "Doubt" marks a choice of an agent. Each such choice is **provisional**, with the other answer beside it.

## Start here: what the builder does first

1. The default. `guard/check` takes a rule with no level as a wall (`level` in `se/internal/guard/verdict.go`, `cmp.Or(…, LevelBlock)`). Turn the default to `warn`, and give the rules of part A `level: block` in their manifest.
2. **A value that is no level** is a wall today (DEC-7d). Then: the default of the rule, and a warning that names the bad value.
3. **`settings/effective` cannot be read:** each rule keeps the default of its manifest, as today.
4. The way of a warning is there: the hook gives `out.Context = v.Reason` (`se/internal/agent/bridgehead/bridgehead.go`), so it comes with the answer of the same call.
5. The line reader looks into a shell inside a shell, a loop and a substitution already (`shell.Runs`). So the rules of part A see `bash -c "git push --force"` also when W7 only warns.

## A. Keeps refusing (20)

| ID | Where | What it refuses | Outside | What would be lost with a warning alone |
| --- | --- | --- | --- | --- |
| R1 | `process/module.yaml`, `git.force-push` | a push that overwrites a branch on the remote | yes, a push | the commits of another worker on GitHub |
| R2 | same, `git.no-verify` | `git push --no-verify` | yes, takes the check of a push away | an error or a secret goes out unseen |
| R3 | same, `git.hooks-path` | another hooks folder, for one command or for good | yes, the same | the same, for each later push |
| R4 | same, `git.push-release` | a push of the release branch or of a tag by hand | yes, a release | a release that nobody said yes to |
| R5 | same, `git.push-dev` | a push of the default branch by hand, **only while an open finding of the level error or critical stands in the joined state**; the answer gives the counts and the names. Today: always, in a project without the flow | a push; main itself is dev | broken work in main |
| R6 | same, `git.flow-merge` | in a project of the flow: a push to main, `gh pr merge`, the merge call of the API or of a GitHub tool, **only with an open error or critical finding, as R5**. A merge without a yes says "provisional" in its commit, and no record says "blessed". Today: always | a merge; main itself is dev | broken work in main. **Provisional.** Other answer: the merge waits for the yes |
| R7 | same, `card.direct-write` | the text of a card written to GitHub around its checks | yes, a write to GitHub | a broken card on GitHub. **Doubt, provisional:** it can be undone there. Other answer: warn |
| R8 | same, `acts.reserved`, the acts `work/bless`, `plan/bless`, `gate/verdict` | an agent gives the yes on an issue, a plan or a gate | the yes of the person | a yes that they did not give |
| R9 | same, the act `release/confirm`; `land/release.go`, no terminal | an agent confirms a release | yes, a release | the same |
| R10 | same, the act `issue/close` (`shell/close.go`) | an issue closed by hand on GitHub | yes, a write to GitHub | open work that looks done. **Doubt, provisional:** it can be opened again. Other answer: warn |
| R11 | same, the acts `work/backlog`, `work/unbacklog` | an agent moves an item into or out of the backlog | yes, it writes the label on GitHub | work that nobody sees any more. **Doubt, provisional.** Other answer: warn |
| R12 | `settings/module.yaml`, `settings.agent-change`, only its patterns `se hook` and `se-hook` | an agent calls the hook as if the harness did, so its text counts as typed by the person | the yes of the person | a forged yes. **Doubt, provisional:** it goes nowhere outside by itself. Other answer: warn, and take no yes from a hook that an agent called |
| R13 | `agent/typed/senders.go`, `Sender` | a message or a timer that sends a line `/se:…`, which SE would take as typed by the person | only for an act of R8 or R9 | a forged yes. For each other command it warns (W30). **Provisional.** Other answer: warn always |
| R14 | `land/dev.go` and `land/work.go`, `se push` (chk-048) | a push with an open error, a red test, a handover, or a page made from an item | yes, a push | broken or private work on GitHub |
| R15 | `land/card.go` (chk-056) | in a project of the flow: `se push` from a branch that is no card's | yes, a push | work on GitHub that no card names |
| R16 | `land/dev.go` (vc-011), `se push` on the default branch | a push to main with no work branch, **only with an open error or critical finding, as R5**. Today: always | a push; main itself is dev | broken work in main |
| R17 | `land/release.go` (chk-052, chk-064, chk-078, chk-079) | a release with changes that are not committed, with an open finding, or with a red or unfinished suite | yes, a release | a broken release |
| R18 | `private/private.go` (vc-034, vc-032) | a raw note that leaves the machine; any text, while the list of private words does not read | yes, a private word | private words on GitHub, which nobody gets back |
| R19 | `.claude/settings.json` of the repository SE, not SE itself | `flow.html bless`, `send-back`, `park` and `urgent` by an agent | the yes of the person | a yes that they did not give |
| R20 | `learn/notes/collect.go` (lrn-007) | an agent reads the list of the open notes of the person | yes, private words go to the provider of the model | words that nobody gets back. The integrator decided this on 28 December, provisional. Other answer: warn. It was W31 |

**A push passes only what R14 says, at each way in alike:** `se push`, a plain `git push`, the merge of the flow. Warnings never stop it. An error in a file stops no edit, no commit and no step. It stops the push. That is today's way, and it stays.

## B. Warns from now on (32)

The number W31 is empty: that place is R20 now.

The warning comes with the answer of the same call. "Undo" says how the loss is found and taken back.

### B1. Rules of the sentinel (`guard/check`)

| ID | Where | What it refuses today | What may be lost, and undo |
| --- | --- | --- | --- |
| W1 | `process/module.yaml`, `git.dev-branch` | warns already | nothing new. The commit stands on the main branch here; `se push` takes nothing from there |
| W2 | same, `git.handover` | a commit that adds a handover file | the file is in Git here. R14 stops it at `se push`. **Hole:** a plain `git push` of a work branch looks for no handover (part D) |
| W3 | `sedoc/module.yaml`, `templates.home` | a commit that adds a page made from an item | an old page in Git. R14 stops it at `se push` |
| W4 | `checks/module.yaml`, `files.outside` | a write outside the repository | **no undo, see part C** |
| W5 | same, `files.link-outside` | a link in the repository to a file outside | a later write goes through the link: **see part C** |
| W6 | same, `tests.direct` | `go test`, `pytest`, `npx jest` by hand | time, and the results are not kept |
| W7 | `process/module.yaml`, `shell.nested` | a shell inside a shell | a changed quote or `$`. The result of the command shows it |
| W8 | same, `shell.inline-code` | code in a quoted argument | the same |
| W9 | same, `shell.ps-expanding` | `$` or a backtick inside double quotes in PowerShell | a changed text |
| W10 | same, `shell.here-string` | a here-string that expands | a changed text |
| W11 | same, `shell.long-text` | long text in an argument | a changed text. It can go to GitHub so (`gh issue create --body`); there it can be edited |
| W12 | same, `shell.wrong-shell` | the syntax of the other shell | the command fails by itself |
| W13 | same, `shell.old-shell` | Windows PowerShell 5.1, `cmd.exe` | broken quotes |
| W14 | same, `shell.unparsed` | a line that the guard cannot read | the rules of part A do not see what the line runs. **Provisional:** it warns, but refuses where the raw text holds `push`, `gh ` with `merge` or `close`, `/merge`, or `core.hooksPath`. Other answer: warn always, and let the hook of Git (#3030) stop the push |
| W15 | same, `tools.replaced` | warns already | nothing new |
| W16 | `settings/module.yaml`, `settings.files` | an edit of `se.yaml` or of `.se/sessions/` by hand, also from a folder outside the project (`Foreign`) | the reason is missing. SE writes the record from the difference: who, when, the old value, "no reason given". For the settings of the exception it refuses (`change-request.md`) |
| W17 | same, `settings.agent-change`, `se config set` and `reset` | an agent changes a setting | nothing: the change is recorded, and one word undoes it. It is no warning either, but a line in the record |
| W18 | `checks/module.yaml`, `no-example` | nothing: no code uses this rule. `requirement.example` (chk-001) warns | nothing. Take the rule out |

### B2. Commands of SE

| ID | Where | What it refuses today | What may be lost, and undo |
| --- | --- | --- | --- |
| W19 | `settings/cfg.go` (cfg-006), `se cfg set` in the chat and with `--project` | an agent changes a setting | as W17. Record it as `by: agent`: today `Long` writes `by: person` always |
| W20 | `settings/renew.go` (cfg-006), `se cfg renew` | an agent renames old keys of `se.yaml` | nothing: the file is in Git |
| W21 | `state/config.go` (cfg-006), `se config set` and `reset` | the same as W19, in the older command | the same |
| W22 | `cli/confirm.go` (cli-009, cli-010) and `guard/rung.go`, the acts `cfg/set`, `cfg/renew` | a reserved act with no terminal | nothing, for these are no reserved acts any more. The y in a terminal stays for R8 and R9 |
| W23 | the same two places, the act `doc/trust` | an agent trusts the code of a template module | the code of a stranger runs on the machine: **see part C.** **Doubt, provisional.** Other answer: the person says yes |
| W24 | `state/checkpoint.go` and `vc/checkpoint.go` (vc-011) | `se <step>` on the default branch | nothing: main is dev. The commit stands on main here, and the push looks at its findings |
| W25 | `state/config.go` (vc-011), `se config set --project` on the default branch | the same | the same |
| W26 | `state/checkpoint.go` (cfg-042) | the end of a step whose output lacks something | nothing, if it is built so: SE commits the output, the step **stays not done**, and the answer names what is missing |
| W27 | same (cfg-043) | the end of a step whose tests do not do what the step needs | the same. The commit gets no line that the tests passed |
| W28 | `state/manifest.go` (cfg-044) | the end of a step while the README does not name the list of the documents | the same |
| W29 | `state/checkpoint.go` (doc-119) | the end of a step with a page made from an item | as W3 |
| W30 | `agent/typed/senders.go`, for each command that is not in R13 | a message that sends `/se:cfg …` or the like | the log says "typed by the person", and an agent wrote it. Record it as the act of an agent |
| W32 | same (lrn-010, lrn-001) | the end of a notes report with empty entries | nothing, if it is built so: SE files the filled entries and **deletes only those notes**. The rest stay open |
| W33 | `sedoc/service.go` (doc-105, with doc-101 to doc-104) and `learn/raid.go` (lrn-013, a high risk with no tripwire) | a document or a risk with a wrong or a missing value | nothing: it is written as a draft, with an open finding for each field. A document that would not read at all is refused (part E) |

## C. Warnings after which nobody can undo it

These warn as well. The person sees this list, for here a warning can come too late.

| What an agent can then do | Rule | Why it cannot be undone |
| --- | --- | --- |
| Overwrite or delete a file outside the repository, such as in the home folder, or in a project without Git | W4 | no Git holds the old file |
| The same through a link that an agent made in the repository | W5 | the same |
| Trust the code of a template module, which then runs | W23 | what ran, ran. The trust itself can be taken back |
| Change files that Git ignores, such as `.se/sessions/` or the notes | W16 | no Git holds them. The log of SE names the change of a setting, not of another file |

**Provisional, to make it smaller:** before such a write SE copies the old file to its own folder of the temp folder and names the copy in the warning. It works for the tools that write a file, and for a plain `rm` or `>` of the shell. A program that writes by itself is not seen. Other answer: no copy, the warning alone.

**No rule sees these today, and none is planned here:** a delete of a file in the repository that was never committed (`git clean`, `rm`, `git reset --hard`); a program that writes outside by itself.

## D. The outside world with no check today: open

The survey looked for walls and found these gaps. The build of "warn, not wall" closes none of them, but the new rule rests on them: with fewer walls inside, the wall outside has to hold. The last column says who takes each one, as the integrator decided on 28 December, provisional.

| Gap | What there is | Who takes it |
| --- | --- | --- |
| Private words and secrets | `private` cleans the report of a retro and refuses a raw note. No rule looks at `git push`, `gh issue create`, or a commit message | #2902, after #3030. It weighs more now |
| Money for a paid run | nothing in SE. Only SE's own tests ask for `SE_PAID=1`. `se bench --agent` and `se showcase` start an agent with no question | open. It waits for the word of the person on paid agents |
| A plain `git push` of a work branch | R1, R2 and R3 look at it. No check for errors, handovers or red tests | open. The hook of Git in #3030 (`se/internal/guard/hook.sh`) is the place, and since the correction it has to give R5 and R6 too. It looks at main, the release branch, tags and a forced push so far |
| No verdict | a call passes when SE gives no answer in time or is down (DEC-U84), a push too | open, and it stays as today. Other answer: the hook of Git refuses a push when SE does not answer |

## E. No judgement: SE cannot do what was asked

These keep saying no, for there is nothing to do in their place. In the register they are the entries with `fixed:` and one of these reasons:

| Reason in the register | Entries | Examples |
| --- | --- | --- |
| the command stopped here, and nothing after it ran | 146 | a conflict of Git, a closed change, no answer of the remote |
| what the command needs is not there | 50 | no such file, step, setting or test |
| the request lacks what SE needs to do it | 45 | a missing argument, an empty note, a decision without its options |
| the part that answers cannot go on | 33 | the hub does not start |
| SE cannot read what it needs | 23 | a file that does not parse |
| nothing was written, so there is nothing to go on with | 12 | the disk refuses the write |

Some entries under these reasons are judgements all the same: chk-048, chk-056, chk-064, chk-078, chk-079, vc-011 (part A or B), cfg-042, cfg-043, cfg-044, doc-105, doc-119, lrn-010, lrn-013, vc-034 and vc-032. The entries "only the person decides this" are cli-009, cli-010, cfg-006, prc-010, doc-109 and lrn-007 (parts A and B), and two that belong here: doc-108 (below) and vc-029, where GitHub gives no right.

Four that look like a judgement and stay here:

- **cfg-005, a project setting or a guard with no reason.** The reason is an argument that is missing, and the record needs it. **Provisional.** Other answer: SE takes the change, writes "no reason given" and warns.
- **cfg-010, a name that fits many settings, without `--batch`.** SE cannot tell which one is meant (F11.a).
- **agt-010, agt-011, agt-012.** SE deletes a note only after it saw it on the page of the notes. It refuses its own delete, not an act of the agent.
- **doc-108, the code of a module that nobody trusts.** It does not run. The remedy, `se trust`, is open to an agent then (W23), so it is a step and no wall.

## F. On branches that are not in the package

A builder meets these when the branches join.

| Branch | Rule | Then |
| --- | --- | --- |
| `3030-on-package` | `git.record`: records of SE, such as `SE-Step` or `SE-Fits`, written by hand into a commit | refuse for a line that says a yes of the person (`SE-Blessed`, `SE-Blessed-By`), warn for all else. **Provisional** |
| `3030-on-package` | the hook of Git for a commit: `git.dev-branch` | warn, as W1 |
| `3030-on-package` | the hook for a push: `git.force-push`, `git.push-release`; a write to `.git/hooks/`, a word that hides the marks of the session, `git send-pack` | refuse: R1 to R4 |
| `3030-on-package` | the same hook, `git.push-dev` | refuse only with an open error or critical finding: R5 |
| `3030-on-package` | `git commit --no-verify` | warn: a commit goes nowhere outside |
| `3030-on-package` | "a call without a verdict is refused" in three cases | warn, but for an act of part A: **provisional** |
| `3030-on-package` | cfg-053 `settings.changed` | falls away: the change is recorded, by W16 |
| `settings-on-package` | cfg-053 `settings.ask`: a question to the person with a number, before an agent changes a setting | falls away, but for the settings of the exception. There it is the way to a yes |
| `2985-now` | `shell.own-terminal`: a program that gives the agent a terminal of its own | refuse only for an act of R8 or R9, else warn. **Provisional** |
| `2985-now` | `steps.decided`: the file with the words of the person on a step (`docs/gates/decided/`), written by an agent | refuse: it is a yes in the name of the person. **Provisional** |
| `2903-on-package` | `git.retro`: a commit adds a private report of a retro | warn at the commit, stop at the push, as W2 |
| `gates-on-main` | doc-120: two fields that do not fit together | warn, as W33 |

The flow tool (se-flow) refuses acts too, such as a bless by a session, a hand-in with an open check, or an edit of a design with a yes. It is another repository and not in this list.

## What this survey did not do

- It read the code and ran nothing. The counts of part E come from the register of errors.
- The refusals inside the pages and the installer (`RUNME`) were read by their texts alone. All of them fell under part E.
- The person decided some of these walls before. `change-request.md` names those decisions.
