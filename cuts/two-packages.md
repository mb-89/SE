# What others see stands apart from the index

- **What is different:** the package `internal/items` holds the pages, the check of one page, and the asks. The index, its watcher and
  its answers stand in `internal/items/index`. The function `refuse`, which only called `msg.Refuse`, is gone.
- **For whom:** a developer of SE only. No command, no text and no value changes. The names `items.Keep`, `items.Options`,
  `items.Folder` and `items.PutName` are now `index.Keep` and so on.
- **The harm that it prevented:** none. One package was simpler to find.
- **The one rule:** a caller that runs no index imports none.
- **What is lost:** nothing. The list `between.yaml` has two lines more: the program and the test kit run the index, so both import
  the new package as they imported the old one.
- **Back:** move the files of `items/index` up again.
