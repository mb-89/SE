# Small joins in the hook and the daemon

- **Different:** for a developer only, but for the last point.
  - `doors.Action` reads the inputs of a tool call by their names from one map. Before, it read them into 11 fields and then put 7 of them into a map.
  - The daemon keeps the places, the top folders and the desks in three `sync.Map`, as it does for the paths. The lock around them is gone.
  - `Above.Without` asks itself which names are new, and its caller does not.
  - An answer of the sentinel that is not one verdict has one text, not two.
  - The names of the inputs count with their exact case, as the tools themselves read them. Before, `State` counted as `state`. So a call can no
    longer hide what it does behind a second name in another case.
- **Harm that the lock prevented:** two events that write one map at a time. `sync.Map` does the same.
- **Lost:** nothing.
- **Back:** take the commit back.
