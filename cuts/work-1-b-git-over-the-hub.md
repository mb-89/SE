# One question to vc/read

`HubGit` in `se/internal/work/vcread.go` has one function that asks and reads the fields. Before, there were four.

- **What is different:** an answer of `vc/read` that is no single item gives one text, "vc/read head did not give one item". Before, two texts said how many messages came or of which
  type. A path or a ref that is not there is "not found" for each question. Before, only for the questions `files`, `show` and `head`, which alone can meet it.
- **For whom:** nobody, while `vc` keeps its contract. A developer sees the text where it does not.
- **What is lost:** the number and the type of the wrong messages in that text.
- **How it comes back:** put the two texts back into `ask`.
