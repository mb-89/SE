# Findings are written at the levels of the person in one place

- **What is different:** `WriteFindings` and `FindingOf` in `module/sdk` do what the hub and the tool files each did.
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** a finding that the person set to another level comes with the old one.
- **The one rule that does it now:** read the levels, then write.
- **What is lost:** nothing.
- **How it comes back:** revert the change of `parts.go`, `forward.go`, `toolfile/run.go` and `module/sdk`.
