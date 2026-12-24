# One reading of an answer, of a CUE rule and of a line

- **Different:** what stood two or three times stands once.
  - `cli.Lines` gives the results, the warnings and the refusals in the answer of a request. The shell, the MCP tools and a typed command each had a loop of their own for it.
  - `agent.Lines` works out the lines of a CUE rule, for the step context and for the restate after a compaction.
  - `lines` in `mcp` reads one message for each line, for the server and for `Follow`.
  - The band reads the values of `work/state` as JSON only. Before, it had a case for each type that a writer in this process can use.
  - `tally.StateOf` gives the state in the value `work/state`, for the band, `se status` and the steps.
  - The table `kinds` of the MCP server says of each type of an input what the schema and the check need.
  - The two CUE rules are shorter. A random test gave the old and the new form 400 inputs each, and the lines were the same.
  - The folder of the plugin comes from `localdoor.HooksPath`, by which the install writes it.
- **For whom:** a developer. A person sees two things:
  - A typed command that is refused shows the refusal line, as the shell does. Before, it showed the verdict as raw JSON.
  - When the pipe of the MCP server breaks, the one text is "the connection to the MCP client broke", with the cause. Before, there was one text for
    reading and one for writing.
- **Harm that it prevents:** the same answer that reads differently in two places.
- **A message of more than 16 MB to the MCP server:** at the start this limit held. `Follow` read the long line and handed it on, the server behind it failed on
  it, and the whole session of `se mcp` ended. Now such a message gets the error "the message is longer than 16 MB", and the session goes on with the
  next one. No more than its first 16 MB are kept. `TestAMessageTooLongEndsAlone` holds it.
- **Four answers that change a little:**
  - A tool of the agent with nothing in its list says `none`, as the shell does. Before, the text was empty.
  - A warning stands before the result in the text of a tool, as the corrections do.
  - A shell command with a refusal and other answers behind it shows them too. It ends with 2, as before.
  - The band reports a state that is no JSON as an error. It takes the last state when the value holds several, as before.
- **Lost:** nothing.
- **Back:** take the commit back.
