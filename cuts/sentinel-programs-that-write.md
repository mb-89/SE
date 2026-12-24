# The reader of sed and of the downloads is smaller

- **What is different:** the reader of a sed script works on the rest of the text and no more with an index into it. One expression reads the address of a line. `fetched` gives one list for wget, tar and unzip.
- **For whom:** nobody notices.
- **The harm** that it prevents: a command writes a guarded file, such as `se.yaml`, by a w command in a script of sed, or by a download.
- **The one rule:** the file after `w`, and the file or the folder of a download, count as written.
- **What is lost:** nothing. 60 scripts in seven forms, and 100 calls of the programs that write, each in seven places, gave the same answer as before.
- **How it comes back:** revert `sentinel/line/programs.go`.
