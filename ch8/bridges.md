# Bridges as remotes: notes (10 Dec)
Status: ideas, in the [backlog](../backlog.md). Nothing is built. Diagrams: [bridges.html](bridges.html). Prior art and the full list of uses: [git-research.md](git-research.md), section "Bridges as remotes".

## The idea
A document is a branch in a Git repository (a vault): a manifest and its files. Each place it goes is a remote. The remote is a program (`git-remote-<name>`). A push publishes the document there. A pull brings back what happened there. This is the model of the person's other machine and of obs's adapters.

## First: the HTML remote
The person's choice for the first try (10 Dec): it is the cleanest case.

How it works:
1. `git remote add html html::~/se-html/ch8` names one folder per document.
2. `git push html doc/ch8` renders the pushed tree into the folder: `index.html`, its assets, and a file with the pushed commit id.
3. The person opens the page through a small local server (`se html serve`) and comments on selected text. The server writes each comment as `comments/<id>.json` in the folder.
4. `git pull html doc/ch8` makes a new commit on the pushed commit. It adds the comment files. The merge brings them into the work.
5. An open comment is a finding. A reply or a resolve changes or deletes the comment file, and a push sends it back.
6. A push is refused while the folder has comments that are not pulled. The answer is "fetch first", as Overleaf does.

Why these choices:
- The folder holds the whole state of the remote. A test can make one in a temporary folder; a fake needs no network.
- The pull builds on the pushed commit, so every clone gets the same commit ids. The snapshot spike did not, because it had no such anchor.
- A page opened from a file cannot write files, so a local server takes the comments. Without it, comments would need a download and a copy.

A comment file (W3C Web Annotation, cut down):
```json
{"id": "c1", "author": "reviewer-1", "created": "2026-12-10T19:02:00Z",
 "commit": "4cabe46", "body": "This step needs an example.",
 "target": {"prefix": "the worker pushes ", "exact": "its branch", "suffix": " and reports"},
 "replies": []}
```
The anchor is the quoted text with its prefix and suffix, not a position. After the text changes, the page finds the quote again by a fuzzy match (Hypothesis's method). A comment whose quote is gone is shown as "orphaned", not lost.

To think through in detail:
- Who renders: SE's own page generator (`ch6/pages.py` today) or obs-html behind the remote. Reuse wins if obs-html fits.
- One folder per document, or one folder for all documents with a folder per branch.
- Several reviewers: comments from more than one person, and the author name.
- What the manifest lists: which files, in which order, and which parts do not travel.
- Later forms of the same remote: a shared folder, or a Claude artifact, where the comments are built in.

## Second: a cloud session as a remote
1. `git push session task/i7` pushes the task branch to GitHub and starts a cloud session on it. The brief is a file on the branch.
2. The worker clones from GitHub, works, and pushes `work/i7` to GitHub.
3. `git fetch session` fetches `work/i7` and asks the session for its state and report. The report becomes a note.
4. `git branch -r` shows every worker and its branch: the board.

GitHub stays. Cloud sessions clone from GitHub and push to it, so GitHub carries the commits. The remote hides it: the person and the integrator type only push and fetch. A second form, `session::local`, runs the worker in a local worktree and needs no GitHub.

Open point: a program needs a way to start a cloud session. Claude has tools for it, but a helper program is not Claude. If there is no such way, the integrator does that one step, and the helper does the Git part.

## obs's adapters as remotes
obs builds documents from Obsidian notes, with adapters (obs-html and others) for each output. Each adapter can be a remote: push renders, pull brings back what the output can hold (comments, status). Then SE's `html::` and obs's HTML adapter are one program, not two. Check this against the other machine's work before SE builds its own.
