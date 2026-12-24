# One reading of an answer, of a CUE rule and of a line

- **Different:** what stood two or three times stands once.
  - `cli.Lines` turns the answer of a request into texts. The shell, the MCP tools and a typed command each had a loop of their own for it.
  - `agent.Lines` works out the lines of a CUE rule, for the step context and for the restate after a compaction.
  - `lines` in `mcp` reads one message for each line, for the server and for `Follow`.
  - The band reads the values of `work/state` as JSON only. Before, it had a case for each type that a writer in this process can use.
  - The folder of the plugin comes from `localdoor.HooksPath`, by which the install writes it.
- **For whom:** a developer. A person sees two things:
  - A typed command that is refused shows the refusal line, as the shell does. Before, it showed the verdict as raw JSON.
  - When the pipe of the MCP server breaks, the one text is "the connection to the MCP client broke", with the cause. Before, there was one text for
    reading and one for writing.
- **Harm that it prevents:** the same answer that reads differently in two places.
- **Lost:** the limit of 16 MB for one message to the MCP server. `Follow` stands before the server and had no limit, so none held.
- **Back:** take the commit back.
