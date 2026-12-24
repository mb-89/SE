# The places of a document are read by one set of functions

**What is different:** `sedoc`, the widgets and the reader of forms each had functions for a JSON Pointer and for the value at a path.
They stand once in `se/internal/sedoc/places.go`. **For whom:** who fills in a form of a document that holds a wrong entry in a list.

- **What they see:** the right entries beside the wrong one keep their fields. Before, the form said of each of their values "The template has no field here", with a button that removes it.
- A choice of the keys of other rows stays when a key with a hyphen has a wrong value. Before, the form said that there are no options yet.

- **The harm that the copies prevented:** none. They came to be one after the other.
- **The one rule:** a path is a list of names and indices, and `Get`, `Without`, `With` and `At` read it.
- **What is lost:** nothing. The forms of each template with some 300 changed documents are the same but for the two points above.

**How it comes back:** take back `places.go` and `shape.go` in `se/internal/pages/forms/widgets`.

**A doubt:** the widgets import `sedoc` now, so a change below `sedoc` reaches them too. The reach of all of SE went from 47.7 % to 48.1 % by that. A package for these functions
alone avoids it. But then the module pages imports one package more of the module sedoc, and `between.yaml` may only get shorter.
