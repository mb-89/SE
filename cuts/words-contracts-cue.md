# A contract says only what is special

- **What is different:** in `contracts.cue` a request asks a `request` and answers an `answer` when it says nothing else, and an answer meets `#Answer`.
  A value with a `key` is a set. Two lists at the end copy the words of a contract in one line each. An example and an error case share one shape, `#Case`.
- **For whom:** who writes a contract. One that says it all, as before, is right too.
- **The harm it prevented:** none. The lines said the same thing 40 times.
- **The one rule that does:** the shape holds what is usual.
- **What is lost:** a new request that forgets `asks` or `answers` is no error any more: it gets the usual ones. The check of the ports still finds
  it when its module says another type. A value with a `key` and no `many` was "one" before and is a set now; no contract of SE had that. This also
  holds for the `contract.cue` of a module from outside.
- **The proof:** the JSON of all contracts, with and without examples, is the same before and after, and so are the evaluated `assume`, `guarantee`,
  `act`, `invariant`, `examples`, `errors` and all types. Seven planted faults in an example give the same verdict in both.
- **How it comes back:** revert `contracts.cue` and `examples.cue`; nothing else hangs on it.
