# The package items is two: the page, and the index

- **What is different:** `se/internal/items` reads one page and asks the element. `se/internal/items/part` runs the element: the index, its
  watcher, its answers and its findings. Nine changes in ten were in the second part, and 29 files use only the first.
- **For whom:** a developer of SE finds the running part one folder deeper. A user or an agent notices nothing.
- **The harm it prevented:** none. One package was the first shape.
- **The one rule:** who runs or follows the index imports `items/part`; anyone else imports `items`.
- **The language server** gets the check of a text from its host, as the agent gets the other checks. So a change of the index reaches no editor code.
- **The list `between.yaml` has two lines more:** the shell and the test kit named one package of the items, and name two now. No module
  asks another one that it did not ask before. The folder has the name that this list has for the running part of a module.
- **What is lost:** nothing. Each test went with its code; those of the index are in `se/internal/items/part`.
- **How it comes back:** move the files of `items/part` up again.
