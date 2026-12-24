# The setup reads the components of a se.yaml in one place

**What is different.** `askedIn` reads the entries under `components:`. What a project needs and which tool files it uses had a reader each, with half of the keys.

**For whom.** Somebody whose se.yaml has a wrong type in an entry, such as a list as `version`. `RUNME setup list` then names neither the tool files nor the missing components. Before, only the
one of the two whose keys were wrong was silent. `se check` names such an entry as before.

- **The harm it prevents:** the setup says nothing of a component that is missing.
- **The one rule:** one reader for one part of a file.
- **What is lost:** the half of the list in the case above.
- **A door that fails.** A se.yaml that cannot be read gave no line and stopped nothing. It is the same now.
- **How it comes back:** `needs` and `toolFiles` in `se/internal/install/editable.go` at 8fad1a13.
