# CUE is asked once for the fields at a place

- **What is different:** a template keeps the names of the fields at each place that was asked for, at most 1,000 places. Writing a document asked CUE for the same names for each object in it, which took most of the time.
- The order of the fields asks the document only for the names that the template does not order. Before, it read the whole document again for each object in it.
- **For whom:** a user waits less for a write; the texts are the same. `TestAnyDocumentKeepsItsText`, the longest test here, took 61 s and takes 21 s on the same busy computer.
- **Does the kept answer follow its inputs?** They are the template and the path. A template never changes after it is loaded, and the path is the key. `TestKeptNamesAreThoseOfTheTemplate` holds
  both and the bound.
- **How it comes back:** `order` calls `place.Fields(t.at(p))`.
