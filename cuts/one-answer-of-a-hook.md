# The answer of a hook is one value

- **Different:** the hook route works with the answer as a value (`sio.Answer`) and writes JSON once, at the end. Before, each step wrote JSON, and
  the next one read that JSON to add its part. `RunAt` is now `Place.Answer`, one switch with a method for each kind of event, and the event is read once.
- **For whom:** a developer. A person or an agent sees six small faults less:
  - A call that a rule warns about keeps its `--chat`, also when a second project judges the same call. Before, the second answer took it out.
  - A call that nobody checked gets `--chat` too, so `se` still knows that the agent calls. Before, the notice took it out.
  - A tool of SE that a rule warns about keeps the project that SE put into the call.
  - The text for a prompt (`/se-config`, the open looks) stands beside a notice. Before, the agent read the notice as raw JSON.
  - The answer to the end of a shell line that failed names `PostToolUseFailure`. Before, one with the work of the elements named `PostToolUse`,
    which the harness did not ask for.
  - With a broken module, `/build` of another tool is not stopped any more. Only commands of SE say what is broken.
- **Also:** an event that SE does not read, which its plugin does not register, no longer counts as a sign that its session is open.
- **Harm that it prevents:** two parts of one answer that replace each other.
- **The one rule:** `with(a, b)`: the lines of both, each once, and one new input.
- **Lost:** nothing. At a prompt, a note of a typed command and the lines on the settings now stand before the step, also when there is no note.
- **Tests:** `TestHTTPForm` and `TestTheAnswerOfTwoProjects` hold the same cases as values. `RunAt` stands in `run_test.go` and gives the form that the
  harness gets (`httpForm`). `testkit/toolcall` asks through `Bridge.Route`, as the local door does. Three tests want that JSON now, not the plain text.
- **What stays:** `harness.Real.Answer`, the form of a command hook. `se hook` prints it: `se-hook` starts that when no daemon runs.
- **Back:** take the commit back.
