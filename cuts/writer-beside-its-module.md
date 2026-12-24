# The writer of work/state stands beside the module

- **What is different:** `state.Writer` is `work.Writer`. Only the Work module writes work/state, but 20 packages built the writer.
  It takes the states themselves, and no longer a function that can fail: the one caller handed in a function that never did.
- **For whom:** a developer. Its tests are `se/internal/work/writer_test.go` and `hubfindings_test.go`.
- **The harm it prevented:** none. **The one rule:** the one that writes a value has the writer. **What is lost:** nothing; a user does not notice it.
- **How it comes back:** move the three files to `se/internal/work/state`.
- **The tests:** a file that claims a contract case may import no package of an element, and the check takes `work/state` for one. So `statesOf`, which makes the states for
  these tests, stands in `hubfindings_test.go`.
