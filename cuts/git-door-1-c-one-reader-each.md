# One reader for each form that Git writes

- **What is different:** some things stood twice in the Git door. Each stands once now.

| What | Now |
|---|---|
| The lines of `git log --raw`, read by the history and by the look at a push | `changesOf` |
| An answer for a range from the whole history was written as text and read again | `within` gives the lines (`logLine`) |
| An answer to another part that no longer holds is asked again, for the settings and for the place | `newest` |
| The version and the age of an answer in a file | `recall`. The files have the same form |
| The file that says where a shallow clone is cut | `shallow` |
| The branches, and the branches with their commits | `Branches` takes the names of `Tips` |
| The two lines of `git ls-remote` for a tag with a message | the second one always comes after the first, and wins |

- **For whom:** nobody notices it. The starts of Git and what each command says are the same or fewer.
- **The harm that it prevents:** two readers of one form that drift apart.
- **The one rule:** one form, one reader.
- **What is lost:** nothing.
- **A small repair:** where the index of a hook (`GIT_INDEX_FILE`) is set twice, SE takes the last one, as Git does. Before it took the first.
- **How it comes back:** each is a change of its own in `real.go`, `carries.go`, `plain.go` and `remembered.go`.
