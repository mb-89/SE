# A wrong facet is told once in the editor

- **What is different:** an open item with a wrong facet showed the finding itm-025 twice: from the saved file and from the text. The
  list of what the check of a text finds (`items.TextRules`) did not name it. Now it does.
- **For whom:** a person who edits a requirement. A facet that is repaired and not saved yet shows no error any more, as it is with each
  other field.
- **The one rule:** what the text says takes the place of what the saved file said.
- **What is lost:** the second copy of the same line.
- **Back:** take `RuleFacet` out of `items.TextRules`.
