# The start of the index is one way, not two

- **What is different:** a start from the saved index and a full build are one function: both read the files that can have changed. Only the
  list differs. When Git fails while a start moves the base, the index keeps the old base. Before, it threw the index away and built a new one.
- **For whom:** a person whose Git fails at that moment gets an index at once. The next start reads some more files. Else nobody notices it.
- **In the log** a saved index with broken bytes "cannot be read", with the cause. Before, it said "is broken".
- **What the index asks Git** goes through the one ask that the callers of the items use.
- **The front matter of an item** is read as YAML once for its values and its lines, and not twice. 60,000 pages, a third of them broken, read the same.
- **The harm it prevented:** none. The old base is right too: the saved index names each path that differs from it.
- **The one rule:** the index holds the working tree; the base only says what the next start need not read.
- **What is lost:** nothing. `TestAStartThatCannotMoveItsBaseKeepsIt` holds the old base.
- **How it comes back:** revert `Start` in `index.go`.
