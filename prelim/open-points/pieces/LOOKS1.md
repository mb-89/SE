Provisional LOOKS1: The status bar has a small file, and a problem waits for the next step

What the person sees: In two more places SE does something else than your text says. SE writes one small file into the project, which Git does not keep. The status bar reads the counts and the current step from it, and SE never reads its own state back. And a new problem reaches the agent at its next step, or with your next message. While one long command runs, that can take longer than the one minute of your text. Nobody has measured how long.

Provisional decisions:
- SE keeps one small file with the counts for the status bar; instead of your text, where SE never stores the state on disk; why: the program that draws the bar only reads a file, and when you delete it nothing is lost; no file says which steps are done, as you wanted; if no: the file goes, and the bar needs another way to its counts, or shows none
- A new problem waits until the next step of the agent; instead of one minute at most; why: your minute is marked as a guess, and breaking into each step costs time and turns; if no: SE gets a way to break into a running step

Theme Inside SE: LOOKS1
