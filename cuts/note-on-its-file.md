# A note keeps the file that it is on

No cut: a repair that the review asked for. **What somebody sees:** after a review copy with a comment came back, SE says "comments wait" for the file of the comment, until the
note is closed. The code for that line was there, but `notes/add` dropped the file on the way to the store.

- **A note of an older SE** has no file. When the same comment comes again, the store adds the file, and it stays one note.
- **The same words on two files in one session** stay one note, as before, on the file that came first.

**How it comes back:** revert this commit.
