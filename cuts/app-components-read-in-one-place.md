# The setup reads the components of a se.yaml in one place

**What is different.** `asked` reads the entries under `components:`, and each caller says which keys it wants. What a project needs and which tool files it uses had a reader of the file each.
`usersOf` says who asks for a component. The list of what is missing and the removal of a component had it each.

**For whom.** A user would not notice it. A wrong type in one key hides nothing from a reader that does not ask for that key, as before.

- **The harm it prevents:** the setup says nothing of a component that is missing.
- **The one rule:** one reader for one part of a file, and each caller names its keys.
- **What is lost:** nothing.
- **A door that fails.** A se.yaml that cannot be read gave no line and stopped nothing. It is the same now.
- **How it comes back:** `needs` and `toolFiles` in `se/internal/install/editable.go` at 8fad1a13.
