# The places of a value stand once

- **What is different:** `sedoc/value` has the paths of a JSON value, the JSON Pointers, the step from JSON to CUE and the names of the fields. The gate and the widgets had each their own copy
  (`widgets/places.go` is gone), and the forms wrote and read pointers by hand in six places. `keep.JSONable` stands for the copy of it in `home.go`.
- **For whom:** a developer.
- **What a person can notice:** a form with a wrong value at a name that CUE quotes, such as the criterion `always-lit`, now keeps the choices of the other fields.
  The copy of the widgets did not take the quotes off, so it did not find that value.
- **The harm** that two copies prevented: none. **The one rule:** a place is read and written in one package. **What is lost:** nothing.
- **A second thing that a person can notice:** a form whose list has one entry of a wrong type, such as a number where a function belongs, now gives the other entries their fields.
  It said "The template has no field here" at each of them, with a button that removes the value. The widgets asked the template for the entry with its number alone;
  the gate asked for any entry too, and both ask with `value.Entry` now.
