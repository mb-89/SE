# One join says whether somebody else changed a document

**What is different:** when a form comes back, SE joins its answers with what the document says now. A second walk over the same three values said before whether that is needed. The join says it itself now.
**For whom:** who gives a form back a second time, while somebody else changed the document.

- **What they see:** SE took some rows of a list before, and somebody changed another place since. The rest of the rows is taken now, also where the rows have no names. Before,
  the answer said that this list was not taken.
- **The harm that it prevents:** a form writes over what another person wrote since it went out.
- **The one rule:** a value that only one of the two changed is taken. Where both changed it, the document stays, and the answer names the place.
- **What is lost:** nothing.

**How it comes back:** take back `follows` in `se/internal/pages/forms/back.go`.
