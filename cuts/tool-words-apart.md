# The words of the tools stand apart from the private check

- **What is different:** `SendsTexts`, `Texts` and `TextMark` are in `private/toolwords`. The hook and the reader of a command line take them from there.
- **For whom:** nobody who uses SE sees it. A change of the patterns of private data no longer touches the hook door.
- **The harm that the old way prevents:** none.
- **The one rule:** who makes or reads an action needs the mark of a text, and not the list of private data.
- **What is lost:** nothing. The code is moved and not changed. The send check of the sentinel asks both packages as before.
- **How it comes back:** revert the commit.
