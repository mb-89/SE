# The start of the index is one way, not two

- **What is different:** a start from the saved index and a full build are one function: both read the files that can have changed. Only the
  list differs. When Git fails while a start moves the base, the index keeps the old base. Before, it threw the index away and built a new one.
- **For whom:** a person whose Git fails at that moment gets an index at once. The next start reads some more files. Else nobody notices it.
- **The harm it prevented:** none. The old base is right too: the saved index names each path that differs from it.
- **The one rule:** the index holds the working tree; the base only says what the next start need not read.
- **What is lost:** nothing.
- **How it comes back:** revert `Start` in `index.go`.
