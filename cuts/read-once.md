# A retro reads the log and the names of the files once

- **Different:** one overhaul read `.se/op.log` four times, and asked Git three times for the names of the files. For each command that nobody ran it asked Git for the
  same commits and the same file again. Now each of them is read once and handed on. The document of a retro is written by the same function as its pages.
- **For whom:** who runs a retro. Git is started less often, and the report is the same. The time was not measured.
- **The harm:** a command that is proposed to go, though the project does not have it for 90 days. **The one rule:** the first commit after that day holds
  the file and the text that brought it. **What is lost:** nothing.
- **New case:** a command whose file came later and has no text of its own, in `TestOverhaulProposesToDropWhatNobodyUses`. Only a reader would have seen that loss.
- **Kept answer:** the text of a file is kept for one retro, by its name, at one commit that does not change.
- **Back:** revert the commit.
