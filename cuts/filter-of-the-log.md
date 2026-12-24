# The filter of log/read is one switch

- **What is different:** `parseFilter`, `fields`, `wildcard` and `splitAnd` are one function and one small getter. The form of a session name is one expression.
- **For whom:** nobody sees it: the same filters are read, and the same words refuse the others.
- **The harm that it prevents:** a filter that is read in another way than it was meant. So each other form is still refused.
- **What is lost:** nothing. 300,000 random filters gave the same refusal, word by word, or picked the same lines, in the old and the new code. So did 300,000 random session names.
- **Why not the filter language of `items/filter`:** there `kind: note` finds a part of the text, and here the whole of it. So a filter would give other lines.
- **How it comes back:** revert the commit.
