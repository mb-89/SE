# The watcher takes the options of its element

- **What is different:** `WatchOptions` had seven fields of `KeepOptions` again, and the keeper copied each. Now it holds a `KeepOptions`. `KeepOptions.Source`
  is called `Open`, as it was in `WatchOptions`. The type `client`, which only held the options, is gone: the options ask `vc/read`
  themselves. The option `Window` is gone: nobody set it.
- **For whom:** a developer of SE only.
- **What is lost:** another time than 100 ms for a burst, which no program and no test had.
- **Back:** the commit alone.
