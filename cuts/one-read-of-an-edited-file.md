# One read of the file that an edit writes, and small joins

- **Different:** nothing that a person or an agent can see. For a developer:
  - `doors.Edits` fills in the text, the words and the act of a tool call at once. `doors.Edit` and `doors.Mark` each read the file and the call again,
    so each edit of an agent now costs one read of a file less.
  - The daemon keeps where each session worked last in one list, not in a map and a list. The limit of 100 sessions stays.
  - The notes of the band are made in one function less, and `plugin.Door` is `localdoor.Config` itself.
  - `Place.Files` are the files of the project themselves. Before, it was a reader, and the hook asked whether it can do more; a "no" would have
    let an edit pass with its text unread. In `hook_test.go` one parameter has the new type.
- **Harm that it prevents:** none; it was the same thing twice.
- **Lost:** nothing. `doors.Mark` stands in `export_test.go`, for the tests that ask for the act alone.
- **Back:** take the commit back.
