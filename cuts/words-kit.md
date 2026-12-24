# The test kit compiles the contracts once

- **What is different:** `kit.Sends`, `Check` and `Checker` compiled the contracts at each call. Now one compile serves all tests of a package,
  and so does one reading of the built-in manifests.
- **For whom:** who waits for tests: `se/internal/msg/kit` took 33 s and takes 7 s. Two texts changed: a message that `msg.Encode` refuses is now
  one "that its readers refuse", and a refusal with two empty parts names the first.
- **The harm it prevented:** none. Both come from the binary, so they cannot get old while it runs. The checker renews itself, as in the hub.
- **The one rule that does:** what comes from the binary is read once.
- **What is lost:** nothing.
- **How it comes back:** call `contract.New` in `contracts` of `kit.go`.
