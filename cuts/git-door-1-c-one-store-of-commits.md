# One store of the commits that Git gave

- **What is different:** `Head` kept the last commit of each ref, and beside it stood a store of commits by their ID. Now there is the second one alone. A commit whose trailers only Git
  can read goes into it as well, once `git log` read it. One function reads the text of a commit: before, four functions looked for its files, its parents and its words.
- **For whom:** nobody notices it. `Head` of a name that is not there starts no Git now; before it started one each time.
- **The harm that it prevents:** a start of Git for a commit that the process knows. A commit never changes, so its ID is the whole key.
- **The one rule:** a ref gives an ID, from Git's own files or the kept process, and the ID gives the commit.
- **What is lost:** nothing. The files and the parents of a commit are still asked for each time, because `git replace` can change them (`stored`, not `object`). An ID that is not there
  still gives the words of Git, and not "not found".
- **`Newest` is a search for any line,** so both have one command. `Newest` with 0 gives one commit now, and gave none; no one asks for 0.
- **How it comes back:** take back the changes of `Head` in `real.go` and of `object.go`.
