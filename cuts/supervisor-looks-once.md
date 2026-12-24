# The supervisor says why a module does not answer in one place

- **What is different:** In `supervise.go` an ask looked at the refusal, the fault and the start of a module twice, before and after its wait. Now it waits, and then looks once. A module that waits for its next start has one time, `next`.
  Before, a broken one and a held copy had each their own. `Register` puts the components in a list, and `serve` answers the names of one.
- **For whom:** Nobody. A caller waits 200 ms for a module that starts. When its hello comes in the very last moment, it now gets the ask.
  Before, the caller got the refusal "is starting".
- **The harm that it prevents:** a caller waits for a module that is off, broken or not there yet.
- **The one rule that does it now:** wait at most 200 ms for a start, then say what is wrong.
- **What is lost:** nothing: the order of the refusals is the same, and so are the words.
- **How it comes back:** revert the change of `supervise.go`.
