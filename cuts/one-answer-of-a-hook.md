# The answer to a hook stays one value until it goes out

- **What is different:** the daemon built the answer to a hook as the output of a command (an exit code and two texts), made JSON of it, read that JSON again to join it with the
  next answer, and wrote it anew. Now it joins the answers as values and writes the JSON once. The texts are the same. In some rare cases the answer is better:

  | Case | Before | Now |
  |---|---|---|
  | A prompt has a note for the agent and one for the person, and SE says where `/se-config` went | the agent read raw JSON, and the person nothing | each reads its own text |
  | Two projects judge one call, and only the first gives the call a new input | the new input was lost | it stays |
  | The end of a shell line that failed has a finding | the answer named the event `PostToolUse` | it names `PostToolUseFailure`, as the harness asks |
  | A prompt with no note of a typed command, where the settings of the chat and the step both have a text | the step first | the settings first, as at a prompt with such a note |
  | The sentinel gives more than one message, or one that is no verdict | two causes | one: "gave n messages, and not one verdict" |
- **For whom:** an agent and a person in a session. Also: an event that SE does not know, which its plugin does not register, no longer counts as a sign that its session is open.
- **The harm** that the texts in between prevented: none. They come from the time when a program of its own answered each hook.
- **The one rule:** two answers become one in `with`, and `httpForm` writes it.
- **What is lost:** nothing.
- **The tests:** `RunAt` was the form of that old program, and only tests called it. It is 8 lines in `run_test.go` now. The case of `both` in `places_test.go` and the cases of `httpForm`
  in `route_test.go` ask the same with values in place of JSON, and two cases more.
- **How it comes back:** revert the commit "Agent: the answer to a hook is one value until it goes out".
