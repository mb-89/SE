# A components list with wrong types in several entries names them all at once

- **What is different:** the refusal of a `components:` in `se.yaml` where one entry is no map and another has a field of a wrong type, such as `obs: 4` and `vale: {version: [1]}`.
  Before, it named the entries that are no map, and the wrong fields only after these were repaired. Now one refusal names all, each with its line.
- **For whom:** a person who sets up a component with such a list. A list with one kind of fault gives the same words as before.
- **The harm** that the two steps prevented: none. The list was decoded twice, once for the names of the fields and once for their types.
- **The one rule:** the list is decoded once.
- **What is lost:** nothing.
- **How it comes back:** decode the list into maps first, and stop at a fault there.
