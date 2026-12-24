# Smaller ways to the same in the pages and the help

Nobody notices these. Each one is the same thing said once, or with what the language has.

- **The front matter of a note** (`frame.go`): the YAML library writes the fields in order by itself, so SE builds no tree of them. A name with a
  number in it stands by its number now, `a2` before `a10`. No page of SE has such a field.
- **The path of a file in the vault** (`frame.go`): `fs.ValidPath` says what a clean path inside the folder is.
- **The temporary vault** (`frame.go`): one loop removes the files and the folders, the longest path first.
- **The name of the temp folder of a page** (`frame.go`): `rand.Text` gives it, with 130 random bits for 64 before. It is still `se-page-` and letters.
- **The branch of the style** (`frame.go`): it stands in `se/internal/io` alone, and has no second name in the frame.
- **The search of the help** (`help.go`): the best entries are gathered, and a tie is two topics among them. The everyday words that `words` leaves out
  anyway stand only there.
- **The island of a copy** (`comments.go`): one pattern finds the script elements, and the JSON library reads the comments. A copy with a
  letter that gets longer in lower case, such as İ, before its island is read right now. Before, SE looked in the wrong place.
- **The three kinds of an entry** (`model.go`): one shape for the file that is read and the file that is written.
- **A stored file of a name with no letter** gets another text in its refusal: that its principal is not the form of its names.
- **A file `comments.json`** in the store is none of SE's names now. Before, it counted as the one of a reader "json".

**Proof:** `se help` gave the same answer to 120 questions, old and new. 4000 pages gave the same vault or the same refusal, and 30000 pieces of HTML
the same loads from outside.

**How it comes back:** take back the commits with the frame, the help or the review in their first line.
