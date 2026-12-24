# One reader of env, sudo, timeout and xargs

- **What is different:** two tables and two loops took the programs off a line that only run another one. One was for the rules, one for the files. Now
  `shell.prefixed` does it for both, with the one table of options (`shell.Grammars`, before in `sentinel/line`).
- **For whom:** an agent, in rare lines:
  - `env -S'git push --force'` and `env --split-string='git push --force'` are refused now, as `env -S 'git push --force'` was before. They passed.
  - In a line that such a program itself refuses the reader ends the options elsewhere: `timeout 5 --x ...`, `sudo - ...`, `xargs -k=d {}`. The last one
    is refused now (`shell.unparsed`) and passed before. A `se` behind `timeout -s 5` with no duration gets the chat.
- **What stays as it was, on purpose:** the rules do not look behind `doas` and `builtin`, and the reader of files does not look behind `wsl`. See
  `for-the-owner-sentinel.md`.
- **The harm** of two readers: a line that one of them reads and the other does not is a way around a rule.
- **The one rule:** one table says which options take a value.
- **What is lost:** nothing.
- **How it is proved:** 119,353 judgements of the start and of this branch were compared: each line of the tests, each form of `forms_test.go` with
  each rule, and 45,000 lines made by chance from pieces of shell, Git, gh and the writing programs, in Bash and PowerShell. Two judgements differ, and
  both are the line with `xargs -k=`.
- **How it comes back:** `stripVars`, `prefixValues` and `longValue` in `shell.go`, and `strip` in `read.go`, of the start.
