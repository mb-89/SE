# One walk of a folder

**What is different.** `owns.Below` gives the files below a folder, beside `owns.TreeHash`. The setup had one such walk, and the launcher of the side tools a second one with a hash of its own.
The launcher now takes that walk and `owns.TreeHash`, which hashes the same bytes. So the key of a built tool stays, and no tool is built again.

**For whom.** Nobody who uses SE. One edge: a file of a side tool vanishes while the launcher reads its folder. The launcher passed over it, and now the call is refused; the next call works.

- **The harm it prevents:** a tool runs that does not fit its source, or a file of SE is not seen.
- **The one rule:** read each name of a folder; what is no file is a folder.
- **What is lost:** nothing.
- **A door that fails.** A folder that cannot be listed stopped the launch, the repair and the build of an editable component. It still does. The text now names the file and the folder.
  A folder that is not there has no files, as before.
- **How it comes back:** `source` in `se/internal/tools/launch.go` and `below` in `se/internal/install/harness.go`, at 8fad1a13.

The walk stands in `se/internal/io/files/owns` and not in the setup, for the setup and the launcher are of two modules. So 25 of the lines that left the two folders stand there.
