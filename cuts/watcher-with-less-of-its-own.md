# The watcher uses what Go has

- **What is different:** the end of the watcher is a context, the marks that wait stand in a `sync.Map`, and the new files of a burst are
  judged one by one by a function (`inGit`) and not in a second list. In `items/changed` the new files of a burst now stand among the others, sorted by path;
  before, they came behind them. An ask with no file watcher leaves no mark behind any more: it did, one for each ask.
- **For whom:** nobody sees it. A reader of `items/changed` takes the items as a set.
- **The harm that it prevents:** an answer must hold each change made before the ask.
- **The one rule:** a mark goes through the same channel as the changes.
- **What is lost:** nothing.
- **Back:** the commit alone.
