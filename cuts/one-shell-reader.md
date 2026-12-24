# The retro reads a shell line with the reader of the sentinel

- **Different:** `learn/retro/miner.go` had a second reader of shell lines, about 70 lines. Now `shell.Split` and `shell.Substitutions` read it.
- **For whom:** who reads the tables of a retro. Tried on 1,875 lines of the tests of the sentinel: 104 read in another way, and nearly all of them better.
  A comment is no part of a command now. An escaped quote stays as it was written. Arithmetic such as `$((i+1))` is no command. A
  command in backticks counts, as one in `$( )` did.
- **The harm:** two readers of the same line, of which only one is tested against odd lines.
- **The one rule:** the sentinel's reader says what a line runs.
- **What is lost:** a line that no shell runs, as with an open quote, is named by the first word of its first line, and its other commands are not named.
  The same holds for a line with over 1,000 commands. A command in `<( )` is part of the command that reads it.
- **Back:** revert the commit.
