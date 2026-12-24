# Work without progress: a sweep of 24 December

The class: something slow is taken for dead, ended, and begun anew from nothing; work that grows with the history and not with what changed; long work under a lock that short asks need.

Three agents searched SE and se-flow. A fourth tried to refute each case. Only cases that held stand here. Not all are measured: each repair begins with a number or a red test.

## 1. The known repair is not on the trial branch: a look that takes over 30 s still ends the module host, again and again

- Weight: high. Kind: no-progress
- Where: SE: se/internal/hub/parts.go fault(); se/internal/hub/fault.go stuckAfter; se/internal/checks/owner.go look(); se/internal/hub/daemon.go with handover.go AgainEnv
- Branches: SE main and dev-next. Repaired only on origin/provisional/main-second (1fa44e95c, 651a6fb77, 7a0e84887, b8cdf1c99); neither main nor dev-next holds these commits.
- Proof: dev-next fault.go:23-27: `const stuckWait = 30 * time.Second`, `return n.Wait + cmp.Or(n.Stuck, stuckWait)`. dev-next parts.go:89-92: on Stuck it calls `p.endHost(program, f.From, ...)` with no count of earlier ends (main parts.go:96 `p.endHost()`). main-second has the count: parts.go:148 `mayEnd(id, within)`. dev-next owner.go:326-328: "The caller holds o.mu" stands above look(), and answer() takes the same lock (line 779). For parts of the hub itself, daemon.go:326-327 asks AgainEnv, and handover.go:59 counts only starts younger than faultWindow (1 minute). One failure takes at least 30 s, so three never fall into one minute.
- What a user meets: Someone opens a big project. SE's checks look again in the background, and the person's next command asks the checks. The ask waits behind the lock and counts as stuck after 30 s. The host is ended and the work is lost. The next host starts the same look from nothing. The person sees "is stuck" findings, slow commands and never an end.
- Repair: Bring 1fa44e95c, 651a6fb77, 7a0e84887 and b8cdf1c99 into dev-next, and get main-second into main.
- The opponent: Confirmed. Kept as the one entry for the known case; 'The known case: the look reads Git's history while it holds the lock of the checks' is its double. git merge-base: 1fa44e95c, 651a6fb77, 7a0e84887 and b8cdf1c99 are ancestors of main-second only, not of main or dev-next. fault.go gives Wait + 30 s, and checks/run declares no wait. dev-next parts.go fault() ends the program at each stuck fault with no count; main-second has mayEnd(). dev-next work() holds o.mu around step(), which calls look(), and answer() takes the same o.mu. Limit: on dev-next an ask for the open looks (a prompt) answers at once until the first look is done (o.begun), so there it is an ask for named files, for --all or for the trace that gets stuck. The commits need a port by hand: judge(), ahead() and lastPush() differ on dev-next. Weight high.

## 2. A module that dies more than about 20 s after its start is started again for ever, and never counts as broken for long

- Weight: high. Kind: no-progress
- Where: SE: se/internal/hub/supervise.go exited()/ended(), recent(), Tick()
- Branches: SE main and dev-next. Not repaired on main-second either: it has the same lines at 332-337 and 357-360.
- Proof: dev-next supervise.go:77-79: `faultWindow = time.Minute`, `brokenFor = time.Minute`, `maxFaults = 3`. Lines 310-315: `m.faults = append(recent(m.faults, now), now)`, then `else { s.start(m) }`. recent() (344-347) drops faults older than a minute. Tick() (554) sets `m.faults = nil` after the minute and starts again. main: 114-116, 328-333, 353-356, 546-547. The finding for each restart is only a warning: parts.go down() "ended and was started again".
- What a user meets: On a big project the host runs out of memory, or Go ends it, half a minute into the first look. The hub starts it again at once, and it does the same work and dies again. The laptop is busy for hours. The person sees only the warning that the part was started again.
- Repair: Count the exits over an hour as well, as main-second does for stuck parts. After the third, wait longer each time and say once, as critical, that this part does not come up.
- The opponent: Confirmed on both branches; I did not check main-second. The number is about 30 s, not 20 s: recent() drops faults older than 1 minute, and the third fault must come within 60 s of the first, so two runs of 30 s each never reach maxFaults = 3. Then ended()/exited() calls s.start(m) at once, with no longer wait. After a broken minute, Tick() clears the faults and starts again, so there is no lasting end either. Down tells only a warning. What makes the host die (memory) is assumed, not shown. Weight medium to high.

## 5. Who waits 3 s for the git that another part runs starts the same git again beside it

- Weight: medium. Kind: no-progress
- Where: SE: se/internal/io/vcs/shared.go shared() and look()
- Branches: SE main and dev-next
- Proof: shared.go: "patience is how long a part waits for the answer that another part asks git for. Then it asks by itself", `const patience = 3 * time.Second` (main:47, dev-next:52). Timers: main 82, 220, 237; dev-next 87, 239, 256. The running git already has a limit of its own (limitOf), so the second start knows nothing more than the first.
- What a user meets: On a repository where `git status` takes 10 s, several parts start the same status at the same time after 3 s. All of them get slower, the machine is busy, and the limits of the two cases above come nearer.
- Repair: Wait as long as the running git lives. Ask anew only when it failed or was ended.
- The opponent: Confirmed on both. shared(): after patience (3 s) the waiter calls fn() itself, though the running git has a limit of its own. look(): the next one waits 3 s, the others 6 s, then each looks alone. It is a choice that the comment gives ('a git that hangs costs the others this time, and no more'), and the number of starts is bounded by the number of waiting parts. A slowdown, no endless loop. Weight low to medium.

## 6. On main, a command that asks the checks waits in a loop with no end

- Weight: medium. Kind: no-progress
- Where: SE: se/internal/checks/owner.go askOwner()
- Branches: SE main only. dev-next has an end (stillFor, 20 s without progress, line 934 and 949-950).
- Proof: main owner.go:746-753: `for { res, err := items.AskRecord(...); if err != nil || res.Due == 0 || ... { return ... } }`. While the owner answers and names files that are due, the loop asks again. It looks at neither time nor progress.
- What a user meets: The owner of the checks comes no further with one file. `se check` then prints nothing and never ends; the person has to stop it by hand.
- Repair: Take the rule of dev-next into main: end the loop when the number of due files has not fallen for 20 s.
- The opponent: The loop is as described: main askOwner() ends only on an error, on Due == 0, or for trace and looks. But the given trigger is wrong. One file cannot hold it up: each ask checks at least one batch of 32, check() takes these files off the list, a file that cannot be read gives an error, and an ask over the bus wait (5 s) gives an error too. Each of these ends the loop. The real way in stands in the comment of dev-next askOwner(): an index that follows no file makes each changed file due again at each ask, and on a slow disk that has no end. So it needs no file watcher, many changed files and a slow disk. main only. Weight low to medium. The repair is that of dev-next, with its argument 'more'.

## 8. The hub that crashes each time is started again three times a minute with the same open folders

- Weight: medium. Kind: no-progress
- Where: SE: se/internal/hub/revive.go Reviver.Run and again()
- Branches: SE dev-next (main has no revive.go)
- Proof: revive.go, comment of the type: "A hub that crashes again and again costs three starts a minute at most (AgainEnv). Then the Reviver waits until it may try again, as long as a session is open". again() counts with AgainEnv, which forgets after a minute (handover.go:59). `stand`, what the last hub had open, is read once and is the same for each try.
- What a user meets: One damaged project folder makes the hub crash at its start. As long as a session is open (up to 12 hours, SessionLimit), it is started again three times a minute and crashes again. Meanwhile the hooks answer that nobody checks. The reason of the crash does not change the next try.
- Repair: Let the wait grow after each minute that failed, and after the third crash start once without the open folders.
- The opponent: Confirmed, dev-next only. The type comment says 'three starts a minute at most', and Run() goes on as long as left.needed() is true. AgainEnv forgets after a minute, and core.go Revive gives each start the same stand. The endless rate is written down as intended; that the cause can never change is the fault. That a damaged project folder makes the hub crash is assumed, not shown. Weight low to medium.

## 9. When the system has no more file watches, each ask reads all changes again, and nobody hears why

- Weight: medium. Kind: no-progress
- Where: SE: se/internal/io/watch/real_other.go marked(); dev-next se/internal/items/index/watch.go follow()/Fresh(); main se/internal/items/watch.go
- Branches: SE main and dev-next
- Proof: real_other.go:122 sets `r.blind` when one folder cannot be watched; only a new open of the watcher clears it (line 76). real_other.go:204-205: before each mark `r.send(sio.Change{Lost: true, Err: r.blind})`. index/watch.go:227 (main watch.go:265) takes only `lost = true`; the field Err is not read there. Each Fresh sends a mark, so each ask flushes with lost, which reads all that differs.
- What a user meets: On Linux with many folders (node_modules, several projects) the limit of inotify is reached. From then on each command and each call of a tool costs one full read of the changes. SE feels slow for good, and no line names the limit or the remedy.
- Repair: Keep the error of the change and make one finding of it, with the remedy (raise fs.inotify.max_user_watches).
- The opponent: Confirmed on both. real_other.go: blind is set when a folder cannot be added, only watch() clears it, and marked() sends Lost before each mark. follow() in the index takes c.Lost and drops c.Err; no code in items reads that field. A flush with lost asks Git for all changed paths and reads them and all known ones. No text in SE names inotify or its limit, outside comments. It needs a low limit of watches on Linux, and newer kernels set it by memory. Such an index is also a way into the endless loop on main (askOwner). Weight medium to low.

## 10. A new hub that needs over 3 s for its first word is ended and started a second time

- Weight: low. Kind: no-progress
- Where: SE: se/internal/io/programs/successor.go
- Branches: SE main and dev-next
- Proof: successor.go:23 `const takeWait = 3 * time.Second`; used at lines 73 and 115 on both. After the limit the successor is ended and a new process is started without the handover, so it does not get the values and the open door of the old hub. It happens once, so it has an end.
- What a user meets: After an update on a slow Windows laptop, the virus scanner reads the new program for 5 s. The started hub is ended just before it is ready, and the second one derives all again. The person sees a longer pause after the update.
- Repair: Give the first word the same time as any start of a hub (startWait) and keep the 3 s only for the steps after it.
- The opponent: Confirmed; successor.go is the same on both. After takeWait (3 s) the successor is ended, the door is closed and p.Detached starts a program with neither. One limit: the next hub still hears from SE_HUB_LEFT (Left.InEnv) which folders and sessions were open; only the values and the socket are lost. The 3 s are there for older builds that do not know the handover. It happens once and has an end. Weight low.

## 11. se-flow: a design that runs out of time or budget is thrown away, and the next run begins it from nothing

- Weight: high. Kind: no-progress
- Where: se-flow: src/node/runner/run.js handInCard (tail, report, the branch `how === 'released'`); src/node/runner/verdict.js:36-37; src/settings.js work_minutes
- Branches: se-flow main and asks-less. The outcome differs: on main a timeout counts as `stopped, kind: 'time'` and raises the model; on asks-less it is `released` and the same model takes it again.
- Proof: asks-less run.js:415-418: the comment of a release holds only `words`, `why` and `tail`; neither the report nor the card.md of the agent goes out. For a design `where` is empty and no branch is pushed. Only the case `e.fault` (line 400) saves the text, into the summary. The settings text says "a later run or a session goes on", but the next claim() writes `card.body` into in/card.md, the text from before the run. A build does go on: its commits are pushed and git.prepare starts from the branch. The end: tries.js:14 `GIVEN_BACK = 2`, then a session gets the card.
- What a user meets: A big design is stopped after 300 minutes. The issue says "released", with the cost. A second run starts at the old text, spends another 300 minutes and the same money, and ends the same way. What the first one wrote is only in the artifact of the run.
- Repair: When the agent left a card.md, put it into the release, as a comment or as an artifact that the next claim lays into in/ as the draft to go on from. Print the report in this comment too.
- The opponent: Confirmed. asks-less: out_of_time gives 'released', and its comment holds words, why and tail, not the report and not the card.md. claim() writes card.body, the text from before, into in/card.md. For a design no branch is pushed. main: 'stopped, kind time' raises the model; there the comment does hold the report, but not the card.md. A budget that ran out is 'stopped' on both, so its comment also holds the report. The text of the settings on asks-less ('a later run or a session goes on') is not true for a design. The draft is still in the artifact of the run, and after two runs that gave it back a session gets the card. Weight medium to high.

## 12. se-flow: a run that used up its budget is repeated on a dearer model with the same budget

- Weight: high. Kind: no-progress
- Where: se-flow: src/node/runner/verdict.js:36; src/node/runner/run.js `const up` (asks-less:409-411, main:371-373); src/settings.js runner_budget_usd
- Branches: se-flow main and asks-less
- Proof: verdict.js:36: `error_max_budget_usd` gives `how: 'stopped', kind: 'budget'`. run.js: `const up = how === 'stopped' && !refusedPush ? higher(c.model) : null` does not look at the kind. The next run has the same `runner_budget_usd` (50). settings.js:12: "No agent is told it." tries.js:53 takes a raised try out of the count of runs that gave a card back, so that brake does not hold here; the top model is the only end.
- What a user meets: A build on haiku uses up its $50. The card goes to sonnet and then to opus, each with $50, and only then does it get the mark for the person. A design that ends this way starts from the old text each time (see the case above).
- Repair: For kind `budget`, do not raise the model: stop at once with the mark with-person, and say in the comment what the run had done.
- The opponent: Confirmed in the lines: verdict.js gives 'stopped, kind budget', and `up` in run.js does not look at the kind. But the cost is held back more than the case says. day_budget_usd is also 50, so after one run of $50 the round starts no run for 24 hours and sessions take the cards. A run that then gets less than $50 (c.budget) ends as 'released', not 'stopped', and raises nothing. A build goes on from its pushed commits. So the three runs of $50 need three days, or starts by hand, or a higher day budget. Weight medium, not high.

## 13. se-flow: a merge whose check takes over 120 minutes, or whose base moves, starts a new check from nothing, without end

- Weight: medium. Kind: no-progress
- Where: se-flow: src/node/runner/merge.js check(), one() with MOVES, due()
- Branches: se-flow main and asks-less. Only asks-less tells the person once (NO_VERDICT, line 484).
- Proof: asks-less merge.js:100: check() always begins with `gh.dispatch(settings.runner_check, branch, {})`; it does not look for a run that is still on its way for the same commit. Line 121: after `CHECK_MIN = 120` it answers `green: null` and leaves that run alone. due() (701) makes each blessed card due again after an hour. Line 493: when the base moved during the check, it merges and checks again, up to `MOVES = 5`; line 550 then: "the next round tries again". main: 140, 160, 346, 349, 395, 506. The comment on the card says: "The tool tries again by itself. You need to do nothing."
- What a user meets: GitHub's runners are busy and the check waits over two hours in the queue. The tool gives up and an hour later queues another one behind it, so the queue gets longer. Or people push into main every 20 minutes and the check takes 31: a blessed card is checked again and again and does not go in.
- Repair: Before the dispatch, look for a run of this check on the same commit that still goes on, and wait for that one. After the third look without a verdict, or the second look that ended because the base moved, tell the integrator the cause.
- The opponent: Confirmed on both. check() begins with gh.dispatch() and never looks for a run on the same commit. After CHECK_MIN it gives green: null and leaves that run alone. due() takes each blessed card again after an hour. When the base moved, the loop goes on up to MOVES = 5, then 'the next round tries again'. No count is kept over the looks. asks-less says NO_VERDICT once for each yes, and only for a check with no verdict, not for a base that moves. The new check for a new base is needed; what is missing is an end or a word to the integrator. Same repair as in 'One look of the merge can pass GitHub's six hours'. Weight medium.

## 14. se-flow page: a first read that breaks off starts again at the first page and drops the cards it had

- Weight: medium. Kind: no-progress
- Where: se-flow: src/page/cockpit.js readRepo(), poll(), start()
- Branches: se-flow main and asks-less
- Proof: asks-less cockpit.js:652: `if (!st.read) { await readRepo(repo); ... }`. readRepo (473-475) first deletes each issue of the repository and sets `st.pages = null`; `st.read = true` comes only after all lists. readList (448) keeps no place where it stopped, and asks open issues in pages of 25. A lost connection (status -1) is no repoError, so it ends the poll. saveSoon() runs only after a read that went through, so a reload begins at nothing too. The comment in start() promises "What has loaded stays on the page". main: 445-447, 621.
- What a user meets: Someone opens the page for the first time on a phone in a train, with 300 open issues, so 12 pages. The connection breaks at page 9. The next poll deletes the 8 pages in memory and asks for page 1. With breaks every minute the page never gets ready; a banner says that there is no connection.
- Repair: Do not delete at the start: read over what is there and take away what the full list does not name at the end, as openList does. Keep the link of the next page in the state of the repository.
- The opponent: Confirmed on both. poll() calls readRepo() while st.read is false. readRepo() first deletes every issue of the repository, and read = true comes only at its end. readList() keeps no next link. A lost connection is no repoError, so the poll ends in its catch, before saveSoon(). The whole effect needs a first read with no saved copy, and breaks more often than one full read takes. Weight low to medium.

## 16. Each edit of one .go file parses every test file of the project

- Weight: high. Kind: grows
- Where: SE. Both branches. dev-next: se/internal/testsel/golang.go lines 317-320, 333, 682 and testsel.go lines 662-720. main: golang.go lines 261-269, 589-597 and testsel.go line 514.
- Branches: both (main and dev-next)
- Proof: dev-next golang.go 317: `atonce.Each(len(ips), func(i int) { ... goTestNames(x, ips[i], dirs[ips[i]], slices.Concat(p.TestGoFiles, p.XTestGoFiles), ...)`. It runs over all packages (`ips := slices.Sorted(maps.Keys(plain))`). Only line 333 asks `touched := every || slices.ContainsFunc(s.changed, ...)`. The hook after an edit takes this path too: testsel.go 716 `selection{changed: []string{p}, ..., dry: true, ...}`. goTestNames does `parser.ParseFile(fset, p, b, parser.SkipObjectResolution|parser.ParseComments)`. main has the same order, one file after the other: line 261 `for _, ip := range slices.Sorted(maps.Keys(plain))`, 263 `goTestNames(...)`, 269 `touched := ...`. Size: main 494 test files (3.4 MB), dev-next 726 (5.1 MB). On dev-next an answer slower than `EditWait = time.Second` is worked out a second time: Soon, lines 685-686, `<-got` then `s := look()`.
- What a user meets: An agent or the person edits one Go file. The hook parses the test files of all packages. On a slow laptop dev-next then says `[SE] not checked yet: which tests the change of X affects. SE looks on`, and does all of it again. On main the hook itself waits for it.
- Repair: Compute `touched` first, and call goTestNames in dry mode only for the touched packages. In Soon, use the first answer when no newer edit or test run came since.
- The opponent: Confirmed on both. goTestNames, which calls parser.ParseFile for each test file, runs over all packages before `touched` is computed; dev-next does it at once for all (atonce.Each), main one after the other. No parsed result is kept. dev-next Soon() throws the first answer away after 1 s and calls look() again. The number of files is right: 494 and 726. The parse of 3 to 5 MB alone should take well under a second on a normal machine (my estimate, not measured), so weight medium, not high.

## 17. main: each look at the texts asks Git for the whole line of history before it asks whether anything changed

- Weight: high. Kind: grows
- Where: SE main: se/internal/checks/owner.go lines 238-258 (look, settled, h.runs); se/internal/checks/ripple.go lines 108-195 (lastPush, newest), 200-240 (Line, settled), 401; se/internal/testsel/traced.go line 20 (runs); se/internal/io/vcs/history.go (toldMost = 8).
- Branches: main only. dev-next uses the merge base and no kept runs here. main-second moves the look beside the lock, but its sight() still calls settled() and runs() first.
- Proof: owner.go look(): `base, err := settled(o.x)` stands before `if o.trace != nil && at == o.looked { return nil }`. settled() calls Line(): `x.VCS.Trailed("HEAD", state.LookLine)`, whose own comment says `it reads the whole history`. Then lastPush() asks `g.Trailed(far+"..HEAD", FitsTrailer)`. newest() asks two `g.Log(a + ".." + b)` for each further place where the work and the dev branch meet. history.go keeps 8 answers. With more than about 4 such places the questions push each other out, so none is found again. I counted 18 places for origin/main..dev-next, which gives up to 34 git logs per look, and 4 to 7 for 11 of the 94 work branches. look() also reads every kept test run each time: `h.runs()` calls E7.seen, which lists `.se/results/` and reads each .json file.
- What a user meets: On main, after each burst of edits on a branch that merged the dev branch often: many starts of git while the lock of the checks is held. The edit hook, `se check` and the prompt wait. This is what pushes the known `look again` case over 30 s on a work laptop.
- Repair: Keep `base` for the pair (tip of HEAD, tip of the dev branch) and ask only these two tips first. Or take over lastPush of dev-next, which asks for one merge base. For the kept runs, look at the newest file name and time, not at all the texts.
- The opponent: Confirmed, main only. look() calls settled() and h.runs() before it compares at with o.looked. settled() runs Line, lastPush and one Log; newest() runs two git logs for each further place. history.go keeps 8 answers, so with few places the answers are found again and only many places push each other out. I count 18 places for main..dev-next too. h.runs() reads every kept result each time. It makes the known case worse, under the same lock. The look of dev-next has no kept runs and asks one merge base. Weight medium.

## 18. At each start of the hub the checks begin again with every file of the project

- Weight: high. Kind: grows
- Where: SE. dev-next: se/internal/checks/owner.go lines 470-525 (pull), 587-608 (again); se/internal/items/index/since.go line 31. main: se/internal/checks/owner.go lines 363-370, 465-486; se/internal/items/since.go lines 50-52.
- Branches: both (main and dev-next)
- Proof: newJournal() makes the mark from `rand.Read(b)`, so after a start no old mark holds and `ch.New` is true. pull(): `anew := ch.New`, then `o.again(tree)`: `for p := range tree { ... if o.reads(p) { o.due[p] = true } }`. The results are only in memory: `o.files, o.inputs, o.outside = map[string]followed{}, ...`. The item index is kept on disk, the checks are not. The same `again` runs for one changed file that restsOn() names (a module.yaml, .gitignore, se.yaml, a template): `if was, in := o.inputs[p]; !anew && restsOn(p) && o.sum(p) != was { anew = ... }`. Size: 1,510 files on main, 2,421 on dev-next.
- What a user meets: Each new start (a new session, an idle stop after 30 minutes, an update, a host that the hub ended) reads and checks the whole project, though nothing changed. dev-next answers `SE still checks the project; remedy: ask again in a moment`, and a push waits. It also makes the known case endless: a host that ends as stuck begins all of this anew.
- Repair: Keep per file the digest, the findings and what they rest on in the state folder, with the version of SE and the digest of the inputs. After a start, make due only what differs. For a changed module.yaml, make due only the files of its folder and those whose findings rest on it.
- The opponent: Confirmed on both. newJournal() draws a random start, so after a start of the index an old mark gives New = true. pull() then calls again(), which clears files, inputs and outside and makes every file due that a rule reads. The owner keeps its results in memory only. A changed file that restsOn() names does the same. On dev-next ahead() reads the texts beside the lock first, which makes it softer but does not spare the work. Weight medium to high.

## 19. The kept answer of the history is thrown away once it is over 1 MB, so it never hits in a long project

- Weight: high. Kind: grows
- Where: SE: se/internal/io/vcs/history.go lines 15-16 (both), dev-next lines 60 and 64. Consumers on dev-next: process/steps.go 108, work/state/state.go 122, state/dropped.go 65, state/review.go 98, work/recover.go 127, app/handin.go 25, land/confirm.go 115.
- Branches: The code is on both. It bites today on dev-next (4,740 commits). On main the answer is at 687 KB of 1,049 KB (3,048 commits).
- Proof: `toldSize = 1 << 20 // a longer one is not`, and `if err == nil && len(said) <= toldSize {` for memory, the same test on dev-next for the file on disk. I measured the answer that Trailed("HEAD") asks for: 1,103,201 bytes on dev-next, which is over 1,048,576. So it is kept neither in memory nor on disk. within(), which would answer each range from that whole answer, then finds none either. On main, Log("HEAD") has 3.5 MB and is never kept.
- What a user meets: Status, next step, the hand-in of a gate, the review of a gate and the check of what a step dropped each start a git log over the whole history again. dropped.go asks it once per output. It took 60 to 90 ms here on Linux; on a work laptop each start costs far more. It came with the growth of the project alone: nobody changed a line.
- Repair: Keep the parsed result for the key asked (only the commits that have the trailer: a few KB), not the raw text of all commits. Raising toldSize only moves the date.
- The opponent: Confirmed by measuring. The git log that Trailed('HEAD') asks for gives 1,103,201 bytes on dev-next, over toldSize = 1,048,576, and 687,219 bytes on main. remembered() keeps a longer answer neither in memory nor on disk, and within() then finds no whole answer. One read took about 0.13 s here on Linux. It bites on dev-next today and on main later. Weight medium. The repair (keep the parsed result for the key) is right.

## 20. The size of the process is worked out from the whole history at each load of the model

- Weight: medium. Kind: grows
- Where: SE. dev-next: se/internal/process/steps.go lines 31-35 and 104-108; callers state/model.go 78, checks/run.go 147, state/status.go 73, testsel/command.go 39, testsel/green.go 148, app/app.go 381. main: se/internal/process/steps.go lines 29 and 54.
- Branches: both (main and dev-next)
- Proof: SizeOf(): `if size, _ := SizeSet(f); size == Full || GoesOn(f, g)`. GoesOn(): `marks, _, err := g.Trailed("HEAD", vc.TrailerStep)`. It applies when se.yaml sets no size. SE's own se.yaml sets none, and there is no process/ folder. checkRun.steps() loads the model for a run of the checks. ReadStatus loads it, and then asks once more: `st.Size = process.SizeOf(x.Files, x.VCS)`. With the case above, on dev-next no answer is kept.
- What a user meets: Every project from before the sizes: each start of a session and each status reads all commits, to learn a fact that does not change back.
- Repair: Once it is `full`, keep that in the state folder for the first commit of the project (it stays true), or write the size into se.yaml at the next push. In ReadStatus, use the answer that the load already gave.
- The opponent: Confirmed on both: SizeOf() calls GoesOn(), which calls Trailed('HEAD') when se.yaml sets no size, and se.yaml of SE sets none on either branch. ReadStatus asks once more. It is a follow-up of the 1 MB case. While the answer is under 1 MB it is kept: on main in the memory of the process, on dev-next also on disk. So it costs little there, and becomes a full read each time only above that size, as on dev-next now. A run of the checks loads the model once for each project state (t.project.read), not for each file. Weight low to medium.

## 21. One new error in one file runs its rule on every file changed since the last push, twice, and again after each commit

- Weight: medium. Kind: grows
- Where: SE. dev-next: se/internal/checks/olds.go lines 24-68, owner.go lines 549-552. main: olds.go lines 25-67, owner.go lines 427-430. main-second changes only byFile there.
- Branches: both (main and dev-next)
- Proof: olds.go: `if more == nil { more = map[string]int{}; for _, q := range ... was.x.Files.(before).changed, p ... { count(t, q, 1, more); count(was, q, -1, more) } }`. count() runs `r.find` over the file of now and over the file at the last push, which it reads with `f.git.Show(f.rev, p)`. `more` lives for one call, that is one file and one rule. The first line of old() sets `t.rests.git = true`, and pull() has `if head := o.history(); head != o.head { ... o.dueWhere(func(f followed) bool { return f.rests.git }) }`.
- What a user meets: A long branch with many changed files and some open errors. Each edit of a file with an error, and each commit for all such files, runs (files with an error) x (files changed) x 2 checks, while the lock that the edit hook waits for is held. Hooks get slower the longer the branch lives without a push.
- Repair: Keep `more` per rule in the run, and the count of a file by (rule, digest). At a new HEAD, ask only for the base of the last push, and make these files due only when that base is another one.
- The opponent: Confirmed on both. In old() the map `more` lives for one call (one rule in one file). When a finding has no old place, count() runs r.find over each changed file as it is now and as it was at the push. t.rests.git makes these files due again at each new HEAD (pull(), history()). It holds only for rules with `places` at the level error or critical, and only for a finding that is new in its file. Weight medium.

## 22. dev-next: each commit makes the look at the texts new, also a commit of code alone, and under the lock

- Weight: medium. Kind: grows
- Where: SE dev-next: se/internal/checks/owner.go lines 328-360.
- Branches: dev-next only. main has the same key; its repair (beside the lock) is on main-second and not on dev-next.
- Proof: `revs := base + " " + head`, `if revs == o.looked { return nil }`, `texts := revs + " " + hashOf(string(wants))`, `if o.still != texts { ... looks(t, g) }`. HEAD is part of both keys, so the second key, made for `the texts are the same`, never hits after a commit. The comment above says: `The caller holds o.mu.`
- What a user meets: In the trial: after each commit, SE reads and compares all texts that changed since the last push again, and an edit hook or `se check` waits for it. It is the same way into `the part is stuck` as the known case.
- Repair: Take the text key from base, the hash of the texts and the hash of the trailers that close looks, without HEAD. Take over the look beside the lock from main-second (1fa44e95c, 651a6fb77, 7a0e84887, b8cdf1c99).
- The opponent: Confirmed on dev-next: revs holds HEAD, and texts holds revs, so after a commit neither key hits and looks() runs again under o.mu. at() then reads each .md file that changed since the last push from Git once more. It is one of the triggers of the known case on dev-next, so repair the two together. HEAD stands in the key because a commit can close looks by its trailer, so the repair must keep these trailers in the key, as it says. main has the same key and is hit too. Weight medium.

## 23. se-flow: each round asks GitHub once for every file that a build will make new, one after the other

- Weight: medium. Kind: grows
- Where: se-flow asks-less: src/node/round.js lines 168-178 (newNames) and 448; src/same-files.js (filesOf); src/moved.js; src/template/built.js lines 26-30 (placeOf).
- Branches: se-flow origin/provisional/asks-less only (not on se-flow main)
- Proof: `for (const { path, since } of files) if (!there.has(path) && !out.has(path)) out.set(path, await moved(request, [path], ...))`. files are the `where` entries of all issues with a blessed design, in build, or sent back to build. placeOf() cuts the note `(new)` off, so a file that does not exist yet counts as one that was moved. moved() asks `commits?sha=<base>&path=...&since=...` for each. The answer is conditional and costs no rate, but each is a round trip, and they are awaited one by one. Line 448 runs it in every whole round, also when neither the base nor an issue changed.
- What a user meets: With many blessed builds that make new files (say 20 issues with 5 new files: 100 requests in a row) the round comes near its limit of 50 s (CALL_S). It then ends with `The round has not ended; call round again`, and the next round asks the same again.
- Repair: Leave out entries marked `(new)`. Keep the answers with the commit of the base as their mark: with the same base nothing can have moved. Ask the rest through github.pool.
- The opponent: Confirmed, asks-less only (newNames is not in main's round.js). placeOf() cuts '(new)' off. newNames() awaits moved() for each path that is not in the tree, one after the other, and a file that never existed gives one request each time. Nothing keeps the result with the commit of the base; the answers are conditional, so they cost time and no rate. With fewer than two files it asks nothing. The 100 requests are an example, not measured. Weight medium.

## 24. dev-next: the hook after an edit reads a whole test file from Git once for each test in it

- Weight: medium. Kind: grows
- Where: SE dev-next: se/internal/testsel/testsel.go lines 715-740 (pending, ranIn, added); traced.go lines 20-35 (runs).
- Branches: dev-next. On main only the read of all kept runs is there: testsel.go line 514, `passed: passed(x.Files)`.
- Proof: `r.tests = slices.DeleteFunc(r.tests, func(t Result) bool { return !ranIn(last, t.ID) && added(x, t.ID) })`. added() does `x.VCS.Show("HEAD", file)` and a search in the text for every single test. ranIn() goes through all tests of all kept runs for every test. `last := runs(x.Files)` reads every `.se/results/<tree>.json` at each edit. I found no code that removes old ones; one worktree here has 32 (2.6 MB).
- What a user meets: A fresh clone or a new cloud session has no kept run. The first edit of a package that many others use affects hundreds to thousands of tests, and SE asks Git for the same few files that often. The more test runs are kept, the slower each edit gets.
- Repair: One map file -> text for the call, and one set of the ids that ran. Keep the parsed runs by file name and time, and remove the oldest files when a new one is written.
- The opponent: Confirmed on dev-next. added() calls VCS.Show('HEAD', file) for each test that no kept run has, with no map by file. ranIn() goes through all tests of all kept runs for each test. runs() reads every .json in .se/results at each edit. I found no code in testsel.go that removes old results, and I did not search all of SE for it. SE keeps one git process for its object reads, so each Show should be cheap; the cost is felt only with thousands of affected tests. Weight low to medium.

## 25. After each merge the work queue reads the whole history again, not only the new commits

- Weight: low. Kind: grows
- Where: SE. dev-next: se/internal/work/module.go lines 323-338. main: se/internal/work/module.go lines 317-331.
- Branches: both (main and dev-next)
- Proof: `more, edge, err := h.Trailed(g.head+".."+head, vc.TrailerStep)`, then `if err == nil && slices.Contains(edge, g.head) && (len(edge) == 1 || len(more) == 0 && len(g.marks) > 0)`. A range that holds a merge has more than one edge. When it also brings a step trailer, the code goes on to `marks, from, err = h.Trailed(head, vc.TrailerStep)`: all commits. What it remembers is lost at each start of the host.
- What a user meets: A project that works in branches and merges them, as SE does: the status band and the queue are late after each merge, more with each month of history. On dev-next that whole read is kept nowhere (the 1 MB case).
- Repair: With several edges, take the old marks and add `more` when g.head is an ancestor of head (one merge-base question): the commits between are exactly what is new. Read all only when it is no ancestor.
- The opponent: The lines are right on both, but the title is too wide. The full read comes after a merge that brings a step trailer, or while no checkpoint is known; a merge without one takes the short way (len(more) == 0). It is one git log for each such merge. The repair does not hold as written: the comment there says that a merge can bring a checkpoint older than a known one, so the order needs the whole log. The new marks would have to be put in their right place, not in front. Weight low.

## 26. main: the whole history with all file names is read to learn one or two commits

- Weight: low. Kind: grows
- Where: SE main: se/internal/app/target.go line 97; se/internal/land/dev.go lines 86 and 90; se/internal/checks/check.go line 237; se/internal/checks/ripple.go line 154; se/internal/vc/resume.go lines 31 and 78.
- Branches: main only. dev-next replaced most of them (Search, Newest, ranges). land/release.go line 176 still does it in a release.
- Proof: target.go, at the end of each step: `head, err := x.VCS.Log("HEAD")`, and then only `head[0].Files` is used. dev.go, at each push to the dev branch: `onMain, err := g.Log(to.base)` and `mine, err := g.Log(work)`, to find where the two part. check.go: `log, err := g.Log("HEAD")`, to find the newest checkpoint. Log asks git for `--name-only`, so git reads the trees of all 3,048 commits. The answer is 3.5 MB, over the 1 MB that history.go keeps.
- What a user meets: The end of a step, a plain `se check`, and `se push` twice, each wait for a read of all commits, longer with each month. On a dev branch with no remote it is part of each look too (ripple.go 154).
- Repair: target.go: `Changed`/`Log` of `HEAD~1..HEAD` instead of all. dev.go: the merge base and the range. check.go: git log with --grep of the trailer and -1. The way of dev-next can be taken over.
- The opponent: Confirmed on main. target.go checked() asks Log('HEAD') and uses head[0].Files. dev.go leave() asks Log of the base and of the work. check.go sinceCheckpoint() and vc/resume.go ask Log for the newest checkpoint. ripple.go lastPush() does it only when no dev branch is found, or on the dev branch without a remote. Log uses --name-only. On dev-next only land/release.go line 176 still asks Log('HEAD'). Weight low to medium.

## 27. dev-next: each start reads again all texts that changed since the index was first built

- Weight: low. Kind: grows
- Where: SE dev-next: se/internal/items/index/index.go, load() (`append(moved, sv.Working...)`) with rebaseMin = 50 and rebaseShare = 4.
- Branches: dev-next. I did not verify it for main.
- Proof: The kept index stands on the commit of its first build. At each start it reads all Markdown files that differ from that commit, not from the last start. The base moves only when these are more than 50 and more than a quarter of all items. So up to a quarter of the 455 Markdown files are read at each start, though none changed since the last one.
- What a user meets: A new session in a project whose index is some weeks old: the first answer about items comes later than it has to, at every start.
- Repair: Write the new base with the kept index each time it is saved while the tree is clean, or keep the digest of each file next to its item.
- The opponent: Confirmed, and it holds for main too: items/index.go load() there has the same `append(moved, sv.Working...)`, rebaseMin = 50 and rebaseShare = 4. The base moves only when over 50 paths and over a quarter of the items differ. So up to 50 files, or a quarter of the items, are read at each start (at most about 110 of 455 on dev-next). These reads are small. Weight low.

## 28. vc/read counts as stuck after 40 s, but its own Git may take 10 minutes

- Weight: high. Kind: lock
- Where: SE: se/internal/msg/contracts.cue (vc/read), se/internal/io/vcs/real.go limitOf, se/cmd/se/vcread.go, se/internal/hub/fault.go, se/internal/hub/parts.go fault
- Branches: Both: origin/main and origin/provisional/dev-next. Also open on origin/provisional/main-second: its contract for vc/read is unchanged (line 938).
- Proof: The contract says `wait: 10 // git reads each file of a big or cold tree` (main 942, dev-next 872) and sets no `stuck`. fault.go: `stuckAfter = n.Wait + cmp.Or(n.Stuck, stuckWait)` with stuckWait = 30 s (main :22/:26, dev-next :23/:27), so 40 s. The Git door allows more: limitOf gives `diff, log, ls-files, status, ...` 10*time.Minute (main real.go:57-62, dev-next :61-66). At 40 s, parts.go fault calls endHost, which ends the program of all module-host parts (main parts.go:85-96, dev-next :80-91). The contract has no `each`, and route.go holds `one.Lock()` around each answer, so a slow log also holds head, show and changed of every caller. A queued ask does not count as stuck, but its caller gives up after about 10 to 13 s. The next host begins the same work by itself: work/module.go Run ends with `m.Refresh(true)`, then derive, history, and vc/read.
- What a user meets: A project with a long history, a cold or big tree, or a virus scanner that slows Git, where one log or status takes over 40 s. The module host ends and starts again about every 40 s. Commands say that version control did not answer, and the step states stay unknown. The brake of 3 faults in a minute never acts, because one fault comes every 40 s. I read this from the code and did not reproduce it.
- Repair: Set `stuck: 600` on vc/read, so the hub's limit is not under the limit of the Git door. Take the rule of main-second too: one stuck part ends the host at most once an hour.
- The opponent: Confirmed on both; I join 'A slow git status or log ends its caller after 40 s' into this one. The contract has wait 10 and no stuck, so the limit is 40 s, and limitOf gives log, status, diff and ls-files 10 minutes. Correction for main: vcPart runs in the daemon there (daemonParts), not in the module host. So p.again and ErrStuck start the whole hub again, and AgainEnv does not stop it, for it counts only starts within one minute. On dev-next the module host with all its parts ends. It needs one git command over 40 s; not reproduced. Weight medium to high.

## 30. pull() lists the whole tree with Git under the same lock of the checks

- Weight: medium. Kind: lock
- Where: SE: se/internal/checks/owner.go pull, called by work and answer
- Branches: Both. It also stays on main-second after the repair of the look (pull :492, answer lock :789).
- Proof: dev-next: work() locks at :174 and calls o.pull(). pull() (:454) asks files/since, then `Tree(o.x.VCS)` :465 and `o.again(tree)` :504 with o.mu held. answer() locks at :779 and calls o.pull() inside the lock. main: :147, :339, :350, :385, and answer :635 to pull. `o.mark = ch.Mark` is set only at the end, so a host that ends in the middle has kept nothing.
- What a user meets: The first check after a start, after se.yaml or another base file changed, or after a branch change (the index says All or New), in a big or cold tree. A check of one file waits for the whole list. Over 30 s, the host ends and the next one lists again.
- Repair: Read the tree before the lock is taken, and take the lock only to compare the mark and to put the result in. ahead() on dev-next (:204-222) has this shape already.
- The opponent: Confirmed on both. work() and answer() call pull() with o.mu held. pull() asks files/since, and after a start, a full change or a changed base file it runs Tree() and again(), which reads the inputs and asks for the files that are gone. o.mark is set at the end only. On main-second pull() is still called under the lock too. It needs a git listing over 30 s to end the host; a shorter one only makes the hooks wait. Weight medium. It belongs in the same repair as the known case.

## 31. next/get derives all step states inside the ask, under the one lock of the Work module

- Weight: medium. Kind: lock
- Where: SE: se/internal/work/part.go, se/internal/work/module.go Refresh, derive, handover
- Branches: Both: main part.go:40-41 and module.go:212-215, :370-384, :539-540; dev-next part.go:44-45 and module.go:218-221, :376-390, :596-597.
- Proof: The answer begins with `_ = m.Refresh(true)`. Refresh holds m.mu for the whole of derive(): m.history() and state.Read(steps, g, m.Files), which make many vc/read calls. The watches of steps, items and the minute derive under the same lock, and count, moved and answer wait for it. The contract gives `wait: 30`, so the ask counts as stuck at 60 s. The history that was read is kept in the module's memory only.
- What a user meets: `se next`, or the state after a session start, in a project with a long history: the caller hears nothing for 30 s and gets a refusal. At 60 s the module host ends, and the next one reads the checkpoints again.
- Repair: Derive beside the lock, one derivation at a time, and lock only to swap the result in. While one runs, next/get answers from the last states and says that they are being read again.
- The opponent: Confirmed on both: the answer begins with m.Refresh(true), Refresh holds m.mu over derive(), and moved(), touched() and the others wait for that lock. Wait 30 gives stuck at 60 s. One limit makes it rarer than the case says: each vc/read inside has a wait of 10 s, and an error there ends the derivation with a fault. So 60 s need many calls of a few seconds each, or a wait behind another derivation. Weight low to medium.

## 32. ids/take reads all local branches under one lock for all projects

- Weight: medium. Kind: lock
- Where: SE: se/internal/vc/ids.go Take, known, BranchIDs.read; se/cmd/se/vcread.go
- Branches: Both: main ids.go:84 (lock), :322-355 (read) and vcread.go:21, :65; dev-next ids.go:85, :323-356 and vcread.go:20, :62.
- Proof: `t.mu.Lock(); defer t.mu.Unlock()` covers all of Take, with known(w) and b.read(w, tips). read() asks `VCS.Files(tip)` for each new tip, and `VCS.Show(tip, p)` for each .md file that the working tree lacks. `b.tips[tip] = true` comes only when a whole branch is read. `ids := vc.NewIDs()` stands outside `h.Each`, so all projects of the machine share the lock. The contract has no wait: the caller gives up after 1.5 to 3 s, and 30 s counts as stuck. BranchIDs is only in memory.
- What a user meets: The first `se id` (or a tool that takes an ID) in a clone with many local branches with old documents, or in a partial clone where each Show may fetch. It gets no answer. Asked again, it waits behind the first one. After 30 s the host ends, and the read begins again.
- Repair: Read the branches before IDs.mu is taken, with one lock per project, and keep the lock only for the draw. Give the contract a `wait: 60`.
- The opponent: Confirmed on both. Take() holds t.mu over known(), which calls b.read() for each tip, and one IDs object serves every project of the process. The caller waits for the bus wait, 5 s by default, not 1.5 to 3 s. What is read stays in memory branch by branch, so a second ask in the same process goes on from there; it begins from nothing only after a restart. On main ids/take runs in the daemon, so a stuck one starts the whole hub again, not the host. Weight low to medium.

## 33. The sentinel counts as stuck after 3 s, but one Git call in it may take 20 s

- Weight: medium. Kind: lock
- Where: SE: contracts.cue sentinel/check (main: guard/check), se/internal/sentinel/verdict.go and look.go, se/cmd/se/sentinel.go (main)
- Branches: dev-next: proven with the Git calls. main: the same 3 s limit and a harder end, but I found no Git call in se/internal/guard, so there it is a risk and not a proven case.
- Proof: Both contracts: `stuck: 3 // a tool call waits 2 s for it` (line 565). dev-next Git calls in the verdict: `p.VCS.Remotes()` verdict.go:114, `at.VCS.Show("HEAD", p)` look.go:170, `at.VCS.Head(...)` acts.go:107. Hurry (part/part.go:43) stops only the wait for another part's Git, not its own call; rev-parse, config and cat-file have 20 s (real.go:63-64). On main the sentinel is a part of the daemon (cmd/se/sentinel.go:25-45), so a stuck one goes to p.again and ErrStuck (daemon.go:310): the whole hub starts again.
- What a user meets: A slow disk just after waking, or a virus scanner: a tool call waits 2 s and passes unchecked. The program of the sentinel ends, and its warm Git process goes with it, so the next call is slow too. On main all sessions lose the hub for a moment.
- Repair: Give the sentinel's Git a limit under the wait of the hook (Real has a `limit` field: 1 s with Hurry). On that limit it answers with what it knows, and does not get ended.
- The opponent: Confirmed; I join 'The guard has 3 s, the git that it asks has up to 10 minutes' into this one. Both contracts say stuck: 3, and rev-parse, config, cat-file and symbolic-ref have 20 s. Hurry spares only the wait for another part's git. It is proven for main too: guard/place.go calls rd.Standing(at.VCS, ...), which asks DefaultBranch(), Branch() and Head() for a push. There the guard is a part of the daemon, so the whole hub starts again. On dev-next only the program 'judge' ends; three ends within a minute make it broken, and it stays down for a minute. Many of these answers come from Git's files without a git program, so it needs a cold or very slow disk. Weight medium.

## 34. A project tool answers one line at a time, and the wait for the turn uses up the time limit

- Weight: medium. Kind: lock
- Where: SE: se/internal/io/programs/node.go Lines.Ask; se/internal/toolfile/run.go
- Branches: dev-next only. main has neither toolfile/ nor node.go.
- Proof: node.go:76-85: `begin := time.Now(); l.turn.Lock()` and then `time.AfterFunc(max(limit-time.Since(begin), 0), ... Kill())`. run.go:30 sets `callLimit = 590 * time.Second`, used at :190. run.go process() keeps one process per tool and session. The contract of tool/run has `each: true`, so the hub passes the asks on at once, and they meet at this lock.
- What a user meets: An agent runs a long command of a tool and asks a short one meanwhile, such as `look` in se-flow. The short one waits silently for up to 590 s. If the long one took nearly all of that, the short one gets almost no time: its process is killed, and the agent hears that the command took too long and may have done a part, though it did nothing.
- Repair: Refuse a waiting ask after a few seconds with the name of the command that runs, and start the limit when the turn begins.
- The opponent: Confirmed, dev-next only. Lines.Ask takes `begin` before l.turn.Lock(), and the kill comes after max(limit - time.Since(begin), 0). callLimit is 590 s, one process serves a tool and a session, and tool/run has each: true, so the asks meet at this lock. An ask that waited nearly 590 s has its process killed at once and hears 'it may have done a part'. It needs two calls at the same time in one session, one of them very long. If the limit starts at the turn, the wait for the turn needs a bound of its own, or the hub's limit (600 s + 30 s) is reached. Weight low to medium.

## 35. A round that is cut at 50 s keeps nothing that it read and begins again

- Weight: medium. Kind: lock
- Where: se-flow: src/commands/round.js, src/node/round.js, src/node/cards-source.js cardsFor
- Branches: Both se-flow branches: main round.js:45 and :432, commands/round.js:34, cards-source.js:60; provisional/asks-less round.js:52 and :578, commands/round.js:36, cards-source.js:60.
- Proof: In a session the round runs in `within(CALL_S, work)` with CALL_S = 50. door.js within/again: a call past the limit throws. cardsFor does `const out = await github.read(...); if (copy) copy.save(at);`, so the copy is saved only after the whole read. The comments that the round reads are saved only near its end (`if (src.save) src.save()`). No `finally` saves them.
- What a user meets: The integrator's first round in a project with many cards, or on a slow connection. The answer says to call again with the same words, but the next call asks GitHub for all the same answers. If the read does not fit in 50 s, the round never ends, and it spends the rate limit. A project whose read fits in 50 s never meets this.
- Repair: Save the copy in a `finally` in cardsFor and in round, with its old time, so it does not count as a full read. The next call then uses the saved answers with their marks and ETags.
- The opponent: Confirmed on both; I join 'a round that needs over 50 s is cut and asked again, with no count' into this one. deps.read calls cardsFor, which saves its copy only after github.read has ended. commands/round.js saves only asked.json in its finally, and the comments are saved by src.save() near the end of the round. So a first read that does not fit in 50 s never comes further by round alone. With a copy from an earlier read, most answers cost little. Weight medium.

## 36. The MCP server runs all tool calls in one chain, and the round measures its time only from its turn

- Weight: medium. Kind: lock
- Where: se-flow: src/commands/mcp.js run; src/node/round.js t0 and cut; src/node/red.js
- Branches: Both have the chain: main mcp.js:102, asks-less mcp.js:104. The long call before it is worse on asks-less: push can run the design's tests (push.js:31, red.js LIMIT_MS = 10 min). red.js is not on main.
- Proof: `if (m && /^tools\//.test(m.method)) last = last.then(async () => say(await answer(m, at)));`. The round takes `t0` when it starts (main :155, asks-less :186) and decides `cut = now - t0 > CUT_S * 1000` (main :430, asks-less :576). round.js says itself that a cloud session cuts a tool call after 60 s. The server goes on with a call that the client has cut.
- What a user meets: An agent hands in with push while red_tests is on. The call is cut after 60 s, and each next call (look, help, tools/list) waits behind it and is cut too, so the tool looks dead for up to 10 minutes. For the integrator: a round that waited 20 s behind another call and then ran 45 s was cut, but the round counts its words as heard, so they are not said again.
- Repair: Take the time of arrival in mcp.js and count the 50 s and 55 s from there. Answer a call that waits over some seconds with the name of the call that runs.
- The opponent: Confirmed on both: mcp.js chains each tools/ message on `last`, and the round takes t0 when it starts. asks-less makes it worse: push runs red() with LIMIT_MS = 10 minutes, but only where red_tests is on, and its default is off. Without that, the calls before a round are short, so the wait is seconds. Weight low to medium.

## 37. One look of the merge can pass GitHub's six hours, and the check then starts from nothing

- Weight: low. Kind: lock
- Where: se-flow: src/node/runner/merge.js look and check; workflows/merge.yml
- Branches: Both: main merge.js:40, :44, :142-161, :446; asks-less merge.js:45, :49, :102-122, :632. I read the workflow file on asks-less only.
- Proof: A look takes a new card until LOOK_MIN = 200. One check may wait CHECK_MIN = 120 min, and once more 120 min after a red job. A moved base starts it again, up to MOVES = 5 times. The job has `timeout-minutes: 360` and one lane (`group: flow-merge`). check() always starts a new run with `gh.dispatch(...)` and does not first look for a green run on the same commit.
- What a user meets: Several blessed outputs wait, and one has a hanging or twice-run check: all others wait behind it for hours. If GitHub ends the job, the next look begins up to an hour later and runs the same check again. With checks of about half an hour it is rare to pass six hours, but the wait in line is normal.
- Repair: Take a new card, or start a check again, only while the time left covers its longest wait. Before the dispatch, use a green run that exists for the same commit.
- The opponent: Confirmed on both. A look takes a new card until LOOK_MIN = 200 minutes; one check may wait 120 minutes and once more 120 after a red job, and a moved base repeats it. 200 + 240 is over the 360 minutes of the job. asks-less merge.yml has timeout-minutes: 360 and one lane; for main I rest on the code of the tool. It overlaps with 'a merge whose check takes over 120 minutes': both need check() to look first for a run on the same commit. The own point here is that no card is begun which does not fit in the time left. Rare. Weight low.

## 38. A kept answer on the page goes out again only after a whole poll has succeeded

- Weight: low. Kind: lock
- Where: se-flow: src/page/cockpit.js poll
- Branches: main only. Repaired on provisional/asks-less (:638 sends while a read runs, and the pump after `finally`).
- Proof: main :608 `if (running) return schedule();` sends nothing. The only `outbox.pump()` of the poll is at :640, inside the `try`, after readChanges, openList and fillDetails. Any error of these reads jumps to `catch` and skips it.
- What a user meets: On a weak connection the person blesses a card, and the first try fails. Each later poll fails at one of its list reads, or takes long, so the answer stays on the phone, although its own short write might get through. It also goes out when the person hides the page.
- Repair: Take the two lines of asks-less: pump while a read runs, and pump after the `finally`.
- The opponent: Confirmed on main only: poll() returns with schedule() while a read runs, and outbox.pump() stands inside the try after all reads, so any error skips it. An answer also goes out when a new one is given, after a start of the page that went through, and when the page is hidden. asks-less sends during a read and after the finally, so it is repaired there; the repair is to bring asks-less into main. Weight low.
