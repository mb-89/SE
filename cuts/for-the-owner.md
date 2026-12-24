# For the owner: left in, and yours to say

- **F54, sentence c** names the field report of a worker as a collector of notes. se-flow writes that report now, and the collector of SE has no caller until #2517. My proposal:
  #2517 says whether the part for a worker is still wanted.
- **A fault that was there before, read in the code and not run:** a comment of a review sends its file with the note (`path` of `notes/add`), but Learn does not hand
  the file to the store. So the line "comments wait" can name no file. The repair is one field in `notes.Add`. It needs a decision on old notes: the store refuses a note
  that it holds already without a file. I left it out, for it changes what you see.
- **`retro.MostTime`** has no caller. It waits for #2905 and stays.
