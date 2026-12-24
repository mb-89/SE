# One rule for what a block of code is

- **What is different:** the IDs that a page defines were read with a rule of their own: each line that begins with three marks opened or closed a block. Now it is the rule
  that the links and the requirements use (`keep.Fence`). An example inside a longer block, or inside a block of the other mark, defines no ID any more.
- **For whom:** a page that shows Markdown in Markdown. SE took an ID in such an example for a real one. In 613 real pages (SE, se-flow, Go modules) no ID changed.
- **The harm it prevents:** an ID counts as known because an example names it.
- **The one rule:** `keep.Fence` says which lines are code.
- **What is lost:** nothing. The format of the saved index has a new number, so the first start of this version reads every page once.
- **How it comes back:** the pattern `fence` in `partsOf`.
- **Proof:** the reading of a page is written shorter too. The old and the new code gave the same entries, requirements and marks for the 613 pages and for 45,000 made ones;
  the made ones differed only by this rule.
