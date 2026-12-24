# The push is handed the maker of Git's hooks

- **Different:** nothing that a user can see. `land.PrePush` takes `githook.StartHooks` as its last argument (`land.MakeHooks`), and the program hands it in. `se pre-push --on` says and does the same.
- **The harm** of the import: of ten changes of the hooks each reached the whole push, 2,800 lines, for one call.
- **The one rule:** the push needs a way to make the hooks, and does not know the script.
- **What is lost:** nothing. The tests of `land` hand in the same function, so each case runs as before.
- **Back:** call `githook.StartHooks` in `hookOn` again.
