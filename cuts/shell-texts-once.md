# The texts of the shell rules stand once, in the manifest

- **What is different:** the expectation, the remedy and the reason of each `shell.` rule and of `card.direct-write` stood twice: in `process/module.yaml` and in the code. The code
  takes them from the manifest now. The expectation and the remedy are the same, word for word.
- **What somebody can see:** the field `reason` of a verdict that refuses such a line has the sentence of the manifest, which is also what `se help shell.nested` says. For
  example "The outer shell changes the quotes and the $ variables of a script run inside another shell.", before "the outer shell changes the quotes and the $ variables of the inner
  script". A hook shows the cause and the remedy of a refusal and not this field, so a user and an agent notice nothing. A rule at warning shows the same words as before.
- **The harm it prevents:** a line that a shell or a gh call reads otherwise than the agent means it. Each check stays.
- **The one rule:** the manifest has the texts of a rule, the code finds the cause.
- **What is lost:** nothing. When no manifest can be read, the refusal still stands and names the file route.
- **The body of a card** in a `gh` call is found by one loop over the words, not by one for `gh issue` and one for `gh api`. No command line is judged otherwise.
- **The trace:** no requirement, story or use case loses a design or a test.
- **How it comes back:** revert this commit.
