# One package finds a place in a document and in its template

- **What is different:** `se/internal/derived/place` reads JSON Pointers, takes a value out of a document, turns a document into CUE and asks a template for the field at a path. Before, the
  gate and the widgets of the forms each had all of this, and the forms wrote the signs `~0` and `~1` in five more places.
- **For whom:** a person who fills a form of a document that has one broken entry in a list. Before, a list with a wrong plain entry, such as a text between the objects, lost its shape: each
  good entry beside it said "The template has no field here", with a button to remove it. Now the good entries have their fields. The same holds for the words of the problem that `se form` gives.
- Also: a wrong value under a name with a hyphen or a blank is now found by the widgets as the gate finds it, for CUE quotes such a name.
- **The harm that the old way prevented:** none; it was a copy.
- **The one rule that does:** where a list has no entry of an index, its place is what each entry may be.
- **What is lost:** nothing. All templates of se-std were drawn, checked, written and read at the start and here: each example, and up to 60 faults of it, 1,760 documents. The 5,072 lines of the gate are the same. The forms above differ,
  and the empty cell that `one-header-and-one-write.md` names.
- **How it comes back:** each side gets its own functions again.
- **Why it stands below `derived`:** two modules need it, sedoc and pages. The list of the imports between modules may only get shorter (`se/tests/modules/testdata/between.yaml`), so a package that both use is of no module.
