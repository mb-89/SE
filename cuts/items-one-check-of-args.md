# One check of the args of a request

- **What is different:** `args` checks also the texts that a request may leave out. Before, `items/query`, `items/requirements` and `items/put` each had a check. The words of three refusals
  are now those of all others: "items/put has no text body", "items/requirements has no text filter". A `mark`, a `prefix` or a `was` that is no text is refused too, and not taken for none.
- **For whom:** only a program that sends a wrong kind of value. The hub refuses that already by the contract, so a user does not see it.
- **The harm it prevents:** a wrong value counts as no value.
- **The one rule:** a text arg is a text.
- **What is lost:** nothing.
- **How it comes back:** the checks in `query`, `requirements` and `put` of the start commit.
