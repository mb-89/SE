# One table of the options of env, sudo, timeout and xargs

- **What is different:** two readers take off the programs that only run another one, such as `env` and `sudo`: one for the rules (`stripVars`), one for the files
  (`strip`). Each had its own list of the options that take a value. Now both ask `shell.Grammars`, which stood in `sentinel/line` before.
- **For whom:** nobody. No line is judged otherwise.
- **The two readers stay two.** They differ in lines such as `doas - cp a.txt se.yaml`, `env -S'git push --force'` and `timeout 5 -k 3 cp a.txt se.yaml`. A first
  version of this branch had one reader: some lines passed that were refused, and others got another rule. The review found it, and it went back.
- **The harm** of two lists: an option that one of them does not know hides the command behind it from that reader alone.
- **The one rule:** one table says which options take a value.
- **What is lost:** nothing.
- **How it is proved:** 260,734 judgements of the start and of this branch are the same: the verdict, the rule, the cause, the remedy, the log, the places, the calls of
  se, `--chat`, and the judgement from a folder of no project. They are each line of the tests, each form of `forms_test.go` with each rule, 45,000 lines made by
  chance, the lines of the review, and 15 programs such as `env` times 111 forms of their options times 28 acts. The remote was a public one, and one on this computer.
- **How it comes back:** `prefixValues` and `longValue` in `shell.go` of the start.
