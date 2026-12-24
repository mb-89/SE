# For the owner: what the contest of the sentinel left, and why

1. **Two readers of a shell line.** `shell.Runs` finds the commands for the rules. `line.Read` finds the files and the folders. Each follows variables, prefixes such as `sudo`,
   loops and shells inside. One reader would be shorter, but it would judge some lines otherwise. So it is no cut without your yes.
2. **A gap that both the start and this branch have.** `sudo -uroot bash -c 'ls'` passes, though `sudo -u root bash -c 'ls'` is refused by `shell.nested`.
   The first reader takes the last letter of `-uroot`, a t, for an option with a value. So it passes over the word `bash`.
   `sudo -uroot git push --force` passes in the same way.
   My proposal: in `unprefixed` of `se/internal/sentinel/shell/shell.go` the first letter with a value ends the option. The sentinel gets stricter by it, so it stays out of
   this contest.
3. **The name of the module `sentinel`** is one constant in a package of its own, and 29 % of SE imports it. `checks` and `testsel` write as this module, so the name stays.
