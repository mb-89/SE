# A run asks Git once where the last push is

**What is different.** The open looks asked Git twice for the last push in each look, and the rules on old places compared the files with it once more. A
run keeps both answers.

**For whom.** Nobody sees it. A check, a push and the look in the background ask Git less.

- **The harm** that the second question prevented: none, for nothing moves the last push inside a run.
- **The one rule** that does: one run, one answer. The next run asks again.
- **What is lost:** nothing.

**How it comes back:** ask `worktree.LastPush` in place of the method of the run.
