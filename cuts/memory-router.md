# The router in memory and the claims, written shorter

- **Different:** nothing that a user, an agent or a developer can see. The bucket and the stream in memory check their connection in one place. The
  claims have one function that changes a count and tells it.
- **Harm that it prevents:** a test or a run with the hub off would see other values than a run with a hub. A dead client would count as a user.
- **The one rule:** each act on the bucket goes through `do`, and each change of a count through `set`.
- **Lost:** the hub no longer unsubscribes its three claim requests at its end. Their connection closes in the next step, which ends them.
- **Another order:** a count of claims that changed goes to its watchers before the one who claims gets the answer. Before, the answer went first. Both
  still come, with the same numbers.
- **Back:** take the commit back.
