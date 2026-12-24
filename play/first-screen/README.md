# The first screen of an issue

> [!bluf]
> `shot.js` shows what a person sees first of an issue in the cockpit, at the size of a phone. It reads saved copies and stops each write.

1. Save the issue and its comments beside each other: `<n>.json` and `<n>.c.json`, both from `gh api`.
2. Run `OUT=<name> node shot.js <flow.html> <state> <n>...`, with the state `se:wait-input` or `se:wait-output`.
3. Look at `<name>-list.png`, or read `<name>-list.txt`.

`NEW=1` takes the text of an issue from `new-<n>.md`, so you can see a text before anybody writes it on the issue.

`before.txt` and `after.txt` are the five screens that fresh agents read as the owner, and `key.md` is the key. The result
stands in `prelim/lector/story-of-an-issue.md` on the branch `provisional/story-of-an-issue`.
