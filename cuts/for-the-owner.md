# For the owner: left in, and yours to say

- **`notes/collect`** is a name in the contracts that nobody answers, and `process` and `work` say that they call it. My proposal: take the name out with #2517, for the
  preparation of a gate does this work already.
- **F54, sentence c** names the field report of a worker as a collector of notes. se-flow writes that report now. My proposal: the sentence names the gate and the retro only.
- **`lrn-001`, `lrn-006`, `lrn-008`, `lrn-010`** have no code that gives them. My proposal: they go into `gone:` with the name above.
- **A fault that was there before, read in the code and not run:** a comment of a review sends its file with the note (`path` of `notes/add`), but Learn does not hand
  the file to the store. So the line "comments wait" can name no file. The repair is one field in `notes.Add`. It needs a decision on old notes: the store refuses a note
  that it holds already without a file. I left it out, for it changes what you see.
- **`retro.MostTime`** has no caller. It waits for #2905 and stays.
