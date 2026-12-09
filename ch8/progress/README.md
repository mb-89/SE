# Worker notes, one file per item (chapter 8, second run)

Each note gives the state when its item landed. Later items closed some of what a note calls open. The open points of round 2 are in `ch8/chapter8.md`, not here.

Lines that later items closed:
- `i5-checks.md`: the door puts `export SE_CHAT=<chat>; ` in front of the command. Changed by fix-r1 (CR-13 #815): the door adds `--chat <id>` to each `se` call.
- `i9-suite.md`: "Waiting for CR-13 #815". fix-r1 built it.
- `i1-push.md`: "Pushes with uncommitted changes ... are not built". fix-r2 built them (review-r2 #3).
- `i1-push.md`: the "Still red" list. Each of these cases passes now.
- `i2-runme.md`: the real release source and the OS door's real package operations are not built. i9-suite built them.
- `i3-state.md`: "Stuck: F35.v needs the shell door". i5-checks built the door.
- `i8-os.md`: "F40.vd fails until `se push release` says "tested on"". i1-push built that.
