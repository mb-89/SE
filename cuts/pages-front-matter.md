# The front matter of a note comes from the YAML library

- **Different:** the library writes the title and then the fields in the order of their names. Before, the frame built the YAML node by node for the same.
- **What is lost:** nothing. 20,000 made pages gave the same bytes, but for a field with the name `true`: it has quotes now, so it stays a text.
- **Not the same:** the library sorts a number in a name by its value (`a2` before `a10`). No page that a program of SE makes has fields of its own.
- **For whom:** nobody notices it.
- **Back:** revert the commit "Pages: the frame says each thing once".
