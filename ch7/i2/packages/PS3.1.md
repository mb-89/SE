---
id: PS3.1
title: Verdict for any actor
group: PS3
serves: [F51.a, DEC-7f, Q3.a]
in: [ST1.1, MSG1.3, LOG1.1]
where: [se/internal/guard/verdict.go]
---
# PS3.1 Verdict for any actor

For the person:

- SE gives one answer, allowed or refused, to every action of anyone (agent, worker or person), whichever way it comes in.
- A refusal always says why, what is expected, what to do instead, and the exact command that lets you switch that guard off.
- What it refuses at first: a force push (also the hidden forms), a push that skips the checks, and a change of the hook path. The shell rules of the night run first.
- You switch a guard off as a setting; SE then lets those actions through and logs each one. Who may switch, and a warning level, come later.
- Each refusal and each let-through by a switched-off guard is logged. Plain allowed actions are not, so the log does not flood.
- Left out: protected settings files and reserved acts (later packages). Rejected: one guard per door, rules written in code.

## What the package does

It builds the Process steps element's answer to `guard/check`. The ask is an `action` from any actor, through
any door. The answer is a `verdict`: allowed, or refused with cause, expectation, remedy, the guard's name and the
command that switches the guard off. The verdict comes from the shell rules of SH1.1 and from a block list. A guard
that a setting switches off lets its actions through. Each refusal and each let-through by a switched-off guard is
a line in the log.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Package `se/internal/guard` (the card's `where`), file `verdict.go`. It answers `guard/check` as the instance `process`. It does not know the door: hook, ACP, shell, page and typed are the same to it. | Prelim PS3 D1: one verdict for any actor. The doors are AB4 and SH1.2. | One guard per door. |
| R2 | A guard's name, help, expectation and remedy have one home: the `guards` of the manifests (ST1.1). The block list only adds the patterns. | Each fact once. ST1.1 found that `refuses` in a manifest is words for people, not patterns. | Expectation and remedy in the block list too: two homes. |
| R3 | The block list is YAML, `se/process/guards/<module>.yaml`, format `blocklist/2`, embedded in the binary. An entry is `guard` (a registered name), `match` and `cause`. A list that names a guard no manifest has is refused at load. | Prelim PS3 D2; C10 (YAML); `se/process/guards/` is the shared folder of the cut. | TOML lists of old SE; rules in Go. |
| R4 | `match` keeps the syntax of blocklist/1 (`checks/blocklist.go`, ported): the program, then the subcommand after git's own options, then each later word in order anywhere after it. `*` is any word that is no option. A long option also matches an abbreviation longer than half of it. One addition: `+*` is a word that starts with `+` (a forced refspec). | The syntax works and has tests in `checks/guard_test.go`. A `+main` refspec is a force push too. | A new pattern language. |
| R5 | The list holds only what PS3.1 refuses by itself: `git.force-push` (`git push --force`, `-f`, `--force-with-lease`, `+*`), `git.no-verify` (`git push --no-verify`), `git.hooks-path` (`git -c core.hooksPath`, `git config core.hooksPath *`). The two new guards are registered in `process.yaml`. | These are the `refuse` entries of old SE that no other card owns. | The `step.*.manual` entries: tools first, PS3.4. The `se.toml`, `.se/sessions/` and `se config set` entries: ST1.4 (reserved project changes) and PS3.5 (reserved acts). |
| R6 | The manifest text of `git.force-push` changes: expectation "an agent pushes through se push, which merges and checks first", remedy "call se push". | The contract example wants both to name `se push` (DEC-U24). The text of ST1.1 does not. | Change the example: a chapter 6 test. |
| R7 | For a shell (`bash`, `pwsh`, SH1.2's `action` with the line as one argument), first `Rules.Check` of SH1.1; then each simple command of the line against the block list. SH1.1's `lex` gets one exported entry, `Commands(line, pwsh)`, which gives the words of each simple command with the prefixes stripped. Any other tool: its `tool` and `args` are the command. | SH1.1 finding: the responder calls `Rules.Check`; nil means "not a shell". A force push hidden in a bash line must still be found. | A second shell parser here. |
| R8 | The switch: the reader of `settings/effective` gives `guard.<name>` (and `guard.shell.<rule>`). Value `off` lets the action through: `allow: true`, `guard` the name, `reason` "guard <name> is off (<source>, by <by>)". Any other value, or no value, refuses. With no writer, the defaults hold, so every guard is on. | Prelim PS3 D3, DEC-U6, ST1.1 finding. Fail closed (DEC-7d). | A warning level: PS3.2 (Q10). Who may switch: ST1.4 and PS3.2. |
| R9 | A refusal carries `override`: `se cfg set guard.<name> off --why "<why>"`. | Prelim PS3 example and G1; DEC-U6 (the override is a setting). | No hint: the person must look it up. |
| R10 | An `act` without `proof` is refused with the texts of the error case "a missing proof". An `act` with a proof is allowed here. Which rung may do which act is PS3.5. | The contract error case is in PS3.1's tests; the rung is PS3.5's card. | Build the rung here. |
| R11 | An unknown actor is refused with the texts of the error case. The kit's check of `assume` does this; the element adds nothing if the kit already refuses. | Contract error case "an unknown actor". | |
| R12 | Each refusal is logged with `kind: finding`, each let-through by a switched-off guard with `kind: override`, through `log/append`. Text: `<guard> <tool> <args>`. An allowed action with no guard involved is not logged. The session is the element's own, given at `New` (LOG1.1 finding: the process gives its session). | Prelim PS3 D6, F51.d. A log line per tool call would flood the log. | A `session` field in `#Stamp`: a contract change. |
| R13 | `paths` of the action are not matched. No list entry of PS3.1 is a path. | The path entries are ST1.4's. | Port the write-target reading of `checks/guard.go` now: no card here needs it. |

## Ports and message types

- Answers `guard/check` (`action` → `verdict`) on `sio.HubPort`, as the instance `process`.
- Reads `settings/effective` (`settings`) and `install/record` (through SH1.1's `FromInstall`).
- Calls `log/append` (`request` → `answer`).
- Types: `msg.Action`, `msg.Verdict`, `msg.Settings`, `msg.Log`, `msg.Request`, `msg.Refusal`.

## Tests

Contract (`se/internal/guard/contract_test.go`, instance `process`, fake hub):

- C1 answers the example "a force push by the agent".
- C2 refuses the error case "an unknown actor or a missing proof"; C3 refuses "a missing proof"; nothing is
  written.
- C4 refuses a newer major version (through `fakehub.AskRaw`).
- C5, C6 `log/append`: the asks are within assume; the answer of "an operation" is taken.
- C7 to C9 `settings/effective`: the default (not provided) is read and every guard is on; the example "a session
  setting" is read; a newer version is refused.

Element (`se/internal/guard/verdict_test.go`):

- V1 `TestBlockedActionHasCauseExpectationRemedy` (the card): each entry of R5 is refused with the four texts and
  the override command.
- V2 `TestForcePushInAShellLine`: `bash` with `cd x && git push -f origin main` is refused by `git.force-push`.
- V3 `TestShellRulesFirst`: a nested shell is refused by `shell.nested`, not by the list.
- V4 `TestSwitchedOffGuardLetsThrough`: `guard.git.force-push` off in the session gives `allow: true` and one
  `override` log line; the other guards still refuse.
- V5 `TestMatchSyntax`: the matches of blocklist/1 (git's own options, abbreviations, `*`, order) and `+*`; ported
  cases of `checks/guard_test.go`.
- V6 `TestListNamesUnknownGuard`: a list entry with an unregistered guard is refused at load with Q5.
- V7 `TestAllowedActionNotLogged`: `git status` is allowed and makes no log call.
- V8 `TestActWithProofAllowed`: an act with a proof passes here.

`TestCommands` in `se/internal/process/guards/shell/` for the new exported entry.
