# The gate looks below a wrong place with one walk

**What is different:** the walk goes by the value of the document, and not by the kinds that CUE gives. **For whom:** who reads an error of a document. The errors are the same.
Only the words after "allowed" changed, and only where a wrong entry made CUE lose the whole list. Such an error said `_|_ // field not found: 1`. It names the fields of an entry now.

- **The harm that it prevents:** an error names a whole list or object, and the reader looks for the wrong value.
- **The one rule:** go into each object and each list of the document that is wrong, and name the deepest wrong place.
- **What is lost:** nothing. We compared both gates over each template of SE with some 1,000 changed documents.

**How it comes back:** take back `inside.go` and `gate.go` of 2af93f6e3.
