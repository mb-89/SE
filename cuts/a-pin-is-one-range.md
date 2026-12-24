# A pin of a component is one range of versions

- **What is different:** the quote in the refusal of a pin whose signs do not go together. It is refused as before, and the whole pin still stands in the sentence before.

  | Pin | The quote before | The quote now |
  |---|---|---|
  | `>>1` | `">1" is no version` | `">>1" is no version` |
  | `>>x` | `">x" is no version` | `"x" is no version` |

  Nothing else: 32 pins and 1,152 projects gave the same plan, the same `se.lock` and the same other refusals before and after.
- **For whom:** a person who types `RUNME.cmd setup install --editable <folder>`, or uses such a folder, in a project whose `se.yaml` has a pin like that.
- **The harm** that a pin prevents: a project gets a release that does not fit.
- **The one rule:** a version fits from the lowest one up to the first one that is too high.
- **What is lost:** nothing.
- **How it comes back:** revert the commit "Components: a pin is one range".
