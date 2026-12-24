# The prose rules stand in the list of the rules of a file

**What is different.** A run of the checks had a way of its own for the prose rules: it read the file, asked the levels and kept the findings, beside the way
of each other rule. Now they are one entry of the list, with four IDs, for one reading of a text gives all four.

**For whom.** The author of a rule. In `se check --cost` the line of the prose rules counts each Markdown file, also one of an element, on which they do
nothing. A failed write of the findings names no file any more.

- **The harm** that the second way prevented: none.
- **The one rule** that does: a rule is an entry of `fileRules`.
- **What is lost:** the name of the file in the words "cannot keep the findings of <file>"; the cause stands there as before.

**How it comes back:** revert the commit "the prose rules are rules of a file".
