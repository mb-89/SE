# One loop runs every rule of a file

- **Different:** the prose rules had a way of their own beside the rules of a file, and the two rules of the issue references shared a memory of
  the last file. Now one look can answer for several rules, and one loop runs them all.
- **For whom:** who runs `se check --cost` sees one line for the two rules of the issue references (chk-021 and chk-022), as the prose rules had
  already. A check of any file now closes an old finding of chk-037 on it; before, only one of a prose file did. Nothing writes chk-037 any more.
  Where a finding cannot be kept, the error names the file for each rule, as it did for prose.
- **The harm** that the second way prevented: a text read twice. **The one rule** that does: one look, one read.
- **What is lost:** the time of each of the two rules alone.
- **How it comes back:** revert the commit "checks: one loop runs every rule of a file".
