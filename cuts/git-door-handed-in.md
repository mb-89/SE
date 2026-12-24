# Who asks one question of Git gets its Git handed in

- **What is different:** `land`, `work` and `work/known` no longer import the Git door, so a change of it does not reach them, nor `app`.
  - `work`: the program hands in the Git of a workspace.
  - `work/known`: who asks for the saved queue hands in what tells the remotes.
  - `app`: for a project that only se-flow manages it asks its own Git door for the remotes of that folder (`Real.Of`), through the gate.
  - `land`: the Git door that it has tells the top folder. Its second way, a new Git door, was only for a fake one, which stands at the folder of the call.
  - `Top` takes the memory of the process, where the caller has one: the band of the folders above the projects asks it so. Before, it went round `Top` with the same question.
- **A test follows:** `se/internal/app/below_test.go` shows that the queue of a project below is the one of its own origin.
- **What is lost:** nothing that a person sees: the same programs start as before. The work now leaves the machine-local paths out of the answers of its Git; it asks for the branch and the
  remotes alone, which name no path.
- **How it comes back:** revert the commit "Who asks one question of Git gets its Git handed in".
