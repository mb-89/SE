# The rules across the comments of a set stand in Go, not in CUE

`se/internal/pages/review/comments/comments.cue` is gone. CUE still reads obs's own schema and checks the shape of a set. The five
rules across entries, and the loop of replies, are now one function in `comments.go`, `breaks`.

- **The harm it prevents:** a comment set that obs would refuse gets into the store, and then no page builds.
- **The one rule that would do:** an id once, an author of names, a target decided once, an answer to a comment that is there, no loop.
- **What is lost:** nothing that a person sees. Before, Go had to turn the path of each CUE error back into the rule and its words. Now
  the rule says its words itself.

**Proof:** 1500 changed sets went through the old check and the new one, in all three forms and as two sets together. Each verdict was the
same but for one case, and so was each text but for four.

**What is different:**

- A stored file without the list `decisions` is refused now, as obs's schema wants it. The old rules filled the list in. SE always
  writes it, so only a file changed by hand is hit.
- Four texts on a wrong `names` differ, such as `names: field is required but not present` for a file without names. Before it
  said that the list `[]` was too short.
- A loop of replies that goes over the sets of two authors gets the words `together with the stored comments` in front too.

**How it comes back:** take back the commit with this file.
