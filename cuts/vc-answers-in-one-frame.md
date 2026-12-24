# The answers of vc/read and vc/write share their frame

- **What is different, inside `se/internal/vc/serve`:** each of 16 ops wrapped the error of Git by itself. Now an op gives the error, and one place
  wraps it, with the same words. An op reads its arguments once, when they are checked.
- **For whom:** nobody notices it. One case differs: when the manifest of the module does not name a door, the refusal says so by itself, and no
  longer inside "the op failed".
- **The harm it prevented:** none. **The one rule:** one place says what a failed op of Git means. **What is lost:** nothing.
- **How it comes back:** take `serve.go` from the commit before.
