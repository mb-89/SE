# What follows in other folders, and the list for the owner

**Changed outside `msg`, `log`, `private`, `errid` and `atonce`,** each only by the new name of a call or an import: `agent/doors/hook.go`, `checks/big.go`, `checks/check.go`,
`checks/cost.go`, `checks/finding.go`, `cli/line.go`, `help/resolve.go`, `learn/retro/findings.go`, `sentinel/send.go`, `sentinel/shell/byhand.go`, `settings/cfg.go`,
`settings/levels.go`, `settings/owner.go`, `settings/resolve.go`, `state/setting.go`, and tests of `land`, `sentinel`, `settings` and `process`. `api/levels.go` lost `RuleID`,
which is in `errlist`. A comment of `tests/contracts/gen.go` names another function. `tests/modules/testdata/between.yaml` lost one line.
These changes stand in the commits of their cuts and not in the last one, for no commit would build without them.

**For the owner. Nothing here is cut.**

- **The filter of the log.** `log/read` has a small filter of its own, about 80 lines, and no program of SE sends one. The filter language of the items is built now, and the
  refusal here still promises it. It finds a part of a text where this one wants the whole, so to take it changes what `kind: note` gives. Proposal: decide the meaning, then use the one language.
- **Kinds of the private check.** `Check` knows an issue, a commit message, a finding and a raw note, and a program sends only the field report. The rest stands for F54.d.
  Proposal: keep the refusal of a raw note, and ask whether the other three are still wanted.
- **`Log.AppendRaw`** is called by one test only. The card RD1.8 #2807 leaves it out.
