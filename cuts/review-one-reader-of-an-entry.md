# One function reads an entry of a comment model

- **Different:** `decodeEntry` reads each comment, decision and state, with its author and its time. Before, `readCopy`, `build`, `canonical`, `entryTime` and the island each read a part of it again.
- **The harm it prevents:** an entry that is not read whole is lost on its way into the store.
- **The one rule:** a checked entry is read once, and the merge, the notes and the store use that.
- **What is lost:** nothing. 1,400 imports of made copies gave the same report, store, notes and next copy as before, refusals included.
- **Gone with it:** the refusal of a stored file whose first name gives no file name. The check beside it refuses the same file: its principal is not the form of that name.
- **For whom:** nobody notices it.
- **Back:** revert the commit "Review: one reader of an entry".
