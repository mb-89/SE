# A push reads which file has the version before it asks the remote

**What is different:** `se push` reads the setting `release.version-file` right after it saw that the settings read, and hands the name of the file on. Before, it read it after the fetch, and after
the dev branch here had moved up to the remote's.
**For whom:** a person whose settings break in the moment between. The push stops with the same words, a step earlier, and the dev branch here stays where it was. Nobody else notices it.

- **The harm it prevents:** a push that is refused for a setting has moved a branch.
- **The one rule:** what needs no remote is read before the remote is asked.
- **What is lost:** nothing.

**How it comes back:** read the setting in `push` before `raise`, and in `pushCard` after `level`.
