# The reader of tests no longer breaks on a test that ends early

- **What is different:** `testSpan` broke with a Go error on a test inside a block when a line of one sign, such as `}`, came before its own end. It reads on now. The other
  texts give the same tests with the same hash: compared on 60,000 made texts and on each test file of SE.
- **For whom:** a project in which somebody writes a test of JavaScript or Python and saves it half done. The check then gives an answer.
- **The harm that it prevents:** a check that ends in the middle. **The one rule:** look at a sign only where the line has one. **What is lost:** nothing.
- **How it comes back:** take `len(l) > indent` out of `testSpan` in `requirements.go`.
