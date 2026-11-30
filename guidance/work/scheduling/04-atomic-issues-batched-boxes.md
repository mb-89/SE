---
name: scheduling-atomic-issues-batched-boxes
description: 'scheduling: Atomic issues, batched boxes.'
---

## Atomic issues, batched boxes

Every issue stays atomic, one goal closed by the landing that completes it, and a box runs a batch
of them, so a box does not restart for small things. The person, 29 Nov:

> So the reason why I said put multiple things into one issue is actually just because I don't
> want boxes to restart for small things, right? If you have to do 10 things that all belong
> together, just do them all together. That doesn't necessarily mean that they all have to be in
> one issue. It could be 4 issues.

> Okay, so basically from now on, a box owns a part, and as long as there's something to do on
> that part, that one box will do it. I guess that's the way to do it. A box could also own
> multiple parts.

> And I guess at no point can there be two boxes that own the same part running at the same time.

- **A part is a label** `part:<name>` with a one-line description, which `work_tickets.py part add
  <name> --says "<text>"` creates and `part list` lists; the repository's labels are the list of
  parts.
  - SE gives every work issue exactly one at filing, `file --part <name>`, which refuses an
    unknown part or a second; `--fix` labels a bug fix `fix`.
  - An issue that needs two parts is two issues, the one natively blocked by the other.
- **A box owns its parts through leases**, as a Kafka consumer owns its partitions and a Kubernetes
  lease has one holder: the branch `claims/part/<name>`. Its commit names the box, which its one
  branch names; the leases are the one record of which parts a box owns.
  - It is written by git push under a lease on the ref (`--force-with-lease`), and is a branch as
    a cloud session's proxy refuses a push outside `refs/heads/`; the branch sweep and the leftover
    report leave the branches below `claims/part/` alone.
  - A take expects no ref and git refuses it where one stands, so two boxes never hold one part
    at once; a renewal or an end expects the commit it read.
- **`se box start [--part <name>]...`** takes the leases of the parts given, else of the oldest
  ready issue's part (a fix only where no other work is ready).
  - It claims every ready issue on them whose native blockers are closed or in the batch, each
    with a Started comment naming the box's one branch: the first as `start` starts it, the rest
    on the same branch.
  - Its session title names every issue, `SE/<repo>/worker/<n>+<m>/<first issue's title>`, and
    its prompt names the others as Scope rows and the box's branch.
- **`se queue pull --box <branch>`** is the box's poll: it renews the box's leases, where it holds
  none takes the part of the oldest ready issue no box holds, and claims each ready issue on its
  parts, blockers first, one another box or batch waits on first, oldest first among equals.
  - A new fix or an issue whose blocker landed comes back on the next pull.
  - An empty answer means the box is done, and its leases are released.
- **Renewal and the sweep:** each pull renews; `se box end` releases a box's leases.
  - The sweep (`se box sweep`, and every pull and box start) frees a lease whose last renewal is
    older than `[workers] claim_timeout_hours` or whose box's branch is gone.
  - A box that works one issue past that timeout loses its lease, keeps its claims and takes no
    new work on that part.
- **Delivery:** the box delivers each issue from its one branch in that order, one landing each,
  closing what its report fixes. While an issue of its batch stays claimed on the branch, the
  landing keeps the branch and its worktree; the box merges the integration branch back and goes
  on. `start <n>` leases its issue's part too, and refuses one another box holds, naming it.
