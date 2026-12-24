# A decision has one form in the code

The record of a decision is written from `vc.Decision` itself. Before, each field was copied into a second type and back. The bytes of the file are the same.

- **What is different:** `vc.ReadDecision` says "no whole front matter" for a file without one. Before, one text said that there is none and one that it has no end.
- **For whom:** a developer. No program calls it yet (#2804).
- **What is lost:** which of the two it is.
- **How it comes back:** two texts in `ReadDecision`.
