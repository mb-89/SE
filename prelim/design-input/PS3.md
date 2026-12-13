---
id: PS3
title: Guards and verdicts
status: preliminary
element: Process steps
serves: [F51, F64, Q3, Q9, DEC-7f, DEC-7e]
in: [ST1, MSG1, LOG1]
review: person
---
# PS3 Guards and verdicts

## Bottom line

The guards answer one question for any actor, agent or person: may this action run? The block lists stay process
content; the verdict carries cause, expectation and remedy; only a person overrides, for exactly one action; and a
tracked pre-push hook asks the same verdict for every push, also by hand. Today's 900-line `checks/guard.go` moves
here behind the `action` and `verdict` messages.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The guard subscribes to `action` and answers `verdict`; it does not know whether the asker is a hook, an ACP permission request or the CLI | One verdict for any actor (5.5 black box); doors stay in the Agent binding | One guard per door |
| D2 | Block lists stay YAML files per I/O module (`files`, `git`, `programs`, `harness`) under the process content, template `blocklist/2` | Today's lists (`install/release/checks/*.toml`, blocklist/1) work; C10 moves them to YAML | Rules in Go code |
| D3 | An override is one action: the person confirms "allow this action once" with the guard's id and a reason; the verdict lets the next matching action through and the override is spent | DEC-7f (one action, never time-boxed); F51.c | Time-boxed overrides. A separate god mode is not needed: switching every guard off is a setting (`cfg set guard.* off --batch --why`, F11.i) |
| D4 | Only a person can override (F64); an agent's override request is refused and the person is told with the exact command | F51.c, F64.c | Agents override with a log line |
| D5 | The pre-push hook is a tracked file in the repository (`.githooks/pre-push`, `core.hooksPath` set at install), which asks the Checks' push verdict (CK1); a skipped hook (`--no-verify`) is caught at the next push and logged | DEC-7e (tracked pre-push hook); F26.d (everyone) | A server-side check: needs a CI SE does not rely on (C13) |
| D6 | Every refusal, warning and override is logged with who, when, which guard and why | F51.d, Q9 | Log overrides only |

## Open points

1. **"Everyone" without SE installed** (F26.d). Problem: a colleague without SE pushes by hand; the tracked hook
   calls `se`, which is missing. Risk: medium. Confidence: medium. Proposal: the hook prints that SE is not installed
   and how to get it, and allows the push; the next SE push finds the unchecked commits and reports them as an error.
2. **Foreign projects.** Guards only advise there (F13.b); PS4 sets the mode, this package reads it.

## What this package covers

Declared: the guard (`action` → `verdict`), the override record, the tracked pre-push hook. Reused: Settings (levels,
F51.b), the Log, the Checks' push verdict (CK1), the person's confirmation on a page (PG4) or in the chat.

## Settled inputs

F51 (a to d), F64, Q3, Q9, DEC-7e, DEC-7f; today's `se/internal/checks/guard.go` (shell reading, write targets,
`~`/`cd`/`git -C` resolution, foreign-project silence) and `blocklist.go`.

## Story

An agent runs `git push --force origin dev`. The hook sends the action; the guard refuses: "force push to dev is
blocked; expected: push through `se push`, the agent's push tool; remedy: call `se push`". The person, in a hurry, overrides once with a
reason; the next force push passes, the one after is refused again. The retro lists the override.

## Example

```
refused: git push --force origin dev
  guard: git.force-push (level: error)
  expected: an agent pushes to dev through `se push` (merge onto main, checks on the merged result, push; DEC26, DEC-U10)
  remedy: call the push tool se push
  override (person only): se override git.force-push --once --reason "<why>"
```

## Goals and non-goals

- G1: a blocked action is refused with cause, expectation, remedy and the override command.
- G2: a person's override lets exactly one matching action through, then is spent; it is logged with all four.
- G3: an agent's override is refused and the person is told.
- G4: a push with an open error is refused by the tracked hook, also when run by hand.
- G5: lowering a guard's level to warning turns its refusal into a warning, and no other guard changes (Q10).
- Non-goals: findings and the push rule (CK1); the page for confirming acts (PG4).

## How

`se/internal/guard/` takes `guard.go` and `blocklist.go`; `se/process/guards/*.yaml` hold the lists;
`.githooks/pre-push` is written by install.

## Test plan

G1 to G3, G5: today's guard tests ported to `action` messages on the fake hub. G4: a bare remote, a commit with an
error finding, `git push` by hand runs the hook and is refused.

## Builds on

- **quack5 src/modules/hooks (guard, cage, stop, write, command), spec/design_output/stop.md, private.md.** Guards at the write door and the command door, the stop tooth, the cage over native tools, the baseline guards hold.
- **se1 internal/checks (guard.go).** The verdict shape and error levels.

## Sources

F51, F64, Q3, Q9, Q10, DEC-7e, DEC-7f, C13, `se/internal/checks/guard.go`, `blocklist.go`,
`se/internal/install/release/checks/`.
