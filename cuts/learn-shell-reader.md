# The retro reads a shell line with the reader of the sentinel

- **What is different:** `retro/miner.go` had a small reader of shell lines of its own (`simple`, `noDocuments`, `assignment`). It now asks `shell.Split` and
  `shell.Substitutions` of `se/internal/sentinel/shell`, a package that the retro imported already.
- **The harm that it prevents:** the report names a call by a word that is no program, or shows the text of a here-document as commands.
- **The one rule:** one reader of shell lines in SE.
- **What is lost, and for whom:** the reader of a retro sees other names for few lines. I ran both readers over the strings of the tests of the sentinel.
  - Better: a comment is no part of the command; `"say \"hi\""` keeps its words; the rest of a line with a here-document is read;
    a program in backticks inside double quotes is seen, for the shell runs it.
  - Other: a command whose word holds a substitution, such as `git commit -m "$(cat <<'E' ...)"`, shows its whole text and not `$(cat <<'E'` alone. So two commits with
    different messages are no longer "the same words again".
  - Worse: a line that no shell can read (an open quote) counts from what stands before the fault. When that is nothing, it is called `shell`.
- **How it comes back:** take the three functions from `2af93f6e3`.
