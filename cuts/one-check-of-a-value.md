# One check of a value, and one writer of the feed

- **Different:** nothing that a person or an agent can see. For a developer:
  - The MCP server corrects and checks the value of an input with `cli.Corrected`, as the shell does. It had a copy of both.
  - `statusbar.Writer.Refresh` is the one way to write the feed. The function `Refresh` under it stands in `refresh_test.go`, for the tests.
- **Harm that it prevents:** a value that the shell takes and a tool refuses.
- **Lost:** nothing. The refusals have the same words.
- **Back:** take the commit back.
