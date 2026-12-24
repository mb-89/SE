# The same said in fewer lines

- **Different:** nothing that anybody can see. These places say the same in fewer lines: the check of a page that loads from outside, the texts of the rules of the comments, the search and the entries of help, the answer of an import, the name of a file from a person, and the check of a path in the vault.
- **Gone from the code:** `frame.StyleBranch` (it only handed on `io.ObsStyleBranch`), and the named types `frame.Clock` and `data.Excluder`. Each stands in its one field now.
- **How it was checked:** a program ran the start and this branch side by side, and all answers were the same. It took 2,000 pages for the check of loads (200,000 in the first round), 20,000 vaults, 1,400 imports, 20,000 names, 5,000 finished files and 700 questions to help. Then about 60 faults were put into the new code by hand. Most of those that no test saw have a test now; a few in lines that say what they said before have none, as at the start.
- **What is lost:** nothing.
- **Back:** revert the commits "Pages: ..." and "Help: ..." one by one.
