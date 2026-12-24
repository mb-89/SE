# The state folder uses the real path of the files door

**Nearly nobody notices.** `statedir` had a loop of its own that resolved the links of a path. Now it uses `wholefile.RealPath`.

- **The harm it prevents:** the state of SE is written into the repository through a link.
- **The one rule:** compare real paths.
- **What is different:** a link to a folder in the repository that is not there yet is refused too. Before, SE did not see it. On Windows a short name (`RUNNER~1`) is made long too.
- **It comes back** with the function `resolved` of 17 lines.
