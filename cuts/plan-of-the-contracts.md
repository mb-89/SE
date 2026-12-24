# Two words of the contracts that nobody asks for are gone

- **What is different:** `hub.Contracts.Plan` and `hub.Contracts.Info`. The field `Wiring` says the first, and no code read the second.
- **For whom:** Nobody. `Plan` stood on the list of what no program reaches, for the card RD1.1 (#2800), which was to leave it out.
- **The harm that it prevents:** none.
- **The one rule that does it now:** `Wiring`.
- **What is lost:** nothing: `resolve.Check` still gives the infos of the plan to who asks it.
- **How it comes back:** revert the change of `route.go` and of `unreached.yaml`.
