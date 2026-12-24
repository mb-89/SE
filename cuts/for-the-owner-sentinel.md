# For the owner: what we saw in the sentinel and did not change

- **Three lines that pass today and perhaps should not.** They pass as before, for this contest changes no verdict.
  - `sudo -uroot git push --force origin x`: the shell rules take `git` for the value of `-uroot`, so `git.force-push` says nothing. With `sudo -u root` it is refused.
  - `gh -R o/r issue edit 7 --body-file card.md`: with the repository before the command, `card.direct-write` says nothing.
  - `gh issue edit 7 -Fcard.md`: the same with the file in the word of the option.
- **Two readers of one line.** `shell.Runs` reads a line for the rules on commands, and `line.Read` for the files that it writes. Each has its own way with variables, prefixes and loops: about 700 lines. One reader would do, but some lines
  would then be judged otherwise. The first of the three lines above is such a line. We propose a card for it: one reader, and a list of the lines that change for you to say yes to.
- **The name of the module.** `checks`, `land`, `lsp`, `release` and `testsel` import `sentinelname` for one constant. It weighs a quarter of the reach that is left, because a session created that package a short while ago. We left it.
- **The part of Work** stands in the package `work` itself, so each reader of `work` also imports the gate. A package `work/part`, as the other modules have it, would bring one more point of reach. It is not our folder.
