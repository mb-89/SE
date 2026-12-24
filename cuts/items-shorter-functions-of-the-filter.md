# The filter notes its first error

- **What is different:** the parser and the run of a filter handed each error up through each call. Now they note the first one and come to
  the end. A function of the filter gives one answer, which can be an error, and says its type once. `Names` had no reader any more.
- **For whom:** nobody notices it. About 100,000 filters made at random ran in the old code and in the new one, right and broken ones. The tree,
  the answer and the words of the error were the same. One text that nobody reads differs: `note.keys()` failed with a panic, and has a cause now.
- **The harm it prevents:** a filter finds other items than the person asked for, or its error points at the wrong place.
- **The one rule:** the first error counts, and no item matches after it.
- **What is lost:** nothing.
- **How it comes back:** revert the folder `se/internal/items/filter`.
