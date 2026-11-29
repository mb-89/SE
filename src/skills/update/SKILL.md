---
name: update
description: 'Update SE and everything the project relies on to the newest releases, across breaking releases too, then follow the upgrade guide between the versions: the one command SE''s start report names, /se:update. Use when the person runs /se:update, says yes to the report''s update line, or asks to update SE or the components. Every session''s start already runs it before the agent gets control; by hand where the start''s lines say it stopped or failed.'
---

# Update (SE)

The one update the start report names ([docs/boot.md](../../../docs/boot.md#the-update)). Every step
is mechanical: the command decides from versions alone, and you follow what it prints.

1. **Run the update** in the project's checkout, the session's main checkout:
   `se update --se <se> --root <main checkout>` (`se` is the binary the start places, on the
   session's PATH as `~/.se/bin/se`). It
   - brings the checkout to the newest tip of its branch, and stops where that needs a merge over
     local changes or one that conflicts, discarding nothing;
   - moves SE to its newest release, across a major too (a project holds no SE pin);
   - places the session's components at their locks and leaves every tracked file as it is: it
     changes the session, never the branch, and names each pin and lock a newer release waits for;
   - with `--pins`, only where your work is that pin's move (the issue that owns it, or the
     person's own request to move it), also moves each of the project's own pins whose newest
     release lies beyond it to that release, in `se.toml` or the `go.mod` it names, and every lock
     to the newest release its pin admits; a worker or integrator whose issue owns no pin never
     passes it;
   - prints what moved, then the sections of the upgrade guides between the versions left and
     the versions taken, SE's first, in the order to follow them.
2. **A stop**: an update whose `Checkout:` line says it stops did nothing else. Pass that line on
   to the person and start no other work on the checkout until they have decided.
3. **Follow the sections** it printed, in order: every step, then its check; each section names
   where it comes from. A section that names a command runs it; a check that fails is fixed before
   the next section.
4. **Commit** what `--pins` and the sections changed (`se.toml`, `se.lock`, a `go.mod`, the
   sections' edits), committing after each section, where the work model lets this session commit
   ([work-model](../../../guidance/work/00-work-model.md)); else name the changed files for the person.
5. **What another repository moves**: a line that names a component's own pin is a ticket for that
   component's repository, filed as the work model's tickets for other repositories are.
6. **Restart** where SE moved as a Claude Code plugin (its line says so), so the new SE loads.
7. **Report once**: what moved, and what is left with why. Run the update again to confirm: it
   moves nothing and prints `the update is done`.
