# A reset that takes nothing out writes nothing

**A person sees it in one rare case:** `cfg reset` of a setting that the file does not hold, in a file that SE cannot rewrite, such as one with a
strange end of line. SE refused, though it had nothing to change. Now it answers with the value in force.

- **The harm it prevents:** a change that loses what a person wrote. The refusal of each real change stays.
- **The one rule:** with no key taken out, the file stays as it is.
- **What is lost:** nothing.
- **Back:** `Unset` in `settings/effective/edit.go`.
