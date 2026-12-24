# One list names the private files that no commit takes

- **What is different:** the handover and the retro each had a function that finds it, one that words its refusal, and a branch at a push. Now `secrets()` in `checks/intogit`
  holds a line for each. The rules, the causes and the remedies are the same words.
- **For whom:** only the author of a module: `Handovers`, `Retros`, `HandoverRefusal` and `RetroRefusal` are gone; nothing outside asked them.
- **The harm that it prevents:** a private file goes to a remote for good. **The one rule:** each kind of private file is one line of the list, and a commit and a push read
  the same list. **What is lost:** nothing. One small thing changes: the command that allows a large file names no file twice.
- **How it comes back:** a function for each kind, as before.
