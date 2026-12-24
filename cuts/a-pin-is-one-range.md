# A pin of a component is one range of versions

- **What is different:** a pin with two signs that do not go together, such as `>>1`, is refused as before. The refusal now quotes the whole word `">>1"`, where it left
  the first sign out. Nothing else: 32 pins and 1,152 projects gave the same plan, the same `se.lock` and the same refusals before and after.
- **For whom:** nobody today. No program calls `Pin` yet (issue #2500).
- **The harm** that a pin prevents: a project gets a release that does not fit.
- **The one rule:** a version fits from the lowest one up to the first one that is too high.
- **What is lost:** nothing.
- **How it comes back:** revert the commit "Components: a pin is one range".
