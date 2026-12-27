# The issues of the sweep that are done, with the proof

**Provisional.** Checked on 27 December 2026 against `main` 4205a597e. Each commit here is an ancestor of it (`compare` of GitHub says "ahead" or "identical").
I ran no test for this table: "test on main" says that the test stands there. No issue was changed.

## Done: they can be closed with this proof

| Number | What is done | The commit of main and its files | The test on main | What to know before it is closed |
| --- | --- | --- | --- | --- |
| 2762 | The editor offers the values that a port may take. | `730b28f80`: `se/internal/resolve/complete.go`, `complete_test.go`. `4205a597e`: `se/internal/lsp/offers.go`, which calls it, and `offers_test.go` | `TestCompleteOffersOnlyMatchingTypes`, `TestCompleteOffersLinks`, `TestCompleteValuesPassCheck`, `TestTheEditorIsOfferedTheValuesOfThePort` | It waits as a design and has no yes. So `close` of the flow tool, which asks for a yes, may refuse it. |
| 2719 | Every error of SE has an ID, a cause and a remedy, in one register. | `ae4e7effd`, `26a2f4b73`: `se/internal/errid/`, `se/internal/cli/line.go`, the `module.yaml` files | the check of the errors, by type: no other text compiles | It is a cover issue. Its parts 2772 to 2775 and 2777 are closed as completed, and 2771 as not planned. Its hand-in `45e825fb3` changes no file. |
| 2720 | A warning shows its reason in the shell, in the tools of an agent and in typed commands. | `2a7535011`: `se/internal/cli/line.go` (`Warning`), `se/internal/mcp/server.go`, `se/internal/agent/typed/typed.go` | `line_test.go`, `server_test.go`, `typed_test.go` beside them | OP1 and OP2 point to #2548 and #2776. Both are closed as not planned, so nothing is lost with them. |
| 2757 | The core, the module host and the commands over the hub. | `c8307d941`: `se/internal/app/requests_test.go`, `se/internal/hub/forward.go`, `se/cmd/se/answers.go` and others | `TestCoreNamesNoModule`, `TestEveryStoryCommandAnswers`, `TestPendingOnlyShrinks` | Its parts 2783, 2784 and 2785 are closed as completed. On GitHub #2760 and #2651 still wait for it. #3029 wants it left alone until the new flow tool is in. |

## Done but for a rest: not to be closed as it stands

| Number | What is on main | What is left, and why I disagree with "done" |
| --- | --- | --- |
| 2505 | An item stays on the version of its template: `f6d410d6f` and `62d584f7e`, `se/internal/sedoc/freeze.go`, `se/internal/items/findings.go`; test `TestFrozenUntilMoved`. | OP2 is still true: `startItems` in `se/cmd/se/items.go` gives the index no reporter. So the warning "a newer version is there" reaches nobody. That is a small repair in code first. The commit `c0f52992d` that the sweep names holds only the blessed text. |
| 2553 | SE asks its rules before each tool call: `a30e76fed`, `se/internal/agent/bridgehead/bridgehead.go`, `se/internal/agent/doors/hook.go`. | The text says that a refused question refuses the call. On main it passes, with "SE did not check this tool call" (`bridgehead.go`, the case `err != nil`). That is another behaviour than the one that was blessed, and the person was never asked. #3030 asks it now (OP2). Close it after that answer. OP1 is gone: the door reads no words of the hub any more. |

## Not done yet: they stand in se-flow only, and not in SE's copy of the tool

SE's copy is built from `fb30868`. None of these commits is in it. #3029 brings all of them.

| Number | The commits of se-flow's main | What else is needed in SE before it is closed |
| --- | --- | --- |
| 2905 | `1f79cc3`: a field report shows where the time went, in shares | the copy. Part 7, a sign of life once a minute, is there for a run on GitHub (`src/node/runner/agent.js`); for a session I found none |
| 2866 | `88ca492`, `2921bb0`: a design names the decision records that it touches | the copy, and `records: ch5/i2/records.md` in `flow.yaml` |
| 2815 | `f8a78bd`, `b9f6c5b`, `f5b5fc8`, `5ef2c17`: a build is held to its design | the copy, and `red_tests`, `contracts` and `shared_files` in `flow.yaml` |
| 2593 | `8068d83`: a blessed design stays as it was blessed | the copy. OP2, SE's own request `work/bless`, is a small clean-up that still needs a place |
| 2445 | `816a56d`: when each stream ends, and whether that is in time | the copy, and a line `streams:` in `flow.yaml` with the new `ch6/i2/streams.yaml`. The sweep calls it done; `where` of the issue names these two files of SE, and main has no such line |
| 2567 | `080a0fd`: the map of the progress, on the tab Plan of the cockpit | nothing of the copy: the cockpit comes from se-flow's own address and shows the map. But the names of SE's streams are missing there until the two files of 2445 are in main. They stand on the trial branch, `bde9a1339` and `e9a7f6fb1` |
