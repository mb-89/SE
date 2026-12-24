# The reading of a page and the running index are two packages

- **What is different:** `se/internal/items` holds the names, the questions over the hub, and what the text of one page says. The index, its watcher and its answers
  are in `se/internal/items/index`. For a user nothing is different. A developer finds the index one folder deeper.
- **For whom:** `checks`, `testsel` and `lsp` keep their import and all its names. Only the starter in `cmd/se` and the test kit `itemindex` import the index.
- **The harm it prevents:** a change of the watcher or of an answer made the tests of all checks run, and could break them.
- **The one rule:** what other modules import of a module holds nothing that runs.
- **What is lost:** nothing. Two lines more stand in `between.yaml`: the same pairs of modules, with the new folder.
- **How it comes back:** move the files of `items/index` one folder up, and take the prefix `items.` off.
