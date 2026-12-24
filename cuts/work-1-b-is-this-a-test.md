# Whether a file is a test is asked of keep

- **What is different:** `checks.IsTest` is `keep.IsTest`, and `isCode` of the checks is `keep.IsCode`, with the same patterns. The work, the test runner and the retro ask it there.
- **For whom:** a developer. No check says anything else.
- **The harm that it prevents:** the work imported all checks for one question about a path. This link was a part of the circle of 16 modules.
- **The one rule:** a question that needs a path alone stands below the modules.
- **What is lost:** nothing. The `isCode` of `testsel` stays: it asks for the languages whose tests SE can run, which are others.
- **How it comes back:** move `se/internal/keep/code.go` into `requirements.go` and `rules.go` of the checks.
