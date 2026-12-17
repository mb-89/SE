---
id: PS3.1
title: Sentinel before every action
group: PS3
serves: [F51.a, DEC-7f, Q3.a]
in: [ST1.1, MSG1.3, LOG1.1]
where: [se/internal/guard/verdict.go]
estimate_min: 120
---
# PS3.1 Sentinel before every action

Outcome: before any actor does an action through any door, one sentinel says yes, yes with a warning, or no with
cause and remedy. Each module brings its own sentinel rules, and a new module's rules apply with no other change.

## For the person

Answer to your note: done as you asked. The one part before every action is the sentinel. Each module's manifest
holds its sentinel rules with their match patterns. The shared folder `se/process/guards/` is gone. Each rule has a
level `off`, `warn` or `block`; `git push --no-verify` ships at `warn`.

See "Design output", "For the person", for what you accept.

## Changes at send-back

The person sent the built output back in chat:

- Name: the one part that stands before every action is the **sentinel**. The entries each module brings are
  **sentinel rules**. A monitor (CK1.3) is a different thing: it looks at the work after a change and gives findings.
- Patterns in the module: each module's manifest holds its sentinel rules with their match patterns, next to name,
  help, expectation and remedy. The shared folder `se/process/guards/` goes. A new module's rules join the
  sentinel's combined list without any other change.
- Levels: each rule has a level `off`, `warn` or `block`. The module gives the default; the setting overrides it,
  and is registered from the manifest as today. `warn` lets the action through and tells the agent why.
- `git push --no-verify` stays possible. Its rule ships with the default `warn`.

A new hard rule applies too: DEC-U88, a module brings everything; the core names no module and relies on none.

## What the package does

It builds the sentinel: the Process steps element's answer to `guard/check`. The ask is an `action` from any actor,
through any door. The answer is a `verdict`: allowed; allowed with a warning that says why; or refused with cause,
expectation, remedy, the rule's name and the command that switches the rule off.

The sentinel joins the sentinel rules of all manifests into one list. A rule matches by its patterns, or by code
(the shell rules of SH1.1). The level of a rule comes from the setting `guard.<name>`, else from its manifest. Each
refusal, each warning and each let-through by a rule that is off is a line in the log.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Package `se/internal/guard` (the card's `where`), file `verdict.go`. It answers `guard/check` as the instance `process`. It does not know the door: hook, ACP, shell, page and typed are the same to it. | Prelim PS3 D1: one verdict for any actor. The doors are AB4 and SH1.2. | One sentinel per door. A rename of the Go package: the card's `where` names it. |
| R2 | A sentinel rule lives in one place: the `sentinel` list of its module's manifest (ST1.1). A rule has `name`, `help`, `level`, `match`, `expectation`, `remedy`. Each `match` entry is a `pattern` and its `cause`. The field `guards` and its `refuses` (words for people) go. | The person: "the patterns have to go into the module". DEC-U88. Each fact once. | Patterns in a shared folder: the person sent it back. One `cause` per rule: the causes of the patterns differ. |
| R3 | The sentinel joins the rules of every manifest it is given (`Join`). `New` gives the manifests built into SE; `NewFrom` takes any list. The registry checks each rule at load: a name once over all manifests, a known level, a cause for each pattern. | A new module's rules join with no other change (the person). The registry checks manifests already. | A second check of the rules in the sentinel. |
| R4 | `match` keeps the syntax of blocklist/1 (ported from `checks/blocklist.go`): the program, then the subcommand after git's own options, then each later word in order anywhere after it. `*` is any word that is no option. A long option also matches an abbreviation longer than half of it, and an option with `=value`. `+*` is a word that starts with `+` (a forced refspec). | The syntax works and has tests. | A new pattern language. |
| R5 | Levels: `off` lets the action through; `warn` lets it through, with cause, expectation, remedy and a reason that says why; `block` refuses. A rule without `level` is `block`. A setting value that is no level is `block` (fail closed, DEC-7d). | The person: "it makes sense to add a warning level". | `on` and `off` only. Accepting `on` as `block`: no backwards compatibility (DEC-U66). |
| R6 | The setting key stays `guard.<name>`, values `off`, `warn`, `block`, the default from the manifest's level. Settings registers it from the manifest, as before. | The chapter 6 contract names `guard.<name>` and `guard/check` (examples "every guard off", "a guard off for the project"). | Rename the key to `sentinel.<name>`: a contract change, see Open. |
| R7 | The rules of PS3.1: `git.force-push` (block; `git push --force`, `-f`, `--force-with-lease`, `+*`), `git.no-verify` (**warn**; `git push --no-verify`), `git.hooks-path` (block; `git -c core.hooksPath`, `git config [set] core.hooksPath *`), in `process.yaml`. `tests.direct` of CK3.1 (block; `go test`, `pytest`, `npx jest`) moves from `se/process/guards/programs.yaml` to `checks.yaml`, the manifest CK3.1 names. | The person: "If you ever want to push something, we should have the option to". CK3.1 S6 says the Checks manifest registers `tests.direct`. | `git.no-verify` at block. |
| R8 | When several rules match: the first rule at `block` refuses. Else the first rule at `warn` gives the verdict. Else the first rule that is `off` gives it. | A block must not hide behind a warning. | The first match wins, whatever its level. |
| R9 | The log: a refusal is `kind: finding`, text `<rule> <tool> <args>`. A warning is `kind: finding`, text `<rule> (warn) <tool> <args>`. A let-through by a rule that is off is `kind: override`. An action that no rule matches is not logged. | Prelim PS3 D6, F51.d. A log line per tool call floods the log. | A new log kind `warning`: a contract change. |
| R10 | The hook door (AB4.1, `hookclient`) passes a warning to the agent: a verdict with `allow: true`, a rule and a cause gives the reason as the context of the tool event. | "warn tells the agent why". Without it the door drops every allowed verdict silently. | Leave the door to a later package: then `warn` is the same as `off`. |
| R11 | A refusal and a warning carry `override`: `se cfg set guard.<name> off --why "<why>"`. | DEC-U6: the override is a setting. | |
| R12 | Kept from the first build: shell rules first, then each simple command of a shell line against the patterns (`shell.Commands`). An `act` without proof is refused; with proof it passes here (the rung is PS3.5). An unknown actor is refused by the hub. `paths` are not matched. | Unchanged by the send-back. | |

## Interfaces

| Way | Who calls | Through | Messages |
|---|---|---|---|
| `guard/check` | a door (hook, ACP, MCP, shell, page) | the hub, instance `process` | ask `action` (actor, via, tool, args, paths, act, proof); answer `verdict` (allow, cause, expectation, remedy, reason, guard, override) |
| `settings/effective` | the sentinel reads | the process model on the hub | `settings` (key `guard.<name>`, value `off`, `warn` or `block`, origin, by) |
| `install/record` | the sentinel reads | the process model on the hub | the installed pwsh version for the shell rules |
| `log/append` | the sentinel calls | the hub | ask `log` (session, kind, text); answer `answer` |
| manifest `sentinel` | a module brings | its manifest YAML (`template: manifest/1`) | rule: name, help, level, match (pattern, cause), expectation, remedy |
| hook context | the hook door gives the agent | Claude Code `hookSpecificOutput.additionalContext` | the reason of a warning |

## Tests

Contract (`se/internal/guard/contract_test.go`, instance `process`, fake hub):

- C1 answers the example "a force push by the agent".
- C2 refuses the error case "an unknown actor or a missing proof"; C3 refuses "a missing proof"; nothing is written.
- C4 refuses a newer major version.
- C5, C6 `log/append`: the asks are within assume; the answer of "an operation" is taken.
- C7 to C9 `settings/effective`: the default gives each rule the level of its manifest (`git.no-verify` warn, the
  others block); the example "a session setting" is read; a newer version is refused.

Element (`se/internal/guard/verdict_test.go`):

- V1 `TestBlockedActionHasCauseExpectationRemedy`: each pattern of a rule at block is refused with the texts of its
  manifest and the override; `tests.direct` included.
- V2 `TestForcePushInAShellLine`, V3 `TestShellRulesFirst`: unchanged.
- V4 `TestSwitchedOffGuardLetsThrough`: a rule off in the session lets through with one override line.
- V5 `TestMatchSyntax`: unchanged.
- V6 `TestNewModuleRuleJoins` (new): a manifest of a new module, given with the built-in ones, adds a rule at block
  and one at warn; both apply, with no other change.
- V7 `TestAllowedActionNotLogged`, V8 `TestActWithProofAllowed`: unchanged.
- V9 `TestWarnLetsThroughAndTellsWhy` (new): `git push --no-verify` passes with cause, expectation, remedy, the
  reason and one finding line marked warn.
- V10 `TestLevelSettingOverrides` (new): the setting raises warn to block and lowers block to warn; `on` blocks.

Others: `registry` (the `sentinel` field: level, pattern without cause, the old `refuses` refused, a rule declared
twice), `settings` (each rule resolved), `testsel` (S6 reads `tests.direct` from the Checks manifest),
`hookclient` T2b `TestAWarningReachesTheAgent`.

## Red

First build: the tests ran on stubs that compile (`Check` allowed all, `Match` and `Load` found nothing, `Commands`
gave nothing). Each failed for its reason, for example V1 `verdict_test.go:59: git [push --force origin main]:
&{... Allow:true ...}; want refused by git.force-push ...`. C2, C4, C8, V7 and V8 were green on the stub: the hub
refuses first, or the test asks for an allow.

Send-back: `TestAWarningReachesTheAgent` failed on the old door: `hook_test.go:136: a warning: exit 0, stdout "",
stderr ""; want exit 0 and the reason as context`. V6, V9 and V10 were written with the new manifest field. The old
sentinel does not compile against that field, so they had no separate red run.

## Open

- O1 (DEC-U88, a contract change): the wire names still say guard: the standard name `guard/check`, the verdict
  field `guard`, the setting key `guard.<name>`, the help kind `guard`. Renaming them to sentinel changes
  `contracts.cue` and the chapter 6 examples. Integrator: start it as a contract change, or keep the names?
  → mb-89/SE#2509
- O2 (DEC-U88): the sentinel calls the shell rules of SH1.1 by their Go package. These rules are code, not
  patterns. Both are parts of the process element today, so no other module is named. A module that needs a rule
  in code has no generic way in yet. → mb-89/SE#2678
- O3 (DEC-U88): `Match` knows git's own options (`-C`, `-c`, `--git-dir`). The pattern syntax has no way to say
  "skip the global options of this program". A module could bring them in a later format. → mb-89/SE#2678
- O4 (DEC-U88, before this package): all built-in manifests sit in one folder, `se/internal/registry/manifests/`,
  embedded by the registry. That folder is a shared place that lists modules. The sentinel reads it through
  `registry.Builtin`. It goes when modules register their manifests themselves. → mb-89/SE#2678

## Design output

### For the person

Answer to your note: done. The sentinel is the one part before every action; each module's manifest brings its
sentinel rules and patterns; `se/process/guards/` is gone; each rule has a level, and `git push --no-verify` warns.

1. **What you accept:** one sentinel answers every action from any actor: allowed, allowed with a warning, or
   refused with cause, remedy and the command that switches the rule off.
2. **Levels:** `block` refuses, `warn` lets the action through and tells the agent why (through the hook), `off` lets
   it through. The manifest gives the default; `se cfg set guard.<name> <level>` overrides it.
3. **Shipped:** force push and a change of `core.hooksPath` block; `--no-verify` warns; a direct `go test`,
   `pytest` or `npx jest` blocks (moved from the shared folder into the Checks manifest).
4. **Kept, for your call (O1):** the setting is still `guard.<name>` and the hub name `guard/check`, because the
   chapter 6 contract names them. A rename to sentinel is a contract change.
5. **Known gaps:** `sudo -u <user> git push -f` hides the push; `GIT_CONFIG_*` variables are not checked; only the
   hook door shows a warning to the agent so far.

What I built:

- `se/internal/registry/manifest.go`: the manifest field `sentinel` (type `Rule`, `Pattern`), the levels and their
  checks; `guards` and `refuses` are gone.
- `se/internal/registry/manifests/process.yaml`, `checks.yaml`: the rules with their patterns and levels.
  `se/process/guards/` (`git.yaml`, `programs.yaml`, `guards.go`) is removed.
- `se/internal/guard/verdict.go`: `Join` gives the combined list from the manifests; `New`, `NewFrom`; the levels in
  `Check`; the warn verdict and its log line.
- `se/internal/settings/resolve.go`: `guard.<name>` takes the values `off`, `warn`, `block` and the manifest's level
  as its default.
- `se/internal/agent/hookclient/hookclient.go`: a warning goes to the agent as the context of the tool event.
- After night's MSG1.4 merge: the hub checks each ask against `contracts.cue`, so the sentinel's own check of the
  action is gone; the settings origin is now the field `source`.
- The fixtures `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml` were written again
  with `-update`. Tests of `help`, `registry`, `settings` and `testsel` follow the new field.

How it differs from the send-back text:

- The setting key and the wire names keep `guard` (O1).
- The rule `no-example` of Checks has no pattern: the push check enforces it. A rule without `match` is allowed.
- One verdict per action: when two rules warn, the agent sees the first; the log has a line for each.

Findings, each with its issue:

- AB4 and the other doors (MCP, ACP, page): only the hook door shows a warning. `mcp/server.go` drops an allowed
  verdict. Each door should pass the reason of a warning to its actor. → mb-89/SE#2720
- SH1.1: `Rules.Check` stops at its first refusal. With that rule off or at warn, the other shell rules of the line
  are not checked. → mb-89/SE#2721
- SH1.1: `strip` keeps the value of an option of `sudo`, so `sudo -u me git push -f` is not found. → mb-89/SE#2721
- `GIT_CONFIG_KEY_<n>` and `GIT_CONFIG_PARAMETERS` set `core.hooksPath` too; `Commands` strips them. → mb-89/SE#2721
- The fixture `verdict/a-force-push-refused.yaml` names `guard.force-push`; the contract example names
  `git.force-push`. A finding for MSG1. → mb-89/SE#2509
- `contracts.cue` names the fixture `item/registry-guards.yaml`, which does not exist. → mb-89/SE#2509
- The records of CK3.1, SH1.1 and prelim PS3 still name `se/process/guards/`. They are records; not changed. → no issue: records stay as written

### Port to night

Night at 2ead0d0 (TL1.2, PS2.2, IO1.1) was merged in with `git merge`.

- Conflict `se/internal/testsel/affected_test.go`: the imports. Night's `se/internal/io/vcs` (IO1.1 renamed the Git
  port) is kept; PS3.1's `se/internal/registry` is added.
- Conflict `item/manifests-built-into-se.yaml`: night's file was taken and written again with
  `go test ./internal/registry -update`. The result is PS3.1's file with night's new help texts (`boundary.import`,
  the port name `io/vcs`) and a new hash.
- IO1.1 moved `se/internal/hub/fakehub` to `se/internal/testkit/fakehub`. The imports in the tests of
  `internal/guard` and `internal/process/guards/shell` follow.
- PS2.2's removal of `designoutput` touches no PS3.1 file.
- Cleanup: the test binary `se/internal/items/items.test` is removed from Git, and `.gitignore` ignores `*.test`.
- Checks: gofmt, `go vet` (Linux and Windows), `go test -count=1 ./...` pass; `verify65.py` gives errors 0 (with
  `cue` v0.13.2; the latest `cue` refuses the old alias syntax in `contracts.cue`).

### Time

- **Work:** 55 minutes: the manifest field, the sentinel, the door, the tests and this file.
- **Overhead:** 25 minutes: reading the issue (the API needed another tool), merging night twice, reading the brief
  and DEC-U88, installing the `cue` tool for `verify65.py`, the full test runs.
- **Lost:** 10 minutes: the fixture update ran under the wrong test filter twice; a wrong import path in a test; the
  commit form with a hooks override was refused, so a plain commit.
