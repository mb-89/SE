# Seven issues for the work that has none

> [!bluf]
> 37 pieces of the trial branch have no issue. They fit into seven new issues, and eight of the pieces are in #3030 in part.
> Each text below is a first screen. Nothing is filed yet.
>
> For the parts of 1 to 5 that are marked, the owner said on 24 December that they stay on the trial branch. That is no yes for `main`: each piece gets it
> on its issue.
>
> One order holds for all: #3030 first, then the sentinel, then the rest. The later pieces were built on these two.

| New issue | Pieces of the table | You see it |
| --- | --- | --- |
| 1. One list of rules | sentinel, settings-command, go-test, big-files | yes |
| 2. A push tells you when SE did not look | push-looks, and what #3030 lacks of eight pieces | yes |
| 3. SE costs less time | speed, slow-laptop, one-look, no-history | yes |
| 4. What new users met | stories, owner-texts, faults-seen, form-phone, win-finds, cd-guard, S3.r3, review-1 | yes |
| 5. You are asked for fewer looks | looks, untested, unfinished, CK2.1 | yes |
| 6. SE is smaller, and its parts stand apart | declared-reads, fewer-reads, contests, less-tests | nothing |
| 7. The tests of SE are steady | red-tests, hub-rig, live-settings, keeper | nothing |

By the rule, 6 and 7 need no yes from you where their checks are green, for you notice nothing.

## 1. SE has one list of rules, and each rule has one level

The owner said on 24 December that the one sentinel stays on the trial branch.

- **Today:** a rule that stops an agent and a rule that checks a text have settings of two forms. You cannot see all of them in one place.
- **After:** all rules stand in one list, with one scale from off to block. You set each with one command, `/se:cfg set`. A rule at block stops an
  edit before it is written. A large file or a compiled program stops the commit.
- **Your yes:** an agent brings the built work into `main`. You see the result before it goes in.
- **You decide:** does SE help an old project over to the new names? My advice is no: `/se:status` names each old key and its new place. With yes, a
  command that moves them comes back; with no, you or an agent change them by hand once.

What git says: sentinel goes over after #3030 and the texts kept by hand; the other three collide with `main` in two or three files each.

## 2. A push tells you when SE did not look

The owner said on 24 December that this stays on the trial branch: no "all good" without a look, and Git itself checks what an agent commits.

- **Today:** a push can go out although a check gave no answer. A private or large file that a later commit took out again still goes to GitHub.
- **After:** a push looks at each of its commits, and stops for such a file with one line that takes it out. A check that gave no answer stops the push
  or says that nobody looked.
- **Your yes:** an agent brings the built work into `main`, after #3030. You see the result before it goes in.
- **You decide:** nothing more.

#3030 brings the first half of this: Git's hooks for an agent's push, and the prompt for your yes. This issue holds what came after it on the trial
branch. The pieces are dev-hooks, commit-hook, yes-proof, no-silent-pass, three-repairs, nohang, above-projects and the texts kept by hand, each in
part, and push-looks. What of each is left must be compared again when #3030 is in `main`.

What git says: the pieces collide with `main` in 2 to 45 files. After #3030 it is less; nobody has measured that yet.

## 3. SE costs less time, on GitHub and on a slow laptop

The owner said on 24 December that this stays on the trial branch: a faster check on GitHub, and SE on a slow laptop.

- **Today:** GitHub's check of a change takes about 39 minutes. On a slow laptop an edit or a test makes you wait for many small programs.
- **After:** GitHub's check takes about 10 minutes. `se test` and the first `/se:status` come sooner. `se push` takes about twice as long as in the
  best state of the trial.
- **Your yes:** an agent brings the built work into `main`. You see the result before it goes in.
- **You decide:** may `se push` take that longer? My advice is yes: a kept answer once let a failing test out. With yes, SE asks Go at each push. With
  no, the old speed comes back with that risk.

The page prelim/slow-laptop.md has the times, simulated. The cost of a push in the trial went from 412 to 1,090 reads.

What git says: by git alone the speed work goes over by itself. The other three collide with `main` in 7 to 21 files.

## 4. SE does what a new user expects

The owner said on 24 December that played days stay: agents play the day of a user again after each change of the texts.

- **Today:** played days with new users showed places where SE says too little, names no way on, or takes the wrong project.
- **After:** `se release` says when your newest work is not in it. With several projects open, SE works on the one that you mean, or asks. Each remedy
  says what you type. A form no longer zooms the page on a phone.
- **Your yes:** an agent brings the built work into `main`. You see the result before it goes in.
- **You decide:** nothing more.

The commits name each find, and most have a test that was red first. #3030 has the part on several projects already.

What git says: the stories collide with `main` in 20 files, faults-seen in 31, the others in at most 8.

## 5. You are asked for fewer looks

- **Today:** a small change of a text asks you to look again at many others that rest on it.
- **After:** SE asks only from a story to its use cases, its requirements and their tests. The stories and requirements promise only what SE does.
- **Your yes:** an agent brings the built work into `main`. You see the result before it goes in.
- **You decide:** may the stories lose what SE does not do yet? My advice is yes: a story then promises nothing false, and the backlog keeps the idea.
  With no, the sentences come back.

What git says: the pieces collide with `main` in one to five files each.

## 6. SE is smaller, and its parts stand apart

On smaller parts the owner said on 24 December: "Modules changes need to staY local. But yes, challenge for the overhauls: every connection that has
many elements; reduce."

- **Today:** a change in one part of SE often reaches others, and some code and documents serve nobody.
- **After:** each part names what it reads and changes, and is refused anything else. About 5,000 lines less.
- **Your yes:** not needed where the checks are green, for you notice nothing.
- **You decide:** nothing more.

No feature goes with this issue: the ten that the trial had taken out come back on provisional/features-back. 28 old documents then stand only in the history of Git, and the morphological box is a list in place of a picture. If you miss one, say so.

What git says: the contests and the smaller tests need the pieces before them. declared-reads and fewer-reads collide with `main` in 26 and 29 files.

## 7. The tests of SE are steady

- **Today:** a check of SE sometimes fails although the work is fine.
- **After:** the known causes are gone: a port taken twice, a wall clock in a test, a rig that starts its hub too late.
- **Your yes:** not needed where the checks are green, for you notice nothing.
- **You decide:** nothing more.

#3028 has one of these causes already.

What git says: hub-rig collides with `main` in six files; the others are small.

## Not checked

- The words "goes over by itself" are by git alone. No test of these pieces has run on `main` yet.
- Nobody but the author has read these texts, and no fresh reader was played with them.
- Each issue still needs the full template: what it serves, its checks and its files.
