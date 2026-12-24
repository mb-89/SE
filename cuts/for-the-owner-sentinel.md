# For the owner: what the comparison of the sentinel showed

These lines are judged as before. Each looks like a hole or a fault, and a change is a decision about strictness, so nothing was changed.

1. **`doas git push --force` passes the rules of a line.** `sudo` is read, `doas` is not, and `builtin eval '...'` neither. The hook of Git still sees the push.
   `env -S'git push --force'` with no space passes `git.force-push` too. Proposal: let `stripVars` (`shell.go`) read what `strip` (`read.go`) reads.
2. **`time { cp a.txt se.yaml; }` and `if true; then A=1 cp a.txt se.yaml; fi` write the settings** and the reader of files does not see it. The look after the
   call tells it.
3. **`gh issue edit 7 -b'template: work-item'` and `gh -R o/r issue edit 7 ...` pass `card.direct-write`,** which reads only the option with a space. `Filed` reads both forms.
4. **`cp a.txt /dev/null` is refused** as a write outside the repository; `> /dev/null` is not.
5. **`shell.ReadInstallRaw`** is used by one test alone. The line `C3, install/record` of the contract rests on it, so it stayed.
6. **What still makes a change here reach far:** `state` imports the whole module `process` for the size, the model and the end of a step (29 % of SE), and five
   packages name the module by `sentinelname`. Without the first import the number would be 11 % and not 13 %.
