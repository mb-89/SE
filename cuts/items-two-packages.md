# The package items is two: the page, and the index

- **What is different:** `se/internal/items` reads one page and asks the element. `se/internal/items/index` runs the element: the index, its
  watcher, its answers and its findings. Nine changes in ten were in the second part, and 29 files use only the first.
- **For whom:** a developer of SE finds the running part one folder deeper. A user or an agent notices nothing.
- **The harm it prevented:** none. One package was the first shape.
- **The one rule:** who runs or follows the index imports `items/index`; anyone else imports `items`.
- **What is lost:** nothing. Each test went with its code; those of the index are in `se/internal/items/index`.
- **How it comes back:** move the files of `items/index` up again.
