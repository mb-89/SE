# A run asks Git once where the last push is

- **Different:** the open looks asked Git twice for the last push in each look, and the rules on old places compared the files with it once more. A run remembers both answers.
- **For whom:** nobody sees it, but a check, a push and the background look start Git less often.
- **The harm** that the second question prevented: none, for nothing moves the last push inside a run. **The one rule** that does: one run, one answer. The next run asks again.
- **What is lost:** nothing.
- **How it comes back:** revert the commit "checks: a run asks Git once where the last push is".
