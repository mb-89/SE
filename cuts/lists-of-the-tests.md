# The lists that name a file of the checks

- **Different:** four lists of the tests name the new places. `between.yaml` had one line for all that the shell asks of the checks; it has one for each layer that it asks, eight. `pending.yaml` of the
  command line names the layers in the same way. `silent.md` and its test read each new folder, so no dropped error left their sight. The readers of the history in `boundary/history_test.go` have
  the new names.
- **For whom:** a developer of SE.
- **The harm** that it prevents: a list that says "the checks" says nothing of what is asked. **The one rule** that does: a list names the package.
- **What is lost:** `between.yaml` may only get shorter, and it grows by seven lines. No module asks another one more than before, and the module work asks less.
- **How it comes back:** with the layers.
