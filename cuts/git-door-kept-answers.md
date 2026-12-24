# One form of a place, and one way to keep an answer for the next program

- **What is different:** a folder is told from another one at the same path by the number that `files.Number` gives, in memory as in the kept
  file. Before, memory used the file system's own compare, and the kept file that number. The two kept files (where the repository is, its settings)
  share the read, the write, the version and the age. Their names and their content are as before, so an older SE reads them.
- **The harm that it prevents:** an answer of git about a repository that a person removed and made again.
- **The one rule that does:** the number of the folder, its owner, and the size and time of its Git settings are the same.
- **What is lost:** Windows tells a folder by the time at which it was made, and no more by its index on the disk. A system that is neither Linux
  nor Windows gives no number, so there the settings file alone tells (SE is not tested on one). A new repository has a new settings file in both.
- **How it comes back:** revert `place` in `se/internal/io/vcs/kept.go`, and `remembered.go`.
