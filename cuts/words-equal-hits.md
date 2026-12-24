# Two hits of the private check at one place have a fixed order

- **What is different:** where two patterns find the same signs, the one that stands first in the list gives the label. Before, no rule said which.
- **For whom:** who reads the label in a report or in a refusal. The text goes in both cases, and a send stops in both.
- **The harm it prevented:** none. The sort of Go gives no order to equal entries once there are more than a few.
- **The one rule that does:** a stable sort.
- **What is lost:** nothing.
- **How it comes back:** `slices.SortFunc` in place of `slices.SortStableFunc` in `private.go`.
