# Small joins in the hook and the daemon

- **Different:** for a developer only, but for the text of the last point.
  - The daemon keeps the places, the top folders and the desks in three `sync.Map`, as it does for the paths. The lock around them is gone.
  - `Above.Without` asks itself which names are new, and its caller does not.
  - An answer of the sentinel that is not one verdict has one text, not two.
  - A row of the hook table has one type, `resolve.Hook`, so `HTTP` in the plugin is `Door` as in the manifest.
- **Harm that the lock prevented:** two events that write one map at a time. `sync.Map` does the same.
- **Lost:** nothing.
- **Back:** take the commit back.
