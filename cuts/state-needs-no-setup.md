# The state needs nothing of the setup

- **Different:** nothing that anybody can see. `state` and its packages import `install` no more. This was the hardest link of the circle of 16 modules.
  - The editable tags of the setup (`install.Tags`) are made in `se/internal/app/editable.go`, their only caller. `session.EditableTags` is gone.
  - `session.Start`, `land.Push`, `PushWork`, `Release` and `PrePush` take `install.Verify` as an argument, and `Start` the systems of `install.TestedOn` too. The program hands
    them in. `state.Machinery` is a pure function of the causes.
- **The harm** of the import: a change of the setup, 76 commits in two weeks, reached the state and all that stands on it.
- **The one rule:** who knows the machine hands in what it says of the installation.
- **Lists:** `between.yaml` loses the line `internal/install` of `settings`. `shell` gets `internal/settings/component` for the editable tags, there and in `pending.yaml`.
- **The tests** of `land`, `session`, the program and the sentinel hand in the same functions, so each case runs as before.
- **What is lost:** nothing. The arguments are required, so no caller can leave the look at the installation out.
- **Back:** revert the two commits "Open the circle: ...".
