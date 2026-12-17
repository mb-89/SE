---
id: SH1.3
title: Shell rules without gaps
group: SH1
kind: fix
serves: [F51.a, DEC-U28]
in: [SH1.1, PS3.1, PS3.7]
where: [se/internal/process/guards/shell/, se/internal/guard/verdict.go]
estimate_min: 45
---
# SH1.3 Shell rules without gaps

Outcome: no shell form hides a risky action from the sentinel. Every shell rule of a line is checked, also when a
rule that matched first is off or at warn.

Bottom line: two of the card's three forms are already found since PS3.7: the value of a `sudo` option
(`sudo -u me git push -f`) and `core.hooksPath` set through `GIT_CONFIG_KEY_<n>` or `GIT_CONFIG_PARAMETERS`. Their
tests are in `TestOldGuardCasesPorted`. What is left is the first gap: `Rules.Check` stops at its first refusal.
It now gives every refusal of the line, and the sentinel applies each rule's level to each.

## For the person

1. **What changes:** a line with two risky forms gives two verdicts, and both are in the log. With one of the two
   rules off or at warn, the other still refuses.
2. **Already done (PS3.7):** `sudo -u me git push -f` and `GIT_CONFIG_*` are found. This package adds only the tests
   the card names for them, beside the ones PS3.7 wrote.
3. **No point needs you.**

## What the package does

`shell.Rules.Check` returns the first refusal of a line. The sentinel then applies that rule's level. If that rule
is off or at warn, the line passes, even when a second shell rule in it would refuse. `Check` becomes
`CheckAll`, which gives every refusal of the line, one per rule (a rule that matches twice gives one). The sentinel
takes each through the same level step as the pattern rules: the first `block` refuses, warnings are told, an `off`
rule is logged as an override.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | `Rules.CheckAll(a) []*msg.Verdict`. The old-shell and unparsed checks stay first and alone, because nothing else can be read then. Else every simple command against every rule, one verdict per rule. `Check` goes (DEC-U52). | The card. | Keep `Check` and add a loop in the sentinel: the sentinel would know the rules' order. |
| G2 | The sentinel adds each verdict to its list as it does for pattern rules (PS3.1 R8). The first rule at block refuses, then warn, then off. | One level step for every rule. | A separate step for shell rules. |
| G3 | Each verdict of the line writes its log line (PS3.1 R9): a refused line with two rules gives two finding lines. | The card's test: "both verdicts in the log". | One line per action. |

## Interfaces

| Way | Who calls | Through what | Messages |
|---|---|---|---|
| Shell rules | the sentinel | Go: `shell.Rules.CheckAll(action)` | `[]*msg.Verdict`, one per rule that refuses |
| The verdict | a door | `guard/check` (unchanged) | `verdict`; the log has one line per rule |

## Tests

- T1 `TestTwoRulesBothInTheLog` (card): `bash -c "ls" ; python -c "print(1)"` breaks `shell.nested` and
  `shell.inline-code`: two finding lines; the verdict names the first.
- T2 `TestOffRuleDoesNotHideTheNext` (card): with `guard.shell.nested off`, the same line is still refused by
  `shell.inline-code`.
- T3 `TestSudoValueSkipped` (card): `sudo -u me git push -f origin main` is refused by `git.force-push`.
- T4 `TestHooksPathThroughGitConfig` (card): `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath
  GIT_CONFIG_VALUE_0=x git push` and the `GIT_CONFIG_PARAMETERS` form are refused by `git.hooks-path`.
- The SH1.1 tests of `Check` move to `CheckAll`.

## Open

- None.
