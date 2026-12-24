# The port of Git and the set of all doors stand apart

**A user notices nothing.** A developer writes `doorset.IO` for `sio.IO`, and `vcport.VersionControl` for `sio.VersionControl`. `NotChecked` is in
`notchecked`, and `Quote` in `programs/shellword`. `v.Need(remedy)` is `notchecked.Need(v, remedy)`. The values of Git, such as a commit and a tag, stay in `sio`.

- **The harm it prevents:** a new question to Git reached each user of a clock, 91 % of SE.
- **The one rule:** what changes often is a package of its own, and only who uses it imports it.
- **What is lost:** the ports no longer stand in one file. `io.go` is now one file for each port in `se/internal/io`.
- **The number of the tool is too good.** `io.go` is gone, so its 15 commits drop out of the count. By the port that each commit changed, the reach is 46.0 %, not 21.4 %.
- **The count of functions that are not pure is no gain.** It falls from 775 to 631, for the analyzer does not know the new package of the port of Git. The functions are the same.
- **Three folders beside the doors are no doors.** `contracts()` in `checks/boundary/imports.go` names them, and the import check holds for them as for any module.
- **It comes back** by a move of the names into `sio`.
