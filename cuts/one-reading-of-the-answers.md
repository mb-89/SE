# The shell, the agent's tools and the typed commands read the answers of a request in one place

- **What is different:** three places took the warnings, the refusals and the results out of the answers, each in its own way. Now `cli.Lines` does. Four answers change a little:

  | Case | Before | Now |
  |---|---|---|
  | A typed command whose answer is a refusal of a rule | the person read the raw JSON of the verdict | the line of the refusal, as in the shell |
  | A tool of the agent with nothing in its list | an empty text | `none`, as in the shell |
  | A tool of the agent whose answer has a warning behind a result | the warning last | the warning first, as the corrections are |
  | A shell command with a refusal and other answers behind it | it stopped at the refusal | it shows them too, and ends with 2 as before |
- **For whom:** a person who types a command, and an agent.
- **The harm** that the three ways prevented: none.
- **The one rule:** a verdict that lets a call through with a cause is a warning, one that does not is a refusal, and all else is the result.
- **What is lost:** nothing.
- **How it comes back:** revert the commit "One place reads the answers of a request".
- **Also shared now:** `cli.Corrected` reads one of the values of an input for the shell and for the tools of the agent. The words are the same.
