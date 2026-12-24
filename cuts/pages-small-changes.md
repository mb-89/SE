# Small changes that a reader of the code meets

- **`comments.json` is no reader's file.** The store takes only `comments.<name>.json`. Before, a file with the bare name was read as the file of a reader called "json". SE never writes that name.
- **The temporary folder has another name.** It is still `se-page-` with a random end: 26 letters and digits now, 16 before. It is gone after each page.
- **An error in the front matter names the note and not the field.** Before, it named both. Only a value that refuses to be written gives this error, and no page of SE has one. To name the field again costs a second write of each field.
- **An import reads the store once.** The comments that are still open come from the sets that the import made, not from a second read and check of the same files.
- **Gone from the code:** `CopyResult.Index`, `List.Get`, `List.Names` and `Intake.Open`. Each had one use or none.
- **What is lost:** nothing else. For whom: nobody notices it.
- **Back:** revert "Review by the judge: five points", and for the first three the commits "Review: one reader of an entry" and "Pages: the frame says each thing once".
