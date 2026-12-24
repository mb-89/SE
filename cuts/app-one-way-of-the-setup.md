# The setup writes, checks and removes in one way each

- **Files of a harness:** `filesFor` says which files SE has for a harness, and `register` and `registered` both ask it. For Copilot only the presence of a file
  counts, as before. A skill that a component brings no more goes with its folder at once, not after the other files.
- **Removal from the installation:** `taken` removes, for a component that goes and for a side tool that has no such file any more. The door of the files says that a missing file is
  no error (`files.Real.Remove`), so nobody asks for that again. Each other error still stops the removal, and the file stays in the lockfile.
- **Record of the project:** a record with nothing in it is removed with no read before it. An error of the removal still comes to the person.
- **Components of se.yaml:** `asked` reads them for what is missing and for the list of the tool files, each with its own fields, as before.
- **Programs:** a file in `bin/` is a program. A lockfile with a program that SE has no more gets its error from the release source, and not from the embedded files.
- **Harm that it prevents:** two lists of the same files do not agree.
- **Lost:** nothing else.
- **Back:** take the commit back.
