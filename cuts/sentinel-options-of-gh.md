# The options of gh and of git are read in one way

- **What is different:** `Filed` and `Says` went through the options of gh by hand. They use the option reader that each other program has. It learned
  that a word of gh holds one short option, with `=` or without. A Git command is read once for each command (`gitOf`), and not once for each question.
- **For whom:** nobody, but for one word: with `gh gist` and two files that the sentinel cannot read, the refusal may name the other one first.
- **The harm** of the loops: each new option had to be told three times.
- **The one rule:** a table says which options take a value, and one reader reads.
- **What is lost:** nothing. The comparison of `sentinel-one-strip.md` holds for this cut too.
- **How it comes back:** take the functions of the start back; no other cut needs them gone.
