# One join says whether somebody else changed a document

**What is different:** when a form comes back, SE joins its answers with what the document says now. A second walk over the same three values said before whether that is needed. The join says it itself now.
**For whom:** who gives a form back a second time, while somebody else changed the document.

- **What they see:** SE took some rows of a list before, and somebody changed another place since. The rest of the rows is taken now, also where the rows have no names. Before,
  the answer said that this list was not taken.
- A form for something new, with `--to` a file that is there, is taken when the join gives exactly the answers. So the file may hold a part of the answers, such as some rows of a list.
  Nothing in it is lost then. Before, SE refused the form when a list had fewer rows than the form.
- **Repaired on the way:** somebody emptied a list, and the form took the whole list out. The empty list stays now, and the answer names it. Before, the form wrote over it.
- **The harm that it prevents:** a form writes over what another person wrote since it went out.
- **The one rule:** a value that only one of the two changed is taken. Where both changed it, the document stays, and the answer names the place.
- **What is lost:** nothing.

**How it comes back:** take back `follows` in `se/internal/pages/forms/back.go`.
