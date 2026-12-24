# Three faults of the start that are repaired

- **A wrong facet in the editor.** In an open item a fault of a facet (itm-025) stood twice, once of the saved file and once of the text, and stayed after a repair that was not saved. Now the text
  alone counts, as for the other faults of a text. For whom: who edits a requirement. Proof: `TestTextReplacesSavedItemFindings`. It comes back when `ItemsFacet` leaves the list in `publish`.
- **A new base that Git does not give.** After many changes a start moves the base of the index to the head commit. When Git failed in that moment, SE threw the read index away and built it anew, and
  that failed too when Git still did not answer. Now the old base stays with its paths, the answer is right, and the next start moves the base. `Stats.Warning` says it. Proof:
  `TestAStartThatCannotMoveItsBaseKeepsIt`. It comes back with `rebuild("the new base failed")` in `load`.
- **An ask for a list of IDs that is nil.** `AskIDs` with nil was refused as an ask with no IDs. Now it is an empty list: nothing is known, and the count of the items is right.
  No caller sent one. It comes back when `AskIDs` hands on the list as it is.
