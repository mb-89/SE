# One way to take installed files out

**What is different.** `taken` removes files of the installation and takes them out of the lockfile. `drop` had two loops for that, and the side tools had a third.
Two places also passed over the error "not there" of `Files.Remove`, and the record of the editable components read its file only to learn whether it is there.
The door says itself that a missing file is no error, so these checks are gone.

**For whom.** A user would not notice it.

- **The harm it prevents:** a file of SE stays on the machine after its removal, or the lockfile names a file that is gone.
- **The one rule:** remove the file, then its line in the lockfile.
- **The order is the one of before:** the file of the release, `se-hub`, `se`, `se-hook`, then the rest. While the hub cannot be removed, the other programs stay.
- **What is lost:** nothing. The files of SE's release go also where the lockfile does not name them, as before.
- **A door that fails.** A file that cannot be removed stopped the setup, and the lockfile on the disk stayed. Both still hold.
- **New:** a lockfile with the word null for its files is one with no files. Before, an install, a repair of it or an upgrade ended with a crash.
- **How it comes back:** `drop` and `dropTools` in `se/internal/install/install.go` at 8fad1a13.
