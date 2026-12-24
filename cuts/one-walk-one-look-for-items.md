# One walk through a folder, and one look for the items of a text

- **What is different, inside `se/internal/work/state`:** three functions walked through the files of a folder (for the hash, for the text and for the count): now
  one does, `eachFile`. Three functions looked for the items of a text ("- R1: ..."), and each looked again for every item: now `itemsIn` finds all in one
  pass. Five loops over the fields of a YAML mapping are one. `Text` and `textOf` were one function with two names. The files that Git has are kept in one map of folders, not two.
- The derivation kept a list of the green steps beside the state of each step: the state alone says it now.
- **For whom:** nobody notices it. The hash of the inputs is made of the same lines, so no checkpoint gets out of date.
- **The harm it prevented:** none. The walks had the same rules for a folder that does not read, and could drift apart. **The one rule:** `eachFile` tells its caller of each
  file, and of what does not read. **What is lost:** nothing. `Files` of a path that is a file gives 1, and gave 0; its one caller asks for a folder.
- **How it comes back:** take this commit back for the folder.
- **Proof beyond the tests:** the old and the new code ran side by side, once, over 1,606 files of this repository: the same lines, texts, items and
  lacks. The new reader of an ID gave the same as the old one for 2 million random texts, and the new look for a cycle for 200,000 random processes.
