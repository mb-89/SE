# The guidance is decoded once

- **What is different:** Go reads the answer of CUE into one type, in one call. Two notes of one name are counted in Go, so `names` in
  `process/model/guidance.cue` went. The front matter of a note is parted by `keep.Cut` alone.
- **For whom:** who writes notes. The warning "the note ... reaches no step; its tags: ..." names the tags in the order of the alphabet, as the note itself has them.
- **The harm** of the old way: the same notes were decoded three times, and two places said what a double name is.
- **The one rule:** CUE picks, orders and checks; Go reads the answer once.
- **What is lost:** nothing. The steps, notes, digests, pins and findings of both sizes, and of broken models and notes, are the same bytes as before,
  but for that order.
- **How it comes back:** `noteFile`, `fillNotes` and `duplicates` of the start, and the field `names`.
