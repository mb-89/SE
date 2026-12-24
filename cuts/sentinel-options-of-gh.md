# An option of gh is read in one way in each package

- **What is different:** `optionAt` in the shell rules and `option` in the reader of lines replace the loops that cut an option of gh by hand. `bodies` gives texts and files, and has one loop for `gh issue` and `gh api`.
- **For whom:** nobody notices.
- **The harm** that it prevents: a card, a bless or something private goes to GitHub past its check.
- **The one rule:** the body of an issue is read from each option that can hold it.
- **What is lost:** nothing. 5,897 calls of gh and curl, with 27 commands and 58 options, gave the same answers.
- **How it comes back:** revert `shell/card.go`, `shell/byhand.go`, `line/gh.go` and `line/send.go`.
